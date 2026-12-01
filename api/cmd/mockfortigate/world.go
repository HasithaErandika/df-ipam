package main

import (
	"fmt"
	"hash/fnv"
	"math/rand/v2"
	"net/netip"
	"time"
)

const (
	hostname = "FGT-DF-HQ"
	serial   = "FG100FTK23900417"
	version  = "v7.4.4"
	build    = 2662
)

// office is Sri Lanka time: staff devices follow working hours.
var office = time.FixedZone("Asia/Colombo", 5*3600+1800)

// iface is a firewall interface: a VLAN with its gateway address, a WAN port, or a trunk.
type iface struct {
	Name, Alias, Role, Type, Parent, Desc string
	Prefix                                netip.Prefix // gateway address and length; invalid for a port with no address
	VLAN, Speed                           int
	Up                                    bool
	Pool                                  [2]int // DHCP range as offsets from the network address; zero when static
	MAC                                   string
}

// host is a made-up device the firewall knows by ARP, and by DHCP when it leases.
type host struct {
	IP, MAC, Name, VCI, OS, OSVer, Vendor, Type, Iface string
	Leased, Reserved                                   bool   // a DHCP lease; a DHCP reservation on its server
	Object, Comment                                    string // a firewall address object naming it
	Presence                                           float64
	Staff                                              bool // keeps working hours
}

type world struct {
	ifaces []iface
	hosts  []host
	start  time.Time
	macs   map[string]int
	guests pool // DHCP addresses handed out so far, shared by staff and guests
	r      *rand.Rand
}

// newWorld builds the whole office. A fixed seed makes it the same on every start.
func newWorld() *world {
	w := &world{start: time.Now(), macs: map[string]int{}, r: rand.New(rand.NewPCG(2026, 12))} //nolint:gosec // invented data
	w.ifaces = networks()
	for i := range w.ifaces {
		w.ifaces[i].MAC = fmt.Sprintf("70:4c:a5:%02x:%02x:%02x", 0x3e, i/256, i%256)
	}
	w.addFixed()
	w.addStaff()
	w.addGuests()
	return w
}

func (w *world) iface(name string) iface {
	for _, f := range w.ifaces {
		if f.Name == name {
			return f
		}
	}
	panic("no interface " + name)
}

// at is the address offset n from the interface's network.
func (w *world) at(ifname string, n int) string {
	v := u32(w.iface(ifname).Prefix.Masked().Addr()) + uint32(n) //nolint:gosec // small offsets
	return netip.AddrFrom4([4]byte{byte(v >> 24), byte(v >> 16), byte(v >> 8), byte(v)}).String()
}

func u32(a netip.Addr) uint32 {
	b := a.As4()
	return uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
}

// mac gives the next address under a maker's prefix, with df as the fourth
// byte so make mock-fortigate-clean can find what the mock invented. An empty
// prefix is a private (randomised) MAC, as phones use on Wi-Fi.
func (w *world) mac(oui string) string {
	if oui == "" {
		oui = fmt.Sprintf("%02x:%02x:%02x", 0x02|byte(w.r.IntN(64))<<2, w.r.IntN(256), w.r.IntN(256))
	}
	n := w.macs[oui]
	w.macs[oui]++
	return fmt.Sprintf("%s:df:%02x:%02x", oui, n/256, n%256)
}

// present says whether a host is connected now. Each 10-minute window decides
// afresh, so devices come and go; staff devices mostly leave outside working
// hours (08:00 to 18:00, Monday to Friday).
func (h host) present(now time.Time) bool {
	p := h.Presence
	if h.Staff {
		t := now.In(office)
		if t.Weekday() == time.Saturday || t.Weekday() == time.Sunday || t.Hour() < 8 || t.Hour() >= 18 {
			p *= 0.08
		}
	}
	r := rand.New(rand.NewPCG(seed(h.MAC), uint64(now.Unix()/600))) //nolint:gosec // invented data
	return r.Float64() < p
}

func seed(s string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(s))
	return h.Sum64()
}

// load is how many of an interface's hosts are connected now, to scale its traffic.
func (w *world) load(name string, now time.Time) int {
	n := 0
	for _, h := range w.hosts {
		if h.Iface == name && h.present(now) {
			n++
		}
	}
	return n
}
