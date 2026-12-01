package main

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"net/http"
	"time"
)

type obj = map[string]any

// reply wraps results in the FortiOS envelope.
func reply(w http.ResponseWriter, results any, extra obj) {
	body := obj{"http_method": "GET", "status": "success", "http_status": 200, "serial": "FGVMMOCK00000001", "version": "v7.4.4", "build": 2662, "results": results}
	for k, v := range extra {
		body[k] = v
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(body)
}

func (w *world) routes() http.Handler {
	m := http.NewServeMux()
	fixed := func(path string, f func() any) {
		m.HandleFunc("GET "+path, func(rw http.ResponseWriter, _ *http.Request) { reply(rw, f(), nil) })
	}
	m.HandleFunc("GET /api/v2/monitor/system/status", func(rw http.ResponseWriter, _ *http.Request) {
		reply(rw, obj{"hostname": hostname, "model_name": "FortiGate", "model_number": "VM64"}, nil)
	})
	fixed("/api/v2/monitor/system/interface", w.ifaceStats)
	fixed("/api/v2/cmdb/system/interface", w.ifaceConfigs)
	fixed("/api/v2/monitor/system/arp", w.arp)
	fixed("/api/v2/monitor/system/dhcp", w.leases)
	fixed("/api/v2/monitor/user/device/query", w.detected)
	fixed("/api/v2/monitor/vpn/ssl", w.ssl)
	fixed("/api/v2/monitor/vpn/ipsec", w.ipsec)
	fixed("/api/v2/monitor/virtual-wan/health-check", health)
	fixed("/api/v2/monitor/system/resource/usage", usage)
	fixed("/api/v2/cmdb/vpn.ipsec/phase1-interface", phase1)
	fixed("/api/v2/cmdb/vpn.ipsec/phase2-interface", phase2)
	fixed("/api/v2/cmdb/router/static", func() any {
		return []obj{{"seq-num": 1, "dst": "0.0.0.0 0.0.0.0", "gateway": "203.0.113.1", "device": "wan1", "status": "enable"},
			{"seq-num": 2, "dst": "0.0.0.0 0.0.0.0", "gateway": "198.51.100.5", "device": "wan2", "status": "enable"}}
	})
	fixed("/api/v2/cmdb/vpn.ssl/settings", func() any { return obj{"tunnel-ip-pools": []obj{{"name": "SSLVPN_TUNNEL_ADDR1"}}} })
	for _, p := range []string{"/api/v2/cmdb/system.dhcp/server", "/api/v2/cmdb/firewall/address", "/api/v2/cmdb/firewall/vip"} {
		fixed(p, func() any { return []obj{} })
	}
	return m
}

// counter is bytes sent since start at an average rate that rises and falls:
// the rate's integral, so it only ever grows.
func (w *world) counter(rateBps, phase float64) uint64 {
	t := time.Since(w.start).Seconds() + 3600
	return uint64(rateBps / 8 * (t - 120*math.Cos(t/120+phase)))
}

func (w *world) ifaceStats() any {
	out := obj{}
	for i, f := range w.ifaces {
		rate := f.RateBps
		if !f.Up {
			rate = 0
		}
		out[f.Name] = obj{"id": f.Name, "name": f.Name, "alias": f.Alias, "ip": f.IP, "mask": f.Bits, "link": f.Up, "speed": float64(f.Speed),
			"duplex": 1, "rx_bytes": w.counter(rate, float64(i)), "tx_bytes": w.counter(rate*0.35, float64(i)+1), "rx_errors": 0, "tx_errors": 0}
	}
	return out
}

func (w *world) ifaceConfigs() any {
	out := []obj{}
	for _, f := range w.ifaces {
		kind, parent := "physical", ""
		if f.VLAN > 0 {
			kind, parent = "vlan", "internal1"
		}
		status := "up"
		if !f.Up {
			status = "down"
		}
		out = append(out, obj{"name": f.Name, "alias": f.Alias, "role": f.Role, "type": kind, "mode": "static", "vdom": "root", "status": status,
			"ip": fmt.Sprintf("%s %s", f.IP, dotted(f.Bits)), "vlanid": f.VLAN, "interface": parent, "description": "",
			"estimated-upstream-bandwidth": f.Speed * 1000, "estimated-downstream-bandwidth": f.Speed * 1000})
	}
	return out
}

func dotted(bits int) string {
	m := ^uint32(0) << (32 - bits)
	return fmt.Sprintf("%d.%d.%d.%d", byte(m>>24), byte(m>>16), byte(m>>8), byte(m))
}

func (w *world) arp() any {
	out := []obj{}
	now := time.Now()
	for _, h := range w.hosts {
		if h.present(now) {
			out = append(out, obj{"ip": h.IP, "mac": h.MAC, "interface": h.Iface, "age": 0})
		}
	}
	return out
}

func (w *world) leases() any {
	out := []obj{}
	now := time.Now()
	for _, h := range w.hosts {
		if h.Leased && h.present(now) {
			out = append(out, obj{"ip": h.IP, "mac": h.MAC, "hostname": h.Name, "vci": h.VCI, "status": "leased", "interface": h.Iface,
				"expire_time": now.Add(8 * time.Hour).Unix(), "type": "ipv4"})
		}
	}
	return out
}

func (w *world) detected() any {
	out := []obj{}
	now := time.Now()
	for _, h := range w.hosts {
		out = append(out, obj{"mac": h.MAC, "ipv4_address": h.IP, "hostname": h.Name, "os_name": h.OS, "hardware_vendor": h.Vendor,
			"hardware_type": h.Type, "detected_interface": h.Iface, "is_online": h.present(now)})
	}
	return out
}

func (w *world) ssl() any {
	return []obj{
		{"user_name": "demo.user1", "remote_host": "203.0.113.77", "last_login_time": "1 hour", "subsessions": []obj{{"aip": "10.212.134.200"}}},
		{"user_name": "demo.user2", "remote_host": "198.51.100.140", "last_login_time": "12 minutes", "subsessions": []obj{{"aip": "10.212.134.201"}}},
	}
}

func (w *world) ipsec() any {
	tunnel := func(name, gw, comment string, phases []string, rate float64, phase float64, user, dst string) obj {
		ids := []obj{}
		for _, st := range phases {
			ids = append(ids, obj{"status": st, "proxy_dst": []obj{{"subnet": dst}}})
		}
		return obj{"name": name, "rgwy": gw, "comments": comment, "xauth_user": user, "proxyid": ids,
			"incoming_bytes": w.counter(rate, phase), "outgoing_bytes": w.counter(rate*0.6, phase+1)}
	}
	return []obj{
		tunnel("Branch-Kandy", "198.51.100.20", "Site-to-site to the Kandy branch", []string{"up"}, 6e6, 2, "", "10.50.0.0/24"),
		tunnel("DR-Site", "203.0.113.40", "Disaster recovery site", []string{"up", "down"}, 14e6, 3, "", "10.60.0.0/24"),
		tunnel("Dialup_0", "203.0.113.91", "", []string{"up"}, 1e6, 4, "demo.user3", "10.212.140.5-10.212.140.5"),
	}
}

func health() any {
	m := func(lat float64) obj {
		return obj{"status": "up", "latency": lat + rand.Float64()*3, "jitter": rand.Float64() * 2, "packet_loss": 0.0} //nolint:gosec // invented figures
	}
	return obj{"Default_DNS": obj{"wan1": m(4), "wan2": m(11)}, "Office365": obj{"wan1": m(38), "wan2": m(52)}}
}

func usage() any {
	now := func(lo, spread int) []obj { return []obj{{"current": lo + rand.IntN(spread)}} } //nolint:gosec // invented figures
	return obj{"cpu": now(8, 25), "mem": now(46, 10), "session": now(3200, 4000)}
}

func phase1() any {
	return []obj{
		{"name": "Branch-Kandy", "interface": "wan1", "remote-gw": "198.51.100.20", "type": "static", "comments": "Site-to-site to the Kandy branch"},
		{"name": "DR-Site", "interface": "wan1", "remote-gw": "203.0.113.40", "type": "static", "comments": "Disaster recovery site"},
		{"name": "Dialup", "interface": "wan1", "remote-gw": "0.0.0.0", "type": "dynamic", "mode-cfg": "enable", "ipv4-start-ip": "10.212.140.1", "ipv4-end-ip": "10.212.140.50"},
	}
}

func phase2() any {
	return []obj{
		{"phase1name": "Branch-Kandy", "src-addr-type": "subnet", "src-subnet": "0.0.0.0 0.0.0.0", "dst-addr-type": "subnet", "dst-subnet": "10.50.0.0 255.255.255.0"},
		{"phase1name": "DR-Site", "src-addr-type": "subnet", "src-subnet": "0.0.0.0 0.0.0.0", "dst-addr-type": "subnet", "dst-subnet": "10.60.0.0 255.255.255.0"},
	}
}
