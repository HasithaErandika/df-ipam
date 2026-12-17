package sshinv

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

// A WinRM server that refuses the account says so, and a closed port is
// unreachable, over HTTP and HTTPS.
func TestWinRMRefusals(t *testing.T) {
	// Like Windows with a wrong password: it answers the client's NTLM
	// negotiate with a challenge, then refuses the answer.
	refuse := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if auth := r.Header.Get("Authorization"); auth != "" && isNegotiate(auth) {
			w.Header().Set("WWW-Authenticate", "Negotiate "+base64.StdEncoding.EncodeToString(challenge()))
		}
		w.WriteHeader(http.StatusUnauthorized)
	})
	ctx := context.Background()
	ip := netip.MustParseAddr("127.0.0.1")
	for _, method := range []string{MethodWinRM, MethodWinRMHTTPS} {
		var srv *httptest.Server
		if method == MethodWinRMHTTPS {
			srv = httptest.NewTLSServer(refuse)
		} else {
			srv = httptest.NewServer(refuse)
		}
		port := srv.Listener.Addr().(*net.TCPAddr).Port
		_, err := Read(ctx, ip, Login{User: `DIALOG\ops`, Password: "wrong", Port: port, Method: method})
		t.Logf("%s refused: %v", method, err)
		if !errors.Is(err, ErrAuth) {
			t.Errorf("%s: a refused sign-in should say so, got %v", method, err)
		}
		srv.Close()
		if _, err := Read(ctx, ip, Login{User: "ops", Password: "x", Port: port, Method: method}); !errors.Is(err, ErrUnreachable) {
			t.Errorf("%s: closed port: %v", method, err)
		}
	}
}

// isNegotiate says whether the header carries an NTLM negotiate (type 1) message.
func isNegotiate(h string) bool {
	_, tok, _ := strings.Cut(h, " ")
	b, err := base64.StdEncoding.DecodeString(tok)
	return err == nil && len(b) > 12 && string(b[:7]) == "NTLMSSP" && binary.LittleEndian.Uint32(b[8:]) == 1
}

// challenge is a minimal NTLM challenge (type 2) message, empty target info.
func challenge() []byte {
	m := make([]byte, 60)
	copy(m, "NTLMSSP\x00")
	binary.LittleEndian.PutUint32(m[8:], 2)
	binary.LittleEndian.PutUint32(m[16:], 56)         // target name: empty, at 56
	binary.LittleEndian.PutUint32(m[20:], 0xe2898235) // flags: unicode, NTLM, sign, seal, extended security, target info, version, 128, key exchange, 56
	copy(m[24:], "\x01\x23\x45\x67\x89\xab\xcd\xef")
	binary.LittleEndian.PutUint16(m[40:], 4) // target info: MsvAvEOL
	binary.LittleEndian.PutUint16(m[42:], 4)
	binary.LittleEndian.PutUint32(m[44:], 56)
	copy(m[48:], "\x0a\x00\x63\x45\x00\x00\x00\x0f") // version 10.0.17763
	return m
}
