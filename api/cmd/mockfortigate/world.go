package main

import (
	"fmt"
	"hash/fnv"
	"math/rand/v2"
	"net/netip"
	"strings"
	"time"
)

const hostname = "FGT-MOCK-HQ"

// segment is one DF-Atlas segment, as make mock-fortigate exports it.
type segment struct {
	Name      string  `json:"name"`
	Kind      string  `json:"kind"`
	Network   string  `json:"network"`
	Gateway   *string `json:"gateway"`
	VLAN      *int    `json:"vlan"`
	DHCPStart *string `json:"dhcpStart"`
	DHCPEnd   *string `json:"dhcpEnd"`
}

// iface is a firewall interface: a segment's gateway, or a WAN port.
type iface struct {
	Name, Alias, IP, Role string
	Bits, VLAN, Speed     int
	Up                    bool
	RateBps               float64 // average traffic, so byte counters grow believably
}

// host is a made-up device the firewall knows by ARP, and by DHCP lease when it has one.
type host struct {
	IP, MAC, Name, VCI, OS, Vendor, Type, Iface string
	Leased                                      bool
	Presence                                    float64 // share of 10-minute windows it is connected
}

type world struct {
	ifaces []iface
	hosts  []host
	start  time.Time
}

// build makes the firewall: one interface per segment with a gateway, two WAN
// ports, and devices on each segment. Seeded by segment name, so it is the same
// on every start.
func build(segs []segment) *world {
	w := &world{start: time.Now(), ifaces: []iface{
		{Name: "wan1", Alias: "ISP-A Fibre", IP: "203.0.113.2", Bits: 30, Role: "wan", Speed: 1000, Up: true, RateBps: 180e6},
		{Name: "wan2", Alias: "ISP-B Backup", IP: "198.51.100.6", Bits: 30, Role: "wan", Speed: 1000, Up: true, RateBps: 25e6},
	}}
	port := 3
	for i, s := range segs {
		p, err := netip.ParsePrefix(s.Network)
		if err != nil || !p.Addr().Is4() || p.Bits() > 30 || s.Kind == "cloud" || s.Kind == "vpn" {
			continue
		}
		r := rand.New(rand.NewPCG(seed(s.Name), 7))
		name := fmt.Sprintf("port%d", port)
		if s.VLAN != nil {
			name = fmt.Sprintf("vlan%d", *s.VLAN)
		} else {
			port++
		}
		up := i%17 != 5 // one interface in a few is down, to show what that looks like
		if s.Gateway != nil {
			w.ifaces = append(w.ifaces, iface{Name: name, Alias: s.Name, IP: *s.Gateway, Bits: p.Bits(), VLAN: deref(s.VLAN), Role: "lan",
				Speed: 1000, Up: up, RateBps: float64(2+r.IntN(60)) * 1e6})
		}
		if up {
			w.hosts = append(w.hosts, devices(r, s, p, name)...)
		}
	}
	return w
}

func deref(v *int) int {
	if v == nil {
		return 0
	}
	return *v
}

func seed(s string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(s))
	return h.Sum64()
}

// devices fills a segment: people's laptops and phones on DHCP networks,
// virtual machines, switches and cameras on server networks.
func devices(r *rand.Rand, s segment, p netip.Prefix, ifname string) []host {
	first, size := usable(s, p)
	want := 2 + r.IntN(9)
	if s.Kind == "dhcp" {
		want = 12 + r.IntN(30)
	}
	want = min(want, size-1)
	taken := map[int]bool{}
	var out []host
	for len(out) < want {
		off := r.IntN(size)
		ip := addrAt(first, off)
		if taken[off] || (s.Gateway != nil && ip == *s.Gateway) {
			continue
		}
		taken[off] = true
		h := pick(r, s)
		h.IP, h.Iface, h.Presence = ip, ifname, 0.65+r.Float64()*0.35
		out = append(out, h)
	}
	return out
}

