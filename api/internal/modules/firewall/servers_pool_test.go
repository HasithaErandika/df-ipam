package firewall

import (
	"strings"
	"testing"
)

// A DHCP reservation inside the pool can't be registered (the register refuses
// pool addresses), so Import shows it with the reason instead of offering it.
func TestReservationInsideThePoolIsNotOffered(t *testing.T) {
	segs := []segmentRecord{{ID: "s1", Name: "Printers", Kind: "dhcp", Network: "10.10.80.0/27", DHCPStart: "10.10.80.10", DHCPEnd: "10.10.80.29"}}
	in := &hostProposal{IP: "10.10.80.12"}
	place(in, segs)
	if !in.InPool || len(in.Notes) != 1 || !strings.Contains(in.Notes[0], "DHCP pool") {
		t.Fatalf("in the pool: %+v", in)
	}
	out := &hostProposal{IP: "10.10.80.5"}
	place(out, segs)
	if out.InPool || len(out.Notes) != 0 || out.SegmentID != "s1" {
		t.Fatalf("outside the pool: %+v", out)
	}
	edge := &hostProposal{IP: "10.10.80.29"}
	place(edge, segs)
	if !edge.InPool {
		t.Fatal("the pool's last address is in the pool")
	}
}
