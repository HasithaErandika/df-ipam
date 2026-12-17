package fortigate

import (
	"net/netip"
	"strings"
)

func ok4(s string) bool {
	a, err := netip.ParseAddr(s)
	return err == nil && a.Is4() && !a.IsUnspecified()
}

// singleHost reads "10.0.0.5-10.0.0.5", "10.0.0.5/32",
// "10.0.0.5/255.255.255.255" or "10.0.0.5 255.255.255.255" as one address.
func singleHost(subnet string) string {
	subnet = strings.TrimSpace(subnet)
	a, b, found := strings.Cut(subnet, "-")
	if found {
		if a, b = strings.TrimSpace(a), strings.TrimSpace(b); a == b && ok4(a) {
			return a
		}
		return ""
	}
	if a, mask, ok := strings.Cut(strings.Replace(subnet, " ", "/", 1), "/"); ok && mask == "255.255.255.255" && ok4(a) {
		return a
	}
	if p, err := netip.ParsePrefix(subnet); err == nil && p.Bits() == 32 && p.Addr().Is4() {
		return p.Addr().String()
	}
	return ""
}