// usable is the first address hosts may take and how many there are: the DHCP
// pool on a floor network, otherwise the network without its first and last.
func usable(s segment, p netip.Prefix) (netip.Addr, int) {
	if s.DHCPStart != nil && s.DHCPEnd != nil {
		a, errA := netip.ParseAddr(*s.DHCPStart)
		b, errB := netip.ParseAddr(*s.DHCPEnd)
		if errA == nil && errB == nil {
			return a, min(int(u32(b)-u32(a))+1, 4000)
		}
	}
	return p.Masked().Addr().Next(), min(1<<(32-p.Bits())-2, 4000)
}

func u32(a netip.Addr) uint32 {
	b := a.As4()
	return uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
}

func addrAt(first netip.Addr, off int) string {
	v := u32(first) + uint32(off) //nolint:gosec // off is below 4000
	return netip.AddrFrom4([4]byte{byte(v >> 24), byte(v >> 16), byte(v >> 8), byte(v)}).String()
}

// mac builds an address from a real maker prefix, with df as the fourth byte so
// make mock-fortigate-clean can find what this mock invented.
func mac(r *rand.Rand, oui string) string {
	return fmt.Sprintf("%s:df:%02x:%02x", oui, r.IntN(256), r.IntN(256))
}

var users = []string{"FIN", "HR", "OPS", "IT", "RISK", "CRD", "ACC", "MKT"}

func pick(r *rand.Rand, s segment) host {
	n := r.IntN(100)
	tag := fmt.Sprintf("%s-%04d", users[r.IntN(len(users))], r.IntN(10000))
	if s.Kind != "dhcp" {
		low := strings.ToLower(s.Name)
		switch {
		case strings.Contains(low, "cctv") || strings.Contains(low, "camera") || n < 8:
			return host{MAC: mac(r, "c0:56:e3"), Vendor: "Hikvision", Type: "Camera", OS: "Embedded"}
		case n < 18:
			return host{MAC: mac(r, "20:4c:03"), Vendor: "Aruba", Type: "Switch", OS: "ArubaOS"}
		default:
			return host{MAC: mac(r, "00:50:56"), Vendor: "VMware", Type: "Server", OS: "Linux"}
		}
	}
	switch {
	case n < 48:
		oui := []string{"f8:bc:12", "54:e1:ad", "3c:52:82"}[r.IntN(3)]
		return host{MAC: mac(r, oui), Name: "DESKTOP-" + strings.ToUpper(fmt.Sprintf("%07x", r.IntN(1<<28))), VCI: "MSFT 5.0", OS: "Windows", Type: "Laptop", Leased: true}
	case n < 63:
		return host{MAC: fmt.Sprintf("da:%02x:%02x:df:%02x:%02x", r.IntN(256), r.IntN(256), r.IntN(256), r.IntN(256)), Name: "iPhone", OS: "iOS", Type: "Mobile", Leased: true}
	case n < 78:
		return host{MAC: mac(r, "8c:f5:a3"), Name: "Galaxy-" + tag, VCI: "android-dhcp-14", OS: "Android", Vendor: "Samsung", Type: "Mobile", Leased: true}
	case n < 88:
		return host{MAC: mac(r, "f0:18:98"), Name: "MacBook-" + tag, VCI: "", OS: "macOS", Vendor: "Apple", Type: "Laptop", Leased: true}
	case n < 95:
		return host{MAC: mac(r, "fc:3f:db"), Name: fmt.Sprintf("NPI%06X", r.IntN(1<<24)), OS: "Embedded", Vendor: "HP", Type: "Printer"}
	default:
		return host{MAC: mac(r, "c0:56:e3"), Vendor: "Hikvision", Type: "Camera", OS: "Embedded"}
	}
}

// present says whether a host is connected now. Each 10-minute window decides
// afresh, so devices come and go like people do.
func (h host) present(now time.Time) bool {
	r := rand.New(rand.NewPCG(seed(h.MAC), uint64(now.Unix()/600))) //nolint:gosec // time is positive
	return r.Float64() < h.Presence
}
