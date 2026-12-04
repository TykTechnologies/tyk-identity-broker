package providers

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/matryer/is"

	"github.com/TykTechnologies/tyk-identity-broker/tap"
	identityHandlers "github.com/TykTechnologies/tyk-identity-broker/tap/identity-handlers"
)

const proxyConfig_CODE = `
	{
		"TargetHost" : "%s/doesnotexist",
		"OKCode"     : 200,
		"OKResponse" : "",
		"OKRegex"    : "",
		"ResponseIsJson": false,
		"AccessTokenField": "",
		"UsernameField": "",
		"ExrtactUserNameFromBasicAuthHeader": false
	}
`

const proxyConfig_BODY = `
	{
		"TargetHost" : "%s",
		"OKCode"     : 0,
		"OKResponse" : "This wont match",
		"OKRegex"    : "",
		"ResponseIsJson": false,
		"AccessTokenField": "",
		"UsernameField": "",
		"ExrtactUserNameFromBasicAuthHeader": false
	}
`

const proxyConfig_REGEX = `
	{
		"TargetHost" : "%s",
		"OKCode"     : 0,
		"OKResponse" : "",
		"OKRegex"    : "digital hippie",
		"ResponseIsJson": false,
		"AccessTokenField": "",
		"UsernameField": "",
		"ExrtactUserNameFromBasicAuthHeader": false
	}
`

const BODYFAILURE_STR = "Authentication Failed"

// newUpstream stands in for the proxied host so the tests do not depend on an
// external site: "/" answers 200 with a body the regex test matches, and any
// other path answers 404.
func newUpstream(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, "<html><body>a digital hippie writes here</body></html>")
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func getProfile(t *testing.T, profileConfig string) tap.Profile {
	t.Helper()

	is := is.New(t)

	provConf := ProxyHandlerConfig{}
	is.NoErr(json.Unmarshal([]byte(profileConfig), &provConf))

	thisProfile := tap.Profile{
		ID:                    "1",
		OrgID:                 "12345",
		ActionType:            "GenerateTemporaryAuthToken",
		Type:                  "passthrough",
		ProviderName:          "ProxyProvider",
		ProviderConfig:        provConf,
		IdentityHandlerConfig: make(map[string]interface{}),
	}

	return thisProfile
}

func TestProxyProvider_BadCode(t *testing.T) {
	is := is.New(t)

	thisConf := fmt.Sprintf(proxyConfig_CODE, newUpstream(t))
	thisProfile := getProfile(t, thisConf)
	thisProvider := ProxyProvider{}

	is.NoErr(thisProvider.Init(identityHandlers.DummyIdentityHandler{}, thisProfile, []byte(thisConf)))

	recorder := httptest.NewRecorder()
	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatal(err)
	}

	thisProvider.Handle(recorder, req, nil, thisProfile)
	thisBody, err := ioutil.ReadAll(recorder.Body)
	is.NoErr(err)

	if recorder.Code != 401 {
		t.Fatalf("Expected 401 response code, got '%d'", recorder.Code)
	}

	if string(thisBody) != BODYFAILURE_STR {
		t.Fatalf("Body string '%s' is incorrect", thisBody)
	}
}

func TestProxyProvider_BadBody(t *testing.T) {
	is := is.New(t)

	thisConf := fmt.Sprintf(proxyConfig_BODY, newUpstream(t))
	thisProfile := getProfile(t, thisConf)
	thisProvider := ProxyProvider{}

	is.NoErr(thisProvider.Init(identityHandlers.DummyIdentityHandler{}, thisProfile, []byte(thisConf)))

	recorder := httptest.NewRecorder()
	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatal(err)
	}

	thisProvider.Handle(recorder, req, nil, thisProfile)
	thisBody, err := ioutil.ReadAll(recorder.Body)
	is.NoErr(err)

	if recorder.Code != 401 {
		t.Fatalf("Expected 401 response code, got '%d'", recorder.Code)
	}

	if string(thisBody) != BODYFAILURE_STR {
		t.Fatalf("Body string '%s' is incorrect", thisBody)
	}
}

func TestProxyProvider_GoodRegex(t *testing.T) {
	is := is.New(t)

	thisConf := fmt.Sprintf(proxyConfig_REGEX, newUpstream(t))
	thisProfile := getProfile(t, thisConf)
	thisProvider := ProxyProvider{}

	is.NoErr(thisProvider.Init(identityHandlers.DummyIdentityHandler{}, thisProfile, []byte(thisConf)))

	recorder := httptest.NewRecorder()
	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatal(err)
	}

	thisProvider.Handle(recorder, req, nil, thisProfile)

	if recorder.Code != 200 {
		t.Fatalf("Expected 200 response code, got '%v'", recorder.Code)
	}
}
