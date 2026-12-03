package alpsbase

import (
	"errors"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/migadu/alps"
	"github.com/migadu/alps/provider"
)

// tokenOptions signs testUser in with any token that starts with "good".
type tokenOptions struct {
	provider.Options
	down     *atomic.Bool
	connects *atomic.Int32
}

func (o tokenOptions) CreateTokenFactory(timeout time.Duration, debug bool) provider.AuthenticatedProviderFactory {
	connect := o.CreateFactory(timeout, debug)
	return func(username, token string) (provider.MailProvider, error) {
		if o.down.Load() {
			return nil, errors.New("connection refused")
		}
		if !strings.HasPrefix(token, "good") {
			return nil, provider.AuthError{Cause: errors.New("token refused")}
		}
		o.connects.Add(1)
		return connect(username, testPassword)
	}
}

type proxyAuthServer struct {
	*testServer
	down     atomic.Bool
	connects atomic.Int32
	provider tokenOptions
}

func newProxyAuthServer(t *testing.T, trusted string) *proxyAuthServer {
	t.Helper()
	_, cidr, err := net.ParseCIDR(trusted)
	if err != nil {
		t.Fatal(err)
	}
	s := &proxyAuthServer{}
	s.testServer = newTestServerWithOptions(t, "smtp+insecure://127.0.0.1:1", alps.NewLogger(), func(o *alps.Options) {
		s.provider = tokenOptions{o.Provider, &s.down, &s.connects}
		o.Provider = s.provider
		o.TrustedProxies = []*net.IPNet{cidr}
		o.ProxyAuth = alps.ProxyAuthOptions{Enabled: true, LogoutURL: "/oauth2/sign_out?rd=\"x\""}
	})
	return s
}

func as(user, token string) []string {
	return []string{"X-Forwarded-Email", user, "X-Forwarded-Access-Token", token}
}

func (s *proxyAuthServer) cookie(r response, name string) *http.Cookie {
	for _, c := range (&http.Response{Header: r.header}).Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func TestProxyAuthThePageSignsTheUserIn(t *testing.T) {
	s := newProxyAuthServer(t, "127.0.0.0/8")
	r := s.do("GET", "/", nil, as(testUser, "good")...)
	s.expect(r, http.StatusOK)
	if c := s.cookie(r, "alps_logged_in"); c == nil || c.Value != "1" {
		t.Error("the page does not know it is signed in")
	}
	if s.cookie(r, "alps_login_token") != nil {
		t.Error("a login token was issued, with no password to keep in it")
	}
	if !strings.Contains(string(r.body), `<meta name="alps-proxy-logout" content="/oauth2/sign_out?rd=&#34;x&#34;" />`) {
		t.Error("the page is not told where to sign out")
	}

	// One session serves the rest, and takes the token the proxy renewed.
	before := s.connects.Load()
	r = s.do("GET", "/session", nil, as(testUser, "good-renewed")...)
	s.expect(r, http.StatusOK)
	if !strings.Contains(string(r.body), testUser) {
		t.Errorf("session of %s", r.body)
	}
	s.expect(s.do("GET", "/mailboxes/INBOX", nil, as(testUser, "good-renewed")...), http.StatusOK)
	if s.connects.Load() != before {
		t.Error("a request with a session signed in again")
	}
}

// The session cookie alone is worth nothing: it only finds the session of a
// user the proxy vouches for on the same request.
func TestProxyAuthNeedsTheIdentityOnEveryRequest(t *testing.T) {
	s := newProxyAuthServer(t, "127.0.0.0/8")
	s.expect(s.do("GET", "/", nil), http.StatusUnauthorized)
	s.expect(s.do("GET", "/", nil, as(testUser, "good")...), http.StatusOK)
	s.expect(s.do("GET", "/session", nil), http.StatusUnauthorized)
	s.expect(s.do("GET", "/session", nil, "X-Forwarded-Email", testUser), http.StatusUnauthorized)
	s.expect(s.do("GET", "/session", nil, as(testUser+",x", "good")...), http.StatusUnauthorized)
	s.expect(s.do("GET", "/session", nil, as(testUser, "good x")...), http.StatusUnauthorized)
	// Other files of the frontend are anyone's, as ever.
	s.expect(s.do("GET", "/site.webmanifest", nil), http.StatusOK)
}

func TestProxyAuthRefusesAnIdentityGivenTwice(t *testing.T) {
	s := newProxyAuthServer(t, "127.0.0.0/8")
	for _, header := range []string{"X-Forwarded-Email", "X-Forwarded-Access-Token"} {
		req, _ := http.NewRequest("GET", s.url+"/session", nil)
		req.Header.Set("X-Forwarded-Email", testUser)
		req.Header.Set("X-Forwarded-Access-Token", "good")
		req.Header.Add(header, "good-other")
		res, err := s.client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s twice: status %d", header, res.StatusCode)
		}
	}
}

