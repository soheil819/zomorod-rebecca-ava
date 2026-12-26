package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	userapp "github.com/rebeccapanel/rebecca/internal/app/user"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
)

func zomorodReadRegular(path string) ([]byte, os.FileMode, error) {
	real, e := filepath.EvalSymlinks(path)
	if e != nil || real != path {
		return nil, 0, fmt.Errorf("invalid template path")
	}
	f, e := os.Stat(path)
	if e != nil || !f.Mode().IsRegular() || f.Size() > 4*1024*1024 {
		return nil, 0, fmt.Errorf("invalid template file")
	}
	raw, e := os.ReadFile(path)
	return raw, f.Mode().Perm(), e
}
func zomorodAtomicWrite(path string, data []byte, mode os.FileMode) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".zomorod-admin-*")
	if e != nil {
		return e
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	e = f.Chmod(mode)
	if e == nil {
		_, e = f.Write(data)
	}
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e == nil {
		e = os.Rename(tmp, path)
	}
	return e
}
func scopedZomorodRevision(v *zomorodEdit, inherit bool) {
	v.InheritGlobalTheme = &inherit
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s:%t", v.Revision, inherit)))
	v.Revision = hex.EncodeToString(sum[:])
}
func (s *Server) handleZomorodAdminAppearance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPut {
		writeError(w, 405, "Method not allowed")
		return
	}
	principal, _ := r.Context().Value(adminContextKey).(adminPrincipal)
	own := r.URL.Path == "/api/myaccount/zomorod-appearance"
	id := principal.ID
	if !own {
		if principal.Role != "full_access" {
			writeError(w, 403, "Owner access required")
			return
		}
		var e error
		id, e = strconv.ParseInt(r.URL.Query().Get("admin_id"), 10, 64)
		if e != nil || id <= 0 {
			writeError(w, 400, "Select an admin")
			return
		}
	}
	if id <= 0 {
		writeError(w, 403, "Missing admin")
		return
	}
	zomorodLock.Lock()
	defer zomorodLock.Unlock()
	settings, e := s.SubscriptionSettings(r.Context())
	if e != nil {
		writeError(w, 500, "Cannot read subscription settings")
		return
	}
	dataDir := os.Getenv("REBECCA_DATA_DIR")
	if dataDir == "" {
		dataDir = "/var/lib/rebecca"
	}
	expected := filepath.Join(dataDir, "templates")
	if settings.CustomTemplatesDirectory == nil || filepath.Clean(*settings.CustomTemplatesDirectory) != expected || settings.SubscriptionPageTemplate != zomorodTemplate || settings.TemplateDefaults["subscription_page_template"] {
		writeError(w, 409, "Activate the installed Zomorod template first")
		return
	}
	var oldRaw string
	if e = s.db.QueryRowContext(r.Context(), `SELECT COALESCE(subscription_settings,'{}') FROM admins WHERE id=? AND COALESCE(status,'')!='deleted'`, id).Scan(&oldRaw); e != nil {
		writeError(w, 404, "Admin not found")
		return
	}
	overrides := map[string]json.RawMessage{}
	if e = json.Unmarshal([]byte(oldRaw), &overrides); e != nil {
		writeError(w, 409, "Invalid existing admin template settings")
		return
	}
	if overrides == nil {
		overrides = map[string]json.RawMessage{}
	}
	var existing, custom string
	_ = json.Unmarshal(overrides["subscription_page_template"], &existing)
	_ = json.Unmarshal(overrides["custom_templates_directory"], &custom)
	name := fmt.Sprintf("subscription/zomorod-admin-%d-0.1.1-preview.html", id)
	if custom != "" && filepath.Clean(custom) != expected || existing != "" && existing != zomorodTemplate && existing != name {
		writeError(w, 409, "Existing custom admin template is not managed by Zomorod")
		return
	}
	path := filepath.Join(expected, name)
	source := filepath.Join(expected, zomorodTemplate)
	if existing == name {
		source = path
	}
	raw, mode, e := zomorodReadRegular(source)
	if e != nil {
		writeError(w, 409, "Cannot read Zomorod template")
		return
	}
	current, e := readZomorod(raw)
	if e != nil {
		writeError(w, 409, "Invalid Zomorod template format")
		return
	}
	inherit := existing != name
	if value, ok := overrides[userapp.ZomorodInheritThemeKey]; ok {
		_ = json.Unmarshal(value, &inherit)
	}
	scopedZomorodRevision(&current, inherit)
	if r.Method == http.MethodGet {
		writeJSON(w, 200, current)
		return
	}
	var desired zomorodEdit
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256*1024))
	dec.DisallowUnknownFields()
	if e = dec.Decode(&desired); e != nil || dec.Decode(new(any)) != io.EOF {
		writeError(w, 400, "Invalid appearance settings")
		return
	}
	if desired.Revision != current.Revision {
		writeError(w, 409, "Template changed; refresh before saving")
		return
	}
	out, e := editZomorod(raw, desired)
	if e != nil {
		writeError(w, 400, e.Error())
		return
	}
	// Preserve existing, independently selected files if the admin switched templates.
	var previous []byte
	var previousMode os.FileMode
	if _, e = os.Lstat(path); e == nil {
		if existing != name {
			writeError(w, 409, "Existing unselected admin template requires review")
			return
		}
		previous, previousMode, e = zomorodReadRegular(path)
		if e != nil {
			writeError(w, 409, "Invalid existing admin template")
			return
		}
	} else if !os.IsNotExist(e) {
		writeError(w, 500, "Cannot inspect template")
		return
	}
	// The global directory was validated by resolving the existing template. The admin path is fixed to a numeric ID.
	if e = zomorodAtomicWrite(path, out, mode); e != nil {
		writeError(w, 500, "Cannot save admin template")
		return
	}
	rollback := func() {
		if previous != nil {
			_ = zomorodAtomicWrite(path, previous, previousMode)
		} else {
			_ = os.Remove(path)
		}
	}
	flags := map[string]bool{}
	if e = json.Unmarshal(overrides["template_defaults"], &flags); e != nil && len(overrides["template_defaults"]) != 0 {
		rollback()
		writeError(w, 409, "Invalid existing template flags")
		return
	}
	if flags == nil {
		flags = map[string]bool{}
	}
	flags["subscription_page_template"] = false
	overrides["template_defaults"], _ = json.Marshal(flags)
	overrides["subscription_page_template"], _ = json.Marshal(name)
	if desired.InheritGlobalTheme != nil {
		inherit = *desired.InheritGlobalTheme
	} else {
		inherit = false
	}
	overrides[userapp.ZomorodInheritThemeKey], _ = json.Marshal(inherit)
	encoded, e := json.Marshal(overrides)
	if e != nil {
		rollback()
		writeError(w, 500, "Cannot encode admin settings")
		return
	}
	result, e := s.db.ExecContext(r.Context(), `UPDATE admins SET subscription_settings=? WHERE id=? AND COALESCE(subscription_settings,'{}')=?`, string(encoded), id, oldRaw)
	if e != nil {
		rollback()
		writeError(w, 500, "Cannot save admin appearance")
		return
	}
	n, e := result.RowsAffected()
	if e != nil || n != 1 && string(encoded) != oldRaw {
		rollback()
		writeError(w, 409, "Settings changed; refresh before saving")
		return
	}
	next, _ := readZomorod(out)
	scopedZomorodRevision(&next, inherit)
	writeJSON(w, 200, next)
}
