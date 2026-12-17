package scanner

import (
	"os"
	"slices"
	"strings"
)

// Kinds the scanner names from what a host answers. UPnP's own description,
// when a device gave one, wins over these.
const (
	kindThisServer = "DF-Atlas server (this machine)"
	kindDC         = "Domain controller"
	kindDatabase   = "Database server"
	kindWinServer  = "Windows server"
	kindLinux      = "Linux or Unix server"
	kindPrinter    = "Printer"
	kindCamera     = "Camera"
	kindApple      = "iPhone or iPad"
	kindMedia      = "TV or media player"
)

var (
	dbPorts      = []int{1433, 1521, 3306, 5432, 6379, 27017}
	servicePorts = []int{21, 25, 53, 80, 110, 143, 443, 8080, 8443}
)

// windowsServerBuilds are the Windows builds only Windows Server uses. Others
// (14393, 17763, 26100) are shared with desktop Windows, so they say nothing.
var windowsServerBuilds = map[string]string{"10.0.20348": "Windows Server 2022"}

func hasAny(ports []int, want []int) bool {
	return slices.ContainsFunc(want, func(p int) bool { return slices.Contains(ports, p) })
}

// classify names a host's kind from its open ports, Windows details and ping
// TTL, when UPnP didn't. serverSeg says the address is on a server network,
// where a host that answers SSH or Windows remote management is a server.
func classify(x *sighting, serverSeg bool) {
	if x.kind != "" {
		return
	}
	p := x.ports
	windows := x.windows.build != "" || x.source == "netbios" || strings.HasPrefix(x.os, "Windows")
	switch {
	case hasAny(p, []int{88}) && hasAny(p, []int{389}):
		x.kind = kindDC
	case hasAny(p, dbPorts):
		x.kind = kindDatabase
	case hasAny(p, []int{9100, 515, 631}):
		x.kind = kindPrinter
	case hasAny(p, []int{554, 37777}):
		x.kind = kindCamera
	case slices.Contains(p, 62078):
		x.kind = kindApple
	case hasAny(p, []int{8008, 8009}):
		x.kind = kindMedia
	case windows && (windowsServer(x.windows.build) || hasAny(p, []int{5985, 5986}) || (serverSeg && hasAny(p, []int{3389, 445}))):
		x.kind = kindWinServer
	case !windows && slices.Contains(p, 22) && (serverSeg || hasAny(p, servicePorts)):
		x.kind = kindLinux
	}
	if name := windowsServerBuilds[x.windows.build]; name != "" && !strings.Contains(x.os, "Server") {
		x.os = name
	}
}

func windowsServer(build string) bool {
	_, ok := windowsServerBuilds[build]
	return ok
}

// markOwn names this machine's own addresses: the scanner knows it runs here,
// whether or not it answers its own questions.
func markOwn(x *sighting) {
	x.kind = kindThisServer
	if x.hostname == "" {
		if name, err := os.Hostname(); err == nil {
			x.hostname = name
		}
	}
	if x.os == "" || strings.HasPrefix(x.os, "Linux, Android") {
		x.os = "Linux"
	}
}
