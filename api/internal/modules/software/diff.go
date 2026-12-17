package software

import (
	"sort"
	"strings"
	"time"

	"dfipam/api/internal/integrations/sshinv"
)

// maxChanges caps each list in one comparison.
const maxChanges = 500

type changed struct {
	Name string `json:"name"`
	From string `json:"from"`
	To   string `json:"to"`
}

// Changes is what differs from the read before: added, removed, and packages
// whose version moved (an upgrade, or a downgrade).
type Changes struct {
	Since   *time.Time       `json:"since"`
	Added   []sshinv.Package `json:"added"`
	Removed []sshinv.Package `json:"removed"`
	Changed []changed        `json:"changed"`
}

// versions maps each package name to its versions, joined: a name can be
// installed twice (kernels, 32- and 64-bit Windows programs).
func versions(list []sshinv.Package) map[string]string {
	out := map[string][]string{}
	for _, p := range list {
		out[p.Name] = append(out[p.Name], p.Version)
	}
	joined := make(map[string]string, len(out))
	for k, v := range out {
		sort.Strings(v)
		joined[k] = strings.Join(v, ", ")
	}
	return joined
}

// diff compares a read with the one before it.
func diff(old, fresh []sshinv.Package, since time.Time) Changes {
	c := Changes{Since: &since, Added: []sshinv.Package{}, Removed: []sshinv.Package{}, Changed: []changed{}}
	before, after := versions(old), versions(fresh)
	for _, p := range fresh {
		if _, ok := before[p.Name]; !ok && len(c.Added) < maxChanges {
			c.Added = append(c.Added, p)
		}
	}
	for _, p := range old {
		if _, ok := after[p.Name]; !ok && len(c.Removed) < maxChanges {
			c.Removed = append(c.Removed, p)
		}
	}
	names := make([]string, 0, len(after))
	for n := range after {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if was, ok := before[n]; ok && was != after[n] && len(c.Changed) < maxChanges {
			c.Changed = append(c.Changed, changed{Name: n, From: was, To: after[n]})
		}
	}
	return c
}
