package fortigate

import (
	"context"
	"strings"
)

// The firewall reads behind Network Links; the shapes they return are in linktypes.go.

func (c *Client) Interfaces(ctx context.Context) ([]IfaceStat, error) {
	var byName map[string]IfaceStat
	if err := c.get(ctx, "/api/v2/monitor/system/interface?include_vlan=true&include_aggregate=true", &byName); err != nil {
		return nil, err
	}
	out := make([]IfaceStat, 0, len(byName))
	for name, s := range byName {
		if s.Name == "" {
			s.Name = name
		}
		out = append(out, s)
	}
	return out, nil
}

// Tunnels reads the IPsec tunnels' live state.
func (c *Client) Tunnels(ctx context.Context) ([]TunnelStat, error) {
	var out []TunnelStat
	return out, c.get(ctx, "/api/v2/monitor/vpn/ipsec", &out)
}

// usageRaw is resource/usage's answer: per resource, its current value.
type usageRaw map[string][]struct {
	Current *flexInt `json:"current"`
}

// Usage reads current CPU, memory and session counts. FortiOS takes one
// resource per request (a comma list answers 400 on some versions), and
// without one returns them all; the all-in-one read is tried first.
func (c *Client) Usage(ctx context.Context) (Resources, error) {
	raw := usageRaw{}
	err := c.get(ctx, "/api/v2/monitor/system/resource/usage?interval=1-min", &raw)
	if err != nil || len(raw) == 0 {
		raw, err = c.usageEach(ctx)
	}
	if err != nil {
		return Resources{}, err
	}
	first := func(k string) *int {
		if len(raw[k]) > 0 {
			if v := raw[k][0].Current; v != nil {
				n := int(*v)
				return &n
			}
		}
		return nil
	}
	return Resources{CPU: first("cpu"), Memory: first("mem"), Sessions: first("session")}, nil
}

// usageEach reads CPU, memory and sessions one request each. It fails only
// when none could be read.
func (c *Client) usageEach(ctx context.Context) (usageRaw, error) {
	out := usageRaw{}
	var firstErr error
	for _, r := range []string{"cpu", "mem", "session"} {
		one := usageRaw{}
		if err := c.get(ctx, "/api/v2/monitor/system/resource/usage?resource="+r+"&interval=1-min", &one); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		out[r] = one[r]
	}
	if len(out) == 0 {
		return nil, firstErr
	}
	return out, nil
}

// InterfaceConfigs reads the configured interfaces.
func (c *Client) InterfaceConfigs(ctx context.Context) ([]IfaceConfig, error) {
	var out []IfaceConfig
	return out, c.get(ctx, "/api/v2/cmdb/system/interface", &out)
}

// IPsec reads every tunnel's phase 1 and phase 2 settings.
func (c *Client) IPsec(ctx context.Context) ([]Phase1, []Phase2, error) {
	var p1 []Phase1
	var p2 []Phase2
	if err := c.get(ctx, "/api/v2/cmdb/vpn.ipsec/phase1-interface", &p1); err != nil {
		return nil, nil, err
	}
	return p1, p2, c.get(ctx, "/api/v2/cmdb/vpn.ipsec/phase2-interface", &p2)
}

// Routes reads the static routes.
func (c *Client) Routes(ctx context.Context) ([]Route, error) {
	var out []Route
	return out, c.get(ctx, "/api/v2/cmdb/router/static", &out)
}

// DialUp says the tunnel is one remote user's dial-up connection.
func (t TunnelStat) DialUp() bool {
	return t.User() != "" || t.Parent != "" || strings.EqualFold(t.Type, "dialup")
}

// User is the dial-up connection's username, from whichever field the
// firewall puts it in.
func (t TunnelStat) User() string {
	for _, u := range []string{t.XAuth, t.Username, t.Who.User} {
		if u = strings.TrimSpace(u); u != "" {
			return u
		}
	}
	return ""
}

// Up says whether any of the tunnel's phase 2 selectors is up, and how many are.
func (t TunnelStat) Up() (int, int) {
	up := 0
	for _, p := range t.ProxyIDs {
		if strings.EqualFold(p.Status, "up") {
			up++
		}
	}
	return up, len(t.ProxyIDs)
}
