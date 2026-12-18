// Package vpn serves Firewall > VPN: who is connected over VPN now and the
// history of sessions (from which public address, to which tunnel address,
// when and for how long), with user names exactly as the firewall gives them.
// All of it is evidence read from the FortiGate; nothing here changes the
// firewall or the register.
package vpn

import (
	"errors"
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
	g.Handle(http.MethodGet, "/vpn/summary", h.summary, auth.VPNView)
	g.Handle(http.MethodGet, "/vpn/sessions", h.sessions, auth.VPNView)
	g.Handle(http.MethodGet, "/vpn/sessions/export", h.export, auth.VPNView)
	g.Handle(http.MethodGet, "/vpn/person", h.person, auth.VPNView)
	g.Handle(http.MethodPost, "/vpn/read", h.readNow, auth.VPNRead)
}

// activeSQL is a session the latest reads still list. Reads run every two
// minutes; one not seen for ten is stale (the reader stopped), not connected.
const activeSQL = `(v.ended_at IS NULL AND v.last_seen_at > now() - interval '10 minutes')`

// userKey is the VPN user as an Intune or Entra ID sign-in name: lower case,
// without a DOMAIN\ prefix.
const userKey = `lower(regexp_replace(v.username, '^.*\\', ''))`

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
		to_char((SELECT min(started_at) FROM vpn_sessions) AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"') AS oldest
		FROM vpn_sessions v
		-- Every count needs an open session or one from the last 7 days (today
		-- is inside them), so the 400 days of history kept aren't scanned.
		WHERE v.started_at > now() - interval '7 days' OR v.ended_at IS NULL`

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

// readNow reads the firewall's VPN lists at once (Read now), GET only.
func (h *Handler) readNow(c *gin.Context) {
	if h.firewall == nil {
		httpx.Fail(c, httpx.NewError(http.StatusServiceUnavailable, "INTEGRATION_UNAVAILABLE", "The FortiGate reader is not running in this process."))
		return
	}
	err := h.firewall.ReadVPNNow(c)
	switch {
	case errors.Is(err, fortigate.ErrVPNTooSoon):
		httpx.Fail(c, httpx.NewError(http.StatusTooManyRequests, "SYNC_TOO_SOON", "The VPN sessions were read less than 30 seconds ago. Try again shortly."))
	case err != nil:
		httpx.Fail(c, httpx.NewError(http.StatusBadGateway, "FIREWALL_UNREACHABLE", "The FortiGate's VPN lists couldn't be read: "+err.Error()+"."))
	default:
		httpx.OK(c, http.StatusOK, h.firewall.VPNSnapshot())
	}
}
