package sshinv

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"net"
	"net/netip"
	"testing"

	"golang.org/x/crypto/ssh"
)

// fakeServer answers SSH on loopback for user "ops", password "right", and
// prints a Debian package list for any command. It refuses anything else.
func fakeServer(t *testing.T) (port int, key string) {
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &ssh.ServerConfig{PasswordCallback: func(m ssh.ConnMetadata, p []byte) (*ssh.Permissions, error) {
		if m.User() == "ops" && string(p) == "right" {
			return nil, nil
		}
		return nil, errors.New("no")
	}}
	cfg.AddHostKey(signer)
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go serve(c, cfg)
		}
	}()
	return l.Addr().(*net.TCPAddr).Port, ssh.FingerprintSHA256(signer.PublicKey())
}

func serve(c net.Conn, cfg *ssh.ServerConfig) {
	_, chans, reqs, err := ssh.NewServerConn(c, cfg)
	if err != nil {
		return
	}
	go ssh.DiscardRequests(reqs)
	for nc := range chans {
		ch, in, err := nc.Accept()
		if err != nil {
			continue
		}
		go func() {
			for r := range in {
				if r.Type == "exec" {
					_ = r.Reply(true, nil)
					_, _ = ch.Write([]byte("Linux\nDebian GNU/Linux 12 (bookworm)\n" + mark + "\ndpkg\nbash\t5.2.15-2\n"))
					_, _ = ch.SendRequest("exit-status", false, ssh.Marshal(struct{ Status uint32 }{0}))
					_ = ch.Close()
				}
			}
		}()
	}
}

func TestReadOverSSH(t *testing.T) {
	port, key := fakeServer(t)
	ip := netip.MustParseAddr("127.0.0.1")
	ctx := context.Background()
	if _, err := Read(ctx, ip, Login{User: "ops", Password: "wrong", Port: port}); !errors.Is(err, ErrAuth) {
		t.Fatalf("a wrong password should say so: %v", err)
	}
	inv, err := Read(ctx, ip, Login{User: "ops", Password: "right", Port: port})
	if err != nil || inv.OS != "Debian GNU/Linux 12 (bookworm)" || len(inv.Packages) != 1 || inv.HostKey != key {
		t.Fatalf("read: %+v %v", inv, err)
	}
	var changed *HostKeyChanged
	if _, err := Read(ctx, ip, Login{User: "ops", Password: "right", Port: port, TrustedKey: "SHA256:other"}); !errors.As(err, &changed) {
		t.Fatalf("another key must be refused: %v", err)
	}
	if _, err := Read(ctx, ip, Login{User: "ops", Password: "right", Port: 1}); !errors.Is(err, ErrUnreachable) {
		t.Fatalf("closed port: %v", err)
	}
}
