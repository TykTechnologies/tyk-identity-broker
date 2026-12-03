package providers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/markbates/goth"
	"github.com/stretchr/testify/assert"

	"github.com/TykTechnologies/tyk-identity-broker/tap"
)

func Test_ReadNamesFromClaims(t *testing.T) {
	var testMatrix = []struct {
		rawData          map[string]interface{}
		ForeNameClaim    string
		SurNameClaim     string
		ForeNameExpected string
		SurNameExpected  string
	}{
		// read default claim
		{
			rawData: map[string]interface{}{
				DefaultForeNameClaim: "jhon",
				DefaultSurNameClaim:  "doe",
			},
			ForeNameClaim:    "",
			SurNameClaim:     "",
			ForeNameExpected: "jhon",
			SurNameExpected:  "doe",
		},
		// read custom claim
		{
			rawData: map[string]interface{}{
				"custom-forename-claim": "jhon",
				"custom-surname-claim":  "doe",
			},
			ForeNameClaim:    "custom-forename-claim",
			SurNameClaim:     "custom-surname-claim",
			ForeNameExpected: "jhon",
			SurNameExpected:  "doe",
		},
		// read custom claims that doesnt comes from idp...(bad mapping)
		{
			rawData:          map[string]interface{}{},
			ForeNameClaim:    "custom-forename-claim",
			SurNameClaim:     "custom-surname-claim",
			ForeNameExpected: "",
			SurNameExpected:  "",
		},
	}

	for _, ts := range testMatrix {
		forename, surname := ReadNamesFromClaims(ts.ForeNameClaim, ts.SurNameClaim, ts.rawData)
		assert.Equal(t, ts.ForeNameExpected, forename)
		assert.Equal(t, ts.SurNameExpected, surname)
	}
}

func Test_ReadEmailFromClaims(t *testing.T) {
	var testMatrix = []struct {
		rawData       map[string]interface{}
		emailClaim    string
		emailExpected string
	}{
		// read default claim
		{
			rawData: map[string]interface{}{
				DefaultEmailClaim: "jhon@doe.com",
			},
			emailExpected: "jhon@doe.com",
		},
		// read custom claim
		{
			rawData: map[string]interface{}{
				"custom-email-claim": "jhon@doe.com",
			},
			emailClaim:    "custom-email-claim",
			emailExpected: "jhon@doe.com",
		},
		// read custom claims that doesnt comes from idp...(bad mapping)
		{
			rawData:       map[string]interface{}{},
			emailClaim:    "custom-email-claim",
			emailExpected: "",
		},
		// WIF
		{
			rawData: map[string]interface{}{
				"http://schemas.xmlsoap.org/ws/2005/05/identity/claims/": "",
				WIFUniqueName: "jhon@doe.com",
			},
			emailClaim:    "",
			emailExpected: "jhon@doe.com",
		},
	}

	for _, ts := range testMatrix {
		email := ReadEmailFromClaims(ts.emailClaim, ts.rawData)
		assert.Equal(t, ts.emailExpected, email)
	}
}

type recordingHandler struct{ completed bool }

func (h *recordingHandler) Init(interface{}) error { return nil }

func (h *recordingHandler) CompleteIdentityAction(http.ResponseWriter, *http.Request, interface{}, tap.Profile) {
	h.completed = true
}

// A SAML profile's domain constraint is enforced after the IdP has
// authenticated the user, on the email the session is created with: only a
// single address in exactly that domain logs in.
func TestSAMLCompleteLoginDomainConstraint(t *testing.T) {
	cases := []struct {
		name        string
		domain      string
		customField string
		user        goth.User
		wantLogin   bool
	}{
		{"exact match", "example.com", "", goth.User{Email: "user@example.com"}, true},
		{"case-insensitive match", "example.com", "", goth.User{Email: "User@EXAMPLE.com"}, true},
		{"other domain refused", "example.com", "", goth.User{Email: "user@other.io"}, false},
		{"suffix look-alike refused", "example.com", "", goth.User{Email: "user@notexample.com"}, false},
		{"subdomain refused", "example.com", "", goth.User{Email: "user@eu.example.com"}, false},
		{"no email refused", "example.com", "", goth.User{}, false},
		// HandleCallback joins the values of a multi-valued attribute with spaces.
		{"several addresses refused", "example.com", "", goth.User{Email: "attacker@evil.com victim@example.com"}, false},
		{"custom email field in domain", "example.com", "mail",
			goth.User{RawData: map[string]interface{}{"mail": "user@example.com"}}, true},
		{"custom email field outside domain refused", "example.com", "mail",
			goth.User{Email: "user@example.com", RawData: map[string]interface{}{"mail": "user@evil.com"}}, false},
		{"empty custom email field falls back to email", "example.com", "mail",
			goth.User{Email: "user@example.com", RawData: map[string]interface{}{"mail": ""}}, true},
		{"no constraint logs in", "", "", goth.User{Email: "anyone@anywhere.io"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			handler := &recordingHandler{}
			s := &SAMLProvider{
				handler: handler,
				config:  SAMLConfig{FailureRedirect: "/failure"},
				profile: tap.Profile{
					CustomEmailField:    tc.customField,
					ProviderConstraints: tap.ProfileConstraint{Domain: tc.domain},
				},
			}
			w := httptest.NewRecorder()
			s.completeLogin(w, httptest.NewRequest(http.MethodPost, "/auth/saml/callback", nil), tc.user)

			assert.Equal(t, tc.wantLogin, handler.completed)
			if !tc.wantLogin {
				assert.Equal(t, "/failure", w.Header().Get("Location"))
			}
		})
	}
}
