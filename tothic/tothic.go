/*
Package Tothic wraps Gothic behaviour for multi-tenant usage. Package gothic wraps common behaviour when using Goth. This makes it quick, and easy, to get up
and running with Goth. Of course, if you want complete control over how things flow, in regards
to the authentication process, feel free and use Goth directly.

See https://github.com/markbates/goth/examples/main.go to see this in action.
*/
package tothic

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"

	"github.com/TykTechnologies/tyk-identity-broker/internal/jwe"
	"github.com/markbates/goth/providers/openidConnect"
	"github.com/markbates/goth/providers/twitter"

	logger "github.com/TykTechnologies/tyk-identity-broker/log"
	"github.com/TykTechnologies/tyk-identity-broker/tap"
	"github.com/TykTechnologies/tyk-identity-broker/toth"
	"github.com/gorilla/sessions"
	"github.com/markbates/goth"
)

// SessionName is the key used to access the session store.
const SessionName = "_gothic_session"

// stateKey holds, in the session, the state issued for the login in progress.
const stateKey = SessionName + "_state"

// ErrInvalidState is returned when a callback's state does not match the one
// issued to this browser, which is how login CSRF and authorisation-code
// injection are refused.
var ErrInvalidState = errors.New("invalid OAuth state")

const EnvPrefix = "TYK_IB"

var log = logger.Get()

// var pathParams map[string]string
var pathParams tap.AuthRegisterBackend

var TothErrorHandler func(string, string, error, int, http.ResponseWriter, *http.Request)

// Store can/should be set by applications using gothic. The default is a cookie store.
var Store sessions.Store

type PathParam struct {
	Id       string `json:"id"`
	Provider string `json:"provider"`
}

func (p PathParam) UnmarshalBinary(data []byte) error {
	// convert data to yours, let's assume its json data
	return json.Unmarshal(data, p)
}

func (p PathParam) MarshalBinary() ([]byte, error) {
	return json.Marshal(p)
}

func SetupSessionStore() {
	key := KeyFromEnv()
	Store = sessions.NewCookieStore([]byte(key))
}

func KeyFromEnv() (key string) {
	// To handle deprecation
	key = os.Getenv("SESSION_SECRET")
	temp := os.Getenv(EnvPrefix + "_SESSION_SECRET")
	if temp != "" {
		if key != "" {
			log.Warn("SESSION_SECRET is deprecated, TYK_IB_SESSION_SECRET overrides it when you set both.")
		}
		key = temp
	}

	if key == "" && temp == "" {
		log.Warn("toth/tothic: no TYK_IB_SESSION_SECRET environment variable is set. The default cookie store is not available and any calls will fail. Ignore this warning if you are using a different store.")
	}

	return
}

func SetPathParams(newPathParams map[string]string, profile tap.Profile) {

	val, ok := newPathParams[":provider"]
	if ok {
		newPathParams["provider"] = val
		delete(newPathParams, ":provider")
	}

	jsonbody, err := json.Marshal(newPathParams)
	if err != nil {
		log.WithError(err).Error("saving path params")
		return
	}

	params := PathParam{}
	if err := json.Unmarshal(jsonbody, &params); err != nil {
		log.WithError(err).Error("saving path params")
		return
	}

	err = pathParams.SetKey(profile.GetPrefix(), profile.OrgID, params)
	if err != nil {
		log.WithError(err).Error("saving path params")
	}

}

func GetParams(profile tap.Profile) PathParam {
	params := PathParam{}
	pathParams.GetKey(profile.GetPrefix(), profile.OrgID, &params)
	return params
}

/*
BeginAuthHandler is a convienence handler for starting the authentication process.
It expects to be able to get the name of the provider from the query parameters
as either "provider" or ":provider".

BeginAuthHandler will redirect the user to the appropriate authentication end-point
for the requested provider.

See https://github.com/markbates/goth/examples/main.go to see this in action.
*/
func BeginAuthHandler(res http.ResponseWriter, req *http.Request, toth *toth.TothInstance, pathParams map[string]string, profile tap.Profile) {

	SetPathParams(pathParams, profile)

	url, err := GetAuthURL(res, req, toth, profile)
	if err != nil {
		//res.WriteHeader(http.StatusBadRequest)
		//fmt.Fprintln(res, err)
		TothErrorHandler("[TOTHIC]", err.Error(), err, http.StatusBadRequest, res, req)
		return
	}

	http.Redirect(res, req, url, http.StatusTemporaryRedirect)
}

// GetState gets the state returned by the provider during the callback.
// This is used to prevent CSRF attacks, see
// http://tools.ietf.org/html/rfc6749#section-10.12
var GetState = func(req *http.Request) string {
	params := req.URL.Query()

	state := params.Get("state")

	if state == "" && req.Method == http.MethodPost {
		state = req.FormValue("state")
	}

	return state
}

