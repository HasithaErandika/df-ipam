package allocationlite

// alertKind is how many open alerts there are of one kind, and how many of
// them opened in the last 24 hours: the monitor's breakdown of what is wrong.
type alertKind struct {
	Type   string `db:"alert_type" json:"type"`
	Count  int64  `db:"count" json:"count"`
	NewDay int64  `db:"new_day" json:"newDay"`
}

const alertKindsSQL = `SELECT alert_type, count(*) AS count, count(*) FILTER (WHERE opened_at > now() - interval '24 hours') AS new_day
	FROM alerts WHERE status <> 'closed' GROUP BY alert_type ORDER BY count(*) DESC, alert_type LIMIT 8`
