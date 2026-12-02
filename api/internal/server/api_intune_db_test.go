package server

import (
	"testing"

	"dfipam/api/internal/integrations/intune"
	"dfipam/api/internal/modules/monitoring"
)

// What Intune and Entra ID say turns into approvals, owners, departments and
// alerts only when an Admin switched each on; rejected devices stay rejected.
func TestIntuneAutomationAgainstDatabase(t *testing.T) {
	e := newAPI(t)
	floor := id(e.call("POST", "/segments", map[string]any{"name": "Floor 9", "kind": "dhcp", "network": "192.168.90.0/24",
		"gateway": "192.168.90.1", "dhcpStart": "192.168.90.100", "dhcpEnd": "192.168.90.200"}, 200))
	e.exec(`INSERT INTO departments (name) SELECT 'Finance' WHERE NOT EXISTS (SELECT 1 FROM departments WHERE lower(name) = 'finance')`)
	e.exec(`INSERT INTO sightings (segment_id, ip, mac, source, intune_seen_at, intune_user, intune_user_name, intune_device, intune_os, intune_department, intune_compliance, intune_encrypted) VALUES
		($1, '192.168.90.101', '00:cc:00:00:00:01', 'arp', now(), 'a@dialogfinance.lk', 'A Person', 'DF-LT-001', 'Windows', 'finance', 'compliant', true),
		($1, '192.168.90.102', '00:cc:00:00:00:02', 'arp', now(), 'b@dialogfinance.lk', '', 'B iPhone', 'iOS', '', 'noncompliant', true),
		($1, '192.168.90.103', '00:cc:00:00:00:03', 'arp', now(), 'c@dialogfinance.lk', 'C', 'DF-LT-003', 'Windows', '', 'compliant', true)`, floor)
	e.exec(`INSERT INTO devices (mac, status, decided_at) VALUES ('00:cc:00:00:00:03', 'rejected', now())`)
	evaluate := func() {
		t.Helper()
		if err := monitoring.New(e.tx).Evaluate(e.ctx); err != nil {
			t.Fatal(err)
		}
	}
	evaluate()
	if n := total(e.call("GET", "/devices?status=approved", nil, 200)); n != 0 {
		t.Fatal("devices were approved with the switch off")
	}
	if n := total(e.call("GET", "/alerts?type=noncompliant_device", nil, 200)); n != 1 {
		t.Errorf("want one non-compliant alert, got %v", n)
	}

	e.exec(`INSERT INTO settings (key, value) VALUES ('intune.auto_approve', 'true'), ('intune.sync_owners', 'true')`)
	evaluate()
	var status, owner, department, kind, platform string
	e.row(`SELECT status, owner, department, device_type, platform FROM devices WHERE mac = '00:cc:00:00:00:01'`, &status, &owner, &department, &kind, &platform)
	if status != "approved" || owner != "A Person" || department != "Finance" || kind != "laptop" || platform != "windows" {
		t.Errorf("Windows device: got %s %q %q %s %s", status, owner, department, kind, platform)
	}
	e.row(`SELECT device_type FROM devices WHERE mac = '00:cc:00:00:00:02'`, &kind)
	if kind != "phone" {
		t.Errorf("iPhone: want phone, got %s", kind)
	}
	e.row(`SELECT status FROM devices WHERE mac = '00:cc:00:00:00:03'`, &status)
	if status != "rejected" {
		t.Error("a rejected device was approved")
	}

	// The laptop is given to someone else.
	e.exec(`UPDATE sightings SET intune_user = 'd@dialogfinance.lk', intune_user_name = 'D Person' WHERE mac = '00:cc:00:00:00:01'`)
	evaluate()
	e.row(`SELECT owner FROM devices WHERE mac = '00:cc:00:00:00:01'`, &owner)
	if owner != "D Person" {
		t.Errorf("owner should follow Intune, got %q", owner)
	}

	// The laptop missed the latest Intune read but is still on the network.
	e.exec(`UPDATE devices SET intune_seen_at = now() - interval '2 hours' WHERE mac = '00:cc:00:00:00:01'`)
	e.exec(`UPDATE devices SET intune_seen_at = now() WHERE mac = '00:cc:00:00:00:02'`)
	evaluate()
	if n := total(e.call("GET", "/alerts?type=device_left_intune", nil, 200)); n != 1 {
		t.Errorf("want one left-Intune alert, got %v", n)
	}
}

// Adding a person before their first sign-in, and deactivating leavers.
func TestAddPersonAndLeaversAgainstDatabase(t *testing.T) {
	e := newAPI(t)
	e.call("POST", "/users", map[string]any{"email": "New.Person@Example.com", "role": "viewer"}, 201)
	e.call("POST", "/users", map[string]any{"email": "new.person@example.com", "role": "viewer"}, 409)
	e.call("POST", "/users", map[string]any{"email": "not an email", "role": "viewer"}, 422)
	if n, err := intune.Deactivate(e.ctx, e.tx, []string{"new.person@example.com"}); err != nil || n != 1 {
		t.Fatalf("deactivate: %v %d", err, n)
	}
	var active bool
	e.row(`SELECT is_active FROM users WHERE email = 'new.person@example.com'`, &active)
	if active {
		t.Error("a person disabled in Entra ID is still active")
	}
}

func (e *apiEnv) exec(sql string, args ...any) {
	e.t.Helper()
	if _, err := e.tx.Exec(e.ctx, sql, args...); err != nil {
		e.t.Fatal(err)
	}
}

func (e *apiEnv) row(sql string, dest ...any) {
	e.t.Helper()
	if err := e.tx.QueryRow(e.ctx, sql).Scan(dest...); err != nil {
		e.t.Fatal(err)
	}
}
