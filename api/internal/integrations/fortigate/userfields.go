package fortigate

import (
	"encoding/json"
	"sort"
	"strings"
)

// FortiOS names a VPN user in different fields by kind and version:
// user_name (SSL), xauth_user (IPsec XAuth), username (IKEv2 with EAP or
// SAML), and others on some builds. Who reads whichever is there, so the
// Username the firewall shows is the one DF-Atlas shows.
type Who struct {
	User  string `json:"username"`
	Group string `json:"group"`
}

// userKeys are tried in order before any other field with "user" in its name.
var userKeys = []string{"user_name", "username", "xauth_user", "user", "eap_user", "eap_identity", "auth_user"}

// groupKeys hold the user's group, as a name or a list of names.
var groupKeys = []string{"group", "user_group", "usergroup", "groups", "group_name"}

// whoFrom reads the user and group from one entry of a monitor list.
func whoFrom(raw json.RawMessage) Who {
	var m map[string]json.RawMessage
	if json.Unmarshal(raw, &m) != nil {
		return Who{}
	}
	w := Who{User: firstOfKeys(m, userKeys), Group: firstOfKeys(m, groupKeys)}
	if w.User == "" {
		w.User = firstOfKeys(m, otherUserKeys(m))
	}
	return w
}

// firstOfKeys is the first of keys with text in m.
func firstOfKeys(m map[string]json.RawMessage, keys []string) string {
	for _, k := range keys {
		if v := textField(m[k]); v != "" {
			return v
		}
	}
	return ""
}

// otherUserKeys are any other fields with "user" in their name, sorted, for
// builds that use a name DF-Atlas doesn't know yet.
func otherUserKeys(m map[string]json.RawMessage) []string {
	var keys []string
	for k := range m {
		if strings.Contains(k, "user") && !strings.Contains(k, "agent") && !strings.Contains(k, "count") {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return keys
}

// textField reads a string, or a list of strings joined, from one field.
func textField(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return strings.TrimSpace(s)
	}
	var list []string
	if json.Unmarshal(raw, &list) == nil {
		return strings.TrimSpace(strings.Join(list, ", "))
	}
	var named []struct {
		Name string `json:"name"`
	}
	if json.Unmarshal(raw, &named) == nil {
		var names []string
		for _, n := range named {
			if n.Name != "" {
				names = append(names, n.Name)
			}
		}
		return strings.Join(names, ", ")
	}
	return ""
}

// UnmarshalJSON reads the session and who it belongs to.
func (s *sslSession) UnmarshalJSON(b []byte) error {
	type plain sslSession
	if err := json.Unmarshal(b, (*plain)(s)); err != nil {
		return err
	}
	s.Who = whoFrom(b)
	return nil
}

// UnmarshalJSON reads the tunnel and, for a dial-up connection, its user.
func (t *ipsecTunnel) UnmarshalJSON(b []byte) error {
	type plain ipsecTunnel
	if err := json.Unmarshal(b, (*plain)(t)); err != nil {
		return err
	}
	t.Who = whoFrom(b)
	return nil
}
