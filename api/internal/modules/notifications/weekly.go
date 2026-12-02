package notifications

import (
	"context"
	"time"

	"dfipam/api/internal/auth"
	"dfipam/api/internal/notify"
	"dfipam/api/internal/platform/db"
)

// weeklySummary sends the weekly summary once a week, on Monday after the
// summary hour (Sri Lanka time), to the team mailbox and to each active person
// whose role can export reports, unless they switched it off. Claiming the week
// in settings first means a restart or a second process never sends it twice.
func (o *Outbox) weeklySummary(ctx context.Context, cfg config) error {
	now := time.Now().In(sriLanka)
	if now.Weekday() != time.Monday || now.Hour() < cfg.SummaryHour {
		return nil
	}
	tag, err := o.conn.Exec(ctx, `INSERT INTO settings (key, value) VALUES ('email.weekly_sent_on', to_jsonb($1::text))
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now() WHERE settings.value <> EXCLUDED.value`, weekStart(now))
	if err != nil || tag.RowsAffected() == 0 {
		return err
	}
	w, err := readWeek(ctx, o.conn)
	if err != nil {
		return err
	}
	readers, err := db.All[reader](ctx, o.conn, `SELECT u.id::text AS id, u.email, u.role, r.full_access, r.permissions
		FROM users u JOIN roles r ON r.key = u.role
		LEFT JOIN notification_preferences p ON p.user_id = u.id AND p.kind = 'weekly_summary'
		WHERE u.is_active AND COALESCE(p.email, true) AND (r.full_access OR $1 = ANY(r.permissions)) ORDER BY u.email`, auth.ReportsExport)
	if err != nil {
		return err
	}
	b := weekly{w: w, day: now}
	if cfg.Team != "" {
		if e, ok := b.build(nil); ok {
			o.sendWeekly(ctx, e, cfg.Team)
		}
	}
	for _, r := range readers {
		if e, ok := b.build(auth.NewPrincipal(r.ID, r.Email, r.Role, r.Permissions, r.FullAccess)); ok {
			o.sendWeekly(ctx, e, r.Email)
		}
	}
	return nil
}

func (o *Outbox) sendWeekly(ctx context.Context, e notify.Email, to string) {
	if err := o.deliver(ctx, e, to); err != nil {
		o.logFailure(ctx, "weekly summary", err)
	}
}
