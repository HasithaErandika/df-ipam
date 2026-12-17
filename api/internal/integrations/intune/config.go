package intune

import (
	"context"
	"encoding/json"

	"dfipam/api/internal/platform/db"
)

// DefaultInterval is how often Intune is read unless an Admin changes it: as
// often as user networks are scanned, so new devices are matched (and, when
// switched on, approved) within one scan.
const DefaultInterval = 15

// Config is what an Admin set in System > Microsoft Intune.
type Config struct {
	Enabled         bool `json:"enabled"`
	IntervalMinutes int  `json:"intervalMinutes"`
	// AutoApprove approves pending devices Intune lists with a primary user.
	AutoApprove bool `json:"autoApprove"`
	// SyncOwners keeps approved devices' owners and departments as in Intune
	// and Entra ID.
	SyncOwners bool `json:"syncOwners"`
	// DisableLeavers deactivates people whose Entra ID account is disabled.
	DisableLeavers bool `json:"disableLeavers"`
}

// Keys maps each setting to its field, as stored in the settings table.
func (c *Config) Keys() map[string]any {
	return map[string]any{
		"intune.enabled": &c.Enabled, "intune.interval_minutes": &c.IntervalMinutes, "intune.auto_approve": &c.AutoApprove,
		"intune.sync_owners": &c.SyncOwners, "intune.disable_leavers": &c.DisableLeavers,
	}
}

// Load reads the settings, with defaults for those never saved.
func Load(ctx context.Context, conn db.Conn) (Config, error) {
	cfg := Config{IntervalMinutes: DefaultInterval}
	fields := cfg.Keys()
	names := make([]string, 0, len(fields))
	for k := range fields {
		names = append(names, k)
	}
	rows, err := conn.Query(ctx, `SELECT key, value FROM settings WHERE key = ANY($1::text[])`, names)
	if err != nil {
		return cfg, err
	}
	defer rows.Close()
	for rows.Next() {
		var k string
		var v json.RawMessage
		if err := rows.Scan(&k, &v); err != nil {
			return cfg, err
		}
		_ = json.Unmarshal(v, fields[k])
	}
	return cfg, rows.Err()
}
