package fortigate

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIKEv2DialUpUser(t *testing.T) {
	var tunnels []ipsecTunnel
	body := `[{"name":"FCT_0","rgwy":"198.51.100.7","xauth_user":"","username":"nimal@dialogfinance.lk",
		"proxyid":[{"status":"UP","proxy_dst":[{"subnet":"10.10.20.4/255.255.255.255"}]}]},
		{"name":"Branch","rgwy":"203.0.113.1","proxyid":[{"status":"up","proxy_dst":[{"subnet":"10.50.0.0-10.50.0.255"}]}]}]`
	if err := json.Unmarshal([]byte(body), &tunnels); err != nil {
		t.Fatal(err)
	}
	var counts Counts
	out := appendIPsec(nil, tunnels, &counts)
	if len(out) != 1 || out[0].User != "nimal@dialogfinance.lk" || out[0].IP != "10.10.20.4" {
		t.Fatalf("IKEv2 dial-up client not read: %+v", out)
	}
}

func TestSingleHost(t *testing.T) {
	for in, want := range map[string]string{"10.0.0.5-10.0.0.5": "10.0.0.5", "10.0.0.5/32": "10.0.0.5", "10.0.0.5 255.255.255.255": "10.0.0.5",
		"10.0.0.0-10.0.0.255": "", "0.0.0.0/0.0.0.0": "", "10.0.0.0/24": ""} {
		if got := singleHost(in); got != want {
			t.Errorf("singleHost(%q) = %q, want %q", in, got, want)
		}
	}
}

// A FortiGate that answers 400 to the all-in-one read still gives its load
// one resource at a time.
func TestUsageOneAtATime(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("resource") {
		case "":
			w.WriteHeader(http.StatusBadRequest)
		case "cpu":
			_, _ = w.Write([]byte(`{"results":{"cpu":[{"current":"7"}]}}`))
		case "mem":
			_, _ = w.Write([]byte(`{"results":{"mem":[{"current":41}]}}`))
		default:
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer srv.Close()
	c, _ := NewClient(srv.URL, "t", "", false)
	use, err := c.Usage(context.Background())
	if err != nil || use.CPU == nil || *use.CPU != 7 || use.Memory == nil || *use.Memory != 41 || use.Sessions != nil {
		t.Fatalf("usage %+v %v", use, err)
	}
}
