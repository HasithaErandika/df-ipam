package software

import (
	"net/http"
	"strings"
	"time"

	"dfipam/api/internal/platform/db"
	"dfipam/api/internal/platform/httpx"
	"dfipam/api/internal/validate"

	"github.com/gin-gonic/gin"
)

// staleDays is when a read is old enough to read again.
const staleDays = 30

// serversFrom is every server that can be read: Server entries, and entries
// on server or cloud networks, with the last read and the scanner's latest
// evidence at the address.
const serversFrom = ` FROM ip_addresses i JOIN segments g ON g.id = i.segment_id
	LEFT JOIN environments e ON e.id = i.environment_id
	LEFT JOIN server_software w ON w.ip_address_id = i.id
	LEFT JOIN users u ON u.id = w.read_by
	LEFT JOIN LATERAL (SELECT hostname, device_kind, os_hint, open_ports, last_seen FROM sightings WHERE ip = i.ip ORDER BY last_seen DESC LIMIT 1) v ON true
	WHERE (i.ip_type = 'server' OR g.kind IN ('server', 'cloud'))`

type serverDTO struct {
	ID           string     `db:"id" json:"id"`
	IP           string     `db:"ip" json:"ip"`
	Name         string     `db:"name" json:"name"`
	Segment      string     `db:"segment" json:"segment"`
	Environment  *string    `db:"environment" json:"environment"`
	EnvColour    *string    `db:"environment_colour" json:"environmentColour"`
	Platform     string     `db:"platform" json:"platform"`
	Hostname     string     `db:"hostname" json:"hostname"`
	Kind         string     `db:"device_kind" json:"deviceKind"`
	SSHOpen      *bool      `db:"ssh_open" json:"sshOpen"`
	WinRMOpen    *bool      `db:"winrm_open" json:"winrmOpen"`
	LastSeen     *time.Time `db:"last_seen" json:"lastSeen"`
	OS           *string    `db:"os" json:"os"`
	PackageCount *int       `db:"package_count" json:"packageCount"`
	ReadAt       *time.Time `db:"read_at" json:"readAt"`
	ReadBy       *string    `db:"read_by" json:"readBy"`
	SSHUser      *string    `db:"ssh_user" json:"sshUser"`
	SSHPort      *int       `db:"ssh_port" json:"sshPort"`
	Method       *string    `db:"method" json:"method"`
	Added        int        `db:"added" json:"added"`
	Removed      int        `db:"removed" json:"removed"`
	Changed      int        `db:"changed" json:"changed"`
}

const serverColumns = `SELECT i.id::text AS id, host(i.ip) AS ip, COALESCE(NULLIF(i.assigned_name, ''), NULLIF(v.hostname, ''), '') AS name, g.name AS segment,
	e.name AS environment, e.colour AS environment_colour, i.platform, COALESCE(v.hostname, '') AS hostname, COALESCE(v.device_kind, '') AS device_kind,
	CASE WHEN v.open_ports IS NULL OR cardinality(v.open_ports) = 0 THEN NULL ELSE 22 = ANY(v.open_ports) END AS ssh_open,
	CASE WHEN v.open_ports IS NULL OR cardinality(v.open_ports) = 0 THEN NULL ELSE v.open_ports && ARRAY[5985, 5986] END AS winrm_open, v.last_seen,
	w.os, w.package_count, w.read_at, COALESCE(NULLIF(u.display_name, ''), u.email) AS read_by, w.ssh_user, w.ssh_port, w.method,
	COALESCE(jsonb_array_length(w.changes->'added'), 0) AS added, COALESCE(jsonb_array_length(w.changes->'removed'), 0) AS removed,
	COALESCE(jsonb_array_length(w.changes->'changed'), 0) AS changed`

