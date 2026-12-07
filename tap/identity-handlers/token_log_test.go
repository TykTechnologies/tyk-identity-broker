package identityHandlers

import (
	"io"
	"net/http"
	"testing"

	"github.com/markbates/goth"
	"github.com/sirupsen/logrus"
	logtest "github.com/sirupsen/logrus/hooks/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	logger "github.com/TykTechnologies/tyk-identity-broker/log"
	"github.com/TykTechnologies/tyk-identity-broker/tap"
	"github.com/TykTechnologies/tyk-identity-broker/tyk-api"
)

func TestCreateIdentityDoesNotLogUpstreamTokens(t *testing.T) {
	l := logger.Get()
	prevLevel, prevHooks := l.Level, l.Hooks
	l.SetLevel(logrus.DebugLevel)
	hook := logtest.NewLocal(l)
	t.Cleanup(func() { l.SetLevel(prevLevel); l.ReplaceHooks(prevHooks) })

	handler := &TykIdentityHandler{
		API: &tyk.TykAPI{CustomDispatcher: func(_ tyk.Endpoint, _, _ string, _ io.Reader) ([]byte, int, error) {
			return []byte(`{"Meta": "nonce-123"}`), http.StatusOK, nil
		}},
		profile: tap.Profile{OrgID: "test-org", ActionType: tap.GenerateOrLoginDeveloperProfile},
	}

	user := goth.User{
		Email:        "test@example.com",
		AccessToken:  "ACCESS-TOKEN-NOT-VALID",
		RefreshToken: "REFRESH-TOKEN-NOT-VALID",
		IDToken:      "ID-TOKEN-NOT-VALID",
	}

	_, err := handler.CreateIdentity(user)
	require.NoError(t, err)
	require.NotEmpty(t, hook.AllEntries(), "the logger must be captured, or this check proves nothing")

	for _, e := range hook.AllEntries() {
		line, err := e.String()
		require.NoError(t, err)

		for _, secret := range []string{user.AccessToken, user.RefreshToken, user.IDToken} {
			assert.NotContains(t, line, secret)
		}
	}
}