// newState returns an unguessable value to bind one login to the browser that
// started it.
func newState() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

/*
GetAuthURL starts the authentication process with the requested provided.
It will return a URL that should be used to send users to.

It expects to be able to get the name of the provider from the query parameters
as either "provider" or ":provider".

I would recommend using the BeginAuthHandler instead of doing all of these steps
yourself, but that's entirely up to you.
*/
func GetAuthURL(res http.ResponseWriter, req *http.Request, toth *toth.TothInstance, profile tap.Profile) (string, error) {

	providerName, err := GetProviderName(profile)
	if err != nil {
		return "", err
	}

	provider, err := toth.GetProvider(providerName)
	if err != nil {
		return "", err
	}
	state, err := newState()
	if err != nil {
		return "", err
	}

	sess, err := provider.BeginAuth(state)
	if err != nil {
		return "", err
	}

	url, err := sess.GetAuthURL()
	if err != nil {
		return "", err
	}

	session, _ := Store.Get(req, SessionName)
	session.Values[SessionName] = sess.Marshal()
	session.Values[stateKey] = state
	err = session.Save(req, res)
	if err != nil {
		return "", err
	}

	return url, err
}

/*
CompleteUserAuth does what it says on the tin. It completes the authentication
process and fetches all of the basic information about the user from the provider.

It expects to be able to get the name of the provider from the query parameters
as either "provider" or ":provider".

See https://github.com/markbates/goth/examples/main.go to see this in action.
*/
var CompleteUserAuth = func(res http.ResponseWriter, req *http.Request, toth *toth.TothInstance, profile tap.Profile, jweHandler *jwe.Handler) (goth.User, error) {
	providerName, err := GetProviderName(profile)
	if err != nil {
		return goth.User{}, err
	}

	provider, err := toth.GetProvider(providerName)
	if err != nil {
		return goth.User{}, err
	}

	session, err := Store.Get(req, SessionName)
	if err != nil {
		return goth.User{}, errors.New("cannot get session store")
	}

	marshalled, ok := session.Values[SessionName].(string)
	if !ok {
		return goth.User{}, errors.New("could not find a matching session for this request")
	}

	// The issued state is single-use: clear it before anything else so a
	// replayed or failed callback cannot try it again.
	issued, ok := session.Values[stateKey].(string)
	delete(session.Values, stateKey)
	delete(session.Values, SessionName)
	if err := session.Save(req, res); err != nil {
		return goth.User{}, err
	}

	if checksState(provider) &&
		(!ok || issued == "" || subtle.ConstantTimeCompare([]byte(issued), []byte(GetState(req))) != 1) {
		return goth.User{}, ErrInvalidState
	}

	sess, err := provider.UnmarshalSession(marshalled)
	if err != nil {
		return goth.User{}, err
	}

	_, err = sess.Authorize(provider, req.URL.Query())
	if err != nil {
		return goth.User{}, err
	}

	JWTSession, err := prepareJWTSession(sess, jweHandler)
	if err != nil {
		return goth.User{}, err
	}

	return provider.FetchUser(JWTSession)
}

// checksState reports whether the provider's callback carries the state it was
// sent. Twitter uses OAuth 1.0a, which has no state parameter: its callback is
// bound to the browser instead by the request token held in the session, which
// the access token exchange must present alongside the verifier. The exemption
// is by provider, never by a missing state, so an OAuth 2 callback that drops
// state is still refused.
func checksState(provider goth.Provider) bool {
	_, oauth1 := provider.(*twitter.Provider)
	return !oauth1
}

func prepareJWTSession(sess goth.Session, jweHandler *jwe.Handler) (goth.Session, error) {
	// no decryption is required
	if !jweHandler.Enabled {
		return sess, nil
	}

	var err error
	JWTSession := &openidConnect.Session{}
	err = json.NewDecoder(strings.NewReader(sess.Marshal())).Decode(JWTSession)
	if err != nil {
		return nil, err
	}

	// we must decrypt the ID token
	err = jwe.DecryptIDToken(jweHandler, JWTSession)
	if err != nil {
		return nil, err
	}
	return JWTSession, nil
}

// GetProviderName is a function used to get the name of a provider
// for a given request. By default, this provider is fetched from
// the URL query string. If you provide it in a different way,
// assign your own function to this variable that returns the provider
// name for your request.
var GetProviderName = getProviderName

func getProviderName(profile tap.Profile) (string, error) {
	params := GetParams(profile)

	provider := params.Provider
	if provider == "" {
		return provider, errors.New("you must select a provider")
	}

	log.Info("Provider:", provider)
	return provider, nil
}

func SetParamsStoreHandler(newParamsStore tap.AuthRegisterBackend) {
	pathParams = newParamsStore
}
