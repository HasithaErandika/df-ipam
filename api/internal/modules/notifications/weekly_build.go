package notifications

import (
	"fmt"
	"time"

	"dfipam/api/internal/auth"
	"dfipam/api/internal/notify"
)

// alertNames are the alert types as the app names them.
var alertNames = map[string]string{
	"unknown_device": "Unknown device", "unregistered_static": "Unregistered static IP", "register_misuse": "Registered IP misused",
	"unknown_server_ip": "Unknown server IP", "ip_conflict": "IP conflict", "server_down": "Server down", "server_mac_changed": "Server MAC changed",
	"rejected_device": "Rejected device back", "private_mac_device": "Private-MAC device", "server_slow": "Slow server",
	"device_left_intune": "Device left Intune", "noncompliant_device": "Not compliant in Intune",
}

// weekly builds the weekly summary for one person (p), or for the team
// mailbox (p nil). Contract dates go only to people who see link costs.
type weekly struct {
	w   weekFacts
	day time.Time
}

func (s weekly) build(p *auth.Principal) (notify.Email, bool) {
	var sections []notify.Section
	for _, sec := range []notify.Section{s.devices(), s.alerts(), s.pools()} {
		if len(sec.Rows) > 0 {
			sections = append(sections, sec)
		}
	}
	if p != nil && p.Has(auth.LinksCommercialView) {
		if sec := s.renewals(); len(sec.Rows) > 0 {
			sections = append(sections, sec)
		}
	}
	if len(sections) == 0 {
		return notify.Email{}, false
	}
	why := "You get this weekly summary because your role can export reports. Switch it off in Alerts › Email preferences."
	if p == nil {
		why = teamWhy
	}
	return notify.Email{
		Subject: "Weekly summary · week of " + s.day.Format("2 Jan"), Preheader: "Devices, alerts and address use over the last seven days",
		Heading:  "Weekly summary to " + s.day.Format("Monday 2 January"),
		Intro:    "The last seven days on the network: new devices and decisions, alerts raised, and how full the DHCP pools got.",
		Sections: sections, Action: notify.Action{Label: "Open DF-Atlas", Path: "/"}, Why: why,
	}, true
}

func (s weekly) devices() notify.Section {
	w := s.w
	sec := notify.Section{Title: "Devices"}
	row := func(tone, chip, text, path string) {
		sec.Rows = append(sec.Rows, notify.Row{Tone: tone, Chip: chip, Text: text, Path: path})
	}
	row("accent", fmt.Sprint(w.NewDevices), "new devices seen on the network", "/devices")
	if w.AutoApproved > 0 {
		row("ok", fmt.Sprint(w.AutoApproved), "approved automatically from Microsoft Intune", "/audit")
	}
	row("neutral", fmt.Sprint(w.PeopleDecide), "approved or rejected by people", "/audit")
	tone := "ok"
	if w.OldPending > 0 {
		tone = "warn"
	}
	row(tone, fmt.Sprint(w.Pending), fmt.Sprintf("unknown devices still pending, %d of them for over a week", w.OldPending), "/devices?status=pending")
	if w.Deactivated > 0 {
		row("warn", fmt.Sprint(w.Deactivated), "people deactivated because their Entra ID account was disabled", "/access/users")
	}
	return sec
}

func (s weekly) alerts() notify.Section {
	sec := notify.Section{Title: "Alerts raised this week"}
	for _, a := range s.w.Alerts {
		name := alertNames[a.Type]
		if name == "" {
			name = a.Type
		}
		sec.Rows = append(sec.Rows, notify.Row{Tone: "neutral", Chip: fmt.Sprint(a.Count), Text: name, Meta: fmt.Sprintf("%d still open", a.Open), Path: "/alerts"})
	}
	return sec
}

func (s weekly) pools() notify.Section {
	sec := notify.Section{Title: "DHCP pools at their fullest", Note: "The most addresses in each pool answering at once this week, and the week before."}
	for _, p := range s.w.Pools {
		pct := p.Peak * 100 / p.Size
		tone := "ok"
		if pct >= 90 {
			tone = "danger"
		} else if pct >= 75 {
			tone = "warn"
		}
		meta := fmt.Sprintf("%d of %d addresses", p.Peak, p.Size)
		if p.Last != nil {
			meta += fmt.Sprintf(" · %d%% the week before", *p.Last*100/p.Size)
		}
		sec.Rows = append(sec.Rows, notify.Row{Tone: tone, Chip: fmt.Sprintf("%d%%", pct), Text: p.Name, Meta: meta, Path: "/segments/" + p.ID})
	}
	return sec
}

func (s weekly) renewals() notify.Section {
	sec := notify.Section{Title: "Network link contracts ending in the next 60 days"}
	for _, c := range s.w.Renewals {
		sec.Rows = append(sec.Rows, notify.Row{Tone: "warn", Chip: c.End.Format("2 Jan"), Text: c.Code + " · " + c.Name, Path: "/network-links/" + c.ID})
	}
	return sec
}
