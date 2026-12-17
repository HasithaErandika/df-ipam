package software

import (
	"testing"
	"time"

	"dfipam/api/internal/integrations/sshinv"
)

func TestDiff(t *testing.T) {
	old := []sshinv.Package{{Name: "openssl", Version: "3.0.2"}, {Name: "telnet", Version: "0.17"}, {Name: "bash", Version: "5.1"}}
	fresh := []sshinv.Package{{Name: "openssl", Version: "3.0.13"}, {Name: "bash", Version: "5.1"}, {Name: "nginx", Version: "1.24"}}
	c := diff(old, fresh, time.Now())
	if len(c.Added) != 1 || c.Added[0].Name != "nginx" || len(c.Removed) != 1 || c.Removed[0].Name != "telnet" ||
		len(c.Changed) != 1 || c.Changed[0].From != "3.0.2" || c.Changed[0].To != "3.0.13" {
		t.Fatalf("%+v", c)
	}
}
