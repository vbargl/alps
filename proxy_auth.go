package alps

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/migadu/alps/provider"
)

// The headers oauth2-proxy names the user and the access token in.
const (
	DefaultProxyAuthUserHeader  = "X-Forwarded-Email"
	DefaultProxyAuthTokenHeader = "X-Forwarded-Access-Token"
)

// ProxyAuthOptions has a reverse proxy in front of alps sign users in, such as
// oauth2-proxy with an OpenID Connect provider.
//
// The proxy names the user and their access token on every request it passes
// on, and alps signs in to the mail and submission servers with that token.
// There is no sign-in page, and no password: alps takes neither the header nor
// a session from anyone but the proxy (TrustedProxies).
type ProxyAuthOptions struct {
	Enabled     bool
	UserHeader  string // Login name at the mail server; empty means DefaultProxyAuthUserHeader
	TokenHeader string // OAuth 2.0 access token; empty means DefaultProxyAuthTokenHeader
	// Where the browser goes once the user has signed out of alps, to end the
	// proxy's session as well. Without that, the next page would sign them
	// straight in again.
	LogoutURL string
}

// errNoProxyIdentity is a request that does not come from the proxy, or that
// the proxy named no user or no token on.
var errNoProxyIdentity = errors.New("request carries no identity from a trusted proxy")

// setupProxyAuth readies the session manager to sign users in with tokens, and
// refuses options that would leave the identity headers open to anyone or the
// tokens without a use.
func (s *Server) setupProxyAuth() error {
	o := &s.Options.ProxyAuth
	if !o.Enabled {
		return nil
	}
	if len(s.Options.TrustedProxies) == 0 {
		return errors.New("proxy authentication needs trusted_proxies: the proxy's headers are taken from no one else")
	}
	if u, err := url.Parse(o.LogoutURL); err != nil || !(u.Scheme == "https" || u.Scheme == "http" || u.Scheme == "" && strings.HasPrefix(u.Path, "/")) {
		return errors.New("proxy authentication needs a logout URL: a path such as /oauth2/sign_out, or an http(s) address")
	}
	tokens, ok := s.Options.Provider.(provider.TokenAuthenticator)
	if !ok {
		return fmt.Errorf("proxy authentication does not work with the %s mail provider, which cannot sign in with access tokens", s.Options.Provider.Type())
	}
	if o.UserHeader == "" {
		o.UserHeader = DefaultProxyAuthUserHeader
	}
	if o.TokenHeader == "" {
		o.TokenHeader = DefaultProxyAuthTokenHeader
	}
	s.Sessions.connectTokenFunc = tokens.CreateTokenFactory(s.Options.ProviderTimeout, s.Options.Debug)
	return nil
}

func (s *Server) proxyAuthEnabled() bool {
	return s != nil && s.Options != nil && s.Options.ProxyAuth.Enabled
}

// proxyIdentity is the user the proxy signed in, and their access token.
func proxyIdentity(ctx *Context) (username, token string, err error) {
	if !isRequestFromTrustedProxy(ctx) {
		return "", "", errNoProxyIdentity
	}
	o := ctx.Server.Options.ProxyAuth
	// A header given twice is one the proxy added to rather than replaced,
	// and which of the two is the proxy's cannot be told.
	users := ctx.Request.Header.Values(o.UserHeader)
	tokens := ctx.Request.Header.Values(o.TokenHeader)
	if len(users) != 1 || len(tokens) != 1 || !validCredential(users[0]) || !validCredential(tokens[0]) {
		return "", "", errNoProxyIdentity
	}
	return users[0], tokens[0], nil
}

// validCredential reports whether a header's value can be sent in a SASL
// response, whose fields end at a control character and, for the user name, at
// a comma. No mailbox address or bearer token has any of these.
func validCredential(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if r <= ' ' || r == 0x7f || r == ',' {
			return false
		}
	}
	return true
}

