// Command mockfortigate is a stand-in FortiGate for local development only. It
// answers the read-only REST calls DF-Atlas makes, with a made-up firewall built
// around the segments it is given, so the Firewall and Discovery screens can be
// seen working without a real firewall. Never point a production DF-Atlas at it:
// everything it reports is invented. It refuses to start with APP_ENV=production.
//
//	mockfortigate -segments segments.json -listen :8443 -token mock-token
package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"flag"
	"log"
	"math/big"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	if strings.EqualFold(os.Getenv("APP_ENV"), "production") {
		log.Fatal("mockfortigate is for development only: it reports invented data")
	}
	file := flag.String("segments", "segments.json", "segments exported from DF-Atlas (make mock-fortigate writes it)")
	listen := flag.String("listen", ":8443", "address to listen on")
	token := flag.String("token", envOr("MOCK_FORTIGATE_TOKEN", "mock-token"), "API token DF-Atlas must send")
	flag.Parse()

	raw, err := os.ReadFile(*file)
	if err != nil {
		log.Fatalf("read segments: %v", err)
	}
	var segs []segment
	if err := json.Unmarshal(raw, &segs); err != nil {
		log.Fatalf("segments file: %v", err)
	}
	w := build(segs)
	log.Printf("mock FortiGate %s: %d interfaces, %d hosts, listening on https://%s", hostname, len(w.ifaces), len(w.hosts), *listen)

	cert, err := selfSigned()
	if err != nil {
		log.Fatal(err)
	}
	srv := &http.Server{
		Addr: *listen, Handler: auth(*token, w.routes()), ReadHeaderTimeout: 5 * time.Second,
		TLSConfig: &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{cert}},
	}
	log.Fatal(srv.ListenAndServeTLS("", ""))
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// auth accepts only GET with the expected bearer token, like a read-only API admin.
func auth(token string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+token {
			http.Error(w, `{"http_status":401}`, http.StatusUnauthorized)
			return
		}
		if r.Method != http.MethodGet {
			http.Error(w, `{"http_status":405}`, http.StatusMethodNotAllowed)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// selfSigned makes a throwaway certificate, as a FortiGate's factory one is
// self-signed too: DF-Atlas connects with "Verify the certificate" off.
func selfSigned() (tls.Certificate, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, err
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()), Subject: pkix.Name{CommonName: "mock-fortigate"},
		DNSNames: []string{"mock-fortigate", "localhost"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().AddDate(1, 0, 0),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, err
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, nil
}
