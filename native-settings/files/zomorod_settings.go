package api

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"
)

const zomorodTemplate = "subscription/zomorod-rebecca-0.1.1-preview.html"

var zomorodLock sync.Mutex
var zomorodScript = regexp.MustCompile(`(?s)<script id="rebecca-theme">window\.__REBECCA_THEME_CONFIG__=(.*?);</script>`)
var zomorodLang = regexp.MustCompile(`data-zomorod-default-lang="([a-z]+)"`)
var zomorodColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
var zomorodTime = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

type zomorodDownload struct {
	Name     string `json:"name"`
	URL      string `json:"url"`
	Language string `json:"language"`
}
type zomorodApp struct {
	Name          string            `json:"name"`
	Platform      string            `json:"platform"`
	IconURL       string            `json:"icon_url"`
	Recommended   bool              `json:"recommended"`
	ImportURL     string            `json:"import_url"`
	Description   map[string]string `json:"description"`
	DownloadLinks []zomorodDownload `json:"download_links"`
}
type zomorodTheme struct {
	Headers map[string]string `json:"headers"`
	Apps    []zomorodApp      `json:"apps,omitempty"`
}
type zomorodEdit struct {
	Config             zomorodTheme `json:"config"`
	Lang               string       `json:"lang"`
	Revision           string       `json:"revision"`
	InheritGlobalTheme *bool        `json:"inherit_global_theme,omitempty"`
}

