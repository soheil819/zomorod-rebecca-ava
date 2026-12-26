package user

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestZomorodNamespaceOwnership(t *testing.T) {
	s, key := newSubscriptionClientTestService(t)
	ctx := context.Background()
	u, e := s.repo.subscriptionUserByKey(ctx, "", key)
	if e != nil {
		t.Fatal(e)
	}
	db := s.repo.db
	if _, e = db.Exec(`ALTER TABLE admins ADD COLUMN status TEXT DEFAULT 'active'`); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(`INSERT INTO admins(id,username,subscription_settings,status) VALUES (71,'qa-a','{"zomorod_namespace_slug":"alpha","zomorod_namespace_enabled":true}','active'),(72,'qa-b','{"zomorod_namespace_slug":"beta","zomorod_namespace_enabled":true}','active')`); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(`UPDATE users SET admin_id=71,created_at='2025-01-01 00:00:00' WHERE id=?`, u.ID); e != nil {
		t.Fatal(e)
	}
	secret, e := s.repo.subscriptionSecretKey(ctx)
	if e != nil {
		t.Fatal(e)
	}
	tok := createIDSubscriptionToken(u.ID, 0, secret, time.Now())
	for _, tail := range []string{"", "/info", "/usage", "/wg/test.conf", "/push/config"} {
		req, matched, e := s.ResolveSubscriptionAlias(ctx, "/sub/alpha/"+tok+tail, url.Values{})
		if e != nil || !matched || req.ZomorodAdminID != 71 {
			t.Fatalf("alpha %s not resolved: %v", tail, e)
		}
		got, e := s.resolveSubscriptionUser(ctx, req)
		if e != nil || got.ID != u.ID {
			t.Fatalf("authorized token failed: %v", e)
		}
		req, matched, e = s.ResolveSubscriptionAlias(ctx, "/sub/beta/"+tok+tail, url.Values{})
		if e != nil || !matched {
			t.Fatal("beta route missing")
		}
		if _, e = s.resolveSubscriptionUser(ctx, req); e == nil {
			t.Fatal("foreign user's token accepted")
		}
	}
	for _, tail := range []string{"", "/info", "/usage"} {
		req, matched, e := s.ResolveSubscriptionAlias(ctx, "/sub/alpha/"+key+tail, url.Values{})
		if e != nil || !matched || req.ZomorodAdminID != 71 {
			t.Fatal("raw namespace route failed", e)
		}
		if got, e := s.resolveSubscriptionUser(ctx, req); e != nil || got.ID != u.ID {
			t.Fatal("valid raw namespace key denied", e)
		}
		req, matched, e = s.ResolveSubscriptionAlias(ctx, "/sub/beta/"+key+tail, url.Values{})
		if e != nil || !matched {
			t.Fatal("foreign raw route failed to resolve", e)
		}
		if _, e = s.resolveSubscriptionUser(ctx, req); e == nil {
			t.Fatal("foreign raw key accepted")
		}
	}
	if _, _, e = s.ResolveSubscriptionAlias(ctx, "/sub/unknown/"+tok, url.Values{}); e == nil {
		t.Fatal("unknown namespace accepted")
	}
	if _, e = db.Exec(`UPDATE admins SET subscription_settings='{"zomorod_namespace_slug":"alpha","zomorod_namespace_enabled":false}' WHERE id=71`); e != nil {
		t.Fatal(e)
	}
	if _, _, e = s.ResolveSubscriptionAlias(ctx, "/sub/alpha/"+tok, url.Values{}); e == nil {
		t.Fatal("disabled namespace accepted")
	}
	req, ok, e := s.ResolveSubscriptionAlias(ctx, "/sub/"+tok+"/info", url.Values{})
	if e != nil || !ok || req.ZomorodAdminID != 0 {
		t.Fatal("native subscription changed")
	}
	if _, e = s.resolveSubscriptionUser(ctx, req); e != nil {
		t.Fatal(e)
	}
}
func TestZomorodNamespacePrimaryPreservesNativeLinks(t *testing.T) {
	a := AdminLinkSettings{AdminID: 1, SubscriptionSettings: json.RawMessage(`{"zomorod_namespace_slug":"alpha","zomorod_namespace_enabled":true}`)}
	links, e := BuildSubscriptionLinks(SubscriptionLinkRequest{UserID: 1, Username: "qa", CredentialKey: "11111111111141118111111111111111", RequestOrigin: "https://example.invalid"}, SubscriptionSettings{}, a, "test-secret")
	if e != nil || !strings.HasPrefix(links.Primary, "/sub/alpha/") {
		t.Fatal("missing private signed primary", e)
	}
	native, _ := links.Links.Get("token")
	if !strings.HasPrefix(native, "/sub/") || strings.HasPrefix(native, "/sub/alpha/") {
		t.Fatal("native link changed")
	}
}
