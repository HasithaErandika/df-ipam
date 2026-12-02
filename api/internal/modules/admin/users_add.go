package admin

import (
	"errors"
	"net/http"
	"net/mail"
	"strings"

	"dfipam/api/internal/auth"
	"dfipam/api/internal/platform/db"
	"dfipam/api/internal/platform/httpx"
	"dfipam/api/internal/validate"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

type newUser struct {
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
	Role        string `json:"role"`
}

var errUserExists = httpx.NewError(http.StatusConflict, "USER_EXISTS", "This person is already in the list. Edit them instead.")

// addUser adds a person before their first sign-in, with a role. Their first
// Microsoft sign-in with that email takes the account over, as with make admin.
// Nobody can give a role holding more than they hold themselves.
func (h *Handler) addUser(c *gin.Context) {
	var in newUser
	if !httpx.Bind(c, &in) {
		return
	}
	if err := h.checkNewUser(&in); err != nil {
		httpx.Fail(c, err)
		return
	}
	var id string
	err := db.InTx(c, h.conn, func(tx pgx.Tx) error {
		if err := lockUserManagers(c, tx); err != nil {
			return err
		}
		if err := checkUserGrant(c, tx, "", in.Role); err != nil {
			return err
		}
		var taken bool
		if err := tx.QueryRow(c, `SELECT EXISTS (SELECT 1 FROM users WHERE lower(email) = $1)`, in.Email).Scan(&taken); err != nil {
			return err
		}
		if taken {
			return errUserExists
		}
		if err := tx.QueryRow(c, `INSERT INTO users (email, display_name, auth_provider, auth_subject, role)
			VALUES ($1, $2, $3, $4, $5) RETURNING id::text`,
			in.Email, in.DisplayName, auth.ProviderEntra, auth.PendingSubject(in.Email), in.Role).Scan(&id); err != nil {
			return err
		}
		return record(c, tx, "create", "user", id, nil, in)
	})
	if errors.Is(err, errUserExists) {
		httpx.Fail(c, errUserExists)
		return
	}
	if err != nil {
		httpx.Fail(c, db.Friendly(err))
		return
	}
	httpx.OK(c, http.StatusCreated, gin.H{"id": id})
}

func (h *Handler) checkNewUser(in *newUser) error {
	var v validate.V
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if a, err := mail.ParseAddress(in.Email); err != nil || a.Address != in.Email || len(in.Email) > 254 {
		v.Add("email", "Enter a work email address.")
	} else if len(h.domains) > 0 && !auth.AllowedDomain(in.Email, h.domains) {
		v.Add("email", "Use an address on "+strings.Join(h.domains, " or ")+".")
	}
	v.Text("displayName", &in.DisplayName, 120, false, "Display name")
	if in.Role == "" {
		v.Add("role", "Choose a role.")
	}
	return v.Err()
}
