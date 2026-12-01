package server

import (
	"errors"
	"testing"

	"dfipam/api/internal/auth"
)

// Deactivating someone ends their sessions at once, so reactivating them later
// can't bring an old session back: they must sign in again.
func TestDeactivationEndsSessions(t *testing.T) {
	e := newAPI(t)
	var uid string
	if err := e.tx.QueryRow(e.ctx, `INSERT INTO users (email, auth_provider, auth_subject, role)
		VALUES ('leaver@example.com', 'test', 'leaver', 'viewer') RETURNING id`).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	sessions := &auth.Sessions{Conn: e.tx}
	token, err := sessions.Create(e.ctx, e.tx, uid, "10.0.0.1", "test")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sessions.Resolve(e.ctx, token); err != nil {
		t.Fatalf("a fresh session doesn't work: %v", err)
	}
	e.call("PUT", "/users/"+uid, map[string]any{"role": "viewer", "isActive": false}, 204)
	if _, err := sessions.Resolve(e.ctx, token); !errors.Is(err, auth.ErrNoSession) {
		t.Fatalf("deactivated user's session still works: %v", err)
	}
	e.call("PUT", "/users/"+uid, map[string]any{"role": "viewer", "isActive": true}, 204)
	if _, err := sessions.Resolve(e.ctx, token); !errors.Is(err, auth.ErrNoSession) {
		t.Fatalf("reactivation brought the old session back: %v", err)
	}
	var open int
	if err := e.tx.QueryRow(e.ctx, `SELECT count(*) FROM sessions WHERE user_id = $1::uuid AND revoked_at IS NULL`, uid).Scan(&open); err != nil || open != 0 {
		t.Fatalf("open sessions after deactivation: %d (%v)", open, err)
	}
}
