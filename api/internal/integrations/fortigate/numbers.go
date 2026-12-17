package fortigate

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
)

// FortiOS sends some numbers as decimals (speed 1000.0), some in quotes, and
// this changes between versions. These read any of them.

type flexInt int

func (n *flexInt) UnmarshalJSON(b []byte) error {
	f, err := flexFloat(b)
	*n = flexInt(math.Round(f))
	return err
}

type flexUint uint64

func (n *flexUint) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	if u, err := strconv.ParseUint(s, 10, 64); err == nil {
		*n = flexUint(u)
		return nil
	}
	f, err := flexFloat(b)
	if f > 0 {
		*n = flexUint(f)
	}
	return err
}

func flexFloat(b []byte) (float64, error) {
	s := strings.Trim(string(b), `"`)
	if s == "" || s == "null" {
		return 0, nil
	}
	return strconv.ParseFloat(s, 64)
}

// UnmarshalJSON reads an interface's numbers whatever their JSON form, and the
// link flag as a boolean or "up".
func (s *IfaceStat) UnmarshalJSON(b []byte) error {
	type plain IfaceStat
	aux := struct {
		*plain
		Link     json.RawMessage `json:"link"`
		Mask     flexInt         `json:"mask"`
		Speed    flexInt         `json:"speed"`
		TxBytes  flexUint        `json:"tx_bytes"`
		RxBytes  flexUint        `json:"rx_bytes"`
		TxErrors flexUint        `json:"tx_errors"`
		RxErrors flexUint        `json:"rx_errors"`
	}{plain: (*plain)(s)}
	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}
	v := strings.Trim(string(aux.Link), `"`)
	s.Link = v == "true" || strings.EqualFold(v, "up")
	s.Mask, s.Speed = int(aux.Mask), int(aux.Speed)
	s.TxBytes, s.RxBytes, s.TxErrors, s.RxErrors = uint64(aux.TxBytes), uint64(aux.RxBytes), uint64(aux.TxErrors), uint64(aux.RxErrors)
	return nil
}

// UnmarshalJSON reads a tunnel's byte counters whatever their JSON form.
func (t *TunnelStat) UnmarshalJSON(b []byte) error {
	type plain TunnelStat
	aux := struct {
		*plain
		InBytes  flexUint `json:"incoming_bytes"`
		OutBytes flexUint `json:"outgoing_bytes"`
	}{plain: (*plain)(t)}
	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}
	t.InBytes, t.OutBytes = uint64(aux.InBytes), uint64(aux.OutBytes)
	t.Who = whoFrom(b)
	return nil
}

// UnmarshalJSON reads an interface's VLAN and bandwidth whatever their JSON form.
func (c *IfaceConfig) UnmarshalJSON(b []byte) error {
	type plain IfaceConfig
	aux := struct {
		*plain
		VLAN     flexInt `json:"vlanid"`
		UpKbps   flexInt `json:"estimated-upstream-bandwidth"`
		DownKbps flexInt `json:"estimated-downstream-bandwidth"`
	}{plain: (*plain)(c)}
	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}
	c.VLAN, c.UpKbps, c.DownKbps = int(aux.VLAN), int(aux.UpKbps), int(aux.DownKbps)
	return nil
}
