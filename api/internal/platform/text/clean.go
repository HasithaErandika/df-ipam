// Package text cleans strings that come from the network (DHCP, NetBIOS, SNMP,
// mDNS, firewalls, Microsoft Graph) before they are stored. PostgreSQL refuses
// NUL bytes and invalid UTF-8 in text ("invalid byte sequence for encoding
// UTF8: 0x00"), and one bad name would otherwise fail a whole batch.
package text

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Clean drops NUL and other control characters (tabs become spaces) and
// invalid UTF-8, and trims the result.
func Clean(s string) string {
	if isClean(s) {
		return strings.TrimSpace(s)
	}
	s = strings.ToValidUTF8(s, "")
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		switch {
		case r == '\t':
			return ' '
		case unicode.IsControl(r):
			return -1
		}
		return r
	}, s))
}

// CleanAll cleans every string in each list, in place.
func CleanAll(lists ...[]string) {
	for _, list := range lists {
		for i, s := range list {
			list[i] = Clean(s)
		}
	}
}

func isClean(s string) bool {
	return utf8.ValidString(s) && strings.IndexFunc(s, unicode.IsControl) < 0
}
