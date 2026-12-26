package api

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestZomorodEdit(t *testing.T) {
	raw := []byte(`<html data-zomorod-default-lang="fa"><script id="rebecca-theme">window.__REBECCA_THEME_CONFIG__={"headers":{"x-zomorod-theme-layout":"original"}};</script><p>{{ user.username }}</p></html>`)
	v, e := readZomorod(raw)
	if e != nil {
		t.Fatal(e)
	}
	v.Lang = "en"
	v.Config.Headers["x-zomorod-theme-layout"] = "glass"
	v.Config.Headers["x-zomorod-store-name-b64"] = base64.StdEncoding.EncodeToString([]byte("</script>{{evil}}"))
	out, e := editZomorod(raw, v)
	if e != nil {
		t.Fatal(e)
	}
	parsed, e := readZomorod(out)
	if e != nil || parsed.Lang != "en" || parsed.Config.Headers["x-zomorod-theme-layout"] != "glass" || !strings.Contains(string(out), "{{ user.username }}") {
		t.Fatal("wrong edit", e)
	}
	v.Config.Headers["x-zomorod-theme-layout"] = "../../etc"
	if _, e = editZomorod(raw, v); e == nil {
		t.Fatal("invalid layout accepted")
	}
	v.Config.Headers["x-zomorod-theme-layout"] = "glass"
	v.Config.Apps = []zomorodApp{{Name: "test", Platform: "android", IconURL: "javascript:alert(1)"}}
	if _, e = editZomorod(raw, v); e == nil {
		t.Fatal("unsafe URL accepted")
	}
}
