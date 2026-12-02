package reports

import "dfipam/api/internal/auth"

// usageReports come from segment_usage, recorded after each scan.
var usageReports = []Report{
	{Key: "address-use-history", Title: "Address use over time", Description: "Each segment's address use per day in the date range, at the day's peak: register entries, addresses answering and DHCP pool use.", Dated: true,
		Needs:   []string{auth.InventoryView},
		Columns: []string{"Day", "Segment", "Type", "Network", "Register entries", "Answering", "Pool size", "Pool in use", "Pool use %"},
		sql: `SELECT to_char(u.day, 'YYYY-MM-DD'), s.name, s.kind, s.network::text, u.registered::text, u.seen::text,
			COALESCE(u.pool_size::text, ''), COALESCE(u.pool_used::text, ''),
			COALESCE(round(100.0 * u.pool_used / NULLIF(u.pool_size, 0))::text, '')
			FROM segment_usage u JOIN segments s ON s.id = u.segment_id
			WHERE u.day >= $1::date AND u.day < $2::date + 1 AND $3::text IS NOT NULL ORDER BY u.day DESC, s.kind, s.name`},
}
