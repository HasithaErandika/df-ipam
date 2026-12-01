package admin

import (
	"encoding/json"
	"net/mail"
	"slices"
	"strconv"
	"strings"

	"dfipam/api/internal/validate"
)

// emailChanges adds the email switch and the team mailbox. The mailbox must be
// one address on a sign-in domain, or empty for none: it receives the alerts,
// requests and daily summary, so it never goes outside the company.
func (in settingsInput) emailChanges(v *validate.V, changes map[string]string) {
	if in.EmailEnabled != nil {
		changes[emailKey] = strconv.FormatBool(*in.EmailEnabled)
	}
	if in.TeamAddress == nil {
		return
	}
	addr := strings.TrimSpace(*in.TeamAddress)
	if a, err := mail.ParseAddress(addr); addr != "" && (err != nil || a.Address != addr) {
		v.Add("teamAddress", "Enter one email address, such as netops@dialogfinance.lk, or leave it empty.")
	} else if addr != "" && len(in.domains) > 0 && !onDomain(addr, in.domains) {
		v.Add("teamAddress", "Use an address on "+strings.Join(in.domains, " or ")+".")
	}
	b, _ := json.Marshal(addr)
	changes[teamKey] = string(b)
}

// onDomain says whether addr ends in @ one of domains, ignoring case.
func onDomain(addr string, domains []string) bool {
	at := strings.LastIndex(addr, "@")
	return at > 0 && slices.ContainsFunc(domains, func(d string) bool { return strings.EqualFold(addr[at+1:], d) })
}
