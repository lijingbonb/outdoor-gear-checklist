package config

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"io"
	"math/big"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"software.sslmate.com/src/go-pkcs12"
)

func TestTLSModes(t *testing.T) {
	for _, c := range []struct {
		query                              string
		enabled, insecure, chain, fallback bool
	}{
		{"", false, false, false, false},
		{"sslmode=disable", false, false, false, false},
		{"ssl=false", false, false, false, false},
		{"ssl=true", true, true, false, false},
		{"sslmode=require", true, true, false, false},
		{"sslmode=prefer", true, true, false, true},
		{"sslmode=verify-ca", true, true, true, false},
		{"sslmode=verify-full", true, false, false, false},
		{"sslaccept=strict", true, false, false, false},
		{"ssl=true&sslaccept=strict", true, false, false, false},
		{"sslaccept=accept_invalid_certs", true, true, false, false},
	} {
		t.Run(c.query, func(t *testing.T) {
			cfg, err := MySQLConfig("mysql://u:p@db.example/test?" + c.query)
			if err != nil {
				t.Fatal(err)
			}
			if (cfg.TLS != nil) != c.enabled || cfg.AllowFallbackToPlaintext != c.fallback {
				t.Fatalf("TLS enabled=%v fallback=%v", cfg.TLS != nil, cfg.AllowFallbackToPlaintext)
			}
			if c.enabled && (cfg.TLS.InsecureSkipVerify != c.insecure || (cfg.TLS.VerifyConnection != nil) != c.chain || cfg.TLS.MinVersion != tls.VersionTLS12 || cfg.TLS.ServerName != "db.example") {
				t.Fatalf("unexpected TLS verification: %+v", cfg.TLS)
			}
		})
	}
}

func TestTLSVerification(t *testing.T) {
	caKey, ca := makeTestCA(t)
	_, otherCA := makeTestCA(t)
	caPath := writeTestFile(t, "ca.pem", pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: ca.Raw}))
	otherPath := writeTestFile(t, "other-ca.pem", pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: otherCA.Raw}))
	_, valid := makeTestLeaf(t, caKey, ca, false, false)
	_, expired := makeTestLeaf(t, caKey, ca, false, true)
	for _, c := range []struct {
		name, mode, host, root string
		cert                   tls.Certificate
		ok                     bool
	}{
		{"strict accepts trusted host", "verify-full", "db.example", caPath, valid, true},
		{"strict rejects wrong host", "verify-full", "other.example", caPath, valid, false},
		{"strict rejects untrusted CA", "verify-full", "db.example", otherPath, valid, false},
		{"strict rejects expired certificate", "verify-full", "db.example", caPath, expired, false},
		{"verify-ca accepts different host", "verify-ca", "other.example", caPath, valid, true},
		{"verify-ca rejects untrusted CA", "verify-ca", "db.example", otherPath, valid, false},
		{"verify-ca rejects expired certificate", "verify-ca", "db.example", caPath, expired, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			query := url.Values{"sslmode": {c.mode}, "sslcert": {c.root}}
			cfg, err := MySQLConfig("mysql://u:p@" + c.host + "/test?" + query.Encode())
			if err != nil {
				t.Fatal(err)
			}
			err = testTLSHandshake(t, cfg.TLS, &tls.Config{Certificates: []tls.Certificate{c.cert}})
			if (err == nil) != c.ok {
				t.Fatalf("handshake error=%v; want success=%v", err, c.ok)
			}
		})
	}
}

