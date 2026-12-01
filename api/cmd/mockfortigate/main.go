// Command mockfortigate is a stand-in FortiGate 100F for local development only.
// It answers the read-only REST calls DF-Atlas makes, in FortiOS 7.4's format,
// for an invented head office: two internet lines, a VLAN per floor and purpose,
// about 200 staff with laptops and phones, servers and hypervisors, switches,
// access points, printers, cameras and meeting-room screens, IPsec tunnels and
// SSL VPN users. Devices come and go, and staff devices keep working hours.
// Never point a production DF-Atlas at it: everything it reports is invented.
// It refuses to start with APP_ENV=production.
//
//	mockfortigate -listen 127.0.0.1:8443 -token mock-token
package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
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
	listen := flag.String("listen", "127.0.0.1:8443", "address to listen on")
	token := flag.String("token", envOr("MOCK_FORTIGATE_TOKEN", "mock-token"), "API token DF-Atlas must send")
	flag.Parse()

	w := newWorld()
	log.Printf("mock FortiGate %s %s: %d interfaces, %d devices, listening on https://%s", hostname, version, len(w.ifaces), len(w.hosts), *listen)

	cert, err := selfSigned()
	if err != nil {
		log.Fatal(err)
	}
	srv := &http.Server{
		Addr: *listen, Handler: handler(*token, w.endpoints()), ReadHeaderTimeout: 5 * time.Second,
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
