package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

type obj = map[string]any

// endpoint answers one REST path with its results.
type endpoint struct {
	path    string // after /api/v2/
	results func(r *http.Request) any
}

// envelope is FortiOS's wrapper: monitor calls say their action, CMDB tables
// say how many entries they hold.
func envelope(path string, results any) obj {
	parts := strings.Split(path, "/")
	body := obj{"http_method": "GET", "results": results, "vdom": "root", "path": parts[1], "name": strings.Join(parts[2:], "/"),
		"status": "success", "http_status": 200, "serial": serial, "version": version, "build": build}
	if parts[0] == "cmdb" {
		if list, ok := results.([]obj); ok {
			body["size"], body["matched_count"], body["next_idx"], body["limit_reached"] = len(list), len(list), len(list)-1, false
		}
		body["revision"] = "c3f1a4b8e0d7a2f6a5b9e1d4c7f0a3b6"
	} else {
		body["action"] = ""
	}
	return body
}

func fail(w http.ResponseWriter, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(obj{"http_method": "GET", "status": "error", "http_status": status, "serial": serial, "version": version, "build": build})
}

// handler serves the endpoints like FortiOS's REST API: an API token as a
// bearer header or access_token parameter, GET only for a read-only profile,
// one VDOM named root, and 404 for anything else.
func handler(token string, endpoints []endpoint) http.Handler {
	byPath := map[string]endpoint{}
	for _, e := range endpoints {
		byPath[e.path] = e
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		given := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if given == "" || given == r.Header.Get("Authorization") {
			given = r.URL.Query().Get("access_token")
		}
		switch {
		case given != token:
			fail(w, http.StatusUnauthorized)
			return
		case r.Method != http.MethodGet:
			fail(w, http.StatusForbidden) // a read-only admin profile can't write
			return
		case r.URL.Query().Has("vdom") && r.URL.Query().Get("vdom") != "root":
			fail(w, http.StatusBadRequest)
			return
		}
		path := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/v2/"), "/")
		e, ok := byPath[path]
		if !ok || !strings.HasPrefix(r.URL.Path, "/api/v2/") {
			fail(w, http.StatusNotFound)
			return
		}
		body := envelope(path, e.results(r))
		if path == "monitor/system/status" {
			body["results"] = obj{"model_name": "FortiGate", "model_number": "100F", "model": "FGT100F", "hostname": hostname, "log_disk_status": "available"}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(body)
	})
}

func (w *world) endpoints() []endpoint {
	static := func(v any) func(*http.Request) any { return func(*http.Request) any { return v } }
	return []endpoint{
		{"monitor/system/status", static(obj{})},
		{"monitor/system/interface", w.ifaceStats},
		{"monitor/network/arp", w.arp}, // FortiOS 7; older versions used monitor/system/arp
		{"monitor/system/dhcp", w.leases},
		{"monitor/system/resource/usage", w.usage},
		{"monitor/user/device/query", w.detected},
		{"monitor/vpn/ssl", w.ssl},
		{"monitor/vpn/ipsec", w.ipsec},
		{"cmdb/system/interface", w.ifaceConfigs},
		{"cmdb/system.dhcp/server", w.dhcpServers},
		{"cmdb/firewall/address", w.addresses},
		{"cmdb/firewall/vip", static(vips)},
		{"cmdb/vpn.ssl/settings", static(obj{"status": "enable", "port": 10443, "source-interface": []obj{{"name": "wan1"}},
			"tunnel-ip-pools": []obj{{"name": "SSLVPN_TUNNEL_ADDR1"}}})},
		{"cmdb/vpn.ipsec/phase1-interface", static(phase1)},
		{"cmdb/vpn.ipsec/phase2-interface", static(phase2)},
		{"cmdb/router/static", static(routes)},
	}
}
