package integrations

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"dfipam/api/internal/audit"
	"dfipam/api/internal/auth"
	"dfipam/api/internal/integrations/snmp"
	"dfipam/api/internal/platform/db"
	"dfipam/api/internal/platform/httpx"
	"dfipam/api/internal/validate"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// SwitchesHandler manages the switches read over SNMP (System > Switches).
type SwitchesHandler struct {
	conn db.Conn
	sync *snmp.Syncer
}

func NewSwitches(conn db.Conn, sync *snmp.Syncer) *SwitchesHandler {
	return &SwitchesHandler{conn: conn, sync: sync}
}

func (h *SwitchesHandler) Register(g *auth.Guard) {
	g.Handle(http.MethodGet, "/integrations/snmp", h.get, auth.SystemManage)
	g.Handle(http.MethodPut, "/integrations/snmp", h.saveConfig, auth.SystemManage)
	g.Handle(http.MethodPost, "/integrations/snmp/sync", h.syncNow, auth.SystemManage)
	g.Handle(http.MethodPost, "/integrations/switches", h.create, auth.SystemManage)
	g.Handle(http.MethodPut, "/integrations/switches/:id", h.update, auth.SystemManage)
	g.Handle(http.MethodDelete, "/integrations/switches/:id", h.remove, auth.SystemManage)
	g.Handle(http.MethodPost, "/integrations/switches/:id/test", h.test, auth.SystemManage)
}

var errSNMPOff = httpx.NewError(http.StatusServiceUnavailable, "INTEGRATION_UNAVAILABLE", "Switch reading is not running in this process.")

// switchDTO is a switch without its credentials.
type switchDTO struct {
	ID           string          `db:"id" json:"id"`
	Name         string          `db:"name" json:"name"`
	Address      string          `db:"address" json:"address"`
	Port         int             `db:"port" json:"port"`
	Version      string          `db:"version" json:"version"`
	Username     string          `db:"username" json:"username"`
	AuthProtocol string          `db:"auth_protocol" json:"authProtocol"`
	PrivProtocol string          `db:"priv_protocol" json:"privProtocol"`
	Enabled      bool            `db:"enabled" json:"enabled"`
	LastReadAt   *time.Time      `db:"last_read_at" json:"lastReadAt"`
	LastOKAt     *time.Time      `db:"last_ok_at" json:"lastOkAt"`
	LastError    string          `db:"last_error" json:"lastError"`
	MACs         int             `db:"macs" json:"macs"`
	ARPEntries   int             `db:"arp_entries" json:"arpEntries"`
	Neighbours   json.RawMessage `db:"neighbours" json:"neighbours"`
	Placed       int             `db:"placed" json:"placed"`
}

const switchSelect = `SELECT w.id::text AS id, w.name, host(w.address) AS address, w.port, w.version, w.username, w.auth_protocol, w.priv_protocol,
	w.enabled, w.last_read_at, w.last_ok_at, w.last_error, w.macs, w.arp_entries, w.neighbours,
	(SELECT count(DISTINCT s.mac) FROM sightings s WHERE s.switch_id = w.id)::integer AS placed
	FROM switches w ORDER BY lower(w.name)`

func (h *SwitchesHandler) get(c *gin.Context) {
	cfg, err := snmp.LoadConfig(c, h.conn)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	list, err := db.All[switchDTO](c, h.conn, switchSelect)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	out := gin.H{"config": cfg, "switches": list, "running": h.sync != nil, "canStoreSecrets": h.sync != nil && h.sync.Keys() != nil}
	if h.sync != nil {
		out["status"] = h.sync.Snapshot()
	}
	httpx.OK(c, http.StatusOK, out)
}

func (h *SwitchesHandler) saveConfig(c *gin.Context) {
	var in snmp.Config
	if !httpx.Bind(c, &in) {
		return
	}
	var v validate.V
	v.IntRange("intervalMinutes", &in.IntervalMinutes, 5, 1440, "Read interval")
	if err := v.Err(); err != nil {
		httpx.Fail(c, err)
		return
	}
	enabled, _ := json.Marshal(in.Enabled)
	interval, _ := json.Marshal(in.IntervalMinutes)
	err := db.InTx(c, h.conn, func(tx pgx.Tx) error {
		if _, err := tx.Exec(c, `INSERT INTO settings (key, value, updated_by) VALUES ('snmp.enabled', $1::jsonb, $3::uuid), ('snmp.interval_minutes', $2::jsonb, $3::uuid)
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now(), updated_by = EXCLUDED.updated_by`,
			string(enabled), string(interval), auth.Current(c).UserID); err != nil {
			return err
		}
		return audit.Write(c, tx, audit.Entry{ActorID: auth.Current(c).UserID, Action: "update", ObjectType: "integration", ObjectID: "snmp", New: in})
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	h.get(c)
}

func (h *SwitchesHandler) syncNow(c *gin.Context) {
	if h.sync == nil {
		httpx.Fail(c, errSNMPOff)
		return
	}
	err := db.InTx(c, h.conn, func(tx pgx.Tx) error {
		if err := audit.Write(c, tx, audit.Entry{ActorID: auth.Current(c).UserID, Action: "sync", ObjectType: "integration", ObjectID: "snmp"}); err != nil {
			return err
		}
		return h.sync.Trigger() // last, so a refusal rolls the audit row back
	})
	switch {
	case errors.Is(err, snmp.ErrBusy):
		httpx.Fail(c, httpx.NewError(http.StatusConflict, "SYNC_RUNNING", "A switch read is already running."))
	case errors.Is(err, snmp.ErrTooSoon):
		httpx.Fail(c, httpx.NewError(http.StatusTooManyRequests, "SYNC_TOO_SOON", "The switches were read less than a minute ago. Try again shortly."))
	case err != nil:
		httpx.Fail(c, err)
	default:
		httpx.OK(c, http.StatusAccepted, gin.H{"queued": true})
	}
}

// test asks the switch its name with the saved credentials.
func (h *SwitchesHandler) test(c *gin.Context) {
	id, ok := httpx.PathID(c)
	if !ok {
		return
	}
	if h.sync == nil {
		httpx.Fail(c, errSNMPOff)
		return
	}
	t, err := snmp.LoadTarget(c, h.conn, h.sync.Keys(), id)
	if err != nil {
		httpx.Fail(c, notFoundOr(err))
		return
	}
	name, err := t.SysName(c)
	if err != nil {
		httpx.OK(c, http.StatusOK, gin.H{"ok": false, "error": err.Error()})
		return
	}
	httpx.OK(c, http.StatusOK, gin.H{"ok": true, "sysName": name})
}

func (h *SwitchesHandler) remove(c *gin.Context) {
	id, ok := httpx.PathID(c)
	if !ok {
		return
	}
	err := db.InTx(c, h.conn, func(tx pgx.Tx) error {
		var old switchDTO
		if err := tx.QueryRow(c, `DELETE FROM switches WHERE id = $1::uuid RETURNING name, host(address)`, id).Scan(&old.Name, &old.Address); err != nil {
			return err
		}
		return audit.Write(c, tx, audit.Entry{ActorID: auth.Current(c).UserID, Action: "delete", ObjectType: "switch", ObjectID: id, Old: old})
	})
	if err != nil {
		httpx.Fail(c, notFoundOr(err))
		return
	}
	c.Status(http.StatusNoContent)
}

func notFoundOr(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.NewError(http.StatusNotFound, "NOT_FOUND", "That switch no longer exists.")
	}
	return err
}
