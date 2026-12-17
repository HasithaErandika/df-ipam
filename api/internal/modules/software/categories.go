package software

import (
	"net/http"

	"dfipam/api/internal/platform/db"
	"dfipam/api/internal/platform/httpx"
	"dfipam/api/internal/validate"

	"github.com/gin-gonic/gin"
)

type categoryDTO struct {
	Category string `db:"category" json:"category"`
	Items    int64  `db:"items" json:"items"`
	Servers  int64  `db:"servers" json:"servers"`
}

// categories counts items and servers per category, for every server or,
// with serverId, one: the filter choices and the overview.
func (h *Handler) categories(c *gin.Context) {
	var w db.Where
	if id := c.Query("serverId"); id != "" {
		var v validate.V
		v.UUID("serverId", id, true, "a server")
		if err := v.Err(); err != nil {
			httpx.Fail(c, err)
			return
		}
		w.Add("w.ip_address_id = ?::uuid", id)
	}
	rows, err := db.All[categoryDTO](c, h.conn, `SELECT p.category, count(*) AS items, count(DISTINCT w.ip_address_id) AS servers`+
		packagesFrom+w.SQL()+` GROUP BY p.category ORDER BY count(*) DESC`, w.Args...)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if rows == nil {
		rows = []categoryDTO{}
	}
	httpx.OK(c, http.StatusOK, rows)
}
