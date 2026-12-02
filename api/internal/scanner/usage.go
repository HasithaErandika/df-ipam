package scanner

import (
	"context"

	"dfipam/api/internal/platform/db"
)

// usageSQL records today's address use per segment, keeping the day's highest
// counts, and drops days older than two years. "Answering" is the same window
// the segment cards use. Days are counted in the database's time zone.
const usageSQL = `WITH now_seen AS (
	SELECT v.segment_id, count(DISTINCT v.ip) AS seen,
		count(DISTINCT v.ip) FILTER (WHERE v.ip BETWEEN s.dhcp_start AND s.dhcp_end) AS pool_used
	FROM sightings v JOIN segments s ON s.id = v.segment_id
	WHERE v.last_seen > now() - ` + db.SeenWindow + `
	GROUP BY v.segment_id
), cleared AS (
	DELETE FROM segment_usage WHERE day < current_date - interval '2 years'
)
INSERT INTO segment_usage (segment_id, day, registered, seen, pool_size, pool_used)
SELECT s.id, current_date, (SELECT count(*) FROM ip_addresses i WHERE i.segment_id = s.id), COALESCE(n.seen, 0),
	s.dhcp_end - s.dhcp_start + 1, CASE WHEN s.dhcp_start IS NULL THEN NULL ELSE COALESCE(n.pool_used, 0) END
FROM segments s LEFT JOIN now_seen n ON n.segment_id = s.id
ON CONFLICT (segment_id, day) DO UPDATE SET registered = EXCLUDED.registered,
	seen = GREATEST(segment_usage.seen, EXCLUDED.seen), pool_size = EXCLUDED.pool_size,
	pool_used = GREATEST(segment_usage.pool_used, EXCLUDED.pool_used)`

func (s *Scanner) recordUsage(ctx context.Context) error {
	_, err := s.conn.Exec(ctx, usageSQL)
	return err
}
