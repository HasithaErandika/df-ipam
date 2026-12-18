// Package sshinv reads a server's installed software over SSH, with a
// username and password a person types for that one read. Nothing it is given
// is stored or logged. It runs fixed, read-only commands (the package
// manager's list on Linux, the uninstall registry on Windows) and never sends
// anything a person typed to the server's shell.
package sshinv

import (
	"bytes"
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"strconv"
	"time"

	"golang.org/x/crypto/ssh"
)

// Timeout covers the whole read: connecting, signing in and both commands.
const Timeout = 40 * time.Second

// maxOutput caps what one command may return.
const maxOutput = 8 << 20

var (
	ErrAuth        = errors.New("the server refused the username or password")
	ErrUnreachable = errors.New("can't reach the server on that port")
	// ErrNoList means the server signed in and ran the read, but its output
	// held no software list.
	ErrNoList = errors.New("the server answered, but gave no software list")
)

// HostKeyChanged says the server's key isn't the one trusted before: another
// machine may be answering at this address.
type HostKeyChanged struct{ Trusted, Offered string }

func (e *HostKeyChanged) Error() string {
	return "the server's SSH key changed (trusted " + e.Trusted + ", now " + e.Offered + ")"
}

// Login is one read's credentials. TrustedKey is the SHA256 fingerprint
// trusted before; empty trusts the first key the server offers.
type Login struct {
	User, Password, TrustedKey string
	Port                       int
	// Method is MethodSSH (the default), MethodWinRM or MethodWinRMHTTPS.
	Method string
}

// session is one signed-in connection, and the key the server offered.
type session struct {
	client *ssh.Client
	key    string
}

func connect(ctx context.Context, ip netip.Addr, in Login) (*session, error) {
	var offered string
	cfg := &ssh.ClientConfig{
		User: in.User,
		Auth: []ssh.AuthMethod{ssh.Password(in.Password), ssh.KeyboardInteractive(func(_, _ string, qs []string, _ []bool) ([]string, error) {
			answers := make([]string, len(qs))
			for i := range answers {
				answers[i] = in.Password
			}
			return answers, nil
		})},
		HostKeyCallback: func(_ string, _ net.Addr, key ssh.PublicKey) error {
			offered = ssh.FingerprintSHA256(key)
			if in.TrustedKey != "" && subtle.ConstantTimeCompare([]byte(offered), []byte(in.TrustedKey)) != 1 {
				return &HostKeyChanged{Trusted: in.TrustedKey, Offered: offered}
			}
			return nil
		},
		Timeout: 10 * time.Second,
	}
	addr := net.JoinHostPort(ip.String(), strconv.Itoa(in.Port))
	conn, err := (&net.Dialer{Timeout: 10 * time.Second}).DialContext(ctx, "tcp4", addr)
	if err != nil {
		return nil, ErrUnreachable
	}
	if dl, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(dl)
	}
	c, chans, reqs, err := ssh.NewClientConn(conn, addr, cfg)
	if err != nil {
		_ = conn.Close()
		var changed *HostKeyChanged
		switch {
		case errors.As(err, &changed):
			return nil, changed
		case bytes.Contains([]byte(err.Error()), []byte("unable to authenticate")):
			return nil, ErrAuth
		}
		return nil, fmt.Errorf("SSH handshake failed: %w", err)
	}
	return &session{client: ssh.NewClient(c, chans, reqs), key: offered}, nil
}

// run executes one fixed command and returns its output, at most maxOutput.
// A command that exits non-zero still returns what it printed.
func (s *session) run(cmd string) (string, error) {
	sess, err := s.client.NewSession()
	if err != nil {
		return "", err
	}
	defer sess.Close()
	out, err := sess.StdoutPipe()
	if err != nil {
		return "", err
	}
	if err := sess.Start(cmd); err != nil {
		return "", err
	}
	b, readErr := io.ReadAll(io.LimitReader(out, maxOutput))
	waitErr := sess.Wait()
	var exit *ssh.ExitError
	if readErr == nil && waitErr != nil && !errors.As(waitErr, &exit) {
		readErr = waitErr
	}
	return string(b), readErr
}
