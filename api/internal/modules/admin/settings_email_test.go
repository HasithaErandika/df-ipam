package admin

import (
	"strings"
	"testing"

	"dfipam/api/internal/validate"
)

// The team mailbox receives alerts, requests and the daily summary, so it must
// be on a sign-in domain: never an outside address.
func TestTeamMailboxStaysOnTheCompanyDomain(t *testing.T) {
	domains := []string{"dialogfinance.lk"}
	cases := map[string]bool{
		"netops@dialogfinance.lk":       true,
		"NetOps@DialogFinance.LK":       true,
		"":                              true, // no team mailbox
		"netops@gmail.com":              false,
		"x@dialogfinance.lk.evil.com":   false,
		"x@sub.dialogfinance.lk":        false,
		"Ops <netops@dialogfinance.lk>": false, // one bare address only
	}
	for addr, want := range cases {
		var v validate.V
		in := settingsInput{TeamAddress: &addr, domains: domains}
		in.emailChanges(&v, map[string]string{})
		if got := v.Err() == nil; got != want {
			t.Errorf("%q accepted=%v, want %v (%v)", addr, got, want, v.Err())
		}
	}
	addr := "netops@dialogfinance.lk"
	var v validate.V
	(settingsInput{TeamAddress: &addr, domains: []string{"dialogfinance.lk", "dfcc.lk"}}).emailChanges(&v, map[string]string{})
	if err := v.Err(); err != nil && !strings.Contains(err.Error(), "dfcc") {
		t.Errorf("second domain: %v", err)
	}
}