// proxyAuthMiddleware is the auth middleware of a server whose users a reverse
// proxy signs in. The session cookie only finds the session again: each request
// must also carry the identity the session is for, and one that does is never
// turned away for want of a session.
func (s *Server) proxyAuthMiddleware(next HandlerFunc) HandlerFunc {
	return func(ctx *Context) error {
		if isPluginAsset(ctx.Request.URL.Path) {
			return next(ctx)
		}
		username, token, err := proxyIdentity(ctx)
		if err != nil {
			return s.refuseProxyAuth(ctx, "", err)
		}
		if proxyAuthTurnsOff(ctx.Request.Method, ctx.Request.URL.Path) {
			return ctx.JSON(http.StatusForbidden, map[string]string{"error": "Sign-in is managed outside the webmail", "code": "proxy_auth"})
		}

		if cookie, err := ctx.Cookie(cookieName); err == nil {
			session, err := s.Sessions.get(cookie.Value)
			if err == nil && session.username == username {
				session.accessToken.Store(&token)
				ctx.Session = session
			} else if err == nil {
				// The proxy has signed someone else in since. A page still
				// showing the first user's mail is told that its session is
				// over, and loads again for the other.
				session.CloseWithReason("user-changed")
				if ctx.Request.URL.Path != "/" {
					ctx.SetSession(nil)
					return redirectToLogin(ctx)
				}
			}
		}
		if ctx.Session == nil {
			// Signing out needs no session, and must not open one.
			if ctx.Request.Method == http.MethodDelete && ctx.Request.URL.Path == "/session" {
				return next(ctx)
			}
			session, err := s.Sessions.PutAccessToken(username, token)
			if err != nil {
				return s.refuseProxyAuth(ctx, username, err)
			}
			s.logger.Slog().Info("sign-in",
				"user", username,
				"ip", ctx.ClientIP(),
				"session", session.ID(),
				"proxy", true,
				"agent", ctx.Request.UserAgent())
			ctx.Session = session
			ctx.SetSessionWithExpiry(session, false)
		}
		ctx.access.noteSession(ctx.Session)
		ctx.Session.ping()
		return next(ctx)
	}
}

// proxyAuthTurnsOff reports whether a route is one of those that sign in with a
// password, ask for a second factor, or keep the password of an account: the
// proxy does the first two, and a session has none to keep.
func proxyAuthTurnsOff(method, path string) bool {
	switch {
	case path == "/session":
		return method == http.MethodPost
	case path == "/accounts" || strings.HasPrefix(path, "/accounts/"):
		return method != http.MethodGet && method != http.MethodHead
	}
	return strings.HasPrefix(path, "/webauthn/") || path == "/settings/2fa" || strings.HasPrefix(path, "/settings/2fa/")
}

// refuseProxyAuth answers a request that could not be signed in. The page
// itself says so in words: the frontend, loaded without a session, would only
// load it again.
func (s *Server) refuseProxyAuth(ctx *Context, username string, err error) error {
	status, code := http.StatusServiceUnavailable, "mail_server_unavailable"
	message := "The mail server is unavailable. Try again later."
	var refused bool
	var authErr provider.AuthError
	var limited *provider.LimitError
	switch {
	case errors.Is(err, errNoProxyIdentity):
		status, code = http.StatusUnauthorized, "401"
		message = "You are not signed in."
	case errors.As(err, &authErr):
		status, code = http.StatusUnauthorized, "401"
		refused = true
		message = "The mail server did not accept your sign-in. This account may have no mailbox."
	case errors.As(err, &limited):
		code = "connection_limit"
		message = "This mailbox has too many open connections. Try again later."
	}
	s.logger.Slog().Warn("sign-in failed",
		"user", username,
		"ip", ctx.ClientIP(),
		"proxy", true,
		"error", err.Error(),
		"agent", ctx.Request.UserAgent())

	if ctx.Request.URL.Path != "/" {
		return ctx.JSON(status, map[string]string{"error": code, "code": code})
	}
	if refused {
		// Signing in again would not help, and some proxies take a 401 for that.
		status = http.StatusForbidden
	}
	ctx.Response.Header().Set("Cache-Control", "no-store")
	http.Error(ctx.Response, message, status)
	return nil
}
