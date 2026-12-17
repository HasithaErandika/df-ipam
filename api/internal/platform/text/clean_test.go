package text

import "testing"

func TestClean(t *testing.T) {
	cases := map[string]string{
		"DESKTOP-7Q2\x00\x00": "DESKTOP-7Q2",
		"Gi1/0/1\x00":         "Gi1/0/1",
		"a\x00b":              "ab",
		"bad\xffutf8":         "badutf8",
		"tab\there":           "tab here",
		"  Nimal’s Mac  ":     "Nimal’s Mac",
		"":                    "",
	}
	for in, want := range cases {
		if got := Clean(in); got != want {
			t.Errorf("Clean(%q) = %q, want %q", in, got, want)
		}
	}
	list := []string{"x\x00", "y"}
	CleanAll(list)
	if list[0] != "x" || list[1] != "y" {
		t.Fatalf("CleanAll: %q", list)
	}
}
