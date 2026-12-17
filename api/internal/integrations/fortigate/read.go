package fortigate

import (
	"context"
	"errors"
	"net/netip"
	"strings"
	"sync"
)

// Entry is one IP the firewall knows about, as evidence for sightings. A VPN
// client also carries its user, the kind of VPN ("ssl" or "ipsec"), the
// IPsec tunnel's name and the public address it connected from.
type Entry struct {
	IP, MAC, Hostname, Vendor, Source string
	User, VPNKind, Tunnel, Remote     string
}

type arpEntry struct {
	IP  string `json:"ip"`
	MAC string `json:"mac"`
}

type lease struct {
	IP       string `json:"ip"`
	MAC      string `json:"mac"`
	Hostname string `json:"hostname"`
	VCI      string `json:"vci"` // DHCP vendor class, such as "MSFT 5.0" or "android-dhcp-14"
	Status   string `json:"status"`
}

type sslSession struct {
	User        string  `json:"user_name"`
	RemoteHost  string  `json:"remote_host"`
	LoginAt     flexInt `json:"last_login_timestamp"` // Unix seconds
	LastLogin   string  `json:"last_login_time"`
	Subsessions []struct {
		AIP      string   `json:"aip"`
		InBytes  flexUint `json:"in_bytes"`
		OutBytes flexUint `json:"out_bytes"`
	} `json:"subsessions"`
}

type ipsecTunnel struct {
	Name    string `json:"name"`
	Gateway string `json:"rgwy"`
	XAuth   string `json:"xauth_user"`
	// IKEv2 dial-up (FortiClient with EAP or SAML) names its user here, and
	// leaves xauth_user empty.
	Username string `json:"username"`
	Parent   string `json:"parent"` // a dial-up connection's parent tunnel
	Type     string `json:"type"`
	// creation_time is how long the tunnel has been up, in seconds (a Unix
	// time on some versions).
	Created  flexInt  `json:"creation_time"`
	InBytes  flexUint `json:"incoming_bytes"`
	OutBytes flexUint `json:"outgoing_bytes"`
	ProxyIDs []struct {
		Status string `json:"status"`
		Dst    []struct {
			Subnet string `json:"subnet"`
		} `json:"proxy_dst"`
	} `json:"proxyid"`
}

// Counts says how much each source returned in the last read.
type Counts struct {
	ARP  int `json:"arp"`
	DHCP int `json:"dhcp"`
	VPN  int `json:"vpn"`
}

// ReadAll collects ARP entries, DHCP leases and VPN sessions, all at once.
// ARP and DHCP are required; VPN endpoints are optional, since not every
// firewall runs both kinds.
func (c *Client) ReadAll(ctx context.Context) ([]Entry, Counts, error) {
	var counts Counts
	var arp []arpEntry
	var leases []lease
	var ssl []sslSession
	var ipsec []ipsecTunnel
	var arpErr, dhcpErr error
	var wg sync.WaitGroup
	wg.Add(4)
	// FortiOS 7 lists ARP under network/, older versions under system/.
	go func() {
		defer wg.Done()
		arpErr = c.getFirst(ctx, &arp, "/api/v2/monitor/network/arp", "/api/v2/monitor/system/arp")
	}()
	go func() { defer wg.Done(); dhcpErr = c.get(ctx, "/api/v2/monitor/system/dhcp", &leases) }()
	go func() { defer wg.Done(); _ = c.get(ctx, "/api/v2/monitor/vpn/ssl", &ssl) }()
	go func() { defer wg.Done(); _ = c.get(ctx, "/api/v2/monitor/vpn/ipsec", &ipsec) }()
	wg.Wait()
	if err := errors.Join(arpErr, dhcpErr); err != nil {
		return nil, counts, err
	}
	var out []Entry
	out = appendARP(out, arp, &counts)
	out = appendLeases(out, leases, &counts)
	out = appendSSL(out, ssl, &counts)
	out = appendIPsec(out, ipsec, &counts)
	return out, counts, nil
}

func appendARP(out []Entry, arp []arpEntry, counts *Counts) []Entry {
	for _, a := range arp {
		if ok4(a.IP) {
			out = append(out, Entry{IP: a.IP, MAC: a.MAC, Source: "arp"})
			counts.ARP++
		}
	}
	return out
}

func appendLeases(out []Entry, leases []lease, counts *Counts) []Entry {
	for _, l := range leases {
		if ok4(l.IP) && (l.Status == "" || l.Status == "leased") {
			out = append(out, Entry{IP: l.IP, MAC: l.MAC, Hostname: l.Hostname, Vendor: l.VCI, Source: "dhcp"})
			counts.DHCP++
		}
	}
	return out
}

func appendSSL(out []Entry, ssl []sslSession, counts *Counts) []Entry {
	for _, s := range ssl {
		for _, sub := range s.Subsessions {
			if ok4(sub.AIP) {
				out = append(out, Entry{IP: sub.AIP, Source: "vpn", User: strings.TrimSpace(s.User), VPNKind: "ssl", Remote: s.RemoteHost})
				counts.VPN++
			}
		}
	}
	return out
}

// user is the tunnel's person: the XAuth user, or the IKEv2 (EAP/SAML) one.
func (t ipsecTunnel) user() string {
	if u := strings.TrimSpace(t.XAuth); u != "" {
		return u
	}
	return strings.TrimSpace(t.Username)
}

// clients are the single-host addresses a dial-up tunnel hands its clients,
// on phase 2 selectors that are up.
func (t ipsecTunnel) clients() []string {
	var out []string
	for _, p := range t.ProxyIDs {
		if !strings.EqualFold(p.Status, "up") {
			continue
		}
		for _, d := range p.Dst {
			if ip := singleHost(d.Subnet); ip != "" {
				out = append(out, ip)
			}
		}
	}
	return out
}

// appendIPsec takes each tunnel's single-host destinations while the proxy is up.
func appendIPsec(out []Entry, ipsec []ipsecTunnel, counts *Counts) []Entry {
	for _, t := range ipsec {
		for _, ip := range t.clients() {
			out = append(out, Entry{IP: ip, Source: "vpn", User: t.user(), VPNKind: "ipsec", Tunnel: t.Name, Remote: t.Gateway})
			counts.VPN++
		}
	}
	return out
}

func ok4(s string) bool {
	a, err := netip.ParseAddr(s)
	return err == nil && a.Is4() && !a.IsUnspecified()
}

// singleHost reads "10.0.0.5-10.0.0.5", "10.0.0.5/32",
// "10.0.0.5/255.255.255.255" or "10.0.0.5 255.255.255.255" as one address.
func singleHost(subnet string) string {
	subnet = strings.TrimSpace(subnet)
	a, b, found := strings.Cut(subnet, "-")
	if found {
		if a, b = strings.TrimSpace(a), strings.TrimSpace(b); a == b && ok4(a) {
			return a
		}
		return ""
	}
	if a, mask, ok := strings.Cut(strings.Replace(subnet, " ", "/", 1), "/"); ok && mask == "255.255.255.255" && ok4(a) {
		return a
	}
	if p, err := netip.ParsePrefix(subnet); err == nil && p.Bits() == 32 && p.Addr().Is4() {
		return p.Addr().String()
	}
	return ""
}
