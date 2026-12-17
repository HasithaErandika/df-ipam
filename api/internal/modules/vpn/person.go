package vpn

import (
	"net/http"
	"strings"
	"time"

	"dfipam/api/internal/platform/db"
	"dfipam/api/internal/platform/httpx"
	"dfipam/api/internal/validate"

	"github.com/gin-gonic/gin"
)

type addressDTO struct {
	IP       string    `db:"ip" json:"ip"`
	Sessions int64     `db:"sessions" json:"sessions"`
	LastAt   time.Time `db:"last_at" json:"lastAt"`
}

type statsDTO struct {
	Sessions30d   int64      `db:"sessions_30d" json:"sessions30d"`
	Hours30d      float64    `db:"hours_30d" json:"hours30d"`
	Addresses30d  int64      `db:"addresses_30d" json:"addresses30d"`
	LastConnected *time.Time `db:"last_connected" json:"lastConnected"`
	FirstSeen     *time.Time `db:"first_seen" json:"firstSeen"`
}

type accountDTO struct {
	Email       string     `db:"email" json:"email"`
	DisplayName string     `db:"display_name" json:"displayName"`
	Active      bool       `db:"is_active" json:"active"`
	LastLoginAt *time.Time `db:"last_login_at" json:"lastLoginAt"`
}

// key is the user as a sign-in name: lower case, without a DOMAIN\ prefix.
func key(user string) string {
	k := strings.ToLower(strings.TrimSpace(user))
	if i := strings.LastIndex(k, `\`); i >= 0 {
		k = k[i+1:]
	}
	return k
}

// person is one VPN user's use, as the firewall reported it: their sessions,
// time connected and the public addresses they came from.
func (h *Handler) person(c *gin.Context) {
	user := c.Query("user")
	var v validate.V
	v.Text("user", &user, 200, true, "User")
	if err := v.Err(); err != nil {
		httpx.Fail(c, err)
		return
	}
	k := key(user)
	accounts, err := db.All[accountDTO](c, h.conn, `SELECT email, display_name, is_active, last_login_at FROM users WHERE lower(email) = $1 LIMIT 1`, k)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	stats, err := db.All[statsDTO](c, h.conn, `SELECT count(*) FILTER (WHERE v.started_at > now() - interval '30 days') AS sessions_30d,
		COALESCE(round((sum(extract(epoch FROM COALESCE(v.ended_at, v.last_seen_at) - v.started_at)) FILTER (WHERE v.started_at > now() - interval '30 days') / 3600)::numeric, 1), 0)::float8 AS hours_30d,
		count(DISTINCT v.remote_ip) FILTER (WHERE v.started_at > now() - interval '30 days') AS addresses_30d,
		max(v.started_at) AS last_connected, min(v.started_at) AS first_seen
		FROM vpn_sessions v WHERE lower(v.username) = lower($1)`, user)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	recent, err := db.All[sessionDTO](c, h.conn, sessionColumns+sessionFrom+` WHERE lower(v.username) = lower($1) ORDER BY v.started_at DESC LIMIT 25`, user)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	addresses, err := db.All[addressDTO](c, h.conn, `SELECT host(v.remote_ip) AS ip, count(*) AS sessions, max(v.started_at) AS last_at FROM vpn_sessions v
		WHERE lower(v.username) = lower($1) AND v.remote_ip IS NOT NULL AND v.started_at > now() - interval '30 days'
		GROUP BY v.remote_ip ORDER BY count(*) DESC, max(v.started_at) DESC LIMIT 10`, user)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	out := gin.H{"user": user, "account": nil, "stats": stats[0],
		"recent": nonNil(recent), "addresses": nonNil(addresses)}
	if len(accounts) > 0 {
		out["account"] = accounts[0]
	}
	httpx.OK(c, http.StatusOK, out)
}

func nonNil[T any](list []T) []T {
	if list == nil {
		return []T{}
	}
	return list
}
