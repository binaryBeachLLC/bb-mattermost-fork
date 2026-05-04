// Copyright (c) 2026-present binarybeach, LLC. All Rights Reserved.
// See LICENSE.txt for license information.
//
// binarybeachio: per-app edge-identity validation.
//
// When Mattermost sits behind oauth2-proxy at the .binarybeach.io platform
// edge, the edge cookie (_bb_oauth2) and Mattermost's own session cookie
// (MMAUTHTOKEN) are independent. Switching accounts at the edge — e.g. via
// bridge.binarybeach.io/switch-account — rebinds _bb_oauth2 to a different
// Zitadel identity but leaves the per-app MMAUTHTOKEN intact, so the user
// continues to see the previous identity's data inside Mattermost.
//
// This middleware closes that gap. AttachSessionCookies pins a marker
// cookie (_bb_edge_sub) to the X-Auth-Request-User header value at the
// moment the MM session is minted; on every subsequent authenticated
// request, this middleware compares the cookie to the header. Mismatch =
// edge identity has been swapped under us → revoke the MM session, clear
// both cookies, and redirect to /login (or 401 for API calls). The
// BridgeBouncer at /login then routes the user through the bridge for a
// fresh OIDC dance against the new edge identity.
//
// Bug repro: 2026-05-04, Mattermost as the canonical reference (per
// docs/conventions/per-app-edge-identity-validation.md).
//
// Behavior of the three branches:
//   - Header absent (mobile bearer-token, local dev without the proxy,
//     webhook): pass through unchanged.
//   - Header present, cookie absent: lazy-populate the cookie. Avoids
//     forcing every existing session to re-OIDC immediately on rollout.
//   - Header present, cookie present, mismatch: revoke + redirect.

package web

import (
	"net/http"
	"strings"

	"github.com/mattermost/mattermost/server/public/shared/mlog"
	"github.com/mattermost/mattermost/server/v8/channels/app"
	"github.com/mattermost/mattermost/server/v8/channels/utils"
)

const (
	bbEdgeSubCookieName  = "_bb_edge_sub"
	bbEdgeUserHeaderName = "X-Auth-Request-User"
)

// validateEdgeIdentity is called from ServeHTTP after the session has been
// loaded into c.AppContext. Returns true when the caller should
// short-circuit (response was already written), false when ServeHTTP
// should continue to the handler normally.
func (c *Context) validateEdgeIdentity(w http.ResponseWriter, r *http.Request) bool {
	edgeSub := r.Header.Get(bbEdgeUserHeaderName)
	if edgeSub == "" {
		return false
	}

	if isEdgeIdentitySkipPath(r.URL.Path) {
		return false
	}

	sess := c.AppContext.Session()
	if sess == nil || sess.UserId == "" {
		return false
	}

	cookie, _ := r.Cookie(bbEdgeSubCookieName)
	var cookieSub string
	if cookie != nil {
		cookieSub = cookie.Value
	}

	if cookieSub == "" {
		c.setEdgeIdentityCookie(w, r, edgeSub)
		return false
	}

	if cookieSub == edgeSub {
		return false
	}

	if err := c.App.RevokeSession(c.AppContext, sess); err != nil {
		c.Logger.Warn("bb_edge_identity: revoke session failed",
			mlog.String("session_id", sess.Id),
			mlog.String("user_id", sess.UserId),
			mlog.Err(err),
		)
	}
	c.RemoveSessionCookie(w, r)
	c.clearEdgeIdentityCookie(w, r)

	c.Logger.Info("bb_edge_identity: edge identity changed; invalidated app session",
		mlog.String("path", r.URL.Path),
		mlog.String("prior_user_id", sess.UserId),
	)

	if isEdgeIdentityAPIPath(r.URL.Path) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"id":"api.context.session_expired.app_error","message":"edge identity changed","status_code":401}`))
		return true
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)
	return true
}

func (c *Context) setEdgeIdentityCookie(w http.ResponseWriter, r *http.Request, edgeSub string) {
	subpath, _ := utils.GetSubpathFromConfig(c.App.Config())
	secure := app.GetProtocol(r) == "https"

	cookie := &http.Cookie{
		Name:     bbEdgeSubCookieName,
		Value:    edgeSub,
		Path:     subpath,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	}
	http.SetCookie(w, cookie)
}

func (c *Context) clearEdgeIdentityCookie(w http.ResponseWriter, r *http.Request) {
	subpath, _ := utils.GetSubpathFromConfig(c.App.Config())

	cookie := &http.Cookie{
		Name:     bbEdgeSubCookieName,
		Value:    "",
		Path:     subpath,
		MaxAge:   -1,
		HttpOnly: true,
	}
	http.SetCookie(w, cookie)
}

// isEdgeIdentitySkipPath enumerates routes that bypass the marker check.
// Per docs/conventions/per-app-edge-identity-validation.md:
//   - login/signup/oauth/saml callback paths (the marker is being set on
//     this very response; checking against it before that point would
//     always lazy-populate, which is wasteful)
//   - healthcheck (probe traffic carries no cookies / edge headers)
//   - public webhook receivers (no session by design)
//   - static assets (cookie-write churn)
//   - Mattermost-as-IdP OAuth2 endpoints (third-party clients carry their
//     own credentials, not edge cookies)
func isEdgeIdentitySkipPath(p string) bool {
	if strings.HasPrefix(p, "/static/") {
		return true
	}
	if p == "/robots.txt" || p == "/unsupported_browser.js" {
		return true
	}
	if p == "/api/v4/system/ping" {
		return true
	}
	if strings.HasPrefix(p, "/hooks/") {
		return true
	}
	if strings.HasPrefix(p, "/oauth/") {
		return true
	}
	if strings.HasPrefix(p, "/login/") || strings.HasPrefix(p, "/signup/") {
		return true
	}
	if strings.HasPrefix(p, "/oauth2/") || strings.HasPrefix(p, "/.well-known/oauth-") {
		return true
	}
	if strings.HasPrefix(p, "/api/v3/oauth/") {
		return true
	}
	return false
}

// isEdgeIdentityAPIPath determines whether to respond with JSON 401
// (API/SPA fetch) or HTML redirect (browser navigation) on mismatch.
func isEdgeIdentityAPIPath(p string) bool {
	return strings.HasPrefix(p, "/api/") || strings.HasPrefix(p, "/plugins/")
}
