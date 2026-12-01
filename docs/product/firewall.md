# Firewall

The **Firewall** section of the menu is DF-Atlas's view of the connected FortiGate. DF-Atlas **only reads** the firewall, with GET requests over its REST API, and never changes it. The connection (address, read-only API token, VDOM, certificate check) is set in **System > FortiGate** (`system:manage`). There the whole connection can be switched off, which stops every read (scheduled, Read now, Test, Live and Import) and keeps the settings, and the stored token can be deleted, which also switches the scheduled read off.

The API token's admin profile needs read access to: System (interfaces, DHCP servers, status and resources), Network (routes), VPN (IPsec, SSL VPN), Firewall (addresses and virtual IPs), and User & Device (device identification). A part the profile can't read is named on screen, and the rest still works.

## Three ways the firewall is read

| | What | When | Stored |
| --- | --- | --- | --- |
| Scheduled read | Address table (ARP), DHCP leases, VPN sessions | Every N minutes, when switched on in System > FortiGate | Yes, as Discovery evidence (sightings), which raises alerts and feeds reports |
| Live | Interfaces and traffic, IPsec tunnels, VPN users, CPU, memory, sessions | Every 10 seconds while someone watches | No |
| Import | WAN lines and tunnels, networks, devices, servers | When someone presses Fetch | Only what people confirm |

Live doesn't replace the scheduled read: Discovery's alerts (unknown devices, conflicts, unregistered addresses) need evidence kept over time, and Live keeps nothing.

## Live

`/firewall/live` (`inventory:view` or `links:view`), read at most once every 10 seconds however many people watch:

- **At a glance:** WAN lines up (of all), IPsec tunnels up, VPN users (SSL and IPsec), CPU and memory with bars (amber from 70%, red from 85%), and sessions, with a live marker showing when the firewall was last read.
- **WAN lines:** a card per WAN or recorded interface: state, address, port speed, the network link it belongs to, errors, and download and upload rates worked out from the byte counters, each as a share of the link's bandwidth (or the port speed). A small chart draws both directions over the last 15 minutes against the bandwidth, with the reading under the pointer on hover; the browser gathers it while the page is open, and nothing is stored.
- **Other interfaces** (LAN, DMZ, VLAN, management) are hidden until **Show** is switched on.
- **VPN users:** everyone connected over SSL VPN or dial-up IPsec, with their tunnel address and where they connected from.
- **IPsec tunnels:** up, partly up or down (phase 2 selectors), down ones first, and traffic in and out.
- **Load:** CPU, memory and sessions.

People who may see network links also see which link each interface and tunnel belongs to, and a link's page shows a **Live from the firewall** card.

## Import

`/firewall/import` (the old `/firewall/review` address still opens it): fetch, look, tick, confirm. Nothing is saved before the confirmation, which lists every change. One **Fetch from firewall** reads everything the person may import. A tab per kind (Networks, Devices, Servers, Network links), each its own path (`/firewall/import/links`), shows how many items wait for a decision; each list opens on **To review** (new or different) with **All** a click away, has **Choose all** (every item listed, across pages), Shift-click to choose or clear a range from the last item clicked, pages of 25 (50, 100 or 200 on request), and one save bar stays at the bottom while something is chosen. What was saved is listed until dismissed.

| Tab | From the firewall | Becomes | Needs |
| --- | --- | --- | --- |
| Networks | LAN, DMZ and VLAN interfaces with a static address (network, gateway, VLAN, DHCP pool); SSL VPN tunnel pools and dial-up IPsec address ranges | Segments (DHCP, server, cloud or VPN client pool). A recorded segment shows its differences (gateway, VLAN, DHCP pool), which can be applied. Overlapping networks and sizes outside /16 to /30 can't be added | `network:manage` |
| Devices | Every MAC in the address table, DHCP leases and the firewall's device identification, with IP, hostname, system, vendor and kind, and the device's Intune user (from Microsoft Entra ID, as in Discovery) when one is known | Approved devices, with a name, type and platform suggested from what the firewall identified. Devices already decided show their decision | `inventory:edit` |
| Servers | Single-host address objects, inside addresses of virtual IPs, and DHCP reservations (with their MAC) | Register entries in the segment that holds them, with the object's name as Assigned to, a type (Server on server and cloud segments) and optional monitoring. Already registered addresses, addresses outside any segment and addresses inside the segment's DHCP pool (the register refuses those; approve the device instead) are shown with why, but can't be ticked | `inventory:edit` |
| Network links | WAN-role interfaces and IPsec tunnels | Network links, or updates to recorded ones; tunnels are linked to the line they run over. Saved after the server reads the firewall again | `links:create`, `links:edit` |

Networks, devices and servers are saved one at a time through the same routes as the rest of DF-Atlas, so every check, permission and audit record applies; a refused item is listed with the field-level reason the server gave (not just "invalid fields"), and the others still save. The firewall is fetched again afterwards.
