package scanner

import (
	"net/netip"
	"testing"
)

func TestClassify(t *testing.T) {
	cases := []struct {
		name      string
		x         sighting
		serverSeg bool
		want      string
	}{
		{"domain controller", sighting{ports: []int{53, 88, 135, 389, 445}, source: "netbios"}, false, kindDC},
		{"database", sighting{ports: []int{22, 5432}}, false, kindDatabase},
		{"printer", sighting{ports: []int{80, 9100}}, false, kindPrinter},
		{"linux web server", sighting{ports: []int{22, 443}, os: "Linux, Android or Apple (TTL 64)"}, false, kindLinux},
		{"linux on a server network", sighting{ports: []int{22}}, true, kindLinux},
		{"ssh alone on a floor is not a server", sighting{ports: []int{22}}, false, ""},
		{"windows server 2022 by build", sighting{source: "netbios", windows: windowsInfo{build: "10.0.20348"}}, false, kindWinServer},
		{"windows with RDP on a server network", sighting{source: "netbios", ports: []int{135, 445, 3389}}, true, kindWinServer},
		{"windows laptop on a floor", sighting{source: "netbios", ports: []int{135, 445}}, false, ""},
		{"iPhone", sighting{ports: []int{62078}}, false, kindApple},
		{"UPnP wins", sighting{kind: "Router", ports: []int{22, 80}}, true, "Router"},
	}
	for _, c := range cases {
		classify(&c.x, c.serverSeg)
		if c.x.kind != c.want {
			t.Errorf("%s: kind %q, want %q", c.name, c.x.kind, c.want)
		}
	}
}

func TestOwnHostIsRecorded(t *testing.T) {
	own := map[string]string{"10.0.0.5": "aa:bb:cc:dd:ee:ff"}
	hosts := []netip.Addr{netip.MustParseAddr("10.0.0.5"), netip.MustParseAddr("10.0.0.6")}
	got := addNeighbours(t.Context(), segment{kind: "server"}, hosts, nil, map[string]string{}, own)
	if len(got) != 1 || got[0].kind != kindThisServer || got[0].mac != "aa:bb:cc:dd:ee:ff" {
		t.Fatalf("this machine wasn't recorded as itself: %+v", got)
	}
}
