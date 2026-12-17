package sshinv

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"net"
	"net/netip"
	"strings"
	"time"

	"github.com/masterzen/winrm"
)

// Methods a read can use. WinRM is how Windows is reached without OpenSSH:
// Windows Remote Management, on by default on Windows Server.
const (
	MethodSSH        = "ssh"
	MethodWinRM      = "winrm"       // HTTP 5985, NTLM sign-in with every message encrypted
	MethodWinRMHTTPS = "winrm-https" // HTTPS 5986: the certificate is trusted on first use, like an SSH key
)

// readWinRM signs in over WinRM with NTLM (the password itself is never
// sent) and runs the same read-only PowerShell as over SSH.
func readWinRM(ctx context.Context, ip netip.Addr, in Login) (Inventory, error) {
	https := in.Method == MethodWinRMHTTPS
	var offered string
	ep := winrm.NewEndpoint(ip.String(), in.Port, https, https, nil, nil, nil, Timeout)
	if https {
		ep.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12, VerifyPeerCertificate: func(raw [][]byte, _ [][]*x509.Certificate) error {
			if len(raw) == 0 {
				return errors.New("the server sent no certificate")
			}
			sum := sha256.Sum256(raw[0])
			offered = "SHA256:" + base64.RawStdEncoding.EncodeToString(sum[:])
			if in.TrustedKey != "" && subtle.ConstantTimeCompare([]byte(offered), []byte(in.TrustedKey)) != 1 {
				return &HostKeyChanged{Trusted: in.TrustedKey, Offered: offered}
			}
			return nil
		}}
	}
	params := winrm.NewParameters("PT40S", "en-US", 512000)
	params.Dial = (&net.Dialer{Timeout: 10 * time.Second}).Dial
	params.TransportDecorator = func() winrm.Transporter {
		if https {
			return &winrm.ClientNTLM{} // TLS already encrypts
		}
		enc, _ := winrm.NewEncryption("ntlm") // Windows refuses unencrypted messages by default
		return enc
	}
	client, err := winrm.NewClientWithParameters(ep, in.User, in.Password, params)
	if err != nil {
		return Inventory{}, err
	}
	out, _, _, err := client.RunWithContextWithString(ctx, "powershell -NoProfile -NonInteractive -EncodedCommand "+encode(windowsScript), "")
	if err != nil {
		return Inventory{}, winrmError(err)
	}
	if !strings.Contains(out, mark) {
		return Inventory{}, errors.New("the server answered, but PowerShell gave no software list")
	}
	inv := parse(out)
	inv.HostKey = offered
	return inv, nil
}

// winrmError turns the library's errors into the reader's.
func winrmError(err error) error {
	var changed *HostKeyChanged
	var opErr *net.OpError
	s := err.Error()
	switch {
	case errors.As(err, &changed):
		return changed
	case errors.As(err, &opErr) && opErr.Op == "dial", strings.Contains(s, "connection refused"), strings.Contains(s, "no route to host"), strings.Contains(s, "i/o timeout"):
		return ErrUnreachable
	case strings.Contains(s, "401"):
		return ErrAuth
	}
	return err
}
