package fortigate

import (
	"context"
	"errors"
	"log/slog"
	"net/netip"
	"time"

	"dfipam/api/internal/platform/db"
	"dfipam/api/internal/platform/text"

	"github.com/jackc/pgx/v5"
)

// VPNEvery is how often VPN sessions are read for the history. A session's
// end is known to within this.
const VPNEvery = 2 * time.Minute

// VPNStatus is how the last VPN history read went, kept in memory.
type VPNStatus struct {
	LastRun *time.Time `json:"lastRun"`
	LastOK  *time.Time `json:"lastOk"`
	Error   string     `json:"error"`
	Open    int        `json:"open"`
}

// RunVPN records VPN sessions every VPNEvery while the FortiGate's
// connection and schedule are on. It returns when ctx ends.
func (s *Syncer) RunVPN(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(VPNEvery):
		}
		cfg, err := Load(ctx, s.conn, s.keys)
		if err != nil || !cfg.Enabled || !cfg.Active {
			continue
		}
		s.readVPN(ctx, cfg)
	}
}

func (s *Syncer) readVPN(ctx context.Context, cfg Config) {
	now := time.Now()
	client, err := cfg.Client()
	var r VPNRead
	if err == nil {
		r = client.ReadVPN(ctx)
		if r.SSLErr != nil && r.IPsecErr != nil {
			err = r.SSLErr
		} else {
			err = RecordVPN(ctx, s.conn, r)
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.vpn.LastRun = &now
	s.vpn.Error = ""
	if err != nil {
		s.vpn.Error = err.Error()
		if ctx.Err() == nil {
			slog.WarnContext(ctx, "recording vpn sessions failed", "error", err)
		}
		return
	}
	done := time.Now()
	s.vpn.LastOK, s.vpn.Open = &done, len(r.Sessions)
}

// ErrVPNTooSoon limits "Read now" on the VPN history.
var ErrVPNTooSoon = errors.New("the VPN sessions were read less than 30 seconds ago")

// ReadVPNNow reads the VPN sessions at once, when a person asks, at most
// every 30 seconds. It works while the schedule is off, not while the
// connection is.
func (s *Syncer) ReadVPNNow(ctx context.Context) error {
	s.mu.Lock()
	if s.vpn.LastRun != nil && time.Since(*s.vpn.LastRun) < 30*time.Second {
		s.mu.Unlock()
		return ErrVPNTooSoon
	}
	s.mu.Unlock()
	cfg, err := Load(ctx, s.conn, s.keys)
	if err != nil {
		return err
	}
	s.readVPN(ctx, cfg)
	if st := s.VPNSnapshot(); st.Error != "" {
		return errors.New(st.Error)
	}
	return nil
}

// VPNSnapshot is the VPN history reader's status.
func (s *Syncer) VPNSnapshot() VPNStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.vpn
}

const endReconnectedSQL = `UPDATE vpn_sessions v SET ended_at = v.last_seen_at
	FROM unnest($1::text[], $2::text[], $3::text[], $4::text[], $5::timestamptz[]) AS x(usr, kind, rip, tip, started)
	WHERE v.ended_at IS NULL AND v.kind = x.kind AND v.username = x.usr
	  AND v.remote_ip IS NOT DISTINCT FROM NULLIF(x.rip, '')::inet AND v.tunnel_ip IS NOT DISTINCT FROM NULLIF(x.tip, '')::inet
	  AND x.started > v.last_seen_at + interval '1 minute'`

const upsertSessionSQL = `INSERT INTO vpn_sessions (username, kind, tunnel, remote_ip, tunnel_ip, started_at, last_seen_at, bytes_in, bytes_out, user_group)
	SELECT x.usr, x.kind, x.tunnel, NULLIF(x.rip, '')::inet, NULLIF(x.tip, '')::inet, LEAST(COALESCE(x.started, $9), $9), $9, x.bin, x.bout, x.grp
	FROM unnest($1::text[], $2::text[], $3::text[], $4::text[], $5::text[], $6::timestamptz[], $7::bigint[], $8::bigint[], $10::text[])
		AS x(usr, kind, tunnel, rip, tip, started, bin, bout, grp)
	ON CONFLICT (kind, username, tunnel_ip, remote_ip) WHERE ended_at IS NULL DO UPDATE SET
		last_seen_at = EXCLUDED.last_seen_at, tunnel = EXCLUDED.tunnel, user_group = COALESCE(NULLIF(EXCLUDED.user_group, ''), vpn_sessions.user_group), started_at = LEAST(vpn_sessions.started_at, EXCLUDED.started_at),
		bytes_in = GREATEST(vpn_sessions.bytes_in, EXCLUDED.bytes_in), bytes_out = GREATEST(vpn_sessions.bytes_out, EXCLUDED.bytes_out)`

// RecordVPN keeps the session history in step with one read: a session seen
// again is extended, a new one opened, and an open one of a kind that was
// read but no longer lists it is ended at the last read that did. A kind that
// couldn't be read leaves its sessions open. Old history is dropped.
func RecordVPN(ctx context.Context, conn db.Conn, r VPNRead) error {
	c := vpnColumns(r.Sessions)
	var kinds []string
	if r.SSLErr == nil {
		kinds = append(kinds, "ssl")
	}
	if r.IPsecErr == nil {
		kinds = append(kinds, "ipsec")
	}
	return db.InTx(ctx, conn, func(tx pgx.Tx) error {
		var now time.Time
		if err := tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); err != nil { // the real time, even inside a longer transaction
			return err
		}
		if _, err := tx.Exec(ctx, endReconnectedSQL, c.users, c.kinds, c.remotes, c.tunnelIPs, c.started); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, upsertSessionSQL, c.users, c.kinds, c.tunnels, c.remotes, c.tunnelIPs, c.started, c.in, c.out, now, c.groups); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE vpn_sessions SET ended_at = last_seen_at
			WHERE ended_at IS NULL AND last_seen_at < $1 AND kind = ANY($2::text[])`, now, kinds); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `DELETE FROM vpn_sessions WHERE ended_at < now() - interval '400 days'`)
		return err
	})
}

// vpnCols are the sessions as the parallel arrays the statements unnest, one
// per connection (a repeated connection would update one row twice).
type vpnCols struct {
	users, kinds, tunnels, remotes, tunnelIPs, groups []string
	started                                           []*time.Time
	in, out                                           []int64
}

func vpnColumns(list []VPNSession) vpnCols {
	var c vpnCols
	seen := map[string]bool{}
	for _, s := range list {
		user, remote, tip := text.Clean(s.User), ipOrEmpty(s.From), ipOrEmpty(s.TunnelIP)
		key := s.Kind + "|" + user + "|" + remote + "|" + tip
		if seen[key] {
			continue
		}
		seen[key] = true
		c.users, c.kinds, c.tunnels = append(c.users, clipText(user, 200)), append(c.kinds, s.Kind), append(c.tunnels, clipText(text.Clean(s.Tunnel), 120))
		c.remotes, c.tunnelIPs, c.started = append(c.remotes, remote), append(c.tunnelIPs, tip), append(c.started, s.ConnectedAt)
		c.in, c.out = append(c.in, clampInt(s.BytesIn)), append(c.out, clampInt(s.BytesOut))
		c.groups = append(c.groups, clipText(text.Clean(s.Group), 200))
	}
	return c
}

func ipOrEmpty(s string) string {
	if a, err := netip.ParseAddr(s); err == nil {
		return a.String()
	}
	return ""
}

func clipText(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

func clampInt(u uint64) int64 {
	if u > 1<<62 {
		return 1 << 62
	}
	return int64(u)
}
