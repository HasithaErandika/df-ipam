# Status

What is built, what isn't, and what waits on others. Update this when a feature changes status. What each feature does is in [product/](product/overview.md).

## Built

| Area | Status |
| --- | --- |
| Foundation | 23 tables with RLS, policies and grants (18 core, 5 for Network Links); roles and permissions; route guard; audit in the same transaction; Docker (`db`, `migrate`, `backend`, `web`, and the link attachment volume) |
| Segments | Floor, server and cloud segments; DHCP pools; gateways (set or detected); host-address and pool checks, also on edit against the register; only private ranges swept; warnings for segments too large to scan, public or without a pool; private-MAC alerts and port checks per segment |
| IP register | Create, edit, release; Available candidate; range reservations; CSV, text and Excel import and export, including servers |
| Devices | Pending, approve, reject; register on approval; departments; import and export |
| Discovery | Ping, NetBIOS, TCP presence check for hosts that block ping, ARP table (ARP-only hosts too), DNS, mDNS, SSDP/UPnP, optional port checks (always on server networks); servers named as domain controller, database, Windows or Linux server from their ports; DF-Atlas's own server recorded as itself; network text cleaned of NUL bytes before storing; ARP MAC preferred over NetBIOS; NetBIOS computer name by name type, and the workgroup or domain; Windows version, full name and domain from the SMB handshake; device details apart from the network card; device icons from the evidence in order of reliability; red and orange for what needs attention; registered-elsewhere detection; findings with counts, shareable details and filters; segment pages with an address map; a network map of segments by gateway (FortiGate interface or router MAC) with every device seen, and a By type view; devices pending as soon as their segment is scanned; static addresses in use for 30 days after last seen; a failed segment scan keeps its alerts open |
| Steady scanning | One ICMP socket per scan; 100 pings and 100 TCP connections a second; full identification at most every 6 hours (15 minutes on Scan now), remembered across restarts; no rescan on restart; send failures reported; 90-day evidence and one-year closed-alert retention |
| Server checks | Every hour by default; two pings, then the check port; Down after N failures; response time recorded, Slow server alert over a limit; batched updates; environment severities |
| Alerts | Eleven rules (with Device left Intune and Not compliant in Intune), dedupe (device alerts per MAC), DHCP-aware conflicts, quiet reopen, summaries, batched writes, re-checked after every inventory change |
| Requests and reservations | One-step approval; holds with reminders, extend, convert, release |
| Notifications | Bell, email outbox (off by default), per-type preferences, hourly limit, daily and weekly summaries |
| Reports and audit | Ten reports in CSV, Excel and PDF (with Address use over time), plus three for network links; audit screen with filters and export |
| Roles and users | Roles set up by administrators from twenty permissions, six starting roles, never locked out; users given roles |
| Administration | Network setup (segments with import from text, environments, departments), Users and roles, Audit log, System (settings, FortiGate, Microsoft Intune) as separate pages; every edit confirmed with its list of changes |
| Imports | Devices, register and servers from CSV, text or Excel, and segments from FortiGate output; every import reviewed in a dry run first |
| Apache | Optional host Apache in place of the web container: site file, compose override, `make apache-up` and `make apache-web`; syntax and a live proxy test passed |
| FortiGate | Optional read-only ARP, DHCP leases (counted as present only when ARP confirms them) and VPN sessions with their user (IKEv2 dial-up users included), VPN kind and origin, read in parallel; VPN client pools as their own segment type, never swept |
| Server software | Software page in the sidebar: every readable server, read one or several at once over SSH; Find software across servers. Linux: dpkg, rpm or apk, snaps, Flatpaks and software installed by hand (`/opt`, `/usr/local`); Windows over WinRM (HTTP with NTLM message encryption, or HTTPS with the certificate trusted on first use) or OpenSSH: installed programs (machine and user) and server roles. WinRM tested against a fake NTLM server only, not a real Windows Server yet. System details and changes since the read before. Password asked each time and never stored; host key trusted on first read and checked after; reads and refused reads audited. Tested against an in-process SSH server, not yet against Dialog Finance's servers |
| VPN history | Firewall › VPN: sessions recorded every 2 minutes (user as the firewall names them, public → tunnel address, start, end, length, traffic), Read now, filters, paging and export; no Intune lookup. Tested with database tests, not yet against Dialog Finance's FortiGate |
| Microsoft Intune | Read every 15 minutes by default; the last read is applied again after every scan and FortiGate read, and the alert rules run straight after each read, so automatic approval is immediate. Optional read-only Graph read of managed devices: each discovered device's primary user, serial, maker and model, OS, compliance, disk encryption and last check-in, matched by MAC or a unique computer name. Needs the `DeviceManagementManagedDevices.Read.All` application permission with admin consent. Each read also lists Entra ID devices and their registered owner, matched by computer name (needs `Device.Read.All` and `User.Read.All`; the Graph query works against the tenant, but owners mostly cover registered devices, not hybrid-joined PCs). Optional, each off by default: automatic approval of pending devices Intune lists with a primary user (as Laptop, or Phone for iOS and Android), owners and departments kept in step, and people disabled in Entra ID deactivated; all audited as the system. Alerts for approved devices that left Intune and for non-compliant or unencrypted ones |
| Switches (SNMP) | Optional read-only SNMPv2c/v3: each device's switch port and VLAN from the MAC tables (uplinks left out), ARP evidence from layer 3 switches, LLDP neighbours; credentials sealed. Built and tested against recorded tables, not yet against the real switches |
| Address use over time | Daily peak per segment after each scan, kept two years: trend on each segment page, Address use over time report, fullest pools in the weekly summary |
| Network Links | Links with basic, technical, VPN, commercial and support details; providers; primary, secondary, backup and underlying links; overview with counts, per-currency costs and renewals; list with search, filters, sorting, column chooser and 10–100 rows; details page with change history; attachments on a private volume (15 MB, type checked against content); archive and restore; contract reminders at 90, 60, 30, 7 and 0 days; Excel template, import with dry run and confirmed updates, export with VPN subnet and related link sheets; links shown on segment pages and register entries; eight permissions with commercial information hidden server side. Not yet tried in a browser signed in through Entra ID, and the backup and restore of attachments has not been rehearsed |
| Firewall | Its own menu section: Live (interfaces with rates, VPN users, IPsec tunnels, SD-WAN health, load) and Import (networks and VPN pools as segments, devices to approve, named hosts as register entries, WAN lines and tunnels as network links), each confirmed before saving; the connection is in System > FortiGate, where it can be switched off and its token deleted. Tested against a simulated FortiOS API; **not yet tried against the real FortiGate** (none is connected in this setup). Monitor view for a wall screen, and a dashboard status line |
| Microsoft sign-in | Entra ID authorization code flow with PKCE and a nonce, pinned tenant, `@dialogfinance.lk` only, HttpOnly session cookie with idle and 10-hour limits, CSRF header, audited. The only way in, locally and on servers; the API won't start in production without it or HTTPS. Supabase and the development sign-in are removed |
| First administrator | `make admin EMAIL=…`; pending accounts that a person's first Microsoft sign-in takes over. **Add person** in Users and roles does the same from the screen, with any role |

