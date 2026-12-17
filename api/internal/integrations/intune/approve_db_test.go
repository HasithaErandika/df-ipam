package intune

import (
	"context"
	"os"
	"testing"
	"time"

	"dfipam/api/internal/modules/monitoring"

	"github.com/jackc/pgx/v5"
)

// An Intune read, applied to a sighting, approves the pending device at once
// when automatic approval is on; applying the same read again matches a
// sighting found later. Needs TEST_APP_DATABASE_URL (make test-db).
func TestAutoApproveAgainstDatabase(t *testing.T) {
	url := os.Getenv("TEST_APP_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_APP_DATABASE_URL is not set")
	}
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := tx.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO segments (name, kind, network, dhcp_start, dhcp_end) VALUES ('Intune test', 'dhcp', '10.252.0.0/24', '10.252.0.100', '10.252.0.200')`)
	exec(`INSERT INTO settings (key, value) VALUES ('intune.auto_approve', 'true') ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value`)
	exec(`INSERT INTO sightings (segment_id, ip, mac, hostname, source) SELECT id, '10.252.0.120', '00:1a:2b:3c:4d:5e', 'DESKTOP-7Q2', 'arp' FROM segments WHERE name = 'Intune test'`)
	devs := []Device{{Name: "DESKTOP-7Q2", User: "Nimal@DialogFinance.lk", UserName: "Nimal Perera\x00", WiFiMAC: "001A2B3C4D5E", OS: "Windows", LastSync: time.Now()},
		{Name: "LAPTOP-NEW", User: "kamal@dialogfinance.lk", UserName: "Kamal", WiFiMAC: "00AA00BB00CC", OS: "Windows"}}
	at := time.Now()
	if _, err := save(ctx, tx, devs, nil, at); err != nil {
		t.Fatalf("a NUL in a name must not fail the read: %v", err)
	}
	if err := monitoring.New(tx).Evaluate(ctx); err != nil {
		t.Fatal(err)
	}
	var status, owner string
	if err := tx.QueryRow(ctx, `SELECT status, owner FROM devices WHERE mac = '00:1a:2b:3c:4d:5e'`).Scan(&status, &owner); err != nil {
		t.Fatal(err)
	}
	if status != "approved" || owner != "Nimal Perera" {
		t.Fatalf("device %s, owner %q: Intune should have approved it", status, owner)
	}
	// Found by a later scan: the cached read matches it without asking Graph.
	exec(`INSERT INTO sightings (segment_id, ip, mac, hostname, source) SELECT id, '10.252.0.121', '00:aa:00:bb:00:cc', '', 'arp' FROM segments WHERE name = 'Intune test'`)
	if _, err := save(ctx, tx, devs, nil, at); err != nil {
		t.Fatal(err)
	}
	if err := monitoring.New(tx).Evaluate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `SELECT status FROM devices WHERE mac = '00:aa:00:bb:00:cc'`).Scan(&status); err != nil || status != "approved" {
		t.Fatalf("later device: %s %v", status, err)
	}
	var stamped bool
	if err := tx.QueryRow(ctx, `SELECT bool_and(intune_seen_at = $1) FROM sightings WHERE ip <<= '10.252.0.0/24'`, at).Scan(&stamped); err != nil || !stamped {
		t.Fatalf("matches should carry the read's time: %v %v", stamped, err)
	}
}
