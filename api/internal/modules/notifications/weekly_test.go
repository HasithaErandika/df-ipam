package notifications

import (
	"testing"
	"time"

	"dfipam/api/internal/auth"
)

func TestWeekStart(t *testing.T) {
	for in, want := range map[string]string{"2026-12-07": "2026-12-07", "2026-12-09": "2026-12-07", "2026-12-13": "2026-12-07"} {
		d, _ := time.Parse(time.DateOnly, in)
		if got := weekStart(d); got != want {
			t.Errorf("%s: got %s, want %s", in, got, want)
		}
	}
}

// Contract dates are commercial: only people who see link costs get them.
func TestWeeklyRenewalsOnlyForCommercialViewers(t *testing.T) {
	last := int64(40)
	b := weekly{day: time.Now(), w: weekFacts{NewDevices: 3, Pools: []poolWeek{{ID: "x", Name: "Floor 2", Size: 100, Peak: 95, Last: &last}},
		Renewals: []contract{{ID: "l", Code: "NL-1", Name: "Fibre", End: time.Now()}}}}
	count := func(p *auth.Principal) int {
		e, ok := b.build(p)
		if !ok {
			t.Fatal("nothing to send")
		}
		return len(e.Sections)
	}
	plain := auth.NewPrincipal("1", "a@x", "viewer", []string{auth.ReportsExport}, false)
	money := auth.NewPrincipal("2", "b@x", "it", []string{auth.ReportsExport, auth.LinksCommercialView}, false)
	if count(nil) != 2 || count(plain) != 2 || count(money) != 3 {
		t.Errorf("sections: team %d, viewer %d, commercial %d", count(nil), count(plain), count(money))
	}
	if got := b.pools().Rows[0]; got.Chip != "95%" || got.Tone != "danger" {
		t.Errorf("pool row: %+v", got)
	}
}
