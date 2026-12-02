package integrations

import (
	"net/http"

	"dfipam/api/internal/audit"
	"dfipam/api/internal/auth"
	"dfipam/api/internal/integrations/snmp"
	"dfipam/api/internal/platform/db"
	"dfipam/api/internal/platform/httpx"
	"dfipam/api/internal/platform/secrets"
	"dfipam/api/internal/validate"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// switchInput adds or changes a switch. Left blank on a change, the community
// and passphrases stay as stored.
type switchInput struct {
	Name         string `json:"name"`
	Address      string `json:"address"`
	Port         int    `json:"port"`
	Version      string `json:"version"`
	Username     string `json:"username"`
	AuthProtocol string `json:"authProtocol"`
	PrivProtocol string `json:"privProtocol"`
	Enabled      bool   `json:"enabled"`
	Community    string `json:"community"`
	AuthPass     string `json:"authPass"`
	PrivPass     string `json:"privPass"`
}

// audited is what the audit log keeps: never the secrets.
func (in switchInput) audited() gin.H {
	return gin.H{"name": in.Name, "address": in.Address, "port": in.Port, "version": in.Version, "username": in.Username,
		"authProtocol": in.AuthProtocol, "privProtocol": in.PrivProtocol, "enabled": in.Enabled,
		"secretChanged": in.Community != "" || in.AuthPass != "" || in.PrivPass != ""}
}

func (in *switchInput) validate(creating bool) error {
	var v validate.V
	v.Text("name", &in.Name, 120, true, "Name")
	v.IPv4("address", &in.Address, true)
	if in.Port == 0 {
		in.Port = 161
	}
	v.IntRange("port", &in.Port, 1, 65535, "Port")
	v.OneOf("version", in.Version, []string{"2c", "3"}, "SNMP version")
	if in.Version == "3" {
		v.Text("username", &in.Username, 64, true, "User")
		v.OneOf("authProtocol", in.AuthProtocol, []string{"SHA", "SHA256", "SHA512"}, "authentication")
		v.OneOf("privProtocol", in.PrivProtocol, []string{"AES", "AES256"}, "privacy")
		for field, pass := range map[string]string{"authPass": in.AuthPass, "privPass": in.PrivPass} {
			if (creating || pass != "") && len(pass) < 8 {
				v.Add(field, "At least 8 characters.")
			}
		}
		in.Community = ""
	} else {
		in.Username, in.AuthProtocol, in.PrivProtocol, in.AuthPass, in.PrivPass = "", "", "", "", ""
		if creating && in.Community == "" {
			v.Add("community", "Enter the read-only community.")
		}
	}
	return v.Err()
}

func (h *SwitchesHandler) create(c *gin.Context) {
	var in switchInput
	if !httpx.Bind(c, &in) {
		return
	}
	if err := in.validate(true); err != nil {
		httpx.Fail(c, err)
		return
	}
	secret, err := h.seal(snmp.Credentials{Community: in.Community, AuthPass: in.AuthPass, PrivPass: in.PrivPass})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var id string
	err = db.InTx(c, h.conn, func(tx pgx.Tx) error {
		if err := tx.QueryRow(c, `INSERT INTO switches (name, address, port, version, username, auth_protocol, priv_protocol, secret, enabled, created_by, updated_by)
			VALUES ($1, $2::inet, $3, $4, $5, $6, $7, $8, $9, $10::uuid, $10::uuid) RETURNING id::text`,
			in.Name, in.Address, in.Port, in.Version, in.Username, in.AuthProtocol, in.PrivProtocol, secret, in.Enabled, auth.Current(c).UserID).Scan(&id); err != nil {
			return err
		}
		return audit.Write(c, tx, audit.Entry{ActorID: auth.Current(c).UserID, Action: "create", ObjectType: "switch", ObjectID: id, New: in.audited()})
	})
	if err != nil {
		httpx.Fail(c, db.Friendly(err, "A switch with this address is already listed."))
		return
	}
	httpx.OK(c, http.StatusCreated, gin.H{"id": id})
}

func (h *SwitchesHandler) update(c *gin.Context) {
	id, ok := httpx.PathID(c)
	if !ok {
		return
	}
	var in switchInput
	if !httpx.Bind(c, &in) {
		return
	}
	if err := in.validate(false); err != nil {
		httpx.Fail(c, err)
		return
	}
	err := db.InTx(c, h.conn, func(tx pgx.Tx) error {
		secret, err := h.mergeSecret(c, tx, id, in)
		if err != nil {
			return err
		}
		tag, err := tx.Exec(c, `UPDATE switches SET name = $2, address = $3::inet, port = $4, version = $5, username = $6, auth_protocol = $7,
			priv_protocol = $8, secret = $9, enabled = $10, updated_by = $11::uuid WHERE id = $1::uuid`,
			id, in.Name, in.Address, in.Port, in.Version, in.Username, in.AuthProtocol, in.PrivProtocol, secret, in.Enabled, auth.Current(c).UserID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return pgx.ErrNoRows
		}
		return audit.Write(c, tx, audit.Entry{ActorID: auth.Current(c).UserID, Action: "update", ObjectType: "switch", ObjectID: id, New: in.audited()})
	})
	if err != nil {
		httpx.Fail(c, db.Friendly(notFoundOr(err), "A switch with this address is already listed."))
		return
	}
	c.Status(http.StatusNoContent)
}

// mergeSecret keeps each stored secret the change leaves blank. Changing
// between v2c and v3 needs the new secrets entered.
func (h *SwitchesHandler) mergeSecret(c *gin.Context, tx pgx.Tx, id string, in switchInput) (string, error) {
	var stored, version string
	if err := tx.QueryRow(c, `SELECT secret, version FROM switches WHERE id = $1::uuid FOR UPDATE`, id).Scan(&stored, &version); err != nil {
		return "", err
	}
	next := snmp.Credentials{Community: in.Community, AuthPass: in.AuthPass, PrivPass: in.PrivPass}
	if next == (snmp.Credentials{}) && version == in.Version {
		return stored, nil
	}
	if version != in.Version && ((in.Version == "2c" && in.Community == "") || (in.Version == "3" && (in.AuthPass == "" || in.PrivPass == ""))) {
		return "", httpx.Validation("version", "Enter the new credentials when changing the SNMP version.")
	}
	if version == in.Version {
		old, err := snmp.Open(h.keys(), stored)
		if err != nil {
			return "", httpx.Validation("community", err.Error())
		}
		next = keepBlank(next, old)
	}
	return h.seal(next)
}

func keepBlank(next, old snmp.Credentials) snmp.Credentials {
	if next.Community == "" {
		next.Community = old.Community
	}
	if next.AuthPass == "" {
		next.AuthPass = old.AuthPass
	}
	if next.PrivPass == "" {
		next.PrivPass = old.PrivPass
	}
	return next
}

func (h *SwitchesHandler) keys() *secrets.Keyring {
	if h.sync == nil {
		return nil
	}
	return h.sync.Keys()
}

func (h *SwitchesHandler) seal(cr snmp.Credentials) (string, error) {
	s, err := snmp.Seal(h.keys(), cr)
	if err != nil {
		return "", httpx.NewError(http.StatusConflict, "NO_ENCRYPTION_KEY", err.Error())
	}
	return s, nil
}
