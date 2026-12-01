package integrations

import (
	"errors"
	"testing"

	"dfipam/api/internal/integrations/fortigate"
)

// Firewall and token problems are shown to the administrator; database errors never are.
func TestOnlyFirewallProblemsAreShown(t *testing.T) {
	cases := map[error]bool{
		errClient{errors.New("can't reach the FortiGate")}:        true,
		fortigate.ErrUndecryptable:                                true,
		errors.New(`ERROR: permission denied for table settings`): false,
	}
	for err, want := range cases {
		if got := reportable(err); got != want {
			t.Errorf("reportable(%q) = %v, want %v", err, got, want)
		}
	}
}
