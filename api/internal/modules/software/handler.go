// Package software reads a registered server's installed software over SSH,
// when a person asks and types a username and password for that one read.
// The credentials are never stored, logged or returned; the server's SSH host
// key is kept so a later read refuses another machine at the address.
package software

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/netip"
	"time"

	"dfipam/api/internal/audit"
	"dfipam/api/internal/auth"
	"dfipam/api/internal/integrations/sshinv"
	"dfipam/api/internal/platform/db"
	"dfipam/api/internal/platform/httpx"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// Handler serves Servers > a server > Software.
type Handler struct {
	conn  db.Conn
	slots chan struct{} // reads at once, across everyone
}

func New(conn db.Conn) *Handler { return &Handler{conn: conn, slots: make(chan struct{}, 4)} }

func (h *Handler) Register(g *auth.Guard) {
	g.Handle(http.MethodGet, "/ip-addresses/:id/software", h.get, auth.InventoryView)
	g.Handle(http.MethodPost, "/ip-addresses/:id/software", h.read, auth.InventoryEdit)
	g.Handle(http.MethodGet, "/software/summary", h.summary, auth.InventoryView)
	g.Handle(http.MethodGet, "/software/servers", h.servers, auth.InventoryView)
	g.Handle(http.MethodGet, "/software/packages", h.packages, auth.InventoryView)
	g.Handle(http.MethodGet, "/software/categories", h.categories, auth.InventoryView)
	g.Handle(http.MethodGet, "/software/packages/export", h.exportPackages, auth.InventoryView)
	g.Handle(http.MethodGet, "/software/servers/export", h.exportServers, auth.InventoryView)
}

type dto struct {
	OS           string          `db:"os" json:"os"`
	Source       string          `db:"source" json:"source"`
	Packages     json.RawMessage `db:"packages" json:"packages"`
	PackageCount int             `db:"package_count" json:"packageCount"`
	SSHUser      string          `db:"ssh_user" json:"sshUser"`
	SSHPort      int             `db:"ssh_port" json:"sshPort"`
	Method       string          `db:"method" json:"method"`
	HostKey      string          `db:"ssh_host_key" json:"hostKey"`
	ReadAt       time.Time       `db:"read_at" json:"readAt"`
	ReadBy       string          `db:"read_by" json:"readBy"`
	Facts        json.RawMessage `db:"facts" json:"facts"`
	Changes      json.RawMessage `db:"changes" json:"changes"`
}

// itemKind is an item's kind, for reads made before kinds were recorded.
const itemKind = `COALESCE(NULLIF(p->>'kind', ''), CASE WHEN w.source = 'windows' THEN 'program' ELSE 'package' END)`

// categorised is a read's items, each with its category (software_category,
// migration 000043), in the order they were read.
const categorised = `(SELECT COALESCE(jsonb_agg(p || jsonb_build_object('kind', ` + itemKind + `,
	'category', software_category(p->>'name', p->>'publisher', ` + itemKind + `)) ORDER BY n), '[]'::jsonb)
	FROM jsonb_array_elements(w.packages) WITH ORDINALITY AS e(p, n))`

const selectSQL = `SELECT w.os, w.source, ` + categorised + ` AS packages, w.package_count, w.ssh_user, w.ssh_port, w.method, w.ssh_host_key, w.read_at, w.facts, w.changes,
	COALESCE(NULLIF(u.display_name, ''), u.email, '') AS read_by
	FROM server_software w LEFT JOIN users u ON u.id = w.read_by WHERE w.ip_address_id = $1::uuid`

