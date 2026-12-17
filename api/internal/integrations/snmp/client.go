// Package snmp reads switches over SNMP, read-only: GET and GETBULK requests
// only, never SET. A switch's ARP table adds evidence like the FortiGate's,
// and its MAC address table says which switch port each device is on. It
// needs SNMPv2c with a read-only community, or SNMPv3 with authentication and
// privacy, on each switch.
package snmp

import (
	"context"
	nettext "dfipam/api/internal/platform/text"
	"fmt"
	"strings"
	"time"

	"github.com/gosnmp/gosnmp"
)

// Target is one switch and how to reach it.
type Target struct {
	ID, Name, Address string
	Port              int
	Version           string // 2c or 3
	Username          string
	AuthProtocol      string // SHA, SHA256, SHA512
	PrivProtocol      string // AES, AES256
	Creds             Credentials
}

// Credentials are the secrets, stored sealed: the community for v2c, the
// passphrases for v3.
type Credentials struct {
	Community string `json:"community,omitempty"`
	AuthPass  string `json:"authPass,omitempty"`
	PrivPass  string `json:"privPass,omitempty"`
}

var authProtocols = map[string]gosnmp.SnmpV3AuthProtocol{"SHA": gosnmp.SHA, "SHA256": gosnmp.SHA256, "SHA512": gosnmp.SHA512}
var privProtocols = map[string]gosnmp.SnmpV3PrivProtocol{"AES": gosnmp.AES, "AES256": gosnmp.AES256}

// dial opens a session. Each switch gets a few seconds per request and one retry.
func (t Target) dial(ctx context.Context) (*gosnmp.GoSNMP, error) {
	g := &gosnmp.GoSNMP{Target: t.Address, Port: uint16(t.Port), Context: ctx, Timeout: 4 * time.Second, Retries: 1,
		MaxRepetitions: 25, MaxOids: gosnmp.MaxOids, Transport: "udp"}
	if t.Version == "3" {
		g.Version, g.SecurityModel, g.MsgFlags = gosnmp.Version3, gosnmp.UserSecurityModel, gosnmp.AuthPriv
		g.SecurityParameters = &gosnmp.UsmSecurityParameters{UserName: t.Username,
			AuthenticationProtocol: authProtocols[t.AuthProtocol], AuthenticationPassphrase: t.Creds.AuthPass,
			PrivacyProtocol: privProtocols[t.PrivProtocol], PrivacyPassphrase: t.Creds.PrivPass}
	} else {
		g.Version, g.Community = gosnmp.Version2c, t.Creds.Community
	}
	if err := g.Connect(); err != nil {
		return nil, fmt.Errorf("can't open SNMP to %s: %w", t.Address, err)
	}
	return g, nil
}

// SysName asks the switch its name, to test the connection.
func (t Target) SysName(ctx context.Context) (string, error) {
	g, err := t.dial(ctx)
	if err != nil {
		return "", err
	}
	defer g.Conn.Close()
	res, err := g.Get([]string{oidSysName})
	if err != nil {
		return "", friendly(err)
	}
	if len(res.Variables) == 0 {
		return "", fmt.Errorf("the switch gave no name")
	}
	return strings.TrimSpace(text(res.Variables[0])), nil
}

// friendly keeps SNMP errors short: a timeout is usually a wrong community,
// user or passphrase, or SNMP not allowed from this server.
func friendly(err error) error {
	if strings.Contains(strings.ToLower(err.Error()), "timeout") {
		return fmt.Errorf("no answer: check the address, the community or SNMPv3 user and passphrases, and that the switch allows SNMP from this server")
	}
	return err
}

func text(v gosnmp.SnmpPDU) string {
	if b, ok := v.Value.([]byte); ok {
		return nettext.Clean(string(b))
	}
	return nettext.Clean(fmt.Sprint(v.Value))
}
