package snmp

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"

	"dfipam/api/internal/platform/db"
	"dfipam/api/internal/platform/secrets"

	"github.com/jackc/pgx/v5"
)

var credsAAD = []byte("switches:secret")

// ErrNoKey means SECRET_ENCRYPTION_KEY is missing, so credentials can't be stored or read.
var ErrNoKey = errors.New("set SECRET_ENCRYPTION_KEY in api/.env before adding switches")

// ErrUndecryptable means the credentials were sealed with a key this server doesn't have.
var ErrUndecryptable = errors.New("the stored SNMP credentials can't be decrypted: enter them again")

type sealed struct {
	Data    string `json:"data"`
	Version int    `json:"version"`
}

// Seal encrypts credentials for the switches table.
func Seal(keys *secrets.Keyring, c Credentials) (string, error) {
	if keys == nil {
		return "", ErrNoKey
	}
	plain, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	data, version, err := keys.Encrypt(plain, credsAAD)
	if err != nil {
		return "", err
	}
	out, err := json.Marshal(sealed{Data: base64.StdEncoding.EncodeToString(data), Version: version})
	return string(out), err
}

// Open decrypts credentials sealed by Seal.
func Open(keys *secrets.Keyring, stored string) (Credentials, error) {
	var c Credentials
	if keys == nil {
		return c, ErrNoKey
	}
	var s sealed
	if err := json.Unmarshal([]byte(stored), &s); err != nil {
		return c, ErrUndecryptable
	}
	raw, err := base64.StdEncoding.DecodeString(s.Data)
	if err != nil {
		return c, ErrUndecryptable
	}
	plain, err := keys.Decrypt(raw, s.Version, credsAAD)
	if err != nil || json.Unmarshal(plain, &c) != nil {
		return c, ErrUndecryptable
	}
	return c, nil
}

type targetRow struct {
	ID       string `db:"id"`
	Name     string `db:"name"`
	Address  string `db:"address"`
	Port     int    `db:"port"`
	Version  string `db:"version"`
	Username string `db:"username"`
	Auth     string `db:"auth_protocol"`
	Priv     string `db:"priv_protocol"`
	Secret   string `db:"secret"`
}

const targetSelect = `SELECT id::text AS id, name, host(address) AS address, port, version, username, auth_protocol, priv_protocol, secret FROM switches`

// LoadTarget reads one switch with its credentials.
func LoadTarget(ctx context.Context, conn db.Conn, keys *secrets.Keyring, id string) (Target, error) {
	rows, err := db.All[targetRow](ctx, conn, targetSelect+` WHERE id = $1::uuid`, id)
	if err != nil {
		return Target{}, err
	}
	if len(rows) == 0 {
		return Target{}, pgx.ErrNoRows
	}
	return rows[0].target(keys)
}

func (r targetRow) target(keys *secrets.Keyring) (Target, error) {
	c, err := Open(keys, r.Secret)
	return Target{ID: r.ID, Name: r.Name, Address: r.Address, Port: r.Port, Version: r.Version, Username: r.Username,
		AuthProtocol: r.Auth, PrivProtocol: r.Priv, Creds: c}, err
}
