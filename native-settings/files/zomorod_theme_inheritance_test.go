package user

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestZomorodInheritedPaletteKeepsPrivateBrand(t *testing.T) {
	own := `<html><script id="rebecca-theme">window.__REBECCA_THEME_CONFIG__={"headers":{"x-zomorod-theme-layout":"glass","x-zomorod-theme-primary":"#123456","x-zomorod-theme-secondary":"#654321","x-zomorod-store-name-b64":"cHJpdmF0ZQ==","x-zomorod-show-apps":"false"},"apps":[{"name":"own"}]};</script></html>`
	global := `<script id="rebecca-theme">window.__REBECCA_THEME_CONFIG__={"headers":{"x-zomorod-theme-layout":"neon","x-zomorod-theme-primary":"#E05265","x-zomorod-theme-secondary":"#7F1D1D","x-zomorod-store-name-b64":"Z2xvYmFs","x-zomorod-show-apps":"true"}};</script>`
	out := mergeZomorodGlobalTheme(own, global)
	m := themeConfigMarker.FindStringSubmatch(out)
	if len(m) != 2 {
		t.Fatal("bad config")
	}
	var c struct {
		Headers map[string]string   `json:"headers"`
		Apps    []map[string]string `json:"apps"`
	}
	if e := json.Unmarshal([]byte(m[1]), &c); e != nil {
		t.Fatal(e)
	}
	if c.Headers["x-zomorod-theme-layout"] != "neon" || c.Headers["x-zomorod-theme-primary"] != "#E05265" || c.Headers["x-zomorod-store-name-b64"] != "cHJpdmF0ZQ==" || c.Headers["x-zomorod-show-apps"] != "false" || len(c.Apps) != 1 {
		t.Fatal("incorrect inheritance")
	}
	if !strings.Contains(out, "</script></html>") {
		t.Fatal("template corrupted")
	}
}
