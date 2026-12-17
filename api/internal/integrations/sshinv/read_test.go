package sshinv

import "testing"

func TestParseDebian(t *testing.T) {
	out := "Linux\nUbuntu 24.04.1 LTS\n" + mark + "\ndpkg\nopenssh-server\t1:9.6p1-3ubuntu13\nnginx\t1.24.0-2\nnginx\t1.24.0-2\n\x00\n"
	inv := parse(out)
	if inv.OS != "Ubuntu 24.04.1 LTS" || inv.Source != "dpkg" || len(inv.Packages) != 2 || inv.Packages[0].Name != "nginx" {
		t.Fatalf("%+v", inv)
	}
}

func TestParseWindowsAndAPK(t *testing.T) {
	inv := parse("Microsoft Windows Server 2022 Standard\r\n" + mark + "\r\nwindows\r\n7-Zip 23.01\t23.01\tIgor Pavlov\r\n")
	if inv.OS != "Microsoft Windows Server 2022 Standard" || len(inv.Packages) != 1 || inv.Packages[0].Publisher != "Igor Pavlov" {
		t.Fatalf("%+v", inv)
	}
	inv = parse("Linux\nAlpine Linux v3.20\n" + mark + "\napk\nmusl-1.2.5-r0\n")
	if len(inv.Packages) != 1 || inv.Packages[0].Name != "musl" || inv.Packages[0].Version != "1.2.5-r0" {
		t.Fatalf("%+v", inv)
	}
}

func TestEncode(t *testing.T) {
	if got := encode("ab"); got != "YQBiAA==" {
		t.Fatalf("encode: %s", got)
	}
}
