package providers

import (
	"crypto/tls"
	"slices"
	"sync"
)

var (
	tlsCipherSuitesMu sync.RWMutex
	tlsCipherSuites   []uint16
)

// SetTLSCipherSuites sets the TLS 1.0-1.2 cipher suites, as crypto/tls IDs, that
// the providers offer on the TLS connections they open with their own TLS config:
// LDAPS of the Active Directory provider. An empty list keeps Go's default list.
// HTTP requests of the providers use http.DefaultTransport and are not affected.
func SetTLSCipherSuites(suites []uint16) {
	tlsCipherSuitesMu.Lock()
	defer tlsCipherSuitesMu.Unlock()

	tlsCipherSuites = slices.Clone(suites)
}

// applyTLSCipherSuites sets the cipher suites from SetTLSCipherSuites on cfg, when
// there are any.
func applyTLSCipherSuites(cfg *tls.Config) {
	tlsCipherSuitesMu.RLock()
	defer tlsCipherSuitesMu.RUnlock()

	if len(tlsCipherSuites) > 0 {
		cfg.CipherSuites = slices.Clone(tlsCipherSuites)
	}
}
