package server

import (
	"testing"

	"dfipam/api/internal/integrations/fortigate"
	"dfipam/api/internal/platform/secrets"
)

// A stored FortiGate token is only ever sent to the firewall it was entered for,
// over a checked connection: switching certificate checking off, or moving to
// another address, without a new token removes it.
func TestFortiGateTokenFollowsTheCheckedConnection(t *testing.T) {
	keys, err := secrets.NewKeyring(1, map[int][]byte{1: make([]byte, 32)})
	if err != nil {
		t.Fatal(err)
	}
	e := newAPI(t, func(d *Deps) { d.FortiGate = fortigate.NewSyncer(d.Conn, keys) })
	save := func(url string, verify bool, token string) bool {
		body := map[string]any{"enabled": false, "url": url, "verifyTls": verify, "intervalMinutes": 10, "token": token}
		return e.call("PUT", "/integrations/fortigate", body, 200)["data"].(map[string]any)["config"].(map[string]any)["hasToken"].(bool)
	}
	if !save("https://fw.example", true, "tok-1") {
		t.Fatal("token not stored")
	}
	if !save("https://fw.example", true, "") {
		t.Fatal("saving without changes dropped the token")
	}
	if save("https://fw.example", false, "") {
		t.Fatal("switching certificate checking off kept the token")
	}
	if !save("https://fw.example", false, "tok-2") {
		t.Fatal("a token entered with checking off was not stored")
	}
	if !save("https://fw.example", false, "") {
		t.Fatal("saving again with checking still off dropped the token")
	}
	if save("https://other.example", false, "") {
		t.Fatal("moving to another address kept the token")
	}
}
