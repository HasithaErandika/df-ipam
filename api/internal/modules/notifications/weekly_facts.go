package notifications

import (
	"context"
	"time"

	"dfipam/api/internal/platform/db"
)

// weekFacts is what the weekly summary reports about the last seven days.
type weekFacts struct {
	NewDevices   int `db:"new_devices"`
	AutoApproved int `db:"auto_approved"`
	PeopleDecide int `db:"people_decided"`
	Pending      int `db:"pending"`
	OldPending   int `db:"old_pending"`
	Deactivated  int `db:"deactivated"`
	Alerts       []alertCount
	Pools        []poolWeek
	Renewals     []contract
}

type alertCount struct {
	Type  string `db:"alert_type"`
	Count int    `db:"n"`
	Open  int    `db:"open"`
}

// poolWeek is one DHCP pool's highest use this week and the week before.
type poolWeek struct {
	ID   string `db:"id"`
	Name string `db:"name"`
	Size int64  `db:"pool_size"`
	Peak int64  `db:"peak"`
	Last *int64 `db:"last_peak"`
}

const weekCountsSQL = `SELECT
	(SELECT count(*) FROM devices WHERE first_seen > now() - interval '7 days') AS new_devices,
	(SELECT count(*) FROM audit_logs WHERE occurred_at > now() - interval '7 days' AND object_type = 'device'
		AND action = 'approved' AND actor_type = 'system') AS auto_approved,
	(SELECT count(*) FROM audit_logs WHERE occurred_at > now() - interval '7 days' AND object_type = 'device'
		AND action IN ('approved', 'rejected') AND actor_type = 'user') AS people_decided,
	(SELECT count(*) FROM devices WHERE status = 'pending') AS pending,
	(SELECT count(*) FROM devices WHERE status = 'pending' AND first_seen < now() - interval '7 days') AS old_pending,
	(SELECT count(*) FROM audit_logs WHERE occurred_at > now() - interval '7 days' AND object_type = 'user'
		AND actor_type = 'system' AND new_values->>'isActive' = 'false') AS deactivated`

// poolsSQL lists DHCP pools by their highest use this week, fullest first.
const poolsSQL = `SELECT s.id::text AS id, s.name, max(u.pool_size) AS pool_size,
	max(u.pool_used) FILTER (WHERE u.day > current_date - 7) AS peak,
	max(u.pool_used) FILTER (WHERE u.day <= current_date - 7) AS last_peak
	FROM segment_usage u JOIN segments s ON s.id = u.segment_id
	WHERE u.day > current_date - 14 AND u.pool_size > 0
	GROUP BY s.id, s.name HAVING max(u.pool_used) FILTER (WHERE u.day > current_date - 7) IS NOT NULL
	ORDER BY max(u.pool_used) FILTER (WHERE u.day > current_date - 7)::float / max(u.pool_size) DESC, s.name LIMIT 10`

func readWeek(ctx context.Context, conn db.Conn) (weekFacts, error) {
	var w weekFacts
	if err := conn.QueryRow(ctx, weekCountsSQL).Scan(&w.NewDevices, &w.AutoApproved, &w.PeopleDecide, &w.Pending, &w.OldPending, &w.Deactivated); err != nil {
		return w, err
	}
	var err error
	if w.Alerts, err = db.All[alertCount](ctx, conn, `SELECT alert_type, count(*) AS n, count(*) FILTER (WHERE status <> 'closed') AS open
		FROM alerts WHERE opened_at > now() - interval '7 days' GROUP BY alert_type ORDER BY n DESC, alert_type`); err != nil {
		return w, err
	}
	if w.Pools, err = db.All[poolWeek](ctx, conn, poolsSQL); err != nil {
		return w, err
	}
	w.Renewals, err = db.All[contract](ctx, conn, `SELECT id::text AS id, code, name, contract_end, officer_id::text AS officer_id
		FROM network_links WHERE archived_at IS NULL AND status <> 'terminated'
		AND contract_end BETWEEN `+today+` AND `+today+` + 60 ORDER BY contract_end, code`)
	return w, err
}

// weekStart is the Monday of t's week, as a date.
func weekStart(t time.Time) string {
	return t.AddDate(0, 0, -((int(t.Weekday()) + 6) % 7)).Format(time.DateOnly)
}
