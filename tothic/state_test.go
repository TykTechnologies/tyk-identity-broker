package tothic

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/TykTechnologies/tyk-identity-broker/internal/jwe"
	"github.com/TykTechnologies/tyk-identity-broker/tap"
	"github.com/TykTechnologies/tyk-identity-broker/toth"
	"github.com/gorilla/sessions"
	"github.com/markbates/goth/providers/faux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const callbackURL = "http://localhost/auth/profile/faux/callback"

// newStateFixture wires tothic to the faux provider with a cookie store, and
// restores the package globals afterwards.
func newStateFixture(t *testing.T) *toth.TothInstance {
	t.Helper()
	prevStore, prevName := Store, GetProviderName
	t.Cleanup(func() { Store, GetProviderName = prevStore, prevName })

	Store = sessions.NewCookieStore([]byte("test-session-secret-of-32-bytes!"))
	GetProviderName = func(tap.Profile) (string, error) { return "faux", nil }

	instance := &toth.TothInstance{}
	instance.Init()
	instance.UseProviders(&faux.Provider{})
	return instance
}

// beginLogin starts a login and returns the session cookies and the state the
// provider was sent.
func beginLogin(t *testing.T, instance *toth.TothInstance) ([]*http.Cookie, string) {
	t.Helper()
	res := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "http://localhost/auth/profile/faux", nil)
	authURL, err := GetAuthURL(res, req, instance, tap.Profile{})
	require.NoError(t, err)

	parsed, err := url.Parse(authURL)
	require.NoError(t, err)
	return res.Result().Cookies(), parsed.Query().Get("state")
}

func callback(
	t *testing.T, instance *toth.TothInstance, cookies []*http.Cookie, query string,
) (*httptest.ResponseRecorder, error) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, callbackURL+query, nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	res := httptest.NewRecorder()
	_, err := CompleteUserAuth(res, req, instance, tap.Profile{}, &jwe.Handler{})
	return res, err
}

func TestAuthURLCarriesRandomState(t *testing.T) {
	instance := newStateFixture(t)

	_, first := beginLogin(t, instance)
	_, second := beginLogin(t, instance)

	assert.NotEqual(t, "state", first, "the fixed legacy value must never be sent")
	assert.GreaterOrEqual(t, len(first), 43, "32 random bytes, base64url-encoded")
	assert.NotEqual(t, first, second, "each login gets its own state")
}

func TestAuthURLIgnoresCallerSuppliedState(t *testing.T) {
	instance := newStateFixture(t)
	res := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "http://localhost/auth/profile/faux?state=chosen", nil)
	authURL, err := GetAuthURL(res, req, instance, tap.Profile{})
	require.NoError(t, err)

	parsed, err := url.Parse(authURL)
	require.NoError(t, err)
	assert.NotEqual(t, "chosen", parsed.Query().Get("state"))
}

func TestCompleteUserAuthAcceptsIssuedState(t *testing.T) {
	instance := newStateFixture(t)
	cookies, state := beginLogin(t, instance)

	_, err := callback(t, instance, cookies, "?code=abc&state="+url.QueryEscape(state))
	assert.NoError(t, err)
}

func TestCompleteUserAuthRejectsBadState(t *testing.T) {
	instance := newStateFixture(t)

	cases := map[string]func(state string) string{
		"missing":      func(string) string { return "?code=abc" },
		"legacy fixed": func(string) string { return "?code=abc&state=state" },
		"other value":  func(string) string { return "?code=abc&state=not-the-issued-state" },
		"truncated":    func(s string) string { return "?code=abc&state=" + url.QueryEscape(s[:len(s)-1]) },
	}
	for name, query := range cases {
		t.Run(name, func(t *testing.T) {
			cookies, state := beginLogin(t, instance)
			_, err := callback(t, instance, cookies, query(state))
			assert.ErrorIs(t, err, ErrInvalidState)
		})
	}
}

// A state issued to one browser cannot complete a login in another, which is
// the authorisation-code injection case.
func TestCompleteUserAuthRejectsStateFromAnotherBrowser(t *testing.T) {
	instance := newStateFixture(t)
	_, otherBrowserState := beginLogin(t, instance)
	victimCookies, _ := beginLogin(t, instance)

	_, err := callback(t, instance, victimCookies, "?code=abc&state="+url.QueryEscape(otherBrowserState))
	assert.ErrorIs(t, err, ErrInvalidState)
}

func TestCompleteUserAuthStateIsSingleUse(t *testing.T) {
	instance := newStateFixture(t)
	cookies, state := beginLogin(t, instance)
	query := "?code=abc&state=" + url.QueryEscape(state)

	res, err := callback(t, instance, cookies, query)
	require.NoError(t, err)

	// A browser that keeps the updated cookie cannot replay the callback.
	_, err = callback(t, instance, res.Result().Cookies(), query)
	assert.Error(t, err)

	// Neither can a failed attempt be retried with the right value.
	cookies, state = beginLogin(t, instance)
	res, err = callback(t, instance, cookies, "?code=abc&state=wrong")
	require.ErrorIs(t, err, ErrInvalidState)
	_, err = callback(t, instance, res.Result().Cookies(), "?code=abc&state="+url.QueryEscape(state))
	assert.Error(t, err)
}
