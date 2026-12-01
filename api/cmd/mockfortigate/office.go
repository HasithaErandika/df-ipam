package main

import (
	"fmt"
	"net/netip"
)

// networks is the head office as a FortiGate 100F would carry it: two internet
// lines, a trunk to the core switch with a VLAN per floor and purpose, and the
// SSL VPN tunnel interface. Gateways are the first address.
func networks() []iface {
	wan := func(name, alias, ip string, speed int) iface {
		return iface{Name: name, Alias: alias, Role: "wan", Type: "physical", Prefix: netip.MustParsePrefix(ip), Speed: speed, Up: true}
	}
	vlan := func(id int, alias, cidr, role string, pool [2]int, desc string) iface {
		return iface{Name: fmt.Sprintf("vlan%d", id), Alias: alias, Role: role, Type: "vlan", Parent: "port1", VLAN: id,
			Prefix: netip.MustParsePrefix(cidr), Speed: 10000, Up: true, Pool: pool, Desc: desc}
	}
	return []iface{
		wan("wan1", "ISP-A Fibre 500M", "203.0.113.2/29", 1000),
		wan("wan2", "ISP-B Backup 100M", "198.51.100.6/30", 1000),
		{Name: "port1", Alias: "Trunk to CORE-SW01", Role: "lan", Type: "physical", Speed: 10000, Up: true},
		vlan(10, "Floor1-Staff", "10.10.10.1/24", "lan", [2]int{20, 240}, "Ground floor: customer service, credit, recoveries"),
		vlan(20, "Floor2-Staff", "10.10.20.1/24", "lan", [2]int{20, 240}, "Finance, accounts, treasury"),
		vlan(30, "Floor3-Staff", "10.10.30.1/24", "lan", [2]int{20, 240}, "IT, risk, compliance, HR"),
		vlan(40, "Floor4-Exec", "10.10.40.1/24", "lan", [2]int{20, 240}, "Executive, legal, marketing"),
		vlan(50, "Staff-WiFi", "10.10.48.1/22", "lan", [2]int{20, 1000}, "Staff Wi-Fi, all floors"),
		vlan(60, "Guest-WiFi", "10.10.60.1/24", "lan", [2]int{20, 250}, "Guest Wi-Fi, internet only"),
		vlan(70, "Meeting-AV", "10.10.70.1/26", "lan", [2]int{10, 60}, "Meeting room screens and video bars"),
		vlan(80, "Printers", "10.10.80.1/27", "lan", [2]int{10, 29}, "Printers, by DHCP reservation"),
		vlan(90, "CCTV", "10.10.90.1/26", "lan", [2]int{}, "Cameras and NVRs"),
		vlan(100, "Net-Mgmt", "10.10.100.1/26", "lan", [2]int{}, "Switches, access points, UPS, leased-line router"),
		vlan(110, "Servers-Prod", "172.20.10.1/24", "lan", [2]int{}, "Production servers and hypervisors"),
		vlan(120, "Servers-DB", "172.20.12.1/26", "lan", [2]int{}, "Database servers"),
		vlan(130, "DMZ", "172.20.14.1/28", "dmz", [2]int{}, "Published servers"),
		vlan(140, "Backup-Storage", "172.20.16.1/27", "lan", [2]int{}, "Backup and storage"),
		{Name: "ssl.root", Alias: "SSL VPN interface", Type: "tunnel", Up: true},
	}
}

// fixed is a named device: on an interface at an offset, with its maker's MAC
// prefix, what the firewall identifies it as, and the address object naming it.
type fixed struct {
	iface        string
	at           int
	name, oui    string
	vendor, kind string
	os, osVer    string
	object, note string
}

