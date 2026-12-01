package discovery

import (
	"fmt"
	"net/http"

	"dfipam/api/internal/platform/db"
	"dfipam/api/internal/platform/httpx"
	"dfipam/api/internal/validate"

	"github.com/gin-gonic/gin"
)

// mapLimit is how many addresses the map draws per segment. The rest are
// counted, and the segment's own page lists them all.
const mapLimit = 150

// mapSegmentDTO is one segment on the network map: its gateway and what the
// scanner saw on it. Evidence only, beside register and device state.
type mapSegmentDTO struct {
	ID      string       `db:"id" json:"id"`
	Name    string       `db:"name" json:"name"`
	Kind    string       `db:"kind" json:"kind"`
	VLAN    *int32       `db:"vlan" json:"vlan"`
	Network string       `db:"network" json:"network"`
	Gateway *string      `db:"gateway" json:"gateway"`
	Total   int64        `db:"-" json:"total"`
	Nodes   []mapNodeDTO `db:"-" json:"nodes"`
}

// mapNodeDTO is one address seen on a segment, with what the icon needs.
type mapNodeDTO struct {
	ID           string  `db:"id" json:"id"`
	SegmentID    string  `db:"segment_id" json:"-"`
	IP           string  `db:"ip" json:"ip"`
	MAC          *string `db:"mac" json:"mac"`
	Name         string  `db:"name" json:"name"`
	Hostname     string  `db:"hostname" json:"hostname"`
	Vendor       string  `db:"vendor" json:"vendor"`
	NICVendor    string  `db:"nic_vendor" json:"nicVendor"`
	Maker        string  `db:"maker" json:"maker"`
	Model        string  `db:"model" json:"model"`
	DeviceKind   string  `db:"device_kind" json:"deviceKind"`
	OSHint       string  `db:"os_hint" json:"osHint"`
	OpenPorts    []int32 `db:"open_ports" json:"openPorts"`
	Source       string  `db:"source" json:"source"`
	Platform     string  `db:"platform" json:"platform"`
	Online       bool    `db:"online" json:"online"`
	IsGateway    bool    `db:"is_gateway" json:"isGateway"`
	IsPrivateMAC bool    `db:"is_private_mac" json:"isPrivateMac"`
	Registered   bool    `db:"registered" json:"registered"`
	DeviceStatus *string `db:"device_status" json:"deviceStatus"`
	Known        bool    `db:"known" json:"known"`
	Alerting     bool    `db:"alerting" json:"alerting"`
	Total        int64   `db:"total" json:"-"`
	Rank         int64   `db:"rn" json:"-"`
}

const mapSegments = `SELECT s.id::text AS id, s.name, s.kind, s.vlan, s.network::text AS network, host(s.gateway) AS gateway
	FROM segments s ORDER BY s.kind, lower(s.name)`

// mapNodes takes every segment's sightings in one query, gateways first, and
// cuts each segment at mapLimit with its full count alongside.
const mapNodes = `SELECT * FROM (SELECT v.id::text AS id, v.segment_id::text AS segment_id, host(v.ip) AS ip, v.mac::text AS mac,
	COALESCE(NULLIF(d.name, ''), NULLIF(i.assigned_name, ''), v.hostname) AS name, v.hostname, v.vendor, v.nic_vendor, v.maker, v.model,
	v.device_kind, v.os_hint, v.open_ports, v.source, COALESCE(NULLIF(i.platform, ''), d.platform, '') AS platform,
	v.last_seen > now() - ` + recent + ` AS online, COALESCE(v.is_gateway OR v.ip = s.gateway, v.is_gateway) AS is_gateway, v.is_private_mac,
	i.id IS NOT NULL AS registered, d.status AS device_status, COALESCE(` + known + `, false) AS known, ` + alerting + ` AS alerting,
	count(*) OVER (PARTITION BY v.segment_id) AS total,
	row_number() OVER (PARTITION BY v.segment_id ORDER BY COALESCE(v.is_gateway OR v.ip = s.gateway, v.is_gateway) DESC, v.ip, v.last_seen DESC) AS rn` +
	findingFrom + `%s) m WHERE rn <= $%d ORDER BY segment_id, rn`

// netmap draws the network as the scanner sees it: each segment, its gateway
// and the addresses that answered within the chosen window.
func (h *Handler) netmap(c *gin.Context) {
	var w db.Where
	var v validate.V
	w.Raw("v.segment_id IS NOT NULL")
	seenFilter(c.DefaultQuery("seen", "now"), &w, &v)
	if err := v.Err(); err != nil {
		httpx.Fail(c, err)
		return
	}
	segments, err := db.All[mapSegmentDTO](c, h.conn, mapSegments)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	query := fmt.Sprintf(mapNodes, w.SQL(), len(w.Args)+1)
	nodes, err := db.All[mapNodeDTO](c, h.conn, query, append(append([]any{}, w.Args...), mapLimit)...)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	bySegment := make(map[string][]mapNodeDTO, len(segments))
	totals := make(map[string]int64, len(segments))
	for _, n := range nodes {
		bySegment[n.SegmentID] = append(bySegment[n.SegmentID], n)
		totals[n.SegmentID] = n.Total
	}
	for i := range segments {
		segments[i].Nodes = bySegment[segments[i].ID]
		if segments[i].Nodes == nil {
			segments[i].Nodes = []mapNodeDTO{}
		}
		segments[i].Total = totals[segments[i].ID]
	}
	httpx.OK(c, http.StatusOK, segments)
}
