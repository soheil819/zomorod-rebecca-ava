package user

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

const ZomorodInheritThemeKey = "zomorod_inherit_global_theme"

var themeConfigMarker = regexp.MustCompile(`(?s)<script id="rebecca-theme">window\.__REBECCA_THEME_CONFIG__=(.*?);</script>`)

// Only layout and two palette colors are inherited. Store branding, support,
// language, notification options, app list, and all other template bytes stay private.
func mergeZomorodGlobalTheme(private, global string) string {
	a, b := themeConfigMarker.FindStringSubmatch(private), themeConfigMarker.FindStringSubmatch(global)
	if len(a) != 2 || len(b) != 2 || len(themeConfigMarker.FindAllStringIndex(private, 2)) != 1 || len(themeConfigMarker.FindAllStringIndex(global, 2)) != 1 {
		return private
	}
	var own, def map[string]json.RawMessage
	if json.Unmarshal([]byte(a[1]), &own) != nil || json.Unmarshal([]byte(b[1]), &def) != nil {
		return private
	}
	var oh, gh map[string]string
	if json.Unmarshal(own["headers"], &oh) != nil || json.Unmarshal(def["headers"], &gh) != nil || oh == nil {
		return private
	}
	for _, k := range []string{"x-zomorod-theme-layout", "x-zomorod-theme-primary", "x-zomorod-theme-secondary"} {
		if v, ok := gh[k]; ok {
			oh[k] = v
		} else {
			delete(oh, k)
		}
	}
	raw, e := json.Marshal(oh)
	if e != nil {
		return private
	}
	own["headers"] = raw
	raw, e = json.Marshal(own)
	if e != nil {
		return private
	}
	text := strings.ReplaceAll(string(raw), "{{", `\u007b\u007b`)
	text = strings.ReplaceAll(text, "{%", `\u007b%`)
	return themeConfigMarker.ReplaceAllStringFunc(private, func(string) string {
		return `<script id="rebecca-theme">window.__REBECCA_THEME_CONFIG__=` + text + `;</script>`
	})
}
func (s Service) inheritZomorodGlobalTheme(ctx context.Context, adminID *int64, content string) string {
	if adminID == nil || s.templates == nil {
		return content
	}
	admins, e := s.repo.adminLinkSettings(ctx, []int64{*adminID})
	if e != nil {
		return content
	}
	var opt map[string]any
	if json.Unmarshal(admins[*adminID].SubscriptionSettings, &opt) != nil {
		return content
	}
	name, _ := opt["subscription_page_template"].(string)
	inherit, _ := opt[ZomorodInheritThemeKey].(bool)
	if !inherit || name != fmt.Sprintf("subscription/zomorod-admin-%d-0.1.1-preview.html", *adminID) {
		return content
	}
	global, e := s.templates.ReadTemplateContent(ctx, "subscription_page_template", nil)
	if e != nil {
		return content
	}
	return mergeZomorodGlobalTheme(content, global.Content)
}
