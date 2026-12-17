package vpn

import (
	"context"
	"os"
	"testing"

	"dfipam/api/internal/platform/db"

	"github.com/jackc/pgx/v5"
)

// The list keeps the firewall's user name as it is, and finds the VPN
// segment of the tunnel address. Needs TEST_APP_DATABASE_URL (make test-db).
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
	if len(rows) != 1 || rows[0].User != `DIALOG\nimal` || rows[0].Segment == nil || rows[0].Seconds < 3500 {
		t.Fatalf("%+v", rows)
	}
	if k := key(`DIALOG\nimal`); k != "nimal" {
		t.Fatalf("key %q", k)
	}
	if sum, err := db.All[summaryDTO](ctx, tx, summarySQL); err != nil || sum[0].Active < 1 || sum[0].PeopleToday < 1 {
		t.Fatalf("summary %+v %v", sum, err)
	}
}
