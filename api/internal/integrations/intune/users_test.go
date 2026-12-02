package intune

import (
	"slices"
	"testing"
)

func TestDirectory(t *testing.T) {
	off, on := false, true
	d := directory([]User{
		{UPN: "A.Person@dialogfinance.lk", Mail: "a@dialogfinance.lk", Department: " Finance ", Enabled: &on},
		{UPN: "gone@dialogfinance.lk", Department: "IT", Enabled: &off},
		{UPN: "unknown@dialogfinance.lk"}, // no accountEnabled: never treated as disabled
	})
	if d.Departments["a.person@dialogfinance.lk"] != "Finance" || d.Departments["a@dialogfinance.lk"] != "Finance" {
		t.Errorf("departments by sign-in name and email: %v", d.Departments)
	}
	if !slices.Equal(d.Disabled, []string{"gone@dialogfinance.lk"}) {
		t.Errorf("disabled: %v", d.Disabled)
	}
	var none *Directory
	if none.departments() != nil {
		t.Error("an unread directory must keep the departments recorded before")
	}
}
