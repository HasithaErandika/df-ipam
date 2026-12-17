package fortigate

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// Sessions open, continue, end when a read no longer lists them, and stay
// open when their kind couldn't be read. Needs TEST_APP_DATABASE_URL (make test-db).
func TestRecordVPNAgainstDatabase(t *testing.T) {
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
	login := time.Now().Add(-time.Hour).Truncate(time.Second)
	nimal := VPNSession{User: "nimal@dialogfinance.lk", Group: "VPN-Staff", Kind: "ssl", From: "203.0.113.9", TunnelIP: "10.212.134.200", ConnectedAt: &login, BytesIn: 10, BytesOut: 20}
	kamal := VPNSession{User: "kamal", Kind: "ipsec", Tunnel: "FCT_0", From: "198.51.100.4", TunnelIP: "10.10.10.5"}
	count := func(where string) int {
		t.Helper()
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM vpn_sessions WHERE `+where).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if err := RecordVPN(ctx, tx, VPNRead{Sessions: []VPNSession{nimal, nimal}}); err != nil {
		t.Fatal(err)
	}
	nimal.BytesIn = 99
	if err := RecordVPN(ctx, tx, VPNRead{Sessions: []VPNSession{nimal, kamal}}); err != nil {
		t.Fatal(err)
	}
	if count(`user_group = 'VPN-Staff'`) != 1 {
		t.Fatal("the user group should be recorded")
	}
	if n := count(`ended_at IS NULL`); n != 2 {
		t.Fatalf("%d open sessions, want 2", n)
	}
	if n := count(`username = 'nimal@dialogfinance.lk' AND started_at = '` + login.Format(time.RFC3339) + `' AND bytes_in = 99`); n != 1 {
		t.Fatal("the session should keep the firewall's sign-in time and the newest traffic")
	}
	// SSL can't be read: Nimal stays open. IPsec was read without Kamal: he ended.
	if err := RecordVPN(ctx, tx, VPNRead{SSLErr: errors.New("403")}); err != nil {
		t.Fatal(err)
	}
	if count(`username = 'kamal' AND ended_at IS NOT NULL`) != 1 || count(`username = 'nimal@dialogfinance.lk' AND ended_at IS NULL`) != 1 {
		t.Fatal("only the kind that was read should end its sessions")
	}
	// Kamal connects again: a new session, the old one kept.
	if err := RecordVPN(ctx, tx, VPNRead{SSLErr: errors.New("403"), Sessions: []VPNSession{kamal}}); err != nil {
		t.Fatal(err)
	}
	if count(`username = 'kamal'`) != 2 {
		t.Fatal("a reconnection should be a new session")
	}
}
