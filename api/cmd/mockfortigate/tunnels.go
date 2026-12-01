package main

import (
	"math/rand/v2"
	"net/http"
	"time"
)

// site is a site-to-site or dial-up IPsec tunnel and how much it carries.
type site struct {
	name, gw, comment, user, dst string
	phases                       []string
	rate                         float64 // bits per second, in
}

var sites = []site{
	{"Branch-Kandy", "198.51.100.20", "Kandy branch, backup to the leased line", "", "10.50.0.0 255.255.255.0", []string{"up"}, 2e6},
	{"Branch-Galle", "198.51.100.36", "Galle branch", "", "10.51.0.0 255.255.255.0", []string{"up"}, 6e6},
	{"DR-Site", "203.0.113.40", "Disaster recovery site", "", "10.60.0.0 255.255.255.0", []string{"up", "down"}, 18e6},
	{"Dialup_0", "203.0.113.91", "", "demo.user07", "10.212.140.5-10.212.140.5", []string{"up"}, 0.8e6},
	{"Dialup_1", "198.51.100.77", "", "demo.user19", "10.212.140.6-10.212.140.6", []string{"up"}, 0.3e6},
}

func (w *world) ipsec(*http.Request) any {
	t := time.Since(w.start).Seconds() + 86400
	out := []obj{}
	for _, s := range sites {
		in := uint64(s.rate / 8 * t)
		ids := []obj{}
		for i, st := range s.phases {
			ids = append(ids, obj{"p2name": s.name, "status": st, "proxy_src": []obj{{"subnet": "0.0.0.0-255.255.255.255"}}, "proxy_dst": []obj{{"subnet": s.dst}},
				"incoming_bytes": in / uint64(i+1), "outgoing_bytes": in / 3 / uint64(i+1), "expire": 1200 + rand.IntN(40000)}) //nolint:gosec // invented data
		}
		out = append(out, obj{"name": s.name, "comments": s.comment, "rgwy": s.gw, "xauth_user": s.user, "username": s.user, "type": "automatic",
			"incoming_bytes": in, "outgoing_bytes": in / 3, "connection_count": 1, "creation_time": int64(t), "proxyid": ids})
	}
	return out
}

var vips = []obj{
	{"name": "VIP-WEB-PUB01", "q_origin_key": "VIP-WEB-PUB01", "type": "static-nat", "extip": "203.0.113.3", "extintf": "wan1", "portforward": "disable",
		"mappedip": []obj{{"range": "172.20.14.4"}}, "comment": "Public website"},
	{"name": "VIP-MAIL-GW01", "q_origin_key": "VIP-MAIL-GW01", "type": "static-nat", "extip": "203.0.113.4", "extintf": "wan1", "portforward": "enable",
		"protocol": "tcp", "extport": "25", "mappedport": "25", "mappedip": []obj{{"range": "172.20.14.5"}}, "comment": "Inbound mail"},
	{"name": "VIP-PORTAL", "q_origin_key": "VIP-PORTAL", "type": "static-nat", "extip": "203.0.113.5", "extintf": "wan1", "portforward": "enable",
		"protocol": "tcp", "extport": "443", "mappedport": "443", "mappedip": []obj{{"range": "172.20.14.6"}}, "comment": "Customer portal"},
}

var phase1 = []obj{
	{"name": "Branch-Kandy", "interface": "wan1", "remote-gw": "198.51.100.20", "type": "static", "comments": "Kandy branch, backup to the leased line"},
	{"name": "Branch-Galle", "interface": "wan1", "remote-gw": "198.51.100.36", "type": "static", "comments": "Galle branch"},
	{"name": "DR-Site", "interface": "wan1", "remote-gw": "203.0.113.40", "type": "static", "comments": "Disaster recovery site"},
	{"name": "Dialup", "interface": "wan1", "remote-gw": "0.0.0.0", "type": "dynamic", "mode-cfg": "enable", "ipv4-start-ip": "10.212.140.1", "ipv4-end-ip": "10.212.140.50",
		"comments": "Dial-up IPsec for staff with FortiClient"},
}

var phase2 = []obj{
	{"name": "Branch-Kandy", "phase1name": "Branch-Kandy", "src-addr-type": "subnet", "src-subnet": "10.10.0.0 255.255.0.0", "dst-addr-type": "subnet", "dst-subnet": "10.50.0.0 255.255.255.0"},
	{"name": "Branch-Galle", "phase1name": "Branch-Galle", "src-addr-type": "subnet", "src-subnet": "10.10.0.0 255.255.0.0", "dst-addr-type": "subnet", "dst-subnet": "10.51.0.0 255.255.255.0"},
	{"name": "DR-Site", "phase1name": "DR-Site", "src-addr-type": "subnet", "src-subnet": "172.20.0.0 255.255.0.0", "dst-addr-type": "subnet", "dst-subnet": "10.60.0.0 255.255.255.0"},
	{"name": "DR-Site-2", "phase1name": "DR-Site", "src-addr-type": "subnet", "src-subnet": "10.10.0.0 255.255.0.0", "dst-addr-type": "subnet", "dst-subnet": "10.60.0.0 255.255.255.0"},
}

var routes = []obj{
	{"seq-num": 1, "q_origin_key": 1, "status": "enable", "dst": "0.0.0.0 0.0.0.0", "gateway": "203.0.113.1", "distance": 10, "device": "wan1", "comment": "ISP-A primary"},
	{"seq-num": 2, "q_origin_key": 2, "status": "enable", "dst": "0.0.0.0 0.0.0.0", "gateway": "198.51.100.5", "distance": 20, "device": "wan2", "comment": "ISP-B backup"},
	{"seq-num": 3, "q_origin_key": 3, "status": "enable", "dst": "10.50.0.0 255.255.255.0", "gateway": "10.10.100.50", "distance": 5, "device": "vlan100", "comment": "Kandy branch over the leased line"},
}
