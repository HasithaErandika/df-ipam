package scanner

import (
	"context"

	"dfipam/api/internal/modules/monitoring"
)

// afterScan evaluates the alert rules once more, clears old evidence and
// records the day's address use.
func (s *Scanner) afterScan(ctx context.Context) []error {
	var scanErrors []error
	if s.BeforeRules != nil {
		if err := s.BeforeRules(ctx); err != nil {
			scanErrors = append(scanErrors, err)
		}
	}
	if err := monitoring.New(s.conn).Evaluate(ctx); err != nil {
		scanErrors = append(scanErrors, err)
	}
	// Evidence is kept for 90 days after a device was last seen. Phones that
	// change their private MAC would otherwise leave rows behind forever.
	// Closed alerts are kept for a year, for the Alert history report.
	if _, err := s.conn.Exec(ctx, `DELETE FROM sightings WHERE last_seen < now() - interval '90 days'`); err != nil {
		scanErrors = append(scanErrors, err)
	}
	if _, err := s.conn.Exec(ctx, `DELETE FROM alerts WHERE status = 'closed' AND closed_at < now() - interval '365 days'`); err != nil {
		scanErrors = append(scanErrors, err)
	}
	if err := s.recordUsage(ctx); err != nil {
		scanErrors = append(scanErrors, err)
	}
	return scanErrors
}

// markScanned records whether a segment's scan failed, and when a sweep last
// finished. The alert rules keep a failed segment's alerts open; the schedule
// counts the next sweep from last_swept_at. A failed sweep isn't counted, so it
// is tried again at the next check.
//
// It also records whether this server has an address on the segment's
// network (on_link): there the scanner reads MACs from its own ARP table.
func (s *Scanner) markScanned(ctx context.Context, segmentID string, failed bool) error {
	_, err := s.conn.Exec(ctx, `UPDATE segments SET scan_failed_at = CASE WHEN $2 THEN COALESCE(scan_failed_at, now()) END,
		last_swept_at = CASE WHEN $2 THEN last_swept_at ELSE now() END,
		on_link = EXISTS (SELECT 1 FROM unnest($3::inet[]) AS own(ip) WHERE own.ip <<= network)
		WHERE id = $1::uuid`, segmentID, failed, ownAddresses())
	return err
}

// ownAddresses lists this machine's IPv4 addresses on network cards with a
// MAC (not loopback or tunnels).
func ownAddresses() []string {
	own := ownMACs()
	out := make([]string, 0, len(own))
	for ip := range own {
		out = append(out, ip)
	}
	return out
}
