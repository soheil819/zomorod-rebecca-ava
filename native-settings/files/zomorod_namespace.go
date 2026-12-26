package user

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
)

var zomorodSlugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,31}$`)
var zomorodSignedPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+\.[A-Za-z0-9_-]{43}$`)
var zomorodRawKeyPattern = regexp.MustCompile(`(?i)^(?:[0-9a-f]{32}|[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})$`)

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
	if !enabled || (!zomorodSignedPattern.MatchString(token) && !zomorodRawKeyPattern.MatchString(token)) {
		return ""
	}
	base.SubscriptionPath = "sub/" + slug
	prefixes := buildSubscriptionBases(base, salt, origin)
	if len(prefixes) == 0 {
		return ""
	}
	return prefixes[0] + "/" + token
}

// Recognize signed tokens and raw native UUIDs in a registered namespace, while preserving exact native username/key collisions.
func (s Service) resolveZomorodNamespace(ctx context.Context, path string) (SubscriptionRenderRequest, bool, error) {
	if !strings.HasPrefix(path, "/sub/") {
		return SubscriptionRenderRequest{}, false, nil
	}
	parts := strings.Split(strings.Trim(strings.TrimPrefix(path, "/sub/"), "/"), "/")
	if len(parts) < 2 || !ValidZomorodNamespaceSlug(parts[0]) || (!zomorodSignedPattern.MatchString(parts[1]) && !zomorodRawKeyPattern.MatchString(parts[1])) {
		return SubscriptionRenderRequest{}, false, nil
	}
	signed := zomorodSignedPattern.MatchString(parts[1])
	// The old username/key URL may be byte-identical to a namespace UUID URL.
	// Preserve a previously valid exact native pair before applying namespace ownership.
	if !signed {
		if native, ok := resolvePrefixedSubscriptionPath(path, "/sub/"); ok && native.Username == parts[0] && native.Key == parts[1] {
			if _, err := s.repo.subscriptionUserByKey(ctx, native.Username, native.Key); err == nil {
				return native, true, nil
			}
		}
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
		if !signed {
			return SubscriptionRenderRequest{}, false, nil
		}
		return SubscriptionRenderRequest{}, true, clientError(404, "Not Found")
	}
	req.ZomorodAdminID = owner
	return req, true, nil
}
func (s Service) resolveZomorodNamespaceUser(ctx context.Context, req SubscriptionRenderRequest) (UserDetail, error) {
	if req.ZomorodAdminID <= 0 {
		return UserDetail{}, clientError(404, "Not Found")
	}
	var u UserDetail
	var e error
	if zomorodSignedPattern.MatchString(req.Identifier) {
		secret, err := s.repo.subscriptionSecretKey(ctx)
		if err != nil {
			return UserDetail{}, err
		}
		payload, ok := parseSubscriptionToken(req.Identifier, secret)
		if !ok {
			return UserDetail{}, clientError(404, "Not Found")
		}
		u, e = s.subscriptionTokenUser(ctx, payload)
	} else if zomorodRawKeyPattern.MatchString(req.Identifier) {
		u, e = s.repo.subscriptionUserByKey(ctx, "", req.Identifier)
	} else {
		return UserDetail{}, clientError(404, "Not Found")
	}
	if e != nil {
		return UserDetail{}, e
	}
	if u.AdminID == nil || *u.AdminID != req.ZomorodAdminID {
		return UserDetail{}, clientError(404, "Not Found")
	}
	return u, nil
}