// servers lists readable servers: never read first, then the oldest reads.
func (h *Handler) servers(c *gin.Context) {
	var w db.Where
	if q := strings.TrimSpace(c.Query("q")); q != "" {
		w.Add(`(host(i.ip) ILIKE ? ESCAPE '\' OR i.assigned_name ILIKE ? ESCAPE '\' OR v.hostname ILIKE ? ESCAPE '\' OR w.os ILIKE ? ESCAPE '\' OR g.name ILIKE ? ESCAPE '\')`, db.Contains(q))
	}
	switch c.Query("state") {
	case "read":
		w.Raw("w.read_at IS NOT NULL")
	case "unread":
		w.Raw("w.read_at IS NULL")
	case "stale":
		w.Raw("w.read_at < now() - interval '30 days'")
	case "changed":
		w.Raw("(jsonb_array_length(w.changes->'added') + jsonb_array_length(w.changes->'removed') + jsonb_array_length(w.changes->'changed')) > 0")
	case "":
	default:
		httpx.Fail(c, httpx.Validation("state", "Choose read, never read, out of date or changed."))
		return
	}
	where := strings.Replace(w.SQL(), "WHERE", "AND", 1)
	page := httpx.ParsePage(c)
	items, total, err := db.ListPage[serverDTO](c, h.conn, serverColumns+serversFrom+where+" ORDER BY w.read_at ASC NULLS FIRST, i.ip",
		"SELECT count(*)"+serversFrom+where, w.Args, page)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.List(c, items, page, total)
}

type summaryDTO struct {
	Servers  int64      `db:"servers" json:"servers"`
	Read     int64      `db:"read" json:"read"`
	Stale    int64      `db:"stale" json:"stale"`
	Changed  int64      `db:"changed" json:"changed"`
	Packages int64      `db:"packages" json:"packages"`
	LastRead *time.Time `db:"last_read" json:"lastRead"`
}

// summary counts servers read, never read and out of date.
func (h *Handler) summary(c *gin.Context) {
	rows, err := db.All[summaryDTO](c, h.conn, `SELECT count(*) AS servers, count(w.read_at) AS read,
		count(*) FILTER (WHERE w.read_at < now() - interval '30 days') AS stale,
		count(*) FILTER (WHERE (COALESCE(jsonb_array_length(w.changes->'added'), 0) + COALESCE(jsonb_array_length(w.changes->'removed'), 0)
			+ COALESCE(jsonb_array_length(w.changes->'changed'), 0)) > 0) AS changed,
		COALESCE(sum(w.package_count), 0) AS packages, max(w.read_at) AS last_read`+serversFrom)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, rows[0])
}

type packageDTO struct {
	Name      string    `db:"name" json:"name"`
	Version   string    `db:"version" json:"version"`
	Publisher string    `db:"publisher" json:"publisher"`
	Kind      string    `db:"kind" json:"kind"`
	ID        string    `db:"id" json:"id"`
	IP        string    `db:"ip" json:"ip"`
	Server    string    `db:"server" json:"server"`
	OS        string    `db:"os" json:"os"`
	ReadAt    time.Time `db:"read_at" json:"readAt"`
}

const packagesFrom = ` FROM server_software w JOIN ip_addresses i ON i.id = w.ip_address_id
	CROSS JOIN LATERAL jsonb_to_recordset(w.packages) AS p(name text, version text, publisher text, kind text)`

// packages finds a package on every server that has it: which servers have
// OpenSSL, and which version.
func (h *Handler) packages(c *gin.Context) {
	q := c.Query("q")
	var v validate.V
	v.Text("q", &q, 100, true, "Package")
	if len([]rune(q)) < 2 {
		v.Add("q", "Type at least 2 characters of a package name.")
	}
	if err := v.Err(); err != nil {
		httpx.Fail(c, err)
		return
	}
	var w db.Where
	w.Add(`(p.name ILIKE ? ESCAPE '\' OR p.publisher ILIKE ? ESCAPE '\')`, db.Contains(q))
	if ver := strings.TrimSpace(c.Query("version")); ver != "" {
		w.Add(`p.version ILIKE ? ESCAPE '\'`, db.Contains(ver))
	}
	if k := c.Query("kind"); k != "" {
		v.OneOf("kind", k, []string{"package", "program", "snap", "flatpak", "manual", "role"}, "Kind")
		w.Add("p.kind = ?", k)
	}
	if err := v.Err(); err != nil {
		httpx.Fail(c, err)
		return
	}
	page := httpx.ParsePage(c)
	items, total, err := db.ListPage[packageDTO](c, h.conn, `SELECT p.name, COALESCE(p.version, '') AS version, COALESCE(p.publisher, '') AS publisher, COALESCE(p.kind, '') AS kind,
		i.id::text AS id, host(i.ip) AS ip, i.assigned_name AS server, w.os, w.read_at`+packagesFrom+w.SQL()+" ORDER BY lower(p.name), p.version, i.ip",
		"SELECT count(*)"+packagesFrom+w.SQL(), w.Args, page)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.List(c, items, page, total)
}
