package intune

import (
	"context"
	"strings"

	"dfipam/api/internal/platform/db"

	"github.com/jackc/pgx/v5"
)

// users asks for every person's sign-in name, email, department and whether
// their account is enabled. Needs User.Read.All.
const users = graphBase + "/v1.0/users?$top=999&$select=userPrincipalName,mail,department,accountEnabled"

// User is one person in Entra ID.
type User struct {
	UPN        string `json:"userPrincipalName"`
	Mail       string `json:"mail"`
	Department string `json:"department"`
	Enabled    *bool  `json:"accountEnabled"`
}

// Users lists Entra ID's people, following Graph's paging.
func (c *Client) Users(ctx context.Context) ([]User, error) {
	tok, err := c.token(ctx)
	if err != nil {
		return nil, err
	}
	return pages[User](ctx, c, tok, users, "User.Read.All")
}

// Directory is what DF-Atlas uses from Entra ID's people: each sign-in name's
// department, and the addresses of disabled accounts.
type Directory struct {
	Departments map[string]string
	Disabled    []string
}

// departments is nil when Entra ID's people couldn't be read.
func (d *Directory) departments() map[string]string {
	if d == nil {
		return nil
	}
	return d.Departments
}

// directory indexes people by lower-case sign-in name and email. An account
// counts as disabled only when Entra says so.
func directory(list []User) Directory {
	d := Directory{Departments: map[string]string{}}
	for _, u := range list {
		names := []string{strings.ToLower(strings.TrimSpace(u.UPN)), strings.ToLower(strings.TrimSpace(u.Mail))}
		for _, n := range names {
			if n == "" {
				continue
			}
			if dep := strings.TrimSpace(u.Department); dep != "" {
				d.Departments[n] = dep
			}
			if u.Enabled != nil && !*u.Enabled {
				d.Disabled = append(d.Disabled, n)
			}
		}
	}
	return d
}

// deactivateSQL deactivates active DF-Atlas people whose Entra ID account is
// disabled, ends their sessions, and audits each as the system.
const deactivateSQL = `WITH gone AS (
	UPDATE users u SET is_active = false WHERE u.is_active AND lower(u.email) = ANY($1::text[]) RETURNING u.id, u.email
), ended AS (
	UPDATE sessions s SET revoked_at = now() FROM gone WHERE s.user_id = gone.id AND s.revoked_at IS NULL
)
INSERT INTO audit_logs (actor_type, action, object_type, object_id, old_values, new_values)
SELECT 'system', 'update', 'user', id::text, '{"isActive": true}'::jsonb,
	jsonb_build_object('isActive', false, 'email', email, 'reason', 'Account disabled in Microsoft Entra ID')
FROM gone`

// Deactivate applies deactivateSQL and returns how many people it deactivated.
func Deactivate(ctx context.Context, conn db.Conn, disabled []string) (int64, error) {
	if len(disabled) == 0 {
		return 0, nil
	}
	var n int64
	err := db.InTx(ctx, conn, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, deactivateSQL, disabled)
		n = tag.RowsAffected()
		return err
	})
	return n, err
}
