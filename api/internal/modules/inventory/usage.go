package inventory

import (
	"net/http"
	"strconv"

	"dfipam/api/internal/platform/db"
	"dfipam/api/internal/platform/httpx"

	"github.com/gin-gonic/gin"
)

// usageDay is one day of a segment's address use, at the day's peak.
type usageDay struct {
	Day        string `db:"day" json:"day"`
	Registered int64  `db:"registered" json:"registered"`
	Seen       int64  `db:"seen" json:"seen"`
	PoolSize   *int64 `db:"pool_size" json:"poolSize"`
	PoolUsed   *int64 `db:"pool_used" json:"poolUsed"`
}

// usage lists a segment's daily address use, oldest first: ?days= from 7 to
// 730, 90 by default.
func (h *Handler) usage(c *gin.Context) {
	id, ok := httpx.PathID(c)
	if !ok {
		return
	}
	days, err := strconv.Atoi(c.DefaultQuery("days", "90"))
	if err != nil || days < 7 || days > 730 {
		httpx.Fail(c, httpx.Validation("days", "From 7 to 730 days."))
		return
	}
	out, err := db.All[usageDay](c, h.conn, `SELECT to_char(day, 'YYYY-MM-DD') AS day, registered, seen, pool_size, pool_used
		FROM segment_usage WHERE segment_id = $1::uuid AND day > current_date - $2::integer ORDER BY day`, id, days)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.OK(c, http.StatusOK, out)
}
