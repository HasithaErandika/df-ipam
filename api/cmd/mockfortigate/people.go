package main

import "fmt"

// departments by floor, with how many people sit there: 200 staff in all.
var departments = []struct {
	floor, people int
	code          string
}{
	{1, 26, "CS"}, {1, 22, "CRD"}, {1, 12, "REC"},
	{2, 22, "FIN"}, {2, 18, "ACC"}, {2, 10, "TRY"},
	{3, 18, "IT"}, {3, 12, "RSK"}, {3, 10, "CMP"}, {3, 10, "HR"},
	{4, 12, "EXE"}, {4, 10, "LGL"}, {4, 18, "MKT"},
}

var laptops = []struct{ oui, vendor string }{{"d0:94:66", "Dell"}, {"54:e1:ad", "Lenovo"}, {"3c:52:82", "HP"}}

// pool hands out DHCP addresses on an interface in order, as a FortiGate does.
type pool map[string]int

func (p pool) next(w *world, ifname string) string {
	f := w.iface(ifname)
	n := f.Pool[0] + p[ifname]
	p[ifname]++
	if n > f.Pool[1] {
		panic("DHCP pool full on " + ifname)
	}
	return w.at(ifname, n)
}

// addStaff gives each person a company laptop, wired on their floor or on
// staff Wi-Fi, and most of them a phone on Wi-Fi. Phones mostly use private MACs.
func (w *world) addStaff() {
	leases := pool{}
	n := 0
	for _, d := range departments {
		floor := fmt.Sprintf("vlan%d", d.floor*10)
		for range d.people {
			n++
			ifname := floor
			if w.r.IntN(100) < 30 {
				ifname = "vlan50"
			}
			if w.r.IntN(100) < 12 {
				w.hosts = append(w.hosts, host{IP: leases.next(w, ifname), MAC: w.mac("f0:18:98"), Name: fmt.Sprintf("DF-%s-MB%03d", d.code, n), Vendor: "Apple",
					Type: "Laptop", OS: "macOS", OSVer: "14", Iface: ifname, Leased: true, Presence: 0.85, Staff: true})
			} else {
				l := laptops[w.r.IntN(len(laptops))]
				w.hosts = append(w.hosts, host{IP: leases.next(w, ifname), MAC: w.mac(l.oui), Name: fmt.Sprintf("DF-%s-LT%03d", d.code, n), VCI: "MSFT 5.0", Vendor: l.vendor,
					Type: "Laptop", OS: "Windows", OSVer: "11", Iface: ifname, Leased: true, Presence: 0.88, Staff: true})
			}
			if w.r.IntN(100) < 65 {
				w.hosts = append(w.hosts, w.phone(leases.next(w, "vlan50"), "vlan50", 0.75, true))
			}
		}
	}
	// A few people still use a desktop at the ground-floor counters.
	for i := range 8 {
		l := laptops[i%len(laptops)]
		w.hosts = append(w.hosts, host{IP: leases.next(w, "vlan10"), MAC: w.mac(l.oui), Name: fmt.Sprintf("DF-CS-PC%03d", i+1), VCI: "MSFT 5.0", Vendor: l.vendor,
			Type: "Desktop", OS: "Windows", OSVer: "11", Iface: "vlan10", Leased: true, Presence: 0.95, Staff: true})
	}
	w.guests = leases
}

// phone is an iPhone or Android phone. iPhones and newer Android phones show a
// private MAC on Wi-Fi; some Android phones still show the real one.
func (w *world) phone(ip, ifname string, presence float64, staff bool) host {
	switch w.r.IntN(10) {
	case 0, 1, 2, 3, 4:
		return host{IP: ip, MAC: w.mac(""), Name: "iPhone", OS: "iOS", OSVer: "17", Vendor: "Apple", Type: "Mobile", Iface: ifname, Leased: true, Presence: presence, Staff: staff}
	case 5, 6:
		models := []string{"Galaxy-S23", "Galaxy-A54", "Galaxy-A34"}
		return host{IP: ip, MAC: w.mac("8c:f5:a3"), Name: models[w.r.IntN(len(models))], VCI: "android-dhcp-14", OS: "Android", OSVer: "14", Vendor: "Samsung",
			Type: "Mobile", Iface: ifname, Leased: true, Presence: presence, Staff: staff}
	default:
		models := []string{"Redmi-Note-12", "HUAWEI-nova-11", "OPPO-A78", "vivo-Y36"}
		return host{IP: ip, MAC: w.mac(""), Name: models[w.r.IntN(len(models))], VCI: "android-dhcp-13", OS: "Android", OSVer: "13", Type: "Mobile",
			Iface: ifname, Leased: true, Presence: presence, Staff: staff}
	}
}

// addGuests puts visitors' phones and laptops on guest Wi-Fi: rarely the same twice.
func (w *world) addGuests() {
	for i := range 30 {
		ip := w.guests.next(w, "vlan60")
		if i%4 == 3 {
			w.hosts = append(w.hosts, host{IP: ip, MAC: w.mac(""), Name: fmt.Sprintf("LAPTOP-%05X", w.r.IntN(1<<20)), VCI: "MSFT 5.0", OS: "Windows",
				Type: "Laptop", Iface: "vlan60", Leased: true, Presence: 0.35, Staff: true})
			continue
		}
		w.hosts = append(w.hosts, w.phone(ip, "vlan60", 0.35, true))
	}
}
