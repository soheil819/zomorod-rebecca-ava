package api

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	userapp "github.com/rebeccapanel/rebecca/internal/app/user"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"
)

var storeTelegram = regexp.MustCompile(`^@?[A-Za-z0-9_]{4,64}$`)

func zomorodDataTemplates() string {
	d := os.Getenv("REBECCA_DATA_DIR")
	if d == "" {
		d = "/var/lib/rebecca"
	}
	return filepath.Join(d, "templates")
}
func namespaceProfile(raw string, id int64, username string) (string, string, bool) {
	var m map[string]json.RawMessage
	if json.Unmarshal([]byte(raw), &m) != nil {
		return username, "", false
	}
	name, support := username, ""
	var val string
	if json.Unmarshal(m["subscription_profile_title"], &val) == nil && strings.TrimSpace(val) != "" {
		name = val
	}
	if json.Unmarshal(m["subscription_support_url"], &val) == nil {
		support = val
	}
	var selected string
	_ = json.Unmarshal(m["subscription_page_template"], &selected)
	rel := fmt.Sprintf("subscription/zomorod-admin-%d-0.1.1-preview.html", id)
	if selected != rel {
		return name, support, false
	}
	b, _, e := zomorodReadRegular(filepath.Join(zomorodDataTemplates(), rel))
	if e != nil {
		return name, support, false
	}
	v, e := readZomorod(b)
	if e != nil {
		return name, support, false
	}
	if b, e := base64.StdEncoding.DecodeString(v.Config.Headers["x-zomorod-store-name-b64"]); e == nil && len(b) > 0 && utf8.Valid(b) {
		name = string(b)
	}
	if b, e := base64.StdEncoding.DecodeString(v.Config.Headers["x-zomorod-support-id-b64"]); e == nil && utf8.Valid(b) && len(b) > 0 {
		support = string(b)
	}
	return name, support, true
}

// Change only the selected store's brand/support fields, keeping other appearance fields and the global template intact.
// The caller commits the merged native admin JSON and calls rollback if the DB transaction fails.
func editNamespaceStore(id int64, m map[string]json.RawMessage, dir string, store, support *string) (func(), error) {
	var selected, custom string
	_ = json.Unmarshal(m["subscription_page_template"], &selected)
	_ = json.Unmarshal(m["custom_templates_directory"], &custom)
	name := fmt.Sprintf("subscription/zomorod-admin-%d-0.1.1-preview.html", id)
	if custom != "" && filepath.Clean(custom) != dir || selected != "" && selected != zomorodTemplate && selected != name {
		return nil, fmt.Errorf("Existing custom admin template is not managed by Zomorod")
	}
	target := filepath.Join(dir, name)
	source := filepath.Join(dir, zomorodTemplate)
	if selected == name {
		source = target
	}
	raw, mode, e := zomorodReadRegular(source)
	if e != nil {
		return nil, e
	}
	v, e := readZomorod(raw)
	if e != nil {
		return nil, e
	}
	if v.Config.Headers == nil {
		v.Config.Headers = map[string]string{}
	}
	if store != nil {
		s := strings.TrimSpace(*store)
		if !utf8.ValidString(s) || utf8.RuneCountInString(s) > 80 {
			return nil, fmt.Errorf("Invalid store name")
		}
		if s == "" {
			delete(v.Config.Headers, "x-zomorod-store-name-b64")
		} else {
			v.Config.Headers["x-zomorod-store-name-b64"] = base64.StdEncoding.EncodeToString([]byte(s))
		}
	}
	if support != nil {
		s := strings.TrimSpace(*support)
		if storeTelegram.MatchString(s) {
			s = "https://t.me/" + strings.TrimPrefix(s, "@")
		}
		if s == "" {
			delete(v.Config.Headers, "x-zomorod-support-id-b64")
		} else if !zomorodHTTPS(s) {
			return nil, fmt.Errorf("Support must be an HTTPS URL or Telegram username")
		} else {
			v.Config.Headers["x-zomorod-support-id-b64"] = base64.StdEncoding.EncodeToString([]byte(s))
		}
	}
	out, e := editZomorod(raw, v)
	if e != nil {
		return nil, e
	}
	var previous []byte
	var previousMode os.FileMode
	if _, e = os.Lstat(target); e == nil {
		if selected != name {
			return nil, fmt.Errorf("Unselected admin template requires review")
		}
		previous, previousMode, e = zomorodReadRegular(target)
		if e != nil {
			return nil, e
		}
	} else if !os.IsNotExist(e) {
		return nil, e
	}
	flags := map[string]bool{}
	if e = json.Unmarshal(m["template_defaults"], &flags); e != nil && len(m["template_defaults"]) != 0 {
		return nil, fmt.Errorf("Invalid existing template flags")
	}
	if flags == nil {
		flags = map[string]bool{}
	}
	flags["subscription_page_template"] = false
	if e = zomorodAtomicWrite(target, out, mode); e != nil {
		return nil, e
	}
	m["template_defaults"], _ = json.Marshal(flags)
	m["subscription_page_template"], _ = json.Marshal(name)
	if _, ok := m[userapp.ZomorodInheritThemeKey]; !ok && selected != name {
		m[userapp.ZomorodInheritThemeKey], _ = json.Marshal(true)
	}
	return func() {
		if previous != nil {
			_ = zomorodAtomicWrite(target, previous, previousMode)
		} else {
			_ = os.Remove(target)
		}
	}, nil
}
