package software

import (
	"net/http"
	"strconv"
	"time"

	"dfipam/api/internal/audit"
	"dfipam/api/internal/auth"
	"dfipam/api/internal/platform/db"
	"dfipam/api/internal/platform/httpx"
	"dfipam/api/internal/platform/tabular"

	"github.com/gin-gonic/gin"
)

// maxExport bounds one download. Narrow the filters to get the rest.
const maxExport = 200_000

// exportPackages downloads All software as Excel (or CSV or text): every item
// on every server, with the list's filters.
func (h *Handler) exportPackages(c *gin.Context) {
	w, err := packageFilter(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	items, err := db.All[packageDTO](c, h.conn, packageColumns+packagesFrom+w.SQL()+packageOrder+" LIMIT "+strconv.Itoa(maxExport), w.Args...)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	rows := make([][]string, len(items))
	for i, p := range items {
		rows[i] = []string{p.Name, p.Version, p.Category, p.Kind, p.Publisher, p.Server, p.IP, p.OS, p.ReadAt.Format(time.RFC3339)}
	}
	h.send(c, "Software", "software", []string{"software", "version", "category", "foundIn", "publisher", "server", "ip", "operatingSystem", "readAt"}, rows)
}

// exportServers downloads the Servers tab: each server's last read, security
// software and changes, with the list's filters.
func (h *Handler) exportServers(c *gin.Context) {
	where, args, err := serverFilter(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	items, err := db.All[serverDTO](c, h.conn, serverColumns+serversFrom+where+serverOrder, args...)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	rows := make([][]string, len(items))
	for i, s := range items {
		rows[i] = []string{s.Name, s.IP, s.Segment, str(s.Environment), str(s.OS), num(s.PackageCount), s.Security, when(s.ReadAt), str(s.ReadBy),
			str(s.SSHUser), str(s.Method), strconv.Itoa(s.Added), strconv.Itoa(s.Removed), strconv.Itoa(s.Changed)}
	}
	h.send(c, "Servers", "software-servers", []string{"server", "ip", "network", "environment", "operatingSystem", "items", "securitySoftware",
		"readAt", "readBy", "account", "method", "added", "removed", "updated"}, rows)
}

// send writes the file in the asked format (Excel by default), audited.
func (h *Handler) send(c *gin.Context, sheet, name string, header []string, rows [][]string) {
	format := c.DefaultQuery("format", "xlsx")
	if _, ok := tabular.Formats[format]; !ok {
		httpx.Fail(c, httpx.Validation("format", "Choose Excel, CSV or text."))
		return
	}
	out, err := tabular.NewWriter(format, sheet, header)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	for _, r := range rows {
		_ = out.Write(r)
	}
	data, err := out.Bytes()
	if err == nil {
		err = audit.Export(c, h.conn, auth.Current(c).UserID, name, format, c.Request.URL.Query())
	}
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="`+name+`.`+format+`"`)
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, tabular.Formats[format], data)
}

func str(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func num(n *int) string {
	if n == nil {
		return ""
	}
	return strconv.Itoa(*n)
}

func when(t *time.Time) string {
	if t == nil {
		return "never"
	}
	return t.Format(time.RFC3339)
}
