package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	userapp "github.com/rebeccapanel/rebecca/internal/app/user"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
)

var namespaceMu sync.Mutex

type namespaceRow struct {
	ID                 int64  `json:"admin_id"`
	Username           string `json:"username"`
	Slug               string `json:"slug"`
	Enabled            bool   `json:"enabled"`
	Users              int64  `json:"user_count"`
	Domain             string `json:"subscription_domain"`
	StoreName          string `json:"store_name"`
	SupportID          string `json:"support_id"`
	CustomAppearance   bool   `json:"custom_appearance"`
	InheritGlobalTheme bool   `json:"inherit_global_theme"`
}
type namespaceUpdate struct {
	ID                 int64   `json:"admin_id"`
	Slug               string  `json:"slug"`
	Enabled            bool    `json:"enabled"`
	StoreName          *string `json:"store_name"`
	SupportID          *string `json:"support_id"`
	InheritGlobalTheme *bool   `json:"inherit_global_theme"`
}

func (s *Server) namespaceRows(ctx context.Context, only int64) ([]namespaceRow, error) {
	q := `SELECT a.id,a.username,COALESCE(a.subscription_settings,'{}'),COALESCE(a.subscription_domain,''),(SELECT COUNT(*) FROM users u WHERE u.admin_id=a.id AND COALESCE(u.status,'')!='deleted') FROM admins a WHERE COALESCE(a.status,'')!='deleted'`
	args := []any{}
	if only > 0 {
		q += " AND a.id=?"
		args = append(args, only)
	}
	q += " ORDER BY a.username"
	rows, e := s.db.QueryContext(ctx, q, args...)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []namespaceRow{}
	for rows.Next() {
		var r namespaceRow
		var raw string
		if e = rows.Scan(&r.ID, &r.Username, &raw, &r.Domain, &r.Users); e != nil {
			return nil, e
		}
		r.Slug, r.Enabled = userapp.ZomorodNamespace(json.RawMessage(raw))
		r.StoreName, r.SupportID, r.CustomAppearance = namespaceProfile(raw, r.ID, r.Username)
		r.InheritGlobalTheme = !r.CustomAppearance
		var opts map[string]json.RawMessage
		if json.Unmarshal([]byte(raw), &opts) == nil {
			if value, ok := opts[userapp.ZomorodInheritThemeKey]; ok {
				_ = json.Unmarshal(value, &r.InheritGlobalTheme)
			}
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
func (s *Server) updateNamespace(ctx context.Context, id int64, u namespaceUpdate) error {
	namespaceMu.Lock()
	defer namespaceMu.Unlock()
	u.Slug = strings.TrimSpace(u.Slug)
	if u.Slug == "" && u.Enabled {
		return errors.New("A private slug is required")
	}
	if u.Slug != "" && !userapp.ValidZomorodNamespaceSlug(u.Slug) {
		return errors.New("Use lowercase letters, digits, hyphens or underscores (max 32)")
	}
	dir := ""
	if u.StoreName != nil || u.SupportID != nil {
		zomorodLock.Lock()
		defer zomorodLock.Unlock()
		glob, e := s.SubscriptionSettings(ctx)
		if e != nil {
			return e
		}
		dir = zomorodDataTemplates()
		if glob.CustomTemplatesDirectory == nil || filepath.Clean(*glob.CustomTemplatesDirectory) != dir || glob.SubscriptionPageTemplate != zomorodTemplate || glob.TemplateDefaults["subscription_page_template"] {
			return errors.New("Activate the installed Zomorod template first")
		}
	}
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	rows, e := tx.QueryContext(ctx, `SELECT id,COALESCE(subscription_settings,'{}') FROM admins WHERE COALESCE(status,'')!='deleted'`)
	if e != nil {
		return e
	}
	var current string
	found := false
	for rows.Next() {
		var aid int64
		var raw string
		if e = rows.Scan(&aid, &raw); e != nil {
			rows.Close()
			return e
		}
		if aid == id {
			found = true
			current = raw
			continue
		}
		slug, _ := userapp.ZomorodNamespace(json.RawMessage(raw))
		if u.Slug != "" && slug == u.Slug {
			rows.Close()
			return errors.New("This private slug is already assigned")
		}
	}
	if e = rows.Err(); e != nil {
		rows.Close()
		return e
	}
	rows.Close()
	if !found {
		return sql.ErrNoRows
	}
	m := map[string]json.RawMessage{}
	if e = json.Unmarshal([]byte(current), &m); e != nil {
		return e
	}
	if m == nil {
		m = map[string]json.RawMessage{}
	}
	if u.Slug == "" {
		delete(m, userapp.ZomorodNamespaceSlugKey)
		delete(m, userapp.ZomorodNamespaceEnabledKey)
	} else {
		m[userapp.ZomorodNamespaceSlugKey], _ = json.Marshal(u.Slug)
		m[userapp.ZomorodNamespaceEnabledKey], _ = json.Marshal(u.Enabled)
	}
	if u.InheritGlobalTheme != nil {
		m[userapp.ZomorodInheritThemeKey], _ = json.Marshal(*u.InheritGlobalTheme)
	}
	var restore func()
	committed := false
	if dir != "" {
		restore, e = editNamespaceStore(id, m, dir, u.StoreName, u.SupportID)
		if e != nil {
			return e
		}
		defer func() {
			if !committed {
				restore()
			}
		}()
	}
	encoded, e := json.Marshal(m)
	if e != nil {
		return e
	}
	res, e := tx.ExecContext(ctx, `UPDATE admins SET subscription_settings=? WHERE id=? AND COALESCE(subscription_settings,'{}')=?`, string(encoded), id, current)
	if e != nil {
		return e
	}
	n, e := res.RowsAffected()
	if e != nil {
		return e
	}
	if n != 1 && string(encoded) != current {
		return errors.New("Settings changed; refresh and retry")
	}
	e = tx.Commit()
	committed = e == nil
	return e
}
func (s *Server) handleZomorodNamespaces(w http.ResponseWriter, r *http.Request) {
	p, _ := r.Context().Value(adminContextKey).(adminPrincipal)
	own := r.URL.Path == "/api/myaccount/zomorod-namespace"
	if !own && p.Role != "full_access" {
		writeError(w, 403, "Owner access required")
		return
	}
	only := int64(0)
	if own {
		only = p.ID
	}
	switch r.Method {
	case http.MethodGet:
		rows, e := s.namespaceRows(r.Context(), only)
		if e != nil {
			writeError(w, 500, "Cannot read admin namespaces")
			return
		}
		writeJSON(w, 200, rows)
	case http.MethodPut:
		var u namespaceUpdate
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
		d.DisallowUnknownFields()
		if e := d.Decode(&u); e != nil || d.Decode(new(any)) != io.EOF {
			writeError(w, 400, "Invalid namespace")
			return
		}
		id := u.ID
		if own {
			id = p.ID
		}
		if id <= 0 {
			writeError(w, 400, "Select an admin")
			return
		}
		if e := s.updateNamespace(r.Context(), id, u); e != nil {
			writeError(w, 400, e.Error())
			return
		}
		rows, e := s.namespaceRows(r.Context(), only)
		if e != nil {
			writeError(w, 500, "Cannot read updated namespaces")
			return
		}
		writeJSON(w, 200, rows)
	default:
		writeError(w, 405, "Method not allowed")
	}
}
