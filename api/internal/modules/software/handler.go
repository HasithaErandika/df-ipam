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
}

type dto struct {
	OS           string          `db:"os" json:"os"`
	Source       string          `db:"source" json:"source"`
	Packages     json.RawMessage `db:"packages" json:"packages"`
	PackageCount int             `db:"package_count" json:"packageCount"`
	SSHUser      string          `db:"ssh_user" json:"sshUser"`
	SSHPort      int             `db:"ssh_port" json:"sshPort"`
	HostKey      string          `db:"ssh_host_key" json:"hostKey"`
	ReadAt       time.Time       `db:"read_at" json:"readAt"`
	ReadBy       string          `db:"read_by" json:"readBy"`
}

const selectSQL = `SELECT w.os, w.source, w.packages, w.package_count, w.ssh_user, w.ssh_port, w.ssh_host_key, w.read_at,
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
	ip      netip.Addr
	hostKey string
}

var errNotServer = httpx.NewError(http.StatusUnprocessableEntity, "NOT_A_SERVER", "Software is read only from servers: entries of type Server, or on a server or cloud network.")

func (h *Handler) target(c *gin.Context, id string) (target, error) {
	var ip, key string
	var server bool
	err := h.conn.QueryRow(c, `SELECT host(i.ip), i.ip_type = 'server' OR s.kind IN ('server', 'cloud'), COALESCE(w.ssh_host_key, '')
		FROM ip_addresses i JOIN segments s ON s.id = i.segment_id LEFT JOIN server_software w ON w.ip_address_id = i.id
		WHERE i.id = $1::uuid`, id).Scan(&ip, &server, &key)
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
	return target{ip: addr, hostKey: key}, err
}

// save records a read and its audit row in one transaction. The packages are
// counted in the audit row, not copied.
func (h *Handler) save(c *gin.Context, id string, in input, inv sshinv.Inventory) error {
	packages, err := json.Marshal(inv.Packages)
	if err != nil {
		return err
	}
	return db.InTx(c, h.conn, func(tx pgx.Tx) error {
		if _, err := tx.Exec(c, `INSERT INTO server_software (ip_address_id, os, source, packages, package_count, ssh_user, ssh_port, ssh_host_key, read_at, read_by)
			VALUES ($1::uuid, $2, $3, $4::jsonb, $5, $6, $7, $8, now(), $9::uuid)
			ON CONFLICT (ip_address_id) DO UPDATE SET os = EXCLUDED.os, source = EXCLUDED.source, packages = EXCLUDED.packages,
				package_count = EXCLUDED.package_count, ssh_user = EXCLUDED.ssh_user, ssh_port = EXCLUDED.ssh_port,
				ssh_host_key = EXCLUDED.ssh_host_key, read_at = now(), read_by = EXCLUDED.read_by`,
			id, inv.OS, inv.Source, string(packages), len(inv.Packages), in.Username, in.Port, inv.HostKey, auth.Current(c).UserID); err != nil {
			return err
		}
		return audit.Write(c, tx, audit.Entry{ActorID: auth.Current(c).UserID, Action: "software_read", ObjectType: "ip_address", ObjectID: id,
			New: gin.H{"os": inv.OS, "source": inv.Source, "packages": len(inv.Packages), "sshUser": in.Username, "sshPort": in.Port, "hostKey": inv.HostKey}})
	})
}
