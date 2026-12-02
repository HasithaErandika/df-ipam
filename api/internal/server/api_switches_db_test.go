package server

import (
	"bytes"
	"strings"
	"testing"

	"dfipam/api/internal/integrations/snmp"
	"dfipam/api/internal/platform/secrets"
)

// Switch credentials are stored sealed, never returned, and kept when a change
// leaves them blank.
func TestSwitchesAgainstDatabase(t *testing.T) {
	keys, err := secrets.NewKeyring(1, map[int][]byte{1: bytes.Repeat([]byte{7}, 32)})
	if err != nil {
		t.Fatal(err)
	}
	var e *apiEnv
	e = newAPI(t, func(d *Deps) { d.Switches = snmp.NewSyncer(d.Conn, keys) })
	e.call("POST", "/integrations/switches", map[string]any{"name": "Core", "address": "10.0.0.2", "version": "2c"}, 422)
	sw := id(e.call("POST", "/integrations/switches", map[string]any{"name": "Core", "address": "10.0.0.2", "version": "2c", "community": "s3cret-ro", "enabled": true}, 201))
	e.call("POST", "/integrations/switches", map[string]any{"name": "Again", "address": "10.0.0.2", "version": "2c", "community": "x"}, 409)
	list := e.call("GET", "/integrations/snmp", nil, 200)
	if text := mustJSONString(list); strings.Contains(text, "s3cret-ro") || strings.Contains(text, "secret") {
		t.Fatal("the community was returned")
	}
	e.call("PUT", "/integrations/switches/"+sw, map[string]any{"name": "Core switch", "address": "10.0.0.2", "version": "2c", "enabled": true}, 204)
	var stored string
	e.row(`SELECT secret FROM switches WHERE name = 'Core switch'`, &stored)
	if c, err := snmp.Open(keys, stored); err != nil || c.Community != "s3cret-ro" {
		t.Fatalf("community after a change that left it blank: %+v %v", c, err)
	}
	e.call("PUT", "/integrations/switches/"+sw, map[string]any{"name": "Core switch", "address": "10.0.0.2", "version": "3", "username": "dfatlas",
		"authProtocol": "SHA256", "privProtocol": "AES"}, 422) // a new version needs its passphrases
	e.call("PUT", "/integrations/snmp", map[string]any{"enabled": true, "intervalMinutes": 2}, 422)
	e.call("PUT", "/integrations/snmp", map[string]any{"enabled": true, "intervalMinutes": 15}, 200)
	e.call("DELETE", "/integrations/switches/"+sw, nil, 204)
}
