package fortigate

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"time"
)

// VPNSession is one person connected over VPN right now: who, from which
// public address, to which tunnel address, since when and how much traffic.
type VPNSession struct {
	// User is the Username the firewall shows for the session, from
	// whichever field this FortiOS version uses; Group is its user group.
	User     string `json:"user"`
	Group    string `json:"group"`
	Kind     string `json:"kind"`   // ssl, ipsec
	Tunnel   string `json:"tunnel"` // the IPsec tunnel's name
	From     string `json:"from"`   // the public address it came from
	TunnelIP string `json:"tunnelIp"`
	// Since is the firewall's own text for the sign-in time (SSL only).
	Since       string     `json:"since"`
	ConnectedAt *time.Time `json:"connectedAt"`
	BytesIn     uint64     `json:"bytesIn"`  // from the client
	BytesOut    uint64     `json:"bytesOut"` // to the client
}

// VPNRead is one read of both VPN lists. A kind that couldn't be read keeps
// its error, so its sessions aren't taken as ended.
type VPNRead struct {
	Sessions []VPNSession
	SSLErr   error
	IPsecErr error
}

// ReadVPN reads SSL sessions and dial-up IPsec tunnels at the same time.
func (c *Client) ReadVPN(ctx context.Context) VPNRead {
	var ssl []sslSession
	var ipsec []ipsecTunnel
	var signedIn map[string]Who
	var r VPNRead
	var wg sync.WaitGroup
	wg.Add(3)
	go func() { defer wg.Done(); r.SSLErr = c.get(ctx, "/api/v2/monitor/vpn/ssl", &ssl) }()
	go func() { defer wg.Done(); r.IPsecErr = c.get(ctx, "/api/v2/monitor/vpn/ipsec", &ipsec) }()
	go func() { defer wg.Done(); signedIn = c.firewallUsers(ctx) }()
	wg.Wait()
	now := time.Now()
	r.Sessions = []VPNSession{}
	for _, s := range ssl {
		r.Sessions = append(r.Sessions, sslToSession(s))
	}
	for _, t := range ipsec {
		// Every dial-up connection, as the firewall lists it, with or
		// without a user name; site-to-site tunnels are not people.
		if u := t.user(); u != "" || t.Parent != "" || strings.EqualFold(t.Type, "dialup") {
			r.Sessions = append(r.Sessions, ipsecToSession(t, u, now))
		}
	}
	for i, s := range r.Sessions {
		if w, ok := signedIn[s.TunnelIP]; ok && s.TunnelIP != "" {
			r.Sessions[i].User = firstText(s.User, w.User)
			r.Sessions[i].Group = firstText(s.Group, w.Group)
		}
	}
	return r
}

// firewallUsers are the users the firewall has signed in (User & Authentication
// > Firewall Users), by address: they name a VPN session the VPN list leaves
// without one. Optional: an older firewall or a narrower token just gives none.
func (c *Client) firewallUsers(ctx context.Context) map[string]Who {
	var list []json.RawMessage
	out := map[string]Who{}
	if c.get(ctx, "/api/v2/monitor/user/firewall", &list) != nil {
		return out
	}
	for _, raw := range list {
		var m struct {
			IP   string `json:"ipaddr"`
			IPv4 string `json:"ip"`
		}
		if json.Unmarshal(raw, &m) != nil {
			continue
		}
		if ip := firstText(m.IP, m.IPv4); ok4(ip) {
			if w := whoFrom(raw); w.User != "" {
				out[ip] = w
			}
		}
	}
	return out
}

func firstText(values ...string) string {
	for _, v := range values {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	return ""
}

// VPNUsers is ReadVPN for Live: it fails only when neither list could be read.
func (c *Client) VPNUsers(ctx context.Context) ([]VPNSession, error) {
	r := c.ReadVPN(ctx)
	if r.SSLErr != nil && r.IPsecErr != nil {
		return nil, r.SSLErr
	}
	return dedupe(r.Sessions), nil
}

// dedupe keeps one row per connection: FortiOS can list a session twice (a
// web-mode and a tunnel-mode entry, or a dial-up parent and its instance).
// The row with a tunnel address and the most traffic wins.
func dedupe(list []VPNSession) []VPNSession {
	out := []VPNSession{}
	at := map[string]int{}
	for _, s := range list {
		k := s.Kind + "|" + strings.ToLower(s.User) + "|" + s.From
		if s.TunnelIP != "" {
			k += "|" + s.TunnelIP
		}
		if i, ok := at[k]; ok {
			if out[i].BytesIn+out[i].BytesOut < s.BytesIn+s.BytesOut {
				out[i] = s
			}
			continue
		}
		at[k] = len(out)
		out = append(out, s)
	}
	return out
}

func sslToSession(s sslSession) VPNSession {
	v := VPNSession{User: firstText(s.User, s.Who.User), Group: s.Who.Group, Kind: "ssl", From: s.RemoteHost, Since: s.LastLogin}
	if s.LoginAt > 0 {
		t := time.Unix(int64(s.LoginAt), 0)
		v.ConnectedAt = &t
	}
	for _, sub := range s.Subsessions {
		if v.TunnelIP == "" && ok4(sub.AIP) {
			v.TunnelIP = sub.AIP // web-mode sessions have none
		}
		v.BytesIn += uint64(sub.InBytes)
		v.BytesOut += uint64(sub.OutBytes)
	}
	return v
}

// unixAfter tells a Unix time from an uptime in creation_time: nothing is up
// for more than ten years.
const unixAfter = 10 * 365 * 24 * 3600

func ipsecToSession(t ipsecTunnel, user string, now time.Time) VPNSession {
	v := VPNSession{User: user, Group: t.Who.Group, Kind: "ipsec", Tunnel: t.Name, From: t.Gateway, BytesIn: uint64(t.InBytes), BytesOut: uint64(t.OutBytes)}
	if ips := t.clients(); len(ips) > 0 {
		v.TunnelIP = ips[0]
	}
	switch c := int64(t.Created); {
	case c > unixAfter:
		at := time.Unix(c, 0)
		v.ConnectedAt = &at
	case c > 0:
		at := now.Add(-time.Duration(c) * time.Second).Truncate(time.Second)
		v.ConnectedAt = &at
	}
	return v
}
