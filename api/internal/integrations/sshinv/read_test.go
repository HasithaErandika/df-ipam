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

func TestParseFacts(t *testing.T) {
	out := "Linux\nfact:kernel=6.8.0-45-generic\nfact:arch=x86_64\nfact:hostname=app01\nUbuntu 24.04.1 LTS\nfact:os=Ubuntu 24.04.1 LTS\nfact:cpus=4\nfact:memoryMb=7962\nfact:uptimeSeconds=86400\nfact:evil=x\n" + mark + "\ndpkg\nbash\t5.2\n"
	inv := parse(out)
	if inv.OS != "Ubuntu 24.04.1 LTS" || inv.Facts["kernel"] != "6.8.0-45-generic" || inv.Facts["memoryMb"] != "7962" || inv.Facts["evil"] != "" || len(inv.Packages) != 1 {
		t.Fatalf("%+v", inv)
	}
}

func TestParseSections(t *testing.T) {
	out := "Linux\n" + mark + "\ndpkg\nkesl\t12.1.0.1297\n@@snap\nlxd\t5.21.2\tcanonical\n@@manual\nkaspersky\t-\t/opt\n"
	inv := parse(out)
	kinds := map[string]string{}
	for _, p := range inv.Packages {
		kinds[p.Name] = p.Kind + " " + p.Version
	}
	if kinds["kesl"] != "package 12.1.0.1297" || kinds["lxd"] != "snap 5.21.2" || kinds["kaspersky"] != "manual " {
		t.Fatalf("%v", kinds)
	}
	win := parse("Windows Server 2022\n" + mark + "\nwindows\nKaspersky Security 11\t11.0.1\tAO Kaspersky Lab\n@@role\nWeb Server (IIS)\t-\tWindows Server role\n")
	if len(win.Packages) != 2 || win.Packages[0].Kind != "program" || win.Packages[1].Kind != "role" {
		t.Fatalf("%+v", win.Packages)
	}
}