var servers = []fixed{
	{"vlan110", 10, "DC01", "00:50:56", "VMware", "Server", "Windows", "Server 2022", "DC01", "Domain controller, DNS"},
	{"vlan110", 11, "DC02", "00:50:56", "VMware", "Server", "Windows", "Server 2022", "DC02", "Domain controller, DNS"},
	{"vlan110", 12, "FS01", "00:50:56", "VMware", "Server", "Windows", "Server 2022", "FS01", "File server"},
	{"vlan110", 13, "PRINT01", "00:50:56", "VMware", "Server", "Windows", "Server 2019", "PRINT01", "Print server"},
	{"vlan110", 14, "WSUS01", "00:50:56", "VMware", "Server", "Windows", "Server 2019", "WSUS01", "Windows updates"},
	{"vlan110", 20, "APP-LOS01", "00:50:56", "VMware", "Server", "Linux", "RHEL 9", "APP-LOS01", "Loan origination, node 1"},
	{"vlan110", 21, "APP-LOS02", "00:50:56", "VMware", "Server", "Linux", "RHEL 9", "APP-LOS02", "Loan origination, node 2"},
	{"vlan110", 22, "APP-CORE01", "00:50:56", "VMware", "Server", "Linux", "RHEL 9", "APP-CORE01", "Core finance application"},
	{"vlan110", 23, "APP-CORE02", "00:50:56", "VMware", "Server", "Linux", "RHEL 9", "APP-CORE02", "Core finance application"},
	{"vlan110", 24, "API-GW01", "00:50:56", "VMware", "Server", "Linux", "Ubuntu 22.04", "API-GW01", "Internal API gateway"},
	{"vlan110", 30, "WEB-INT01", "00:50:56", "VMware", "Server", "Windows", "Server 2022", "WEB-INT01", "Intranet (IIS)"},
	{"vlan110", 31, "MON01", "00:50:56", "VMware", "Server", "Linux", "Ubuntu 22.04", "MON01", "Monitoring"},
	{"vlan110", 32, "SIEM01", "00:50:56", "VMware", "Server", "Linux", "Ubuntu 22.04", "SIEM01", "Log collection"},
	{"vlan110", 33, "JUMP01", "00:50:56", "VMware", "Server", "Windows", "Server 2022", "JUMP01", "Admin jump host"},
	{"vlan110", 40, "ESX01", "d0:94:66", "Dell", "Server", "VMware ESXi", "8.0", "ESX01", "Hypervisor, PowerEdge R750"},
	{"vlan110", 41, "ESX02", "d0:94:66", "Dell", "Server", "VMware ESXi", "8.0", "ESX02", "Hypervisor, PowerEdge R750"},
	{"vlan110", 42, "ESX03", "d0:94:66", "Dell", "Server", "VMware ESXi", "8.0", "ESX03", "Hypervisor, PowerEdge R750"},
	{"vlan110", 45, "VCENTER01", "00:50:56", "VMware", "Server", "Linux", "Photon OS", "VCENTER01", "vCenter"},
	{"vlan120", 10, "SQL01", "00:50:56", "VMware", "Server", "Windows", "Server 2022", "SQL01", "SQL Server, primary"},
	{"vlan120", 11, "SQL02", "00:50:56", "VMware", "Server", "Windows", "Server 2022", "SQL02", "SQL Server, replica"},
	{"vlan120", 12, "ORA01", "00:50:56", "VMware", "Server", "Linux", "Oracle Linux 8", "ORA01", "Oracle, core finance"},
	{"vlan120", 13, "PG01", "00:50:56", "VMware", "Server", "Linux", "Ubuntu 22.04", "PG01", "PostgreSQL"},
	{"vlan130", 4, "WEB-PUB01", "00:50:56", "VMware", "Server", "Linux", "Ubuntu 22.04", "WEB-PUB01", "Public website"},
	{"vlan130", 5, "MAIL-GW01", "00:50:56", "VMware", "Server", "Linux", "Ubuntu 22.04", "MAIL-GW01", "Mail gateway"},
	{"vlan130", 6, "RPROXY01", "00:50:56", "VMware", "Server", "Linux", "Ubuntu 22.04", "RPROXY01", "Reverse proxy, customer portal"},
	{"vlan140", 10, "NAS01", "00:11:32", "Synology", "Storage", "Linux", "DSM 7.2", "NAS01", "File backups"},
	{"vlan140", 11, "NAS02", "00:11:32", "Synology", "Storage", "Linux", "DSM 7.2", "NAS02", "Offsite replica"},
	{"vlan140", 12, "BKP01", "d0:94:66", "Dell", "Server", "Windows", "Server 2022", "BKP01", "Backup server"},
}

var gear = []fixed{
	{"vlan100", 2, "CORE-SW01", "20:4c:03", "Aruba", "Switch", "ArubaOS-CX", "10.12", "CORE-SW01", "Core switch"},
	{"vlan100", 3, "CORE-SW02", "20:4c:03", "Aruba", "Switch", "ArubaOS-CX", "10.12", "CORE-SW02", "Core switch, standby"},
	{"vlan100", 11, "FL1-SW01", "20:4c:03", "Aruba", "Switch", "ArubaOS-CX", "10.12", "", ""},
	{"vlan100", 12, "FL2-SW01", "20:4c:03", "Aruba", "Switch", "ArubaOS-CX", "10.12", "", ""},
	{"vlan100", 13, "FL3-SW01", "20:4c:03", "Aruba", "Switch", "ArubaOS-CX", "10.12", "", ""},
	{"vlan100", 14, "FL4-SW01", "20:4c:03", "Aruba", "Switch", "ArubaOS-CX", "10.12", "", ""},
	{"vlan100", 40, "UPS-01", "00:c0:b7", "APC", "UPS", "", "", "UPS-01", "Server room UPS"},
	{"vlan100", 41, "UPS-02", "00:c0:b7", "APC", "UPS", "", "", "UPS-02", "Server room UPS"},
	{"vlan100", 50, "RTR-KANDY-LL", "4c:5e:0c", "MikroTik", "Router", "RouterOS", "7.14", "RTR-KANDY-LL", "Leased line to the Kandy branch"},
	{"vlan100", 51, "PBX01", "00:0b:82", "Grandstream", "VoIP", "", "", "PBX01", "IP-PBX"},
	{"wan1", 1, "ISP-A-GW", "00:e0:fc", "Huawei", "Router", "", "", "", ""},
	{"wan2", 1, "ISP-B-GW", "00:19:c6", "ZTE", "Router", "", "", "", ""},
	{"vlan90", 5, "NVR-01", "c0:56:e3", "Hikvision", "IP Camera", "", "", "NVR-01", "CCTV recorder, floors 1-2"},
	{"vlan90", 6, "NVR-02", "c0:56:e3", "Hikvision", "IP Camera", "", "", "NVR-02", "CCTV recorder, floors 3-4"},
}

