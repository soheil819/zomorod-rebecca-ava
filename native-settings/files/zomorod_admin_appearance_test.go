package api

import (
	"encoding/json"
	adminapp "github.com/rebeccapanel/rebecca/internal/app/admin"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func TestZomorodAdminNamespacesAndAppearance(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("REBECCA_DATA_DIR", dir)
	s, e := New(Config{Database: "sqlite:///" + filepath.ToSlash(filepath.Join(dir, "test.db")), CertificateBase: filepath.Join(dir, "cert"), ExternalAppsBase: filepath.Join(dir, "apps"), JWTAccessTokenExpireMinutes: 1440})
	if e != nil {
		t.Fatal(e)
	}
	defer s.db.Close()
	hash, e := adminapp.HashPassword("pass123")
	if e != nil {
		t.Fatal(e)
	}
	for _, a := range []struct {
		id         int
		name, role string
	}{{1, "root", "full_access"}, {2, "reseller-qa", "standard"}, {3, "other-qa", "standard"}} {
		if _, e = s.db.Exec(`INSERT INTO admins(id,username,hashed_password,role,permissions,status,subscription_settings) VALUES(?,?,?,?,?,'active','{"subscription_profile_title":"keep"}')`, a.id, a.name, hash, a.role, "{}"); e != nil {
			t.Fatal(e)
		}
	}
	dir = filepath.Join(dir, "templates")
	if e = os.MkdirAll(filepath.Join(dir, "subscription"), 0755); e != nil {
		t.Fatal(e)
	}
	raw := []byte(`<html data-zomorod-default-lang="fa"><script id="rebecca-theme">window.__REBECCA_THEME_CONFIG__={"headers":{"x-zomorod-theme-layout":"original"}};</script></html>`)
	if e = os.WriteFile(filepath.Join(dir, zomorodTemplate), raw, 0644); e != nil {
		t.Fatal(e)
	}
	if _, e = s.db.Exec(`UPDATE subscription_settings SET custom_templates_directory=?,subscription_page_template=?,template_defaults='{"subscription_page_template":false}'`, dir, zomorodTemplate); e != nil {
		t.Fatal(e)
	}
	owner := sqliteAdminToken(t, s)
	login := sqliteJSONRequest(s, "POST", "/api/admin/token", "", `{"username":"reseller-qa","password":"pass123"}`)
	if login.Code != 200 {
		t.Fatal(login.Code)
	}
	var token struct {
		AccessToken string `json:"access_token"`
	}
	if e = json.Unmarshal(login.Body.Bytes(), &token); e != nil {
		t.Fatal(e)
	}
	reseller := "Bearer " + token.AccessToken
	route := "/api/settings/subscriptions/zomorod/namespaces"
	if r := sqliteJSONRequest(s, "GET", route, reseller, ""); r.Code != http.StatusForbidden {
		t.Fatal("reseller accessed owner list", r.Code)
	}
	if r := sqliteJSONRequest(s, "PUT", route, owner, `{"admin_id":2,"slug":"alpha","enabled":true}`); r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
	if r := sqliteJSONRequest(s, "PUT", route, owner, `{"admin_id":3,"slug":"alpha","enabled":true}`); r.Code != 400 {
		t.Fatal("duplicate accepted", r.Code)
	}
	if r := sqliteJSONRequest(s, "PUT", "/api/myaccount/zomorod-namespace", reseller, `{"admin_id":3,"slug":"beta","enabled":true}`); r.Code != 200 {
		t.Fatal(r.Code)
	}
	var meta string
	if e = s.db.QueryRow(`SELECT subscription_settings FROM admins WHERE id=2`).Scan(&meta); e != nil {
		t.Fatal(e)
	}
	var m map[string]any
	_ = json.Unmarshal([]byte(meta), &m)
	if m["zomorod_namespace_slug"] != "beta" || m["subscription_profile_title"] != "keep" {
		t.Fatal("owner isolation/merge failed")
	}
	aRoute := "/api/settings/subscriptions/zomorod/admin-appearance?admin_id=2"
	if r := sqliteJSONRequest(s, "GET", aRoute, reseller, ""); r.Code != 403 {
		t.Fatal("reseller accessed another admin appearance", r.Code)
	}
	r := sqliteJSONRequest(s, "GET", aRoute, owner, "")
	if r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
	var v zomorodEdit
	if e = json.Unmarshal(r.Body.Bytes(), &v); e != nil {
		t.Fatal(e)
	}
	v.Config.Headers["x-zomorod-theme-layout"] = "glass"
	data, _ := json.Marshal(v)
	r = sqliteJSONRequest(s, "PUT", aRoute, owner, string(data))
	if r.Code != 200 {
		t.Fatal(r.Code, r.Body.String())
	}
	orig, e := os.ReadFile(filepath.Join(dir, zomorodTemplate))
	if e != nil || string(orig) != string(raw) {
		t.Fatal("global template changed")
	}
	custom, e := os.ReadFile(filepath.Join(dir, "subscription/zomorod-admin-2-0.1.1-preview.html"))
	if e != nil {
		t.Fatal(e)
	}
	appearance, e := readZomorod(custom)
	if e != nil || appearance.Config.Headers["x-zomorod-theme-layout"] != "glass" {
		t.Fatal("private appearance not applied")
	}
	if e = s.db.QueryRow(`SELECT subscription_settings FROM admins WHERE id=2`).Scan(&meta); e != nil {
		t.Fatal(e)
	}
	_ = json.Unmarshal([]byte(meta), &m)
	if m["zomorod_namespace_slug"] != "beta" || m["subscription_profile_title"] != "keep" || m["subscription_page_template"] != "subscription/zomorod-admin-2-0.1.1-preview.html" {
		t.Fatal("admin options clobbered")
	}
	r = sqliteJSONRequest(s, "PUT", route, owner, `{"admin_id":2,"slug":"beta","enabled":true,"store_name":"QA store","support_id":"@qa_support"}`)
	if r.Code != 200 {
		t.Fatal("combined store save", r.Code, r.Body.String())
	}
	var list []namespaceRow
	if e = json.Unmarshal(r.Body.Bytes(), &list); e != nil {
		t.Fatal(e)
	}
	matched := false
	for _, row := range list {
		if row.ID == 2 {
			matched = row.StoreName == "QA store" && row.SupportID == "https://t.me/qa_support" && row.Enabled && row.Slug == "beta"
		}
	}
	if !matched {
		t.Fatal("store fields not visible")
	}
	custom, e = os.ReadFile(filepath.Join(dir, "subscription/zomorod-admin-2-0.1.1-preview.html"))
	if e != nil {
		t.Fatal(e)
	}
	appearance, e = readZomorod(custom)
	if e != nil || appearance.Config.Headers["x-zomorod-theme-layout"] != "glass" {
		t.Fatal("store save reset appearance")
	}
	r = sqliteJSONRequest(s, "PUT", route, owner, `{"admin_id":2,"slug":"change-failed","enabled":true,"store_name":"Bad","support_id":"javascript:bad"}`)
	if r.Code != 400 {
		t.Fatal("invalid support accepted", r.Code)
	}
	after, e := os.ReadFile(filepath.Join(dir, "subscription/zomorod-admin-2-0.1.1-preview.html"))
	if e != nil || string(after) != string(custom) {
		t.Fatal("failed save changed file")
	}

}
