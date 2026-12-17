package vpn

import (
	"strconv"
	"strings"
	"time"

	"dfipam/api/internal/audit"
	"dfipam/api/internal/auth"
	"dfipam/api/internal/platform/db"
	"dfipam/api/internal/platform/httpx"
	"dfipam/api/internal/platform/tabular"
	"dfipam/api/internal/validate"

	"github.com/gin-gonic/gin"
)

type sessionDTO struct {
	ID         string     `db:"id" json:"id"`
	User       string     `db:"username" json:"user"`
	Kind       string     `db:"kind" json:"kind"`
	Tunnel     string     `db:"tunnel" json:"tunnel"`
	From       *string    `db:"remote_ip" json:"from"`
	TunnelIP   *string    `db:"tunnel_ip" json:"tunnelIp"`
	StartedAt  time.Time  `db:"started_at" json:"startedAt"`
	LastSeenAt time.Time  `db:"last_seen_at" json:"lastSeenAt"`
	EndedAt    *time.Time `db:"ended_at" json:"endedAt"`
	Active     bool       `db:"active" json:"active"`
	Seconds    int64      `db:"seconds" json:"seconds"`
	BytesIn    int64      `db:"bytes_in" json:"bytesIn"`
	BytesOut   int64      `db:"bytes_out" json:"bytesOut"`
	// Who it is, from Microsoft Intune and Entra ID, and DF-Atlas.
	PersonName string  `db:"person_name" json:"personName"`
	Department string  `db:"department" json:"department"`
	Devices    int64   `db:"devices" json:"devices"`
	Compliant  *bool   `db:"compliant" json:"compliant"`
	Account    *string `db:"account" json:"account"`
	Segment    *string `db:"segment" json:"segment"`
}

// sessionFrom joins each session to its person's Intune devices (by sign-in
// name), their DF-Atlas account and the VPN segment holding its address.
const sessionFrom = ` FROM vpn_sessions v
	LEFT JOIN LATERAL (SELECT max(NULLIF(s.intune_user_name, '')) AS name, max(NULLIF(s.intune_department, '')) AS dep,
		count(DISTINCT NULLIF(s.intune_device, '')) AS devices, bool_and(s.intune_compliance = 'compliant') AS compliant
		FROM sightings s WHERE s.intune_user <> '' AND ` + personMatch + `) p ON true
	LEFT JOIN LATERAL (SELECT email, display_name FROM users WHERE lower(email) = ` + userKey + ` ORDER BY is_active DESC, last_login_at DESC NULLS LAST LIMIT 1) u ON true
	LEFT JOIN segments g ON v.tunnel_ip <<= g.network`

const sessionColumns = `SELECT v.id::text AS id, v.username, v.kind, v.tunnel, host(v.remote_ip) AS remote_ip, host(v.tunnel_ip) AS tunnel_ip,
	v.started_at, v.last_seen_at, v.ended_at, ` + activeSQL + ` AS active,
	GREATEST(0, extract(epoch FROM CASE WHEN ` + activeSQL + ` THEN now() ELSE COALESCE(v.ended_at, v.last_seen_at) END - v.started_at))::bigint AS seconds,
	v.bytes_in, v.bytes_out, COALESCE(p.name, NULLIF(u.display_name, ''), '') AS person_name, COALESCE(p.dep, '') AS department,
	COALESCE(p.devices, 0) AS devices, p.compliant, u.email AS account, g.name AS segment`

// filter reads the list's filters: free text (user, name, either address,
// tunnel), status, kind, one person, and a date range in Sri Lanka time.
func filter(c *gin.Context) (db.Where, error) {
	var w db.Where
	var v validate.V
	if q := strings.TrimSpace(c.Query("q")); q != "" {
		w.Add(`(v.username ILIKE ? ESCAPE '\' OR host(v.remote_ip) ILIKE ? ESCAPE '\' OR host(v.tunnel_ip) ILIKE ? ESCAPE '\'
			OR v.tunnel ILIKE ? ESCAPE '\' OR p.name ILIKE ? ESCAPE '\' OR p.dep ILIKE ? ESCAPE '\')`, db.Contains(q))
	}
	if u := strings.TrimSpace(c.Query("user")); u != "" {
		w.Add("lower(v.username) = lower(?)", u)
	}
	switch c.Query("status") {
	case "active":
		w.Raw(activeSQL)
	case "ended":
		w.Raw("NOT " + activeSQL)
	case "", "all":
	default:
		v.Add("status", "Choose connected, ended or all.")
	}
	if k := c.Query("kind"); k != "" {
		v.OneOf("kind", k, []string{"ssl", "ipsec"}, "VPN kind")
		w.Add("v.kind = ?", k)
	}
	from, to := c.Query("from"), c.Query("to")
	v.Date("from", &from, false, "From")
	v.Date("to", &to, false, "To")
	w.AddIf(from != "", "COALESCE(v.ended_at, now()) >= (?::date AT TIME ZONE 'Asia/Colombo')", from)
	w.AddIf(to != "", "v.started_at < ((?::date + 1) AT TIME ZONE 'Asia/Colombo')", to)
	return w, v.Err()
}

// sessions lists sessions, connected ones first, then the newest.
func (h *Handler) sessions(c *gin.Context) {
	w, err := filter(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	page := httpx.ParsePage(c)
	items, total, err := db.ListPage[sessionDTO](c, h.conn, sessionColumns+sessionFrom+w.SQL()+" ORDER BY "+activeSQL+" DESC, v.started_at DESC, v.id",
		"SELECT count(*)"+sessionFrom+w.SQL(), w.Args, page)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.List(c, items, page, total)
}

const maxExport = 50_000

// export downloads the filtered history, newest first.
func (h *Handler) export(c *gin.Context) {
	format := c.DefaultQuery("format", "csv")
	if _, ok := tabular.Formats[format]; !ok {
		httpx.Fail(c, httpx.Validation("format", "Choose CSV, text or Excel."))
		return
	}
	w, err := filter(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	items, err := db.All[sessionDTO](c, h.conn, sessionColumns+sessionFrom+w.SQL()+" ORDER BY v.started_at DESC LIMIT "+strconv.Itoa(maxExport), w.Args...)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	out, err := tabular.NewWriter(format, "VPN sessions", []string{"user", "name", "department", "vpn", "tunnel", "from", "tunnelAddress",
		"connected", "disconnected", "minutes", "bytesIn", "bytesOut", "intuneDevices"})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	for _, s := range items {
		ended := "connected"
		if !s.Active {
			ended = s.LastSeenAt.Format(time.RFC3339)
		}
		_ = out.Write([]string{s.User, s.PersonName, s.Department, s.Kind, s.Tunnel, deref(s.From), deref(s.TunnelIP), s.StartedAt.Format(time.RFC3339), ended,
			strconv.FormatInt(s.Seconds/60, 10), strconv.FormatInt(s.BytesIn, 10), strconv.FormatInt(s.BytesOut, 10), strconv.FormatInt(s.Devices, 10)})
	}
	data, err := out.Bytes()
	if err == nil {
		err = audit.Export(c, h.conn, auth.Current(c).UserID, "vpn_sessions", format, c.Request.URL.Query())
	}
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="vpn-sessions.`+format+`"`)
	c.Header("Cache-Control", "no-store")
	c.Data(200, tabular.Formats[format], data)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
