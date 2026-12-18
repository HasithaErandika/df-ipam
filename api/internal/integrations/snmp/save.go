package snmp

import (
	"context"
	"encoding/json"
	"net"
	"time"

	"dfipam/api/internal/platform/db"

	"github.com/jackc/pgx/v5"
)

// result is one switch's read: its table, or why it failed.
type result struct {
	id    string
	table Table
	err   error
}

// arpSQL adds what layer 3 switches' ARP tables show as evidence, as the
// FortiGate's ARP table does, on addresses inside a known segment.
const arpSQL = `INSERT INTO sightings (segment_id, ip, mac, source, is_static, is_private_mac, first_seen, last_seen)
	SELECT s.id, x.ip::inet, x.mac::macaddr, 'snmp',
		CASE WHEN s.kind <> 'dhcp' THEN true WHEN s.dhcp_start IS NULL THEN false ELSE NOT (x.ip::inet BETWEEN s.dhcp_start AND s.dhcp_end) END,
		x.private, now(), now()
	FROM unnest($1::text[], $2::text[], $3::boolean[]) AS x(ip, mac, private)
	JOIN segments s ON x.ip::inet <<= s.network
	ORDER BY x.ip::inet, x.mac
	ON CONFLICT (ip, mac) DO UPDATE SET segment_id = EXCLUDED.segment_id, last_seen = now()`

// lockSQL locks, before any change, every sighting this save may touch: those
// with a MAC the switches report, and those a switch read this time placed.
// The scanner and the FortiGate lock sightings in (ip, mac) order too, so a
// save running beside them waits instead of deadlocking.
const lockSQL = `SELECT 1 FROM sightings WHERE mac = ANY($1::macaddr[]) OR switch_id = ANY($2::uuid[]) ORDER BY ip, mac FOR UPDATE`

// placeSQL records the switch port of every sighting with that MAC.
const placeSQL = `UPDATE sightings o SET switch_id = x.sw::uuid, switch_port = x.port, switch_vlan = NULLIF(x.vlan, 0), switch_seen_at = now()
	FROM unnest($1::text[], $2::text[], $3::text[], $4::integer[]) AS x(mac, sw, port, vlan) WHERE o.mac = x.mac::macaddr`

// save writes every switch's evidence and status in one transaction. Places
// found by switches that failed this time are kept; the rest are cleared when
// no switch places the MAC any more.
func save(ctx context.Context, conn db.Conn, results []result) error {
	tables := map[string]Table{}
	var read []string
	for _, r := range results {
		if r.err == nil {
			tables[r.id] = r.table
			read = append(read, r.id)
		}
	}
	arp := arpRows(tables)
	var macs, ids, ports []string
	var vlans []int
	for mac, l := range Locate(tables) {
		macs, ids, ports, vlans = append(macs, mac), append(ids, l.SwitchID), append(ports, l.Port), append(vlans, l.VLAN)
	}
	return db.InTx(ctx, conn, func(tx pgx.Tx) error {
		var start time.Time
		if err := tx.QueryRow(ctx, `SELECT now()`).Scan(&start); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, lockSQL, append(append([]string{}, arp.macs...), macs...), read); err != nil {
			return err
		}
		if err := saveARP(ctx, tx, arp); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, placeSQL, macs, ids, ports, vlans); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE sightings SET switch_id = NULL, switch_port = '', switch_vlan = NULL, switch_seen_at = NULL
			WHERE switch_id = ANY($1::uuid[]) AND switch_seen_at < $2`, read, start); err != nil {
			return err
		}
		return saveStatus(ctx, tx, results)
	})
}

// arpEntries are the switches' ARP entries, each (ip, mac) once.
type arpEntries struct {
	ips, macs []string
	private   []bool
}

func arpRows(tables map[string]Table) arpEntries {
	seen := map[string]bool{}
	var e arpEntries
	for _, t := range tables {
		for _, a := range t.ARP {
			if k := a.IP + "|" + a.MAC; !seen[k] {
				seen[k] = true
				hw, _ := net.ParseMAC(a.MAC)
				e.ips, e.macs, e.private = append(e.ips, a.IP), append(e.macs, a.MAC), append(e.private, len(hw) > 0 && hw[0]&0x02 != 0)
			}
		}
	}
	return e
}

func saveARP(ctx context.Context, tx pgx.Tx, e arpEntries) error {
	if len(e.ips) == 0 {
		return nil
	}
	_, err := tx.Exec(ctx, arpSQL, e.ips, e.macs, e.private)
	return err
}

// saveStatus records each switch's last read, in one statement.
func saveStatus(ctx context.Context, tx pgx.Tx, results []result) error {
	var ids, errs, neighbours []string
	var macs, arp []int
	for _, r := range results {
		n, _ := json.Marshal(r.table.Neighbours)
		if r.table.Neighbours == nil {
			n = []byte("[]")
		}
		msg := ""
		if r.err != nil {
			msg = r.err.Error()
		}
		ids, errs, neighbours = append(ids, r.id), append(errs, msg), append(neighbours, string(n))
		macs, arp = append(macs, len(r.table.FDB)), append(arp, len(r.table.ARP))
	}
	_, err := tx.Exec(ctx, `UPDATE switches w SET last_read_at = now(), last_error = x.err,
		last_ok_at = CASE WHEN x.err = '' THEN now() ELSE w.last_ok_at END,
		macs = CASE WHEN x.err = '' THEN x.macs ELSE w.macs END, arp_entries = CASE WHEN x.err = '' THEN x.arp ELSE w.arp_entries END,
		neighbours = CASE WHEN x.err = '' THEN x.n::jsonb ELSE w.neighbours END
		FROM unnest($1::uuid[], $2::text[], $3::integer[], $4::integer[], $5::text[]) AS x(id, err, macs, arp, n) WHERE w.id = x.id`,
		ids, errs, macs, arp, neighbours)
	return err
}
