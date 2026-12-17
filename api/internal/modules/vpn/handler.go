// Package vpn serves Firewall > VPN: who is connected over VPN now and the
// history of sessions (from which public address, to which tunnel address,
// when and for how long), each person joined to their Microsoft Intune devices
// and DF-Atlas account. All of it is evidence read from the FortiGate; nothing
// here changes the firewall or the register.
package vpn

import (
	"net/http"

	"dfipam/api/internal/auth"
	"dfipam/api/internal/integrations/fortigate"
	"dfipam/api/internal/platform/db"
	"dfipam/api/internal/platform/httpx"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	conn     db.Conn
	firewall *fortigate.Syncer
}

func New(conn db.Conn, firewall *fortigate.Syncer) *Handler {
	return &Handler{conn: conn, firewall: firewall}
}

func (h *Handler) Register(g *auth.Guard) {
	g.Handle(http.MethodGet, "/vpn/summary", h.summary, auth.InventoryView)
	g.Handle(http.MethodGet, "/vpn/sessions", h.sessions, auth.InventoryView)
	g.Handle(http.MethodGet, "/vpn/sessions/export", h.export, auth.InventoryView)
	g.Handle(http.MethodGet, "/vpn/person", h.person, auth.InventoryView)
}

// activeSQL is a session the latest reads still list. Reads run every two
// minutes; one not seen for ten is stale (the reader stopped), not connected.
const activeSQL = `(v.ended_at IS NULL AND v.last_seen_at > now() - interval '10 minutes')`

// userKey is the VPN user as an Intune or Entra ID sign-in name: lower case,
// without a DOMAIN\ prefix.
const userKey = `lower(regexp_replace(v.username, '^.*\\', ''))`

// personMatch matches a sighting's Intune user to the VPN user: the same sign-in
// name, or the part before @ when the VPN account has no domain.
const personMatch = `(s.intune_user = ` + userKey + ` OR (position('@' in v.username) = 0 AND v.username <> '' AND split_part(s.intune_user, '@', 1) = ` + userKey + `))`

type summaryDTO struct {
	Active        int64               `db:"active" json:"active"`
	ActiveSSL     int64               `db:"active_ssl" json:"activeSsl"`
	ActiveIPsec   int64               `db:"active_ipsec" json:"activeIpsec"`
	PeopleToday   int64               `db:"people_today" json:"peopleToday"`
	SessionsToday int64               `db:"sessions_today" json:"sessionsToday"`
	People7d      int64               `db:"people_7d" json:"people7d"`
	Sessions7d    int64               `db:"sessions_7d" json:"sessions7d"`
	AvgMinutes7d  float64             `db:"avg_minutes_7d" json:"avgMinutes7d"`
	Oldest        *string             `db:"oldest" json:"oldest"`
	Reader        fortigate.VPNStatus `db:"-" json:"reader"`
	Every         int                 `db:"-" json:"everyMinutes"`
}

// summarySQL counts who is connected now, today (Sri Lanka time) and this week.
const summarySQL = `SELECT
		count(*) FILTER (WHERE ` + activeSQL + `) AS active,
		count(*) FILTER (WHERE ` + activeSQL + ` AND v.kind = 'ssl') AS active_ssl,
		count(*) FILTER (WHERE ` + activeSQL + ` AND v.kind = 'ipsec') AS active_ipsec,
		count(DISTINCT lower(v.username)) FILTER (WHERE v.started_at >= date_trunc('day', now() AT TIME ZONE 'Asia/Colombo') AT TIME ZONE 'Asia/Colombo'
			OR ` + activeSQL + `) AS people_today,
		count(*) FILTER (WHERE v.started_at >= date_trunc('day', now() AT TIME ZONE 'Asia/Colombo') AT TIME ZONE 'Asia/Colombo') AS sessions_today,
		count(DISTINCT lower(v.username)) FILTER (WHERE v.started_at > now() - interval '7 days') AS people_7d,
		count(*) FILTER (WHERE v.started_at > now() - interval '7 days') AS sessions_7d,
		COALESCE(round(avg(extract(epoch FROM COALESCE(v.ended_at, v.last_seen_at) - v.started_at) / 60)
			FILTER (WHERE v.started_at > now() - interval '7 days' AND v.ended_at IS NOT NULL)::numeric, 1), 0)::float8 AS avg_minutes_7d,
		to_char(min(v.started_at) AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"') AS oldest
		FROM vpn_sessions v`

// summary counts who is connected now, today (Sri Lanka time) and this week.
func (h *Handler) summary(c *gin.Context) {
	rows, err := db.All[summaryDTO](c, h.conn, summarySQL)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	out := rows[0]
	out.Every = int(fortigate.VPNEvery.Minutes())
	if h.firewall != nil {
		out.Reader = h.firewall.VPNSnapshot()
	}
	httpx.OK(c, http.StatusOK, out)
}
