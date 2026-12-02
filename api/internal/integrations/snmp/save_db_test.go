package snmp

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
)

// A read places devices on their switch port and adds ARP evidence; a switch
// that failed keeps the places it found before. Needs TEST_APP_DATABASE_URL (make test-db).
func TestSaveAgainstDatabase(t *testing.T) {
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
	exec(`INSERT INTO segments (name, kind, network, dhcp_start, dhcp_end) VALUES ('SNMP test', 'dhcp', '10.251.0.0/24', '10.251.0.100', '10.251.0.200')`)
	var core, floor string
	if err := tx.QueryRow(ctx, `INSERT INTO switches (name, address, version, secret) VALUES ('core', '10.0.0.2', '2c', '{}') RETURNING id::text`).Scan(&core); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO switches (name, address, version, secret) VALUES ('floor', '10.0.0.3', '2c', '{}') RETURNING id::text`).Scan(&floor); err != nil {
		t.Fatal(err)
	}
	coreTable := Table{ARP: []ARPEntry{{IP: "10.251.0.150", MAC: "00:aa:00:00:00:01"}, {IP: "172.31.9.9", MAC: "00:aa:00:00:00:09"}}}
	floorTable := Table{FDB: []FDBEntry{{MAC: "00:aa:00:00:00:01", VLAN: 20, Port: "Gi1/0/7"}}}
	if err := save(ctx, tx, []result{{id: core, table: coreTable}, {id: floor, table: floorTable}}); err != nil {
		t.Fatal(err)
	}
	var port, source string
	var vlan int
	if err := tx.QueryRow(ctx, `SELECT switch_port, switch_vlan, source FROM sightings WHERE ip = '10.251.0.150'`).Scan(&port, &vlan, &source); err != nil {
		t.Fatal(err)
	}
	if port != "Gi1/0/7" || vlan != 20 || source != "snmp" {
		t.Errorf("placed on %s VLAN %d from %s", port, vlan, source)
	}
	var n int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM sightings WHERE ip = '172.31.9.9'`).Scan(&n); err != nil || n != 0 {
		t.Errorf("an address outside every segment was recorded: %d %v", n, err)
	}
	// The floor switch doesn't answer: its place for the laptop stays.
	if err := save(ctx, tx, []result{{id: core, table: coreTable}, {id: floor, err: errors.New("no answer")}}); err != nil {
		t.Fatal(err)
	}
	var last string
	if err := tx.QueryRow(ctx, `SELECT s.switch_port, w.last_error FROM sightings s JOIN switches w ON w.id = s.switch_id WHERE s.ip = '10.251.0.150'`).Scan(&port, &last); err != nil {
		t.Fatal(err)
	}
	if port != "Gi1/0/7" || last != "no answer" {
		t.Errorf("after a failed read: %q %q", port, last)
	}
}
