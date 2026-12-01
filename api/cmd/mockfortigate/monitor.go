package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"net/http"
	"sync"
	"time"
)

// traffic keeps each interface's byte counters, growing with what is connected.
type traffic struct {
	mu    sync.Mutex
	last  time.Time
	bytes map[string][2]float64 // received, sent
}

var counters = traffic{bytes: map[string][2]float64{}}

// rate is an interface's traffic now, in bits per second, received and sent.
func (w *world) rate(f iface, now time.Time) (float64, float64) {
	wave := 1 + 0.35*math.Sin(float64(now.Unix())/97+float64(f.VLAN))
	switch f.Name {
	case "wan1":
		return 140e6 * wave * float64(1+w.load("vlan50", now)/40), 38e6 * wave
	case "wan2":
		return 0.6e6 * wave, 0.3e6 * wave
	case "vlan110", "vlan120":
		return 60e6 * wave, 95e6 * wave
	case "vlan140":
		return 8e6 * wave, 220e6 * wave
	}
	n := float64(w.load(f.Name, now))
	return n * 1.1e6 * wave, n * 0.25e6 * wave
}

func (w *world) ifaceStats(r *http.Request) any {
	now := time.Now()
	counters.mu.Lock()
	defer counters.mu.Unlock()
	if counters.last.IsZero() {
		counters.last = w.start.Add(-36 * time.Hour) // as if up since the day before yesterday
	}
	secs := now.Sub(counters.last).Seconds()
	counters.last = now
	out := obj{}
	vlans := r.URL.Query().Get("include_vlan") == "true"
	for i, f := range w.ifaces {
		rx, tx := w.rate(f, now)
		c := counters.bytes[f.Name]
		c[0] += rx / 8 * secs
		c[1] += tx / 8 * secs
		counters.bytes[f.Name] = c
		if f.Type == "vlan" && !vlans || f.Type == "tunnel" {
			continue
		}
		ip, bits := "0.0.0.0", 0
		if f.Prefix.IsValid() {
			ip, bits = f.Prefix.Addr().String(), f.Prefix.Bits()
		}
		out[f.Name] = obj{"id": f.Name, "name": f.Name, "alias": f.Alias, "mac": f.MAC, "ip": ip, "mask": bits, "link": f.Up, "speed": float64(f.Speed),
			"duplex": 1, "tx_packets": uint64(c[1] / 900), "rx_packets": uint64(c[0] / 900), "tx_bytes": uint64(c[1]), "rx_bytes": uint64(c[0]),
			"tx_errors": 0, "rx_errors": i % 7 / 6} // one port in a few has had an error
	}
	return out
}

func (w *world) arp(*http.Request) any {
	now := time.Now()
	out := []obj{}
	for _, h := range w.hosts {
		if h.present(now) {
			out = append(out, obj{"ip": h.IP, "age": rand.IntN(240), "mac": h.MAC, "interface": h.Iface}) //nolint:gosec // invented data
		}
	}
	return out
}

func (w *world) leases(*http.Request) any {
	now := time.Now()
	out := []obj{}
	for _, h := range w.hosts {
		if h.Leased && h.present(now) {
			out = append(out, obj{"ip": h.IP, "reserved": h.Reserved, "mac": h.MAC, "vci": h.VCI, "hostname": h.Name, "expire_time": now.Add(20 * time.Hour).Unix(),
				"status": "leased", "interface": h.Iface, "type": "ipv4", "server_mkey": w.dhcpID(h.Iface)})
		}
	}
	return out
}

func (w *world) detected(*http.Request) any {
	now := time.Now()
	out := []obj{}
	for _, h := range w.hosts {
		online := h.present(now)
		seen := now.Add(-time.Duration(seed(h.MAC)%86400) * time.Second)
		if online {
			seen = now.Add(-time.Duration(seed(h.MAC)%90) * time.Second)
		}
		out = append(out, obj{"mac": h.MAC, "ipv4_address": h.IP, "hostname": h.Name, "os_name": h.OS, "os_version": h.OSVer, "hardware_vendor": h.Vendor,
			"hardware_type": h.Type, "detected_interface": h.Iface, "is_online": online, "last_seen": seen.Unix(), "is_master_device": true,
			"is_detected_interface_role_wan": false})
	}
	return out
}

func (w *world) usage(*http.Request) any {
	at := func(v int) []obj { return []obj{{"interval": "1-min", "current": v}} }
	n := len(w.arp(nil).([]obj))
	return obj{"cpu": at(6 + n/40 + rand.IntN(8)), "mem": at(41 + rand.IntN(5)), "session": at(n*28 + rand.IntN(900))} //nolint:gosec // invented data
}

// ssl lists SSL VPN sessions: a few in the day, more in the evening.
func (w *world) ssl(*http.Request) any {
	now := time.Now()
	r := rand.New(rand.NewPCG(uint64(now.Unix()/600), 3)) //nolint:gosec // invented data
	count := 2 + r.IntN(3)
	if h := now.In(office).Hour(); h < 8 || h >= 18 {
		count = 5 + r.IntN(5)
	}
	out := []obj{}
	for i := range count {
		login := now.Add(-time.Duration(10+r.IntN(170)) * time.Minute)
		out = append(out, obj{"index": i, "user_name": fmt.Sprintf("demo.user%02d", 1+(i*7)%40), "remote_host": fmt.Sprintf("203.0.113.%d", 100+r.IntN(100)),
			"last_login_time": login.In(office).Format("Mon Jan _2 15:04:05 2006"), "last_login_timestamp": login.Unix(),
			"subsessions": []obj{{"index": 0, "mode": "Tunnel", "aip": fmt.Sprintf("10.212.134.%d", 200+i), "in_bytes": r.IntN(4e8), "out_bytes": r.IntN(9e7)}}})
	}
	return out
}

func (w *world) health(*http.Request) any {
	m := func(lat, jit float64) obj {
		return obj{"status": "up", "latency": lat + rand.Float64()*lat/5, "jitter": jit * rand.Float64(), "packet_loss": 0.0, //nolint:gosec // invented data
			"packet_sent": 3600, "packet_received": 3600, "sla_targets_met": []int{1}, "session": 40 + rand.IntN(400)} //nolint:gosec // invented data
	}
	return obj{"Default_DNS": obj{"wan1": m(3.8, 0.6), "wan2": m(11.5, 3.2)}, "Office365": obj{"wan1": m(36, 1.4), "wan2": m(58, 6.5)},
		"Core-Banking-API": obj{"wan1": m(14, 0.9), "wan2": m(27, 4.1)}}
}
