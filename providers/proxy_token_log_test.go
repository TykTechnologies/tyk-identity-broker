package providers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sirupsen/logrus"
	logtest "github.com/sirupsen/logrus/hooks/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	logger "github.com/TykTechnologies/tyk-identity-broker/log"
	"github.com/TykTechnologies/tyk-identity-broker/tap"
	identityHandlers "github.com/TykTechnologies/tyk-identity-broker/tap/identity-handlers"
)

// captureLogs records every entry written through the shared TIB logger, at all levels.
func captureLogs(t *testing.T) *logtest.Hook {
	t.Helper()

	l := logger.Get()
	prevLevel, prevHooks := l.Level, l.Hooks

	l.SetLevel(logrus.DebugLevel)
	hook := logtest.NewLocal(l)

	t.Cleanup(func() {
		l.SetLevel(prevLevel)
		l.ReplaceHooks(prevHooks)
	})

	return hook
}

func assertNotLogged(t *testing.T, hook *logtest.Hook, secret string) {
	t.Helper()

	require.NotEmpty(t, hook.AllEntries(), "the logger must be captured, or this check proves nothing")

	for _, e := range hook.AllEntries() {
		line, err := e.String()
		require.NoError(t, err)
		assert.NotContains(t, line, secret)
	}
}

// silentIdentityHandler completes the login without logging, so the test only sees
// what the proxy provider itself writes.
type silentIdentityHandler struct {
	identityHandlers.DummyIdentityHandler
}

func (silentIdentityHandler) CompleteIdentityAction(w http.ResponseWriter, _ *http.Request, _ interface{}, _ tap.Profile) {
	w.WriteHeader(http.StatusOK)
}

func TestProxyProviderDoesNotLogAccessToken(t *testing.T) {
	const token = "UPSTREAM-TOKEN-NOT-VALID"

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"` + token + `","user":"bob@example.com"}`))
	}))
	defer upstream.Close()

	conf := `{"TargetHost":"` + upstream.URL + `","OKCode":200,"ResponseIsJson":true,"AccessTokenField":"access_token","UsernameField":"user"}`
	profile := getProfile(t, conf)

	provider := ProxyProvider{}
	require.NoError(t, provider.Init(silentIdentityHandler{}, profile, []byte(conf)))

	hook := captureLogs(t)

	rec := httptest.NewRecorder()
	provider.Handle(rec, httptest.NewRequest(http.MethodGet, "/", nil), nil, profile)

	require.Equal(t, http.StatusOK, rec.Code)
	assertNotLogged(t, hook, token)
}