func TestPrismaClientIdentity(t *testing.T) {
	caKey, ca := makeTestCA(t)
	clientKey, clientCert := makeTestLeaf(t, caKey, ca, true, false)
	_, serverCert := makeTestLeaf(t, caKey, ca, false, false)
	root := writeTestFile(t, "ca.pem", pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: ca.Raw}))
	clientRoots := x509.NewCertPool()
	clientRoots.AddCert(ca)
	for name, encoder := range map[string]*pkcs12.Encoder{
		"legacy": pkcs12.LegacyRC2, "modern": pkcs12.Modern2023, "PBMAC1": pkcs12.Modern2026,
	} {
		t.Run(name, func(t *testing.T) {
			const password = "test-pfx-password"
			pfx, err := encoder.Encode(clientKey, clientCert.Leaf, []*x509.Certificate{ca}, password)
			if err != nil {
				t.Fatal(err)
			}
			identity := writeTestFile(t, "client.p12", pfx)
			query := url.Values{"sslcert": {root}, "sslidentity": {identity}, "sslpassword": {password}, "sslaccept": {"strict"}}
			cfg, err := MySQLConfig("mysql://u:p@db.example/test?" + query.Encode())
			if err != nil {
				t.Fatal(err)
			}
			server := &tls.Config{Certificates: []tls.Certificate{serverCert}, ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: clientRoots}
			if err := testTLSHandshake(t, cfg.TLS, server); err != nil {
				t.Fatalf("mutual TLS: %v", err)
			}
			query.Set("sslpassword", "wrong-password")
			if _, err := MySQLConfig("mysql://u:p@db.example/test?" + query.Encode()); err == nil || !strings.Contains(err.Error(), "sslpassword") || strings.Contains(err.Error(), "wrong-password") {
				t.Fatalf("wrong password must fail without exposing it: %v", err)
			}
		})
	}
}

func TestTLSRejectsInvalidConfiguration(t *testing.T) {
	badCA := writeTestFile(t, "invalid.pem", []byte("not a certificate"))
	for _, query := range []url.Values{
		{"ssl": {"invalid"}},
		{"sslaccept": {"invalid"}},
		{"sslpassword": {"secret"}},
		{"sslmode": {"disable"}, "sslaccept": {"strict"}},
		{"sslmode": {"verify-full"}, "ssl": {"false"}},
		{"sslmode": {"verify-ca"}, "sslaccept": {"accept_invalid_certs"}},
		{"sslmode": {"prefer"}, "sslaccept": {"strict"}},
		{"sslcert": {badCA}},
		{"sslcert": {badCA + ".missing"}},
		{"sslcert": {"one.pem"}, "sslrootcert": {"two.pem"}},
		{"sslidentity": {badCA}},
	} {
		t.Run(query.Encode(), func(t *testing.T) {
			if _, err := MySQLConfig("mysql://u:p@db.example/test?" + query.Encode()); err == nil {
				t.Fatal("expected invalid TLS configuration to fail")
			}
		})
	}
}

func makeTestCA(t *testing.T) (*ecdsa.PrivateKey, *x509.Certificate) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	cert := &x509.Certificate{SerialNumber: big.NewInt(1), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, cert, cert, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return key, parsed
}

func makeTestLeaf(t *testing.T, caKey *ecdsa.PrivateKey, ca *x509.Certificate, client, expired bool) (*ecdsa.PrivateKey, tls.Certificate) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	cert := &x509.Certificate{SerialNumber: big.NewInt(2), DNSNames: []string{"db.example"}, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	if client {
		cert.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}
	}
	if expired {
		cert.NotBefore, cert.NotAfter = time.Now().Add(-2*time.Hour), time.Now().Add(-time.Hour)
	}
	der, err := x509.CreateCertificate(rand.Reader, cert, ca, &key.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	identity, err := tls.X509KeyPair(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}))
	if err != nil {
		t.Fatal(err)
	}
	return key, identity
}

func writeTestFile(t *testing.T, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func testTLSHandshake(t *testing.T, client, server *tls.Config) error {
	t.Helper()
	listener, err := tls.Listen("tcp", "127.0.0.1:0", server)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	done := make(chan struct{})
	go func() {
		defer close(done)
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(3 * time.Second))
		conn.Write([]byte{1})
	}()
	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 3 * time.Second}, "tcp", listener.Addr().String(), client)
	if err == nil {
		conn.SetDeadline(time.Now().Add(3 * time.Second))
		_, err = io.ReadFull(conn, make([]byte, 1))
		conn.Close()
	}
	<-done
	return err
}
