package vpn

import (
	"context"
	"os"
	"testing"

	"dfipam/api/internal/platform/db"

	"github.com/jackc/pgx/v5"
)

// The list joins a session to its person's Intune devices, by sign-in name or
// by the name before @. Needs TEST_APP_DATABASE_URL (make test-db).
func TestQueriesAgainstDatabase(t *testing.T) {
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
	for _, q := range []string{
		`INSERT INTO segments (name, kind, network) VALUES ('VPN pool test', 'vpn', '10.212.134.0/24')`,
		`INSERT INTO sightings (ip, mac, source, intune_user, intune_user_name, intune_device, intune_department, intune_compliance, intune_seen_at)
			VALUES ('10.254.0.20', '00:1a:2b:3c:4d:5f', 'arp', 'nimal@dialogfinance.lk', 'Nimal Perera', 'DF-LT-001', 'Finance', 'compliant', now())`,
		`INSERT INTO vpn_sessions (username, kind, remote_ip, tunnel_ip, started_at, last_seen_at)
			VALUES ('DIALOG\nimal', 'ssl', '203.0.113.9', '10.212.134.200', now() - interval '1 hour', now())`,
	} {
		if _, err := tx.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	rows, err := db.All[sessionDTO](ctx, tx, sessionColumns+sessionFrom+` WHERE `+activeSQL)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].PersonName != "Nimal Perera" || rows[0].Devices != 1 || rows[0].Segment == nil || rows[0].Seconds < 3500 {
		t.Fatalf("%+v", rows)
	}
	k, at := key(`DIALOG\nimal`)
	devs, err := db.All[deviceDTO](ctx, tx, `SELECT DISTINCT ON (s.intune_device) s.intune_device, s.intune_maker, s.intune_model, s.intune_os, s.intune_serial,
		s.intune_compliance, s.intune_encrypted, s.intune_last_sync, host(s.ip) AS ip, s.mac::text AS mac, s.last_seen, NULL::text AS segment,
		NULL::text AS device_id, NULL::text AS status FROM sightings s WHERE s.intune_user <> '' AND `+matchUser+` ORDER BY s.intune_device`, k, at)
	if err != nil || len(devs) != 1 {
		t.Fatalf("devices %+v %v", devs, err)
	}
	if sum, err := db.All[summaryDTO](ctx, tx, summarySQL); err != nil || sum[0].Active < 1 || sum[0].PeopleToday < 1 {
		t.Fatalf("summary %+v %v", sum, err)
	}
}
