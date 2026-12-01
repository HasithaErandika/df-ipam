package integrations

import (
	"context"
	"errors"
	"net/http"
	"time"

	"dfipam/api/internal/integrations/fortigate"
	"dfipam/api/internal/platform/httpx"

	"github.com/gin-gonic/gin"
)

// test checks the saved connection without recording anything.
func (h *Handler) test(c *gin.Context) {
	if h.sync == nil {
		httpx.Fail(c, errOff)
		return
	}
	name, err := h.status(c)
	if err != nil && !reportable(err) {
		httpx.Fail(c, err) // a database error: logged, never shown
		return
	}
	if err != nil {
		httpx.OK(c, http.StatusOK, gin.H{"ok": false, "error": err.Error()})
		return
	}
	httpx.OK(c, http.StatusOK, gin.H{"ok": true, "firewall": name})
}

func (h *Handler) status(c *gin.Context) (string, error) {
	cfg, err := fortigate.Load(c, h.conn, h.sync.Keys())
	if err != nil {
		return "", err
	}
	client, err := cfg.Client()
	if err != nil {
		return "", errClient{err}
	}
	ctx, cancel := context.WithTimeout(c, 20*time.Second)
	defer cancel()
	name, err := client.Status(ctx)
	if err != nil {
		return "", errClient{err}
	}
	return name, nil
}

// errClient is a problem with the address, token or firewall: safe to show.
type errClient struct{ error }

func reportable(err error) bool {
	var ce errClient
	return errors.As(err, &ce) || errors.Is(err, fortigate.ErrUndecryptable)
}
