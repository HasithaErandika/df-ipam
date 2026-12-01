package server

import "testing"

// The monitor's open alerts by kind: busiest first, closed ones left out, and
// how many of each opened in the last 24 hours.
func TestDashboardCountsOpenAlertsByKind(t *testing.T) {
	e := newAPI(t)
	if _, err := e.tx.Exec(e.ctx, `INSERT INTO alerts (alert_type, severity, message, dedupe_key, opened_at) VALUES
		('unknown_device', 'medium', 'a', 'k:a', now()), ('unknown_device', 'medium', 'b', 'k:b', now() - interval '3 days'),
		('ip_conflict', 'high', 'c', 'k:c', now())`); err != nil {
		t.Fatal(err)
	}
	if _, err := e.tx.Exec(e.ctx, `INSERT INTO alerts (alert_type, severity, message, dedupe_key, status, closed_at) VALUES ('ip_conflict', 'high', 'd', 'k:d', 'closed', now())`); err != nil {
		t.Fatal(err)
	}
	kinds := e.call("GET", "/dashboard", nil, 200)["data"].(map[string]any)["alertKinds"].([]any)
	first, second := kinds[0].(map[string]any), kinds[1].(map[string]any)
	if first["type"] != "unknown_device" || first["count"].(float64) != 2 || first["newDay"].(float64) != 1 ||
		second["type"] != "ip_conflict" || second["count"].(float64) != 1 {
		t.Fatalf("alert kinds: %v", kinds)
	}
}
