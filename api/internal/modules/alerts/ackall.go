package alerts

import (
	"net/http"
	"strconv"

	"dfipam/api/internal/audit"
	"dfipam/api/internal/auth"
	"dfipam/api/internal/platform/db"
	"dfipam/api/internal/platform/httpx"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// maxAcknowledge bounds one Acknowledge all, so a single click can't hold
// thousands of rows locked. Press it again for the rest.
const maxAcknowledge = 5000

// acknowledgeAll acknowledges every open alert the page's filters show (all of
// them without filters), in one transaction, with an audit row for each. It
// says how many it acknowledged, and how many are left past the limit.
func (h *Handler) acknowledgeAll(c *gin.Context) {
	w, err := filter(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	w.Raw("a.status = 'open'")
	uid := auth.Current(c).UserID
	var ids []string
	err = db.InTx(c, h.conn, func(tx pgx.Tx) error {
		rows, err := tx.Query(c, `UPDATE alerts SET status = 'acknowledged', acknowledged_by = $`+strconv.Itoa(len(w.Args)+1)+`::uuid, acknowledged_at = now()
			WHERE id IN (SELECT a.id`+alertFrom+w.SQL()+` ORDER BY a.opened_at LIMIT `+strconv.Itoa(maxAcknowledge)+` FOR UPDATE OF a SKIP LOCKED)
			AND status = 'open' RETURNING id::text`, append(w.Args, uid)...)
		if err != nil {
			return err
		}
		ids, err = pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		entries := make([]audit.Entry, len(ids))
		for i, id := range ids {
			entries[i] = audit.Entry{ActorID: uid, Action: "acknowledge", ObjectType: "alert", ObjectID: id,
				Old: map[string]string{"status": "open"}, New: map[string]string{"status": "acknowledged", "how": "acknowledge all"}}
		}
		return audit.WriteMany(c, tx, entries)
	})
	if err != nil {
		httpx.Fail(c, db.Friendly(err))
		return
	}
	var left int64
	if len(ids) == maxAcknowledge {
		_ = h.conn.QueryRow(c, "SELECT count(*)"+alertFrom+w.SQL(), w.Args...).Scan(&left)
	}
	httpx.OK(c, http.StatusOK, gin.H{"acknowledged": len(ids), "left": left})
}
