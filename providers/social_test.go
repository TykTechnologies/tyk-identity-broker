package providers

import (
	"testing"

	"github.com/TykTechnologies/tyk-identity-broker/tap"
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
