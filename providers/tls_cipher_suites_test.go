package providers

import (
	"context"
	"crypto/tls"
	"net"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
)

// markerSuite is a cipher suite Go never offers by default.
const markerSuite = tls.TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA256

// helloRecorder starts a TLS listener that records the cipher suites of every
// ClientHello. Its certificate is not trusted by the client, so the handshakes
// fail after the ClientHello.
func helloRecorder(t *testing.T) (host, port string, hellos func() [][]uint16) {
	t.Helper()

	var (
		mu  sync.Mutex
		got [][]uint16
	)

	certSrv := httptest.NewTLSServer(nil)
	t.Cleanup(certSrv.Close)

	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{
		Certificates: certSrv.TLS.Certificates,
		GetConfigForClient: func(hello *tls.ClientHelloInfo) (*tls.Config, error) {
			mu.Lock()
			got = append(got, slices.Clone(hello.CipherSuites))
			mu.Unlock()

			return nil, nil
		},
	})
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	t.Cleanup(func() {
		if err := ln.Close(); err != nil {
			t.Logf("close listener: %v", err)
		}
	})

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}

			go func(c net.Conn) {
				defer c.Close()

				if tlsConn, ok := c.(*tls.Conn); ok {
					// The handshake fails on purpose; only the ClientHello matters.
					if err := tlsConn.HandshakeContext(context.Background()); err == nil {
						t.Error("handshake succeeded, want it to fail on the untrusted certificate")
					}
				}
			}(conn)
		}
	}()

	host, port, err = net.SplitHostPort(ln.Addr().String())
	if err != nil {
		t.Fatalf("split address: %v", err)
	}

	return host, port, func() [][]uint16 {
		mu.Lock()
		defer mu.Unlock()

		return slices.Clone(got)
	}
}

func TestADProviderTLSCipherSuites(t *testing.T) {
	tests := []struct {
		name       string
		suites     []uint16
		wantMarker bool
	}{
		{name: "unset keeps Go's default list", wantMarker: false},
		{name: "set is offered", suites: []uint16{markerSuite}, wantMarker: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			SetTLSCipherSuites(tt.suites)
			t.Cleanup(func() { SetTLSCipherSuites(nil) })

			host, port, hellos := helloRecorder(t)

			p := &ADProvider{config: ADConfig{LDAPUseSSL: true, LDAPServer: host, LDAPPort: port}}
			p.connect()

			if p.connection != nil {
				t.Fatal("connected, want the handshake to fail on the untrusted certificate")
			}

			got := hellos()
			if len(got) == 0 {
				t.Fatal("the server received no ClientHello")
			}

			for _, suites := range got {
				if slices.Contains(suites, markerSuite) != tt.wantMarker {
					t.Fatalf("ClientHello offers %#04x: %v, want %v", markerSuite, !tt.wantMarker, tt.wantMarker)
				}
			}
		})
	}
}

func TestSetTLSCipherSuitesCopiesTheList(t *testing.T) {
	own := []uint16{markerSuite}
	SetTLSCipherSuites(own)
	t.Cleanup(func() { SetTLSCipherSuites(nil) })

	own[0] = tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256

	cfg := &tls.Config{}
	applyTLSCipherSuites(cfg)

	if !slices.Equal(cfg.CipherSuites, []uint16{markerSuite}) {
		t.Fatalf("CipherSuites = %#04x, want %#04x", cfg.CipherSuites, []uint16{markerSuite})
	}
}

func TestApplyTLSCipherSuitesUnset(t *testing.T) {
	SetTLSCipherSuites(nil)

	cfg := &tls.Config{}
	applyTLSCipherSuites(cfg)

	if cfg.CipherSuites != nil {
		t.Fatalf("CipherSuites = %#04x, want nil", cfg.CipherSuites)
	}
}
