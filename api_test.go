package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

// An empty configured secret must lock the management API, not open it: a
// missing or empty Authorization header must still be rejected.
func TestIsAuthenticated(t *testing.T) {
	prev := config.Secret
	t.Cleanup(func() { config.Secret = prev })

	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	cases := []struct {
		name       string
		secret     string
		sendHeader bool
		header     string
		want       int
	}{
		{"empty secret, no header", "", false, "", http.StatusUnauthorized},
		{"empty secret, empty header", "", true, "", http.StatusUnauthorized},
		{"empty secret, some header", "", true, "anything", http.StatusUnauthorized},
		{"correct secret", "s3cr3t", true, "s3cr3t", http.StatusOK},
		{"wrong secret", "s3cr3t", true, "nope", http.StatusUnauthorized},
		{"valid secret, no header", "s3cr3t", false, "", http.StatusUnauthorized},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			config.Secret = tc.secret
			res := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/api/profiles", nil)
			if tc.sendHeader {
				req.Header.Set("Authorization", tc.header)
			}
			IsAuthenticated(next).ServeHTTP(res, req)
			assert.Equal(t, tc.want, res.Code)
		})
	}
}
