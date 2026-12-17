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
	// Security is the security software found at the last read (antivirus,
	// endpoint protection), named.
	Security string `db:"security" json:"security"`
	Added    int    `db:"added" json:"added"`
	Removed  int    `db:"removed" json:"removed"`
	Changed  int    `db:"changed" json:"changed"`
}

const serverColumns = `SELECT i.id::text AS id, host(i.ip) AS ip, COALESCE(NULLIF(i.assigned_name, ''), NULLIF(v.hostname, ''), '') AS name, g.name AS segment,
	e.name AS environment, e.colour AS environment_colour, i.platform, COALESCE(v.hostname, '') AS hostname, COALESCE(v.device_kind, '') AS device_kind,
	CASE WHEN v.open_ports IS NULL OR cardinality(v.open_ports) = 0 THEN NULL ELSE 22 = ANY(v.open_ports) END AS ssh_open,
	CASE WHEN v.open_ports IS NULL OR cardinality(v.open_ports) = 0 THEN NULL ELSE v.open_ports && ARRAY[5985, 5986] END AS winrm_open, v.last_seen,
	w.os, w.package_count, w.read_at, COALESCE(NULLIF(u.display_name, ''), u.email) AS read_by, w.ssh_user, w.ssh_port, w.method,
	COALESCE((SELECT string_agg(DISTINCT p->>'name', ', ') FROM jsonb_array_elements(w.packages) p
		WHERE software_category(p->>'name', p->>'publisher', COALESCE(NULLIF(p->>'kind', ''), CASE WHEN w.source = 'windows' THEN 'program' ELSE 'package' END)) = 'Security and antivirus'), '') AS security,
	COALESCE(jsonb_array_length(w.changes->'added'), 0) AS added, COALESCE(jsonb_array_length(w.changes->'removed'), 0) AS removed,
	COALESCE(jsonb_array_length(w.changes->'changed'), 0) AS changed`

// serverFilter reads the Servers tab's filters: free text and read state.
// The SQL follows serversFrom, so it starts with AND.
func serverFilter(c *gin.Context) (string, []any, error) {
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
		return "", nil, httpx.Validation("state", "Choose read, never read, out of date or changed.")
	}
	return strings.Replace(w.SQL(), "WHERE", "AND", 1), w.Args, nil
}

// serverOrder puts the most recently read first, so a read just made is at
// the top, then those never read.
const serverOrder = " ORDER BY w.read_at DESC NULLS LAST, i.ip"

// servers lists readable servers.
func (h *Handler) servers(c *gin.Context) {
	where, args, err := serverFilter(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	page := httpx.ParsePage(c)
	items, total, err := db.ListPage[serverDTO](c, h.conn, serverColumns+serversFrom+where+serverOrder, "SELECT count(*)"+serversFrom+where, args, page)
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
	Category  string    `db:"category" json:"category"`
	ID        string    `db:"id" json:"id"`
	IP        string    `db:"ip" json:"ip"`
	Server    string    `db:"server" json:"server"`
	OS        string    `db:"os" json:"os"`
	ReadAt    time.Time `db:"read_at" json:"readAt"`
}

const packagesFrom = ` FROM server_software w JOIN ip_addresses i ON i.id = w.ip_address_id
	CROSS JOIN LATERAL jsonb_to_recordset(w.packages) AS r(name text, version text, publisher text, kind text)
	CROSS JOIN LATERAL (SELECT r.name, r.version, r.publisher,
		COALESCE(NULLIF(r.kind, ''), CASE WHEN w.source = 'windows' THEN 'program' ELSE 'package' END) AS kind) k
	CROSS JOIN LATERAL (SELECT k.name, k.version, k.publisher, k.kind, software_category(k.name, k.publisher, k.kind) AS category) p`

// packageFilter reads All software's filters: free text, one server,
// version, where it was found and category.
func packageFilter(c *gin.Context) (db.Where, error) {
	q := c.Query("q")
	var v validate.V
	v.Text("q", &q, 100, false, "Software")
	var w db.Where
	w.AddIf(q != "", `(p.name ILIKE ? ESCAPE '\' OR p.publisher ILIKE ? ESCAPE '\')`, db.Contains(q))
	if id := c.Query("serverId"); id != "" {
		v.UUID("serverId", id, true, "a server")
		w.Add("w.ip_address_id = ?::uuid", id)
	}
	if ver := strings.TrimSpace(c.Query("version")); ver != "" {
		w.Add(`p.version ILIKE ? ESCAPE '\'`, db.Contains(ver))
	}
	if k := c.Query("kind"); k != "" {
		v.OneOf("kind", k, []string{"package", "program", "snap", "flatpak", "manual", "role"}, "Kind")
		w.Add("p.kind = ?", k)
	}
	if cat := strings.TrimSpace(c.Query("category")); cat != "" {
		v.Text("category", &cat, 60, false, "Category")
		w.Add("p.category = ?", cat)
	}
	return w, v.Err()
}

const packageColumns = `SELECT p.name, COALESCE(p.version, '') AS version, COALESCE(p.publisher, '') AS publisher, p.kind, p.category,
	i.id::text AS id, host(i.ip) AS ip, i.assigned_name AS server, w.os, w.read_at`

const packageOrder = " ORDER BY lower(p.name), p.version, i.ip"

// packages lists every item read on every server, or, with q, finds one: which
// servers have OpenSSL, and which version.
func (h *Handler) packages(c *gin.Context) {
	w, err := packageFilter(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	page := httpx.ParsePage(c)
	items, total, err := db.ListPage[packageDTO](c, h.conn, packageColumns+packagesFrom+w.SQL()+packageOrder,
		"SELECT count(*)"+packagesFrom+w.SQL(), w.Args, page)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.List(c, items, page, total)
}