func TestProxyAuthTakesNoIdentityFromOthers(t *testing.T) {
	s := newProxyAuthServer(t, "192.0.2.1/32")
	s.expect(s.do("GET", "/", nil, as(testUser, "good")...), http.StatusUnauthorized)
	s.expect(s.do("GET", "/session", nil, as(testUser, "good")...), http.StatusUnauthorized)
	if s.connects.Load() != 0 {
		t.Error("signed in for a peer that is not the proxy")
	}
}

func TestProxyAuthAnotherUserGetsNoneOfTheFirstOnesSession(t *testing.T) {
	s := newProxyAuthServer(t, "127.0.0.0/8")
	s.expect(s.do("GET", "/", nil, as(testUser, "good")...), http.StatusOK)
	// testUser's page, still open, finds its session over.
	r := s.do("GET", "/session", nil, as("bob@example.test", "bad")...)
	s.expect(r, http.StatusUnauthorized)
	if c := s.cookie(r, "alps_session"); c == nil || c.MaxAge >= 0 {
		t.Error("the session cookie was left")
	}
	before := s.connects.Load()
	s.expect(s.do("GET", "/session", nil, as(testUser, "good")...), http.StatusOK)
	if s.connects.Load() == before {
		t.Error("the first session was not ended")
	}
}

func TestProxyAuthSignOut(t *testing.T) {
	s := newProxyAuthServer(t, "127.0.0.0/8")
	s.expect(s.do("GET", "/", nil, as(testUser, "good")...), http.StatusOK)
	s.expect(s.do("DELETE", "/session", nil, as(testUser, "good")...), http.StatusOK)
	before := s.connects.Load()
	s.expect(s.do("DELETE", "/session", nil, as(testUser, "good")...), http.StatusOK)
	if s.connects.Load() != before {
		t.Error("signing out signed in")
	}
}

func TestProxyAuthSaysWhyThePageIsNotShown(t *testing.T) {
	s := newProxyAuthServer(t, "127.0.0.0/8")
	r := s.do("GET", "/", nil, as(testUser, "bad")...)
	s.expect(r, http.StatusForbidden)
	if !strings.Contains(string(r.body), "did not accept") {
		t.Errorf("page says %q", r.body)
	}
	s.expect(s.do("GET", "/session", nil, as(testUser, "bad")...), http.StatusUnauthorized)

	s.down.Store(true)
	s.expect(s.do("GET", "/", nil, as(testUser, "good")...), http.StatusServiceUnavailable)
	r = s.do("GET", "/session", nil, as(testUser, "good")...)
	s.expect(r, http.StatusServiceUnavailable)
	if !strings.Contains(string(r.body), "mail_server_unavailable") {
		t.Errorf("answer %q", r.body)
	}
}

func TestProxyAuthTurnsPasswordsOff(t *testing.T) {
	s := newProxyAuthServer(t, "127.0.0.0/8")
	for _, route := range [][2]string{
		{"POST", "/session"}, {"POST", "/accounts"}, {"POST", "/accounts/switch"}, {"DELETE", "/accounts/x"},
		{"GET", "/settings/2fa"}, {"POST", "/settings/2fa/begin"}, {"POST", "/webauthn/verify/begin"},
	} {
		r := s.do(route[0], route[1], map[string]string{"username": testUser, "password": testPassword}, as(testUser, "good")...)
		if r.status != http.StatusForbidden {
			t.Errorf("%s %s: status %d", route[0], route[1], r.status)
		}
	}
	s.expect(s.do("GET", "/accounts", nil, as(testUser, "good")...), http.StatusOK)
	s.expect(s.do("GET", "/settings", nil, as(testUser, "good")...), http.StatusOK)
}

func TestProxyAuthOptionsThatWouldNotHold(t *testing.T) {
	_, cidr, _ := net.ParseCIDR("127.0.0.0/8")
	trusted := []*net.IPNet{cidr}
	s := newProxyAuthServer(t, "127.0.0.0/8")
	good, plain := s.provider, s.provider.Options
	for name, o := range map[string]alps.Options{
		"no trusted proxy":          {Provider: good, ProxyAuth: alps.ProxyAuthOptions{LogoutURL: "/out"}},
		"no logout URL":             {Provider: good, TrustedProxies: trusted},
		"a script for one":          {Provider: good, TrustedProxies: trusted, ProxyAuth: alps.ProxyAuthOptions{LogoutURL: "javascript:alert(1)"}},
		"a passwords-only provider": {Provider: plain, TrustedProxies: trusted, ProxyAuth: alps.ProxyAuthOptions{LogoutURL: "/out"}},
	} {
		o.SMTP.Server = "smtp+insecure://127.0.0.1:1"
		o.ProxyAuth.Enabled = true
		if srv, err := alps.New(alps.NewLogger(), &o); err == nil {
			srv.Close()
			t.Errorf("%s: started", name)
		}
	}
}