## Known code debt

None against the house rules: every production file is under 200 lines and every function at complexity 15 or less, checked by `make lint-size` locally and in CI (tests are left out). Known gaps from the November 2026 review, not yet done:

- The Network Links import still runs a few queries per row inside one transaction (the register import is batched). The 55-second request limit now rolls a slow import back instead of letting it commit late.
- The Content-Security-Policy allows inline styles: the dialogs' scroll lock injects a `<style>` element. Removing it needs a nonce per page.
- Sign-in attempts are kept in the API's memory, which suits one API instance (as deployed). More instances would need them in the database.
- Self-approval of IP requests and a cap on sessions per person are policy decisions, not yet made.

## Not built

| Item | Why it matters | Waiting on |
| --- | --- | --- |
| ARP sweep on each floor VLAN from a trunk port | Every MAC, even with firewalls on. The software is ready: segment pages show which networks the server is on | A trunk port from the network team, and the VLAN addresses in netplan ([setup.md](operations/setup.md#mac-addresses-from-a-trunk-port)) |
| Reading the real switches over SNMP | Switch ports and MACs across routed networks. Built (System › Switches); CDP isn't read, only LLDP | Read-only SNMPv3 (or v2c) on the switches, allowed from the server |
| Reading the floor DHCP server directly | Exact DHCP or static, without relying on the pool range | Read access to the DHCP server. The FortiGate leases cover it if it serves DHCP |

## Waiting on others

| Item | From |
| --- | --- |
| The segment list, DHCP pools and server environments | Network team |
| The real server range (`172.168.x.x` or `172.16`–`172.31`) | Network team |
| Agreement to run port checks on company segments, and the TCP presence check (22, 445, 3389) | Security team |
| Alert email recipients, and who approves requests | IT management |
| An existing device list to import | Asset owners |
| A rehearsed deployment, backup restore and key rotation | Operations, see [runbooks.md](operations/runbooks.md) |

## Security to-do

- Delete the old Supabase project, now unused, and its keys.
- Run the [release checklist](engineering/security.md#release-checklist) before real data is loaded.
