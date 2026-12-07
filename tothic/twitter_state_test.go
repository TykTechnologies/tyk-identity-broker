package tothic

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/TykTechnologies/tyk-identity-broker/internal/jwe"
	"github.com/TykTechnologies/tyk-identity-broker/tap"
	"github.com/TykTechnologies/tyk-identity-broker/toth"
	"github.com/gorilla/sessions"
	"github.com/markbates/goth/providers/twitter"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeTwitter answers goth's Twitter provider in-process. Like Twitter, it
// issues a request token per login and only exchanges a verifier for an access
// token when it is presented with the request token it was issued for.
type fakeTwitter struct {
	mu       sync.Mutex
	issued   int
	rejected int
}

func (f *fakeTwitter) RoundTrip(req *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	switch req.URL.Path {
	case "/oauth/request_token":
		f.mu.Lock()
		f.issued++
		n := f.issued
		f.mu.Unlock()
		fmt.Fprintf(rec, "oauth_token=rt-%d&oauth_token_secret=s-%d&oauth_callback_confirmed=true", n, n)
	case "/oauth/access_token":
		token, verifier := oauthParam(req, "oauth_token"), oauthParam(req, "oauth_verifier")
		if verifier != "verifier-for-"+token {
			f.mu.Lock()
			f.rejected++
			f.mu.Unlock()
			rec.WriteHeader(http.StatusUnauthorized)
			break
		}
		fmt.Fprint(rec, "oauth_token=access&oauth_token_secret=access-secret&screen_name=user")
	case "/1.1/account/verify_credentials.json":
		fmt.Fprint(rec, `{"id_str":"1","screen_name":"user","name":"User","email":"user@example.com",`+
			`"description":"","profile_image_url":"","location":""}`)
	default:
		rec.WriteHeader(http.StatusNotFound)
	}
	return rec.Result(), nil
}

// oauthParam reads an OAuth 1.0a parameter from the Authorization header,
// where mrjones/oauth sends them, falling back to the query.
func oauthParam(req *http.Request, name string) string {
	for _, part := range strings.Split(strings.TrimPrefix(req.Header.Get("Authorization"), "OAuth "), ",") {
		k, v, ok := strings.Cut(strings.TrimSpace(part), "=")
		if ok && k == name {
			unquoted, _ := url.QueryUnescape(strings.Trim(v, `"`))
			return unquoted
		}
	}
	return req.URL.Query().Get(name)
}

func newTwitterFixture(t *testing.T) (*toth.TothInstance, *fakeTwitter) {
	t.Helper()
	prevStore, prevName, prevTransport := Store, GetProviderName, http.DefaultTransport
	t.Cleanup(func() { Store, GetProviderName, http.DefaultTransport = prevStore, prevName, prevTransport })

	fake := &fakeTwitter{}
	http.DefaultTransport = fake
	Store = sessions.NewCookieStore([]byte("test-session-secret-of-32-bytes!"))
	GetProviderName = func(tap.Profile) (string, error) { return "twitter", nil }

	instance := &toth.TothInstance{}
	instance.Init()
	instance.UseProviders(twitter.New("key", "secret", "http://localhost/auth/profile/twitter/callback"))
	return instance, fake
}

// beginTwitterLogin starts a login and returns its cookies and the request
// token Twitter would send back on the callback.
func beginTwitterLogin(t *testing.T, instance *toth.TothInstance) ([]*http.Cookie, string) {
	t.Helper()
	res := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "http://localhost/auth/profile/twitter", nil)
	authURL, err := GetAuthURL(res, req, instance, tap.Profile{})
	require.NoError(t, err)

	parsed, err := url.Parse(authURL)
	require.NoError(t, err)
	assert.Empty(t, parsed.Query().Get("state"), "Twitter is never sent a state")
	return res.Result().Cookies(), parsed.Query().Get("oauth_token")
}

func twitterCallback(t *testing.T, instance *toth.TothInstance, cookies []*http.Cookie, requestToken string) error {
	t.Helper()
	query := url.Values{"oauth_token": {requestToken}, "oauth_verifier": {"verifier-for-" + requestToken}}
	req := httptest.NewRequest(http.MethodGet, "http://localhost/auth/profile/twitter/callback?"+query.Encode(), nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	_, err := CompleteUserAuth(httptest.NewRecorder(), req, instance, tap.Profile{}, &jwe.Handler{})
	return err
}

func TestTwitterLoginCompletesWithoutState(t *testing.T) {
	instance, _ := newTwitterFixture(t)
	cookies, requestToken := beginTwitterLogin(t, instance)

	assert.NoError(t, twitterCallback(t, instance, cookies, requestToken))
}

// The exemption relies on OAuth 1.0a's own binding: a verifier issued for
// another browser's request token does not complete this browser's login.
func TestTwitterLoginRejectsAnotherBrowsersCallback(t *testing.T) {
	instance, fake := newTwitterFixture(t)
	_, attackerToken := beginTwitterLogin(t, instance)
	victimCookies, _ := beginTwitterLogin(t, instance)

	err := twitterCallback(t, instance, victimCookies, attackerToken)
	assert.Error(t, err)
	assert.Equal(t, 1, fake.rejected, "Twitter refuses the token exchange")
}

func TestTwitterLoginNeedsTheLoginSession(t *testing.T) {
	instance, _ := newTwitterFixture(t)
	_, requestToken := beginTwitterLogin(t, instance)

	assert.Error(t, twitterCallback(t, instance, nil, requestToken))
}

func TestStateCheckExemptsOnlyTwitter(t *testing.T) {
	assert.False(t, checksState(twitter.New("key", "secret", "")))

	instance := newStateFixture(t)
	provider, err := instance.GetProvider("faux")
	require.NoError(t, err)
	assert.True(t, checksState(provider), "OAuth 2 providers keep the state check")
}
