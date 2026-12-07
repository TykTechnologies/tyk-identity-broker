package providers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/TykTechnologies/tyk-identity-broker/internal/jwe"
	"github.com/TykTechnologies/tyk-identity-broker/tap"
	"github.com/TykTechnologies/tyk-identity-broker/toth"
	"github.com/TykTechnologies/tyk-identity-broker/tothic"
	"github.com/markbates/goth"
	"github.com/stretchr/testify/assert"
)

// The domain constraint must match the email's domain exactly. A suffix match
// would let "example.com" accept look-alike and sub domains.
func TestCheckConstraintsDomain(t *testing.T) {
	newSocial := func(domain string) *Social {
		s := &Social{}
		s.profile = tap.Profile{ProviderConstraints: tap.ProfileConstraint{Domain: domain}}
		return s
	}

	cases := []struct {
		name    string
		domain  string
		email   string
		wantErr bool
	}{
		{"exact match", "example.com", "user@example.com", false},
		{"case-insensitive match", "example.com", "User@Example.COM", false},
		{"suffix look-alike rejected", "example.com", "user@evil-example.com", true},
		{"prefixed domain rejected", "example.com", "user@notexample.com", true},
		{"subdomain rejected", "example.com", "user@eu.example.com", true},
		{"no at sign rejected", "example.com", "userexample.com", true},
		{"no constraint passes", "", "anyone@anywhere.io", false},
		{"leading at sign in profile matches", "@example.com", "user@example.com", false},
		{"leading at sign in profile still exact", "@example.com", "user@notexample.com", true},
		{"spaces around profile domain ignored", " example.com ", "user@example.com", false},
		{"profile domain of only an at sign rejects all", "@", "user@", true},
		{"blank profile domain rejects all", "   ", "user@example.com", true},
		{"empty email domain rejected", "example.com", "user@", true},
		{"kelvin sign does not fold to k", "kyt.io", "user@Kyt.io", true},
		{"long s does not fold to s", "secure.io", "user@ſecure.io", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := newSocial(tc.domain).checkConstraints(goth.User{Email: tc.email})
			if tc.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestHandleCallbackRejectsInvalidStateWith401(t *testing.T) {
	prev := tothic.CompleteUserAuth
	t.Cleanup(func() { tothic.CompleteUserAuth = prev })
	tothic.CompleteUserAuth = func(
		http.ResponseWriter, *http.Request, *toth.TothInstance, tap.Profile, *jwe.Handler,
	) (goth.User, error) {
		return goth.User{}, tothic.ErrInvalidState
	}

	var gotCode int
	var gotErr error
	onError := func(_, _ string, err error, code int, w http.ResponseWriter, _ *http.Request) {
		gotCode, gotErr = code, err
		w.WriteHeader(code)
	}

	res := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/callback?code=abc&state=state", nil)
	(&Social{}).HandleCallback(res, req, onError, tap.Profile{})

	assert.Equal(t, http.StatusUnauthorized, gotCode)
	assert.True(t, errors.Is(gotErr, tothic.ErrInvalidState))
	assert.Equal(t, http.StatusUnauthorized, res.Code)
}
