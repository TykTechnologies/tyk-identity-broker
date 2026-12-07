package providers

import (
	"errors"
	"strings"

	"github.com/markbates/goth"
)

// constraintEmail returns the email the identity handler logs the user in
// with (GetEmail in tap/identity-handlers): the profile's custom email field
// when it holds a value, otherwise the provider's email. The domain constraint
// must check that same email.
func constraintEmail(user goth.User, customEmailField string) string {
	if customEmailField != "" {
		if email, ok := user.RawData[customEmailField].(string); ok && email != "" {
			return email
		}
	}
	return user.Email
}

// checkEmailDomain returns an error unless email is a single address whose
// domain is exactly domain, ignoring ASCII case. A suffix match would let
// "example.com" accept "user@notexample.com" and "user@eu.example.com", and
// several addresses joined into one value would be judged on the last one.
// Profiles may store the domain as "@example.com", which worked with the old
// suffix check, so a leading "@" is accepted rather than locking users out.
func checkEmailDomain(email, domain string) error {
	want := strings.TrimPrefix(strings.TrimSpace(domain), "@")
	if want == "" {
		return errors.New("domain constraint failed, profile domain is not valid")
	}
	if strings.Count(email, "@") != 1 || strings.ContainsAny(email, " \t\r\n") {
		return errors.New("domain constraint failed, user email is not a single address")
	}
	at := strings.LastIndex(email, "@")
	if !asciiEqualFold(email[at+1:], want) {
		return errors.New("domain constraint failed, user domain does not match profile")
	}
	return nil
}

// asciiEqualFold reports whether a and b are equal ignoring ASCII case only.
// strings.EqualFold also folds some non-ASCII letters onto ASCII ones (the
// Kelvin sign matches "k"), which would let a look-alike domain through.
func asciiEqualFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if 'A' <= ca && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if 'A' <= cb && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}