func zomorodHTTPS(v string) bool {
	u, e := url.Parse(v)
	return e == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && len(v) <= 2048
}
func zomorodAllowed(v string, set ...string) bool {
	for _, s := range set {
		if v == s {
			return true
		}
	}
	return false
}
func validateZomorod(v zomorodEdit) error {
	if !zomorodAllowed(v.Lang, "fa", "en", "ru", "zh") {
		return errors.New("Invalid default language")
	}
	h := v.Config.Headers
	if len(h) > 14 {
		return errors.New("Too many theme options")
	}
	for k, x := range h {
		switch k {
		case "x-zomorod-theme-layout":
			if !zomorodAllowed(x, "original", "neon", "atlas", "glass") {
				return errors.New("Invalid layout")
			}
		case "x-zomorod-theme-primary", "x-zomorod-theme-secondary":
			if !zomorodColor.MatchString(x) {
				return errors.New("Invalid color")
			}
		case "x-zomorod-show-configs", "x-zomorod-show-wireguard", "x-zomorod-show-ping", "x-zomorod-show-apps", "x-zomorod-show-announcement":
			if !zomorodAllowed(x, "true", "false") {
				return errors.New("Invalid toggle")
			}
		case "x-zomorod-announcement-mode":
			if !zomorodAllowed(x, "always", "scheduled") {
				return errors.New("Invalid announcement mode")
			}
		case "x-zomorod-announcement-times":
			if len(x) > 300 {
				return errors.New("Too many announcement times")
			}
			if x != "" {
				for _, t := range strings.Split(x, ",") {
					if !zomorodTime.MatchString(t) {
						return errors.New("Invalid announcement time")
					}
				}
			}
		case "x-zomorod-announcement-duration":
			n, e := strconv.Atoi(x)
			if e != nil || n < 1 || n > 1440 {
				return errors.New("Invalid duration")
			}
		case "x-zomorod-store-name-b64", "x-zomorod-support-id-b64":
			b, e := base64.StdEncoding.DecodeString(x)
			if e != nil || !utf8.Valid(b) || len(b) > 1200 {
				return errors.New("Invalid encoded text")
			}
			if k == "x-zomorod-store-name-b64" && utf8.RuneCount(b) > 80 {
				return errors.New("Brand is too long")
			}
			if k == "x-zomorod-support-id-b64" && !zomorodHTTPS(string(b)) {
				return errors.New("Support URL must use HTTPS")
			}
		default:
			return errors.New("Unknown theme option")
		}
	}
	if h["x-zomorod-announcement-mode"] == "scheduled" && h["x-zomorod-announcement-times"] == "" {
		return errors.New("At least one announcement time required")
	}
	if len(v.Config.Apps) > 80 {
		return errors.New("Too many apps")
	}
	for _, a := range v.Config.Apps {
		if strings.TrimSpace(a.Name) == "" || len(a.Name) > 400 || a.Platform == "" || len(a.Platform) > 120 || a.ImportURL != "" || a.IconURL != "" && !zomorodHTTPS(a.IconURL) || len(a.DownloadLinks) > 40 {
			return errors.New("Invalid application")
		}
		for k, d := range a.Description {
			if !zomorodAllowed(k, "fa", "en") || len(d) > 1200 {
				return errors.New("Invalid app description")
			}
		}
		for _, d := range a.DownloadLinks {
			if d.Name == "" || len(d.Name) > 320 || len(d.Language) > 40 || !zomorodHTTPS(d.URL) {
				return errors.New("Invalid download link")
			}
		}
	}
	return nil
}
func readZomorod(data []byte) (zomorodEdit, error) {
	var v zomorodEdit
	m := zomorodScript.FindSubmatch(data)
	l := zomorodLang.FindSubmatch(data)
	if len(m) != 2 || len(l) != 2 || len(zomorodScript.FindAllIndex(data, 2)) != 1 || len(zomorodLang.FindAllIndex(data, 2)) != 1 {
		return v, errors.New("Unexpected Zomorod template format")
	}
	if e := json.Unmarshal(m[1], &v.Config); e != nil {
		return v, e
	}
	v.Lang = string(l[1])
	sum := sha256.Sum256(data)
	v.Revision = hex.EncodeToString(sum[:])
	return v, nil
}
func editZomorod(data []byte, v zomorodEdit) ([]byte, error) {
	if e := validateZomorod(v); e != nil {
		return nil, e
	}
	if _, e := readZomorod(data); e != nil {
		return nil, e
	}
	cfg, e := json.Marshal(v.Config)
	if e != nil {
		return nil, e
	}
	cfg = bytes.ReplaceAll(cfg, []byte("{{"), []byte(`\u007b\u007b`))
	cfg = bytes.ReplaceAll(cfg, []byte("{%"), []byte(`\u007b%`))
	out := zomorodScript.ReplaceAllFunc(data, func(_ []byte) []byte {
		return append(append([]byte(`<script id="rebecca-theme">window.__REBECCA_THEME_CONFIG__=`), cfg...), []byte(`;</script>`)...)
	})
	out = zomorodLang.ReplaceAllFunc(out, func(_ []byte) []byte { return []byte(`data-zomorod-default-lang="` + v.Lang + `"`) })
	return out, nil
}
func (s *Server) handleZomorodSettings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPut {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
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
	path := filepath.Join(expected, zomorodTemplate)
	resolved, e := filepath.EvalSymlinks(path)
	if e != nil || resolved != path {
		writeError(w, 409, "Zomorod template path is unavailable or not a regular file")
		return
	}
	info, e := os.Stat(path)
	if e != nil || !info.Mode().IsRegular() || info.Size() > 4*1024*1024 {
		writeError(w, 409, "Invalid Zomorod template")
		return
	}
	raw, e := os.ReadFile(path)
	if e != nil {
		writeError(w, 500, "Cannot read Zomorod template")
		return
	}
	current, e := readZomorod(raw)
	if e != nil {
		writeError(w, 409, e.Error())
		return
	}
	if r.Method == http.MethodGet {
		writeJSON(w, 200, current)
		return
	}
	var desired zomorodEdit
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256*1024))
	dec.DisallowUnknownFields()
	if e = dec.Decode(&desired); e != nil {
		writeError(w, 400, "Invalid theme settings")
		return
	}
	if e = dec.Decode(new(any)); e != io.EOF {
		writeError(w, 400, "Invalid trailing content")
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
	f, e := os.CreateTemp(filepath.Dir(path), ".zomorod-theme-*")
	if e != nil {
		writeError(w, 500, "Template directory is not writable by the panel")
		return
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	e = f.Chmod(info.Mode().Perm())
	if e == nil {
		_, e = f.Write(out)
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
	if e != nil {
		writeError(w, 500, "Cannot save template atomically")
		return
	}
	result, _ := readZomorod(out)
	writeJSON(w, 200, result)
}
