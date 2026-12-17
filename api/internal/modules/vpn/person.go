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

// deviceDTO is one of the person's devices in Intune, with where Discovery
// last saw it and DF-Atlas's decision on it.
type deviceDTO struct {
	Device     string     `db:"intune_device" json:"device"`
	Maker      string     `db:"intune_maker" json:"maker"`
	Model      string     `db:"intune_model" json:"model"`
	OS         string     `db:"intune_os" json:"os"`
	Serial     string     `db:"intune_serial" json:"serial"`
	Compliance string     `db:"intune_compliance" json:"compliance"`
	Encrypted  *bool      `db:"intune_encrypted" json:"encrypted"`
	LastSync   *time.Time `db:"intune_last_sync" json:"lastSync"`
	IP         string     `db:"ip" json:"ip"`
	MAC        *string    `db:"mac" json:"mac"`
	LastSeen   time.Time  `db:"last_seen" json:"lastSeen"`
	Segment    *string    `db:"segment" json:"segment"`
	DeviceID   *string    `db:"device_id" json:"deviceId"`
	Status     *string    `db:"status" json:"status"`
}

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

// key is the user as a sign-in name, and whether it has a domain.
func key(user string) (string, bool) {
	k := strings.ToLower(strings.TrimSpace(user))
	if i := strings.LastIndex(k, `\`); i >= 0 {
		k = k[i+1:]
	}
	return k, strings.Contains(k, "@")
}

// matchUser is personMatch for a given key ($1) and whether it has a domain ($2).
const matchUser = `(s.intune_user = $1 OR (NOT $2 AND $1 <> '' AND split_part(s.intune_user, '@', 1) = $1))`

// person is everything about one VPN user: who they are, their Intune
// devices and where each was last seen, and their VPN use.
func (h *Handler) person(c *gin.Context) {
	user := c.Query("user")
	var v validate.V
	v.Text("user", &user, 200, true, "User")
	if err := v.Err(); err != nil {
		httpx.Fail(c, err)
		return
	}
	k, hasAt := key(user)
	devices, err := db.All[deviceDTO](c, h.conn, `SELECT DISTINCT ON (s.intune_device) s.intune_device, s.intune_maker, s.intune_model, s.intune_os, s.intune_serial,
		s.intune_compliance, s.intune_encrypted, s.intune_last_sync, host(s.ip) AS ip, s.mac::text AS mac, s.last_seen, g.name AS segment,
		d.id::text AS device_id, d.status
		FROM sightings s LEFT JOIN segments g ON g.id = s.segment_id LEFT JOIN devices d ON d.mac = s.mac
		WHERE s.intune_user <> '' AND s.intune_device <> '' AND `+matchUser+` ORDER BY s.intune_device, s.last_seen DESC`, k, hasAt)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var name, dep string
	_ = h.conn.QueryRow(c, `SELECT COALESCE(max(NULLIF(s.intune_user_name, '')), ''), COALESCE(max(NULLIF(s.intune_department, '')), '')
		FROM sightings s WHERE s.intune_user <> '' AND `+matchUser, k, hasAt).Scan(&name, &dep)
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
	out := gin.H{"user": user, "personName": name, "department": dep, "account": nil, "devices": nonNil(devices), "stats": stats[0],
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
