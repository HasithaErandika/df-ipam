// Package seed loads reference data. Every statement is safe to run repeatedly, and
// never overwrites a value someone has changed.
package seed

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
)

// Environment is a default server environment from docs/product/register.md.
type Environment struct {
	Name, Colour, Severity string
	Monitor, Critical      bool
}

var Environments = []Environment{
	{"Production", "#dc2626", "critical", true, true},
	{"DR", "#9333ea", "critical", true, true},
	{"UAT", "#d97706", "high", true, false},
	{"Development", "#2563eb", "medium", false, false},
	{"Test", "#64748b", "medium", false, false},
}

// Settings are starting values for an Admin to review.
var Settings = []struct{ Key, Value string }{
	{"scan.interval_minutes", "15"},          // user networks (floors, Wi-Fi)
	{"scan.server_interval_minutes", "1440"}, // server networks, once a day
	{"scan.rate_per_second", "30"},           // probes a second, shared by sweeps and server checks
	{"scan.port_check_hours", "24"},          // where a segment checks ports
	{"scan.method", `"ping"`},
	{"server_check.interval_seconds", "300"},
	{"server_check.down_after_failures", "3"},
	{"server_check.slow_ms", "200"},
	{"scan.auto_devices", "true"},    // scheduled scans of floor (DHCP) segments; Scan now works either way
	{"scan.auto_servers", "true"},    // scheduled scans of server segments
	{"server_check.enabled", "true"}, // scheduled checks of monitored servers
	{"reservations.reminder_days", "7"},
	{"email.enabled", "false"},     // email stays off until an Admin turns it on in Settings
	{"email.digest_minutes", "30"}, // High alerts and new requests are gathered this long
	{"email.summary_hour", "8"},    // the daily summary goes after this hour, Sri Lanka time
	{"email.team_address", `""`},   // a team mailbox for alert and request email; empty sends to each person
	{"session.idle_timeout_minutes", "30"},
	{"fortigate.enabled", "false"}, // optional, read-only; set up in Settings > Integrations
	{"fortigate.verify_tls", "true"},
	{"fortigate.interval_minutes", "10"},
	{"intune.enabled", "false"},       // optional, read-only; set up in System > Microsoft Intune
	{"intune.interval_minutes", "15"}, // as often as user networks are scanned
	{"links.sites", Locations},        // where network links start; Network setup > Locations
}

// Departments are Dialog Finance's starting departments. They are added only
// while the list is empty (a new install, or every department deleted), so one
// an Administrator renames or removes from a full list does not come back.
var Departments = []string{"IT", "Cyber Security", "HR", "Finance", "Marketing", "Management",
	"Operations", "Credit", "Recovery", "Risk and Compliance", "Legal", "Internal Audit", "Customer Service"}

// Locations are where Dialog Finance's network links start.
const Locations = `["DFHO - Head Office", "BCP - Nugegoda", "DFKA - Kandy"]`

// firstLocations replaces the single "Head Office" migration 000023 started
// with, only while nobody has changed it.
const firstLocations = "UPDATE settings SET value = '" + Locations + "'::jsonb, updated_at = now() " +
	"WHERE key = 'links.sites' AND updated_by IS NULL AND value = '[\"Head Office\"]'::jsonb;\n"

// Default is a setting's starting value, as JSON, or "" when the seed has none.
// The Settings screen shows it while the setting has no row, so what people
// see always matches what the system uses.
func Default(key string) string {
	for _, s := range Settings {
		if s.Key == key {
			return s.Value
		}
	}
	return ""
}

func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

// SQL returns the seed as plain SQL, used by Run and by the setup file.
func SQL() string {
	var b strings.Builder
	for i, e := range Environments {
		fmt.Fprintf(&b, "INSERT INTO environments (name, colour, sort_order, default_severity, default_monitor, default_critical) "+
			"VALUES (%s, %s, %d, %s, %t, %t) ON CONFLICT ((lower(name))) DO NOTHING;\n",
			quote(e.Name), quote(e.Colour), (i+1)*10, quote(e.Severity), e.Monitor, e.Critical)
	}
	for _, s := range Settings {
		fmt.Fprintf(&b, "INSERT INTO settings (key, value) VALUES (%s, %s::jsonb) ON CONFLICT (key) DO NOTHING;\n", quote(s.Key), quote(s.Value))
	}
	b.WriteString(firstLocations)
	names := make([]string, len(Departments))
	for i, d := range Departments {
		names[i] = quote(d)
	}
	fmt.Fprintf(&b, "INSERT INTO departments (name) SELECT n FROM unnest(ARRAY[%s]) AS n "+
		"WHERE NOT EXISTS (SELECT 1 FROM departments) ON CONFLICT DO NOTHING;\n", strings.Join(names, ", "))
	return b.String()
}

func Run(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, SQL())
	return err
}