// addFixed places servers, network gear, access points, cameras, printers and
// meeting-room screens. Most stay connected all the time.
func (w *world) addFixed() {
	for _, f := range append(append([]fixed{}, servers...), gear...) {
		w.hosts = append(w.hosts, host{IP: w.at(f.iface, f.at), MAC: w.mac(f.oui), Name: f.name, Vendor: f.vendor, Type: f.kind, OS: f.os, OSVer: f.osVer,
			Iface: f.iface, Object: f.object, Comment: f.note, Presence: 0.995})
	}
	for i := range 14 {
		w.hosts = append(w.hosts, host{IP: w.at("vlan100", 20+i), MAC: w.mac("70:4c:a5"), Name: fmt.Sprintf("FAP-F%d-%02d", i/4+1, i%4+1),
			Vendor: "Fortinet", Type: "Access Point", OS: "FortiAP", Iface: "vlan100", Presence: 0.99})
	}
	for i := range 24 {
		oui, vendor := "c0:56:e3", "Hikvision"
		if i%5 == 4 {
			oui, vendor = "3c:ef:8c", "Dahua"
		}
		p := 0.98
		if i == 17 {
			p = 0 // a dead camera, so the map shows one gone quiet
		}
		w.hosts = append(w.hosts, host{IP: w.at("vlan90", 11+i), MAC: w.mac(oui), Name: fmt.Sprintf("CAM-F%d-%02d", i/6+1, i%6+1), Vendor: vendor, Type: "IP Camera", Iface: "vlan90", Presence: p})
	}
	w.addPrinters()
	w.addScreens()
}

func (w *world) addPrinters() {
	makers := []struct{ oui, vendor, prefix string }{{"fc:3f:db", "HP", "NPI"}, {"00:17:c8", "Kyocera", "KM"}, {"64:eb:8c", "Epson", "EPSON"}}
	for i := range 10 {
		m := makers[i%3]
		mac := w.mac(m.oui)
		w.hosts = append(w.hosts, host{IP: w.at("vlan80", 10+i), MAC: mac, Name: fmt.Sprintf("%s%06X", m.prefix, seed(mac)&0xffffff), Vendor: m.vendor, Type: "Printer",
			Iface: "vlan80", Leased: true, Reserved: true, Comment: fmt.Sprintf("Floor %d printer %d", i/3+1, i%3+1), Presence: 0.97})
	}
}

func (w *world) addScreens() {
	screens := []struct{ oui, vendor, name, vci, os string }{
		{"8c:79:f5", "Samsung", "Samsung-QM55B-MR%02d", "udhcp 1.30.1", "Tizen"}, {"a8:23:fe", "LG", "LGwebOSTV-MR%02d", "udhcp 1.29.3", "webOS"},
		{"fc:f1:52", "Sony", "BRAVIA-4K-MR%02d", "android-dhcp-11", "Android TV"}, {"00:04:a5", "Barco", "ClickShare-CX50-MR%02d", "", "Linux"},
		{"00:04:f2", "Poly", "Poly-StudioX30-MR%02d", "android-dhcp-10", "Android"},
	}
	for i := range 14 {
		s := screens[i%len(screens)]
		kind := "TV"
		if s.vendor == "Barco" || s.vendor == "Poly" {
			kind = "Video conferencing"
		}
		w.hosts = append(w.hosts, host{IP: w.at("vlan70", 10+i), MAC: w.mac(s.oui), Name: fmt.Sprintf(s.name, i+1), VCI: s.vci, Vendor: s.vendor,
			Type: kind, OS: s.os, Iface: "vlan70", Leased: true, Presence: 0.9, Staff: true})
	}
}