// get returns the last read, or null when there is none.
func (h *Handler) get(c *gin.Context) {
	id, ok := httpx.PathID(c)
	if !ok {
		return
	}
	if _, err := h.target(c, id); err != nil {
		httpx.Fail(c, err)
		return
	}
	rows, err := db.All[dto](c, h.conn, selectSQL, id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if len(rows) == 0 {
		httpx.OK(c, http.StatusOK, nil)
		return
	}
	httpx.OK(c, http.StatusOK, rows[0])
}

// target is the entry's address and the host key trusted before. Only
// servers are read: a server type, or an address on a server or cloud network.
type target struct {
	ip              netip.Addr
	hostKey, method string
}

var errNotServer = httpx.NewError(http.StatusUnprocessableEntity, "NOT_A_SERVER", "Software is read only from servers: entries of type Server, or on a server or cloud network.")

func (h *Handler) target(c *gin.Context, id string) (target, error) {
	var ip, key, method string
	var server bool
	err := h.conn.QueryRow(c, `SELECT host(i.ip), i.ip_type = 'server' OR s.kind IN ('server', 'cloud'), COALESCE(w.ssh_host_key, ''), COALESCE(w.method, '')
		FROM ip_addresses i JOIN segments s ON s.id = i.segment_id LEFT JOIN server_software w ON w.ip_address_id = i.id
		WHERE i.id = $1::uuid`, id).Scan(&ip, &server, &key, &method)
	if errors.Is(err, pgx.ErrNoRows) {
		return target{}, httpx.ErrNotFound
	}
	if err != nil {
		return target{}, err
	}
	if !server {
		return target{}, errNotServer
	}
	addr, err := netip.ParseAddr(ip)
	return target{ip: addr, hostKey: key, method: method}, err
}

// save records a read and its audit row in one transaction, with what
// changed since the read before. The packages are counted in the audit row,
// not copied.
func (h *Handler) save(c *gin.Context, id string, in input, inv sshinv.Inventory) error {
	return db.InTx(c, h.conn, func(tx pgx.Tx) error {
		changes, err := h.compare(c, tx, id, inv.Packages)
		if err != nil {
			return err
		}
		packages, _ := json.Marshal(inv.Packages)
		facts := []byte("{}")
		if inv.Facts != nil {
			facts, _ = json.Marshal(inv.Facts)
		}
		diff := []byte("{}") // the first read has nothing to compare with
		if changes != nil {
			diff, _ = json.Marshal(changes)
		}
		if _, err := tx.Exec(c, `INSERT INTO server_software (ip_address_id, os, source, packages, package_count, ssh_user, ssh_port, ssh_host_key, read_at, read_by, facts, changes, method)
			VALUES ($1::uuid, $2, $3, $4::jsonb, $5, $6, $7, $8, now(), $9::uuid, $10::jsonb, $11::jsonb, $12)
			ON CONFLICT (ip_address_id) DO UPDATE SET os = EXCLUDED.os, source = EXCLUDED.source, packages = EXCLUDED.packages,
				package_count = EXCLUDED.package_count, ssh_user = EXCLUDED.ssh_user, ssh_port = EXCLUDED.ssh_port,
				ssh_host_key = EXCLUDED.ssh_host_key, read_at = now(), read_by = EXCLUDED.read_by, facts = EXCLUDED.facts, changes = EXCLUDED.changes, method = EXCLUDED.method`,
			id, inv.OS, inv.Source, string(packages), len(inv.Packages), in.Username, in.Port, inv.HostKey, auth.Current(c).UserID, string(facts), string(diff), in.Method); err != nil {
			return err
		}
		summary := gin.H{"os": inv.OS, "source": inv.Source, "packages": len(inv.Packages), "user": in.Username, "method": in.Method, "port": in.Port, "hostKey": inv.HostKey}
		if changes != nil {
			summary["added"], summary["removed"], summary["changed"] = len(changes.Added), len(changes.Removed), len(changes.Changed)
		}
		return audit.Write(c, tx, audit.Entry{ActorID: auth.Current(c).UserID, Action: "software_read", ObjectType: "ip_address", ObjectID: id, New: summary})
	})
}

// compare locks the read before, if any, and says what changed since. The
// first read of a server has nothing to compare with.
func (h *Handler) compare(c *gin.Context, tx pgx.Tx, id string, fresh []sshinv.Package) (*Changes, error) {
	var raw []byte
	var at time.Time
	err := tx.QueryRow(c, `SELECT packages, read_at FROM server_software WHERE ip_address_id = $1::uuid FOR UPDATE`, id).Scan(&raw, &at)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var old []sshinv.Package
	if err := json.Unmarshal(raw, &old); err != nil {
		return nil, err
	}
	d := diff(old, fresh, at)
	return &d, nil
}
