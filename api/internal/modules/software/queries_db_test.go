package software

import (
	"context"
	"os"
	"testing"

	"dfipam/api/internal/platform/db"

	"github.com/jackc/pgx/v5"
)

// The Software page's lists run against the schema: servers with their last
// read and changes, and a package found across servers. Needs
// TEST_APP_DATABASE_URL (make test-db).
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
		`INSERT INTO segments (name, kind, network) VALUES ('Software test', 'server', '10.249.0.0/24')`,
		`INSERT INTO ip_addresses (segment_id, ip, status, ip_type, assigned_name) SELECT id, '10.249.0.5', 'assigned', 'server', 'app01' FROM segments WHERE name = 'Software test'`,
		`INSERT INTO ip_addresses (segment_id, ip, status, ip_type) SELECT id, '10.249.0.6', 'assigned', 'other' FROM segments WHERE name = 'Software test'`,
		`INSERT INTO server_software (ip_address_id, os, source, packages, package_count, facts, changes)
			SELECT id, 'Ubuntu 24.04', 'dpkg', '[{"name":"openssl","version":"3.0.13"},{"name":"bash","version":"5.2"}]', 2, '{"kernel":"6.8"}',
				'{"added":[],"removed":[],"changed":[{"name":"openssl","from":"3.0.2","to":"3.0.13"}]}'
			FROM ip_addresses WHERE ip = '10.249.0.5'`,
	} {
		if _, err := tx.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	servers, err := db.All[serverDTO](ctx, tx, serverColumns+serversFrom+` AND g.name = 'Software test' ORDER BY i.ip`)
	if err != nil || len(servers) != 2 || servers[0].Changed != 1 || servers[0].PackageCount == nil || servers[1].ReadAt != nil {
		t.Fatalf("servers %+v %v", servers, err)
	}
	found, err := db.All[packageDTO](ctx, tx, `SELECT p.name, COALESCE(p.version, '') AS version, COALESCE(p.publisher, '') AS publisher, COALESCE(p.kind, '') AS kind,
		i.id::text AS id, host(i.ip) AS ip, i.assigned_name AS server, w.os, w.read_at`+packagesFrom+` WHERE p.name ILIKE '%ssl%'`)
	if err != nil || len(found) != 1 || found[0].Version != "3.0.13" || found[0].Server != "app01" {
		t.Fatalf("packages %+v %v", found, err)
	}
	if _, err := db.All[summaryDTO](ctx, tx, `SELECT count(*) AS servers, count(w.read_at) AS read, 0::bigint AS stale, 0::bigint AS changed,
		COALESCE(sum(w.package_count), 0) AS packages, max(w.read_at) AS last_read`+serversFrom); err != nil {
		t.Fatal(err)
	}
}
