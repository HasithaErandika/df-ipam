package software

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"unicode/utf8"

	"dfipam/api/internal/audit"
	"dfipam/api/internal/auth"
	"dfipam/api/internal/integrations/sshinv"
	"dfipam/api/internal/platform/db"
	"dfipam/api/internal/platform/httpx"
	"dfipam/api/internal/validate"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// input is what a person types for one read. The password is used for this
// read only: it is never stored, logged, audited or sent back.
type input struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Port     int    `json:"port"`
	// Method is ssh (the default), winrm or winrm-https.
	Method string `json:"method"`
	// TrustNewKey accepts a host key that differs from the one trusted
	// before, after the person checked the server was rebuilt.
	TrustNewKey bool `json:"trustNewKey"`
}

func (in *input) validate() error {
	var v validate.V
	v.Text("username", &in.Username, 64, true, "Username")
	if in.Method == "" {
		in.Method = sshinv.MethodSSH
	}
	v.OneOf("method", in.Method, []string{sshinv.MethodSSH, sshinv.MethodWinRM, sshinv.MethodWinRMHTTPS}, "Method")
	if in.Port == 0 {
		in.Port = map[string]int{sshinv.MethodSSH: 22, sshinv.MethodWinRM: 5985, sshinv.MethodWinRMHTTPS: 5986}[in.Method]
	}
	v.IntRange("port", &in.Port, 1, 65535, "Port")
	switch {
	case in.Password == "":
		v.Add("password", "Password is required.")
	case utf8.RuneCountInString(in.Password) > 256 || strings.ContainsAny(in.Password, "\x00\r\n"):
		v.Add("password", "Password can be at most 256 characters, on one line.")
	}
	return v.Err()
}

var (
	errBusy    = httpx.NewError(http.StatusTooManyRequests, "SOFTWARE_READ_BUSY", "Several software reads are running. Try again in a minute.")
	errAuth    = httpx.NewError(http.StatusUnprocessableEntity, "SSH_AUTH_FAILED", "The server refused that username or password.")
	errReach   = httpx.NewError(http.StatusBadGateway, "SSH_UNREACHABLE", "The server didn't answer on that port. Check the method and port (SSH 22, WinRM 5985 or 5986), and that its firewall lets DF-Atlas connect.")
	errNoList  = httpx.NewError(http.StatusBadGateway, "SSH_NO_LIST", "The server signed in, but gave no software list. Check the account can run PowerShell (Windows) or the package manager (Linux).")
	errTimeout = httpx.NewError(http.StatusGatewayTimeout, "SSH_TIMEOUT", "The server took too long to answer. Try again, or check it isn't overloaded.")
	// errUnknown never carries the library's error: it can hold the server's
	// own response text. The full error is logged with the correlation ID.
	errUnknown = httpx.NewError(http.StatusBadGateway, "SSH_FAILED", "The software couldn't be read. The reason is in DF-Atlas's API log.")
)

var sources = map[string]bool{"dpkg": true, "rpm": true, "apk": true, "windows": true}

// read signs in to the server over SSH and lists its software.
func (h *Handler) read(c *gin.Context) {
	id, ok := httpx.PathID(c)
	if !ok {
		return
	}
	var in input
	if !httpx.Bind(c, &in) {
		return
	}
	if err := in.validate(); err != nil {
		httpx.Fail(c, err)
		return
	}
	t, err := h.target(c, id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	select {
	case h.slots <- struct{}{}:
		defer func() { <-h.slots }()
	default:
		httpx.Fail(c, errBusy)
		return
	}
	trusted := t.hostKey
	if in.TrustNewKey || t.method != in.Method {
		trusted = "" // a new key, or another way in: an SSH key and a certificate can't be compared
	}
	inv, err := sshinv.Read(c, t.ip, sshinv.Login{User: in.Username, Password: in.Password, Port: in.Port, TrustedKey: trusted, Method: in.Method})
	in.Password = ""
	if err != nil {
		h.failed(c, id, in, err)
		return
	}
	if !sources[inv.Source] {
		inv.Source = ""
	}
	if err := h.save(c, id, in, inv); err != nil {
		httpx.Fail(c, err)
		return
	}
	h.get(c)
}

// failed audits the refused read (who tried, as which user, and why) and
// answers with a stable code.
func (h *Handler) failed(c *gin.Context, id string, in input, err error) {
	var changed *sshinv.HostKeyChanged
	out := errUnknown
	switch {
	case errors.As(err, &changed):
		out = httpx.NewError(http.StatusConflict, "SSH_HOST_KEY_CHANGED", "This server's key or certificate isn't the one trusted before (was "+changed.Trusted+
			", now "+changed.Offered+"). Another machine may be answering at this address. If the server was rebuilt, read again and trust the new key.")
	case errors.Is(err, sshinv.ErrAuth):
		out = errAuth
	case errors.Is(err, sshinv.ErrUnreachable):
		out = errReach
	case errors.Is(err, sshinv.ErrNoList):
		out = errNoList
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, os.ErrDeadlineExceeded):
		out = errTimeout
	default:
		slog.WarnContext(c, "software read failed", "error", err, "method", in.Method, "port", in.Port,
			"correlationId", httpx.MetaFrom(c.Request.Context()).CorrelationID)
	}
	if aerr := db.InTx(c, h.conn, func(tx pgx.Tx) error {
		return audit.Write(c, tx, audit.Entry{ActorID: auth.Current(c).UserID, Action: "software_read_failed", ObjectType: "ip_address", ObjectID: id,
			New: gin.H{"user": in.Username, "method": in.Method, "port": in.Port, "reason": out.Code}})
	}); aerr != nil {
		slog.ErrorContext(c, "auditing a failed software read failed", "error", aerr)
	}
	httpx.Fail(c, out)
}
