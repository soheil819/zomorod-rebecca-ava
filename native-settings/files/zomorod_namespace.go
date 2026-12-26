package user

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
)

var zomorodSlugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,31}$`)
var zomorodSignedPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+\.[A-Za-z0-9_-]{43}$`)

const ZomorodNamespaceSlugKey = "zomorod_namespace_slug"
const ZomorodNamespaceEnabledKey = "zomorod_namespace_enabled"

// Native user tokens remain authoritative; a namespace is not a credential.
func ValidZomorodNamespaceSlug(slug string) bool { return zomorodSlugPattern.MatchString(slug) }
func ZomorodNamespace(raw json.RawMessage) (string, bool) {
	var m map[string]any
	if json.Unmarshal(raw, &m) != nil {
		return "", false
	}
	slug, _ := m[ZomorodNamespaceSlugKey].(string)
	enabled, _ := m[ZomorodNamespaceEnabledKey].(bool)
	if !ValidZomorodNamespaceSlug(slug) {
		return "", false
	}
	return slug, enabled
}
func zomorodNamespaceLink(base SubscriptionSettings, admin AdminLinkSettings, salt, origin, token string) string {
	slug, enabled := ZomorodNamespace(admin.SubscriptionSettings)
	if !enabled || !zomorodSignedPattern.MatchString(token) {
		return ""
	}
	base.SubscriptionPath = "sub/" + slug
	prefixes := buildSubscriptionBases(base, salt, origin)
	if len(prefixes) == 0 {
		return ""
	}
	return prefixes[0] + "/" + token
}

// Recognize only the namespaced, signed-token form. Keep pre-existing native username/key URLs unmodified.
func (s Service) resolveZomorodNamespace(ctx context.Context, path string) (SubscriptionRenderRequest, bool, error) {
	if !strings.HasPrefix(path, "/sub/") {
		return SubscriptionRenderRequest{}, false, nil
	}
	parts := strings.Split(strings.Trim(strings.TrimPrefix(path, "/sub/"), "/"), "/")
	if len(parts) < 2 || !ValidZomorodNamespaceSlug(parts[0]) || !zomorodSignedPattern.MatchString(parts[1]) {
		return SubscriptionRenderRequest{}, false, nil
	}
	req, ok := resolvePrefixedSubscriptionPath(path, "/sub/"+parts[0]+"/")
	if !ok || req.Identifier != parts[1] || req.Username != "" || req.Key != "" {
		return SubscriptionRenderRequest{}, true, clientError(404, "Not Found")
	}
	rows, e := s.repo.db.QueryContext(ctx, `SELECT id,COALESCE(subscription_settings,'{}') FROM admins WHERE COALESCE(status,'')!='deleted'`)
	if e != nil {
		return SubscriptionRenderRequest{}, true, e
	}
	defer rows.Close()
	var owner int64
	for rows.Next() {
		var id int64
		var raw string
		if e = rows.Scan(&id, &raw); e != nil {
			return SubscriptionRenderRequest{}, true, e
		}
		slug, enabled := ZomorodNamespace(json.RawMessage(raw))
		if slug == parts[0] {
			if !enabled || owner != 0 {
				return SubscriptionRenderRequest{}, true, clientError(404, "Not Found")
			}
			owner = id
		}
	}
	if e = rows.Err(); e != nil {
		return SubscriptionRenderRequest{}, true, e
	}
	if owner == 0 {
		return SubscriptionRenderRequest{}, true, clientError(404, "Not Found")
	}
	req.ZomorodAdminID = owner
	return req, true, nil
}
func (s Service) resolveZomorodNamespaceUser(ctx context.Context, req SubscriptionRenderRequest) (UserDetail, error) {
	if req.ZomorodAdminID <= 0 || !zomorodSignedPattern.MatchString(req.Identifier) {
		return UserDetail{}, clientError(404, "Not Found")
	}
	secret, e := s.repo.subscriptionSecretKey(ctx)
	if e != nil {
		return UserDetail{}, e
	}
	payload, ok := parseSubscriptionToken(req.Identifier, secret)
	if !ok {
		return UserDetail{}, clientError(404, "Not Found")
	}
	u, e := s.subscriptionTokenUser(ctx, payload)
	if e != nil {
		return UserDetail{}, e
	}
	if u.AdminID == nil || *u.AdminID != req.ZomorodAdminID {
		return UserDetail{}, clientError(404, "Not Found")
	}
	return u, nil
}
