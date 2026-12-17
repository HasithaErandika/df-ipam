package server

import "testing"

// Acknowledge all acts on the open alerts the filters show, once each, with an
// audit row for each.
func TestAcknowledgeAllAgainstDatabase(t *testing.T) {
	e := newAPI(t)
	e.exec(`INSERT INTO alerts (alert_type, severity, message, dedupe_key, ip) VALUES
		('unknown_device', 'medium', 'ack-all test one', 'ackall:1', '10.247.0.1'),
		('unknown_device', 'high', 'ack-all test two', 'ackall:2', '10.247.0.2'),
		('unknown_device', 'medium', 'ack-all test three', 'ackall:3', '10.247.0.3')`)
	out := e.call("POST", "/alerts/acknowledge-all?severity=medium&q=ack-all+test", nil, 200)["data"].(map[string]any)
	if out["acknowledged"].(float64) != 2 {
		t.Fatalf("only the two medium ones: %v", out)
	}
	var open, audited int
	e.row(`SELECT count(*) FROM alerts WHERE dedupe_key LIKE 'ackall:%' AND status = 'open'`, &open)
	e.row(`SELECT count(*) FROM audit_logs WHERE object_type = 'alert' AND action = 'acknowledge' AND new_values->>'how' = 'acknowledge all'`, &audited)
	if open != 1 || audited < 2 {
		t.Fatalf("open %d, audited %d", open, audited)
	}
	again := e.call("POST", "/alerts/acknowledge-all?severity=medium&q=ack-all+test", nil, 200)["data"].(map[string]any)
	if again["acknowledged"].(float64) != 0 {
		t.Fatalf("acknowledged twice: %v", again)
	}
}
