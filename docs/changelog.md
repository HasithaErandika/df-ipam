# Changelog

What changed, day by day, on branch `lite`. Newest first. The specification is in [product/](product/overview.md); what is and isn't built is in [status.md](status.md).

## 2026-12-18

**Go 1.26.12.** `go.mod` and `api/Dockerfile` (new pinned digest) move to Go 1.26.12, which fixes five standard-library issues `govulncheck` found reachable from our code: GO-2026-7052, GO-2026-7051 and GO-2026-7049 in `net/http` (the FortiGate and WinRM clients), and GO-2026-7039 and GO-2026-7037 in `mime/multipart` (network link attachment uploads). `govulncheck` reports nothing again.

**Lighter dashboard and VPN summary.** The dashboard counted devices in four passes and IP addresses in four; it now makes one pass over each, and "new in the last hour" uses the `last_seen` index instead of reading every sighting. The VPN summary read all 400 days of session history on every refresh; it now reads only open sessions and the last 7 days, with the oldest session found through its index. Results are unchanged.

**Read now has its own permission.** Read now on Firewall › VPN contacts the FortiGate, so it needs the new **Read VPN sessions now** (`vpn:read`) instead of `vpn:view`, which now only shows the history. Migration 000045 gives it to roles that see the VPN and also hold `network:manage` or `inventory:edit` (such as network engineer); view-only roles such as security auditor keep the history, read every two minutes, without the button.

**Software read errors stay short.** A software read that failed for an unexpected reason showed the SSH or WinRM library's own error, which can carry the server's response. It now says the read failed, and the full reason goes to the API log. A server that signs in but gives no list, and a server that times out, get their own messages.

**Switch reads can't deadlock with scans.** Saving switch reads now locks the sightings it will change first, in the same (address, MAC) order the scanner and FortiGate use, so a switch read that overlaps a scan waits instead of failing.

## 2026-12-17

**Counts stay right.** The bell's unread count, the open alerts, and the devices and IP requests waiting were checked once a minute and not after changes, so they lagged after approving, deciding or acknowledging. They now refresh after every change anywhere in the app, every 30 seconds, and when you come back to the tab. The Alerts page's Active tab counts what still needs acknowledging, like the menu badge and the bell, and says how many are acknowledged but still open. Opening a notification marks it read without a toast.

**Acknowledge all alerts at once.** The Alerts page has **Acknowledge all** (with `alerts:manage`): after a confirmation it acknowledges every open alert the filters show, or all open alerts without filters, in one transaction with an audit row for each, and says how many. Up to 5,000 at a time; it says if more are left.

**Software and VPN permissions.** New permissions for roles: **See installed software** (`software:view`), **Read software from servers** (`software:read`, which sends credentials) and **See VPN users and history** (`vpn:view`, personal data). Their endpoints, reports and menu items check them. Migration 000044 gives the starting roles what fits them (network engineer all three, IT officer software, security auditor software and VPN, viewer and requester see software) and other roles what they could already do.

**Reports in Sri Lanka time, and new reports.** Report times and date ranges followed the database's UTC clock, 5½ hours off the screens; they now use Sri Lanka time. New reports: Installed software, Software by server, Software by category and VPN session history, each as CSV, text, Excel or PDF. The old "VPN sessions" report is now "VPN addresses".

**One message per read.** Read now (FortiGate, Intune, switches) said "reading now" and then showed a failure; it now waits and says once whether the read worked or why it failed. Reading software from several servers says success only when every server was read. The Security software column is gone from the Software page.

**Software exports to Excel.** All software (every item on every server, with its server, address, category, version, publisher and operating system), the Servers tab (each server's last read, security software and changes) and one server's own list download as Excel, with the filters on screen. Each export is in the audit log.

**Software is categorised.** Every item read has a category: Security and antivirus, Remote access, Backup, Databases, Web and application servers, Virtualisation and containers, Monitoring and management agents, Office and productivity, Web browsers, Communication, Media and graphics, Development tools, Runtimes and frameworks, Drivers and hardware, Windows Server roles, Operating system and libraries, and **Other** for the rest (such as in-house applications). One database function decides it (migration 000043), so a server's details and All software always agree; earlier reads are categorised too. A server's list has category chips with counts; All software filters by category and shows on how many servers each is found; the Servers tab names each server's security software, or says none was found.

**The firewall's Username.** VPN users, dial-up tunnels and the VPN history show the **Username** the FortiGate shows, from whichever field its version uses (`user_name`, `username`, `xauth_user` and others), with the user's **group**. A connection the VPN lists leave unnamed takes the name the firewall has signed in at that address (User & Authentication › Firewall Users). The group is kept in the history (migration 000043) and searchable.

**Software reads show without searching.** The Servers tab put never-read servers first, so with many of them a server just read sat on the last page and was only found by searching; it now lists the most recently read first. The second tab, now **All software**, lists every item read on every server straight away instead of waiting for a search.

**FortiOS 7 ARP table read.** FortiOS 7 lists the ARP table at `/api/v2/monitor/network/arp` and has no `/api/v2/monitor/system/arp`, so the scheduled read failed with "this FortiOS version has no /api/v2/monitor/system/arp endpoint". The new address is read first, and the old one on firewalls that only have it.

**Windows without OpenSSH.** Software can now be read over **WinRM**, which Windows Server has on by default: HTTP 5985 with NTLM sign-in and every message encrypted (the password isn't sent), or HTTPS 5986 with the certificate trusted on the first read and checked after, like an SSH key. Choose SSH, WinRM or WinRM over HTTPS when reading; the Software page shows whether SSH or WinRM answered at the last scan, and the scanner now checks 5986 too (migration 000042). A failed server can be retried from the read dialog.

**Installed software shows in a server's details again.** After a read, Servers › a server listed only a count with a link; the full list (search, type filter, pages), the system's details and the changes are back, and reading there refreshes the Software page.

**VPN as the firewall reports it.** Live's IPsec tunnels list every tunnel again, dial-up connections included (marked Dial-up, with their user and parent tunnel, and in and out totals); VPN users include dial-up connections without a user name. The VPN tab no longer looks people up in Intune: user names are the firewall's own. **Read now** on the VPN tab, and **Read again** when Live couldn't read everything.

**Dependencies.** `golang.org/x/net` 0.64.0 fixes two HTTP vulnerabilities. Three more are in Go's standard library and need the build image moved to Go 1.26.12.

**Software page.** A new **Software** item in the sidebar lists every server that can be read, never read first, with its last read, what changed and whether SSH answered at the last scan. **Read a server** finds servers by name or IP and reads one or several with one account (typed each time, never stored), each with its own result and a "trust the new key" retry. **Find software** shows which servers have a program and which version. Reads now also list snaps, Flatpaks and software installed by hand on Linux, the signed-in account's programs and server roles on Windows (Kaspersky, Office, SQL Server and so on were already listed), the system's details (host name, kernel, architecture, CPUs, memory, uptime) and what was added, removed or updated since the read before (migration 000041).

**VPN history (Firewall › VPN).** VPN sessions are now recorded every 2 minutes (migration 000040): who, from which public address, to which tunnel address, when, until when, for how long and how much traffic. Each person is linked to their Intune devices (compliance, encryption, where Discovery last saw each), their DF-Atlas account and their 30-day use. Filters, paging and export.

**Firewall Live is clearer.** Dial-up IPsec connections are listed with the VPN users instead of inflating the site-to-site tunnel count; VPN users show from → to, how long and how much, and link to their history; every table has search and pages; duplicate rows from the firewall are merged.

**Intune approves devices straight away, and is read every 15 minutes.** Automatic approval only ran when the next scan's alert rules did, and an Intune read (hourly) only matched the sightings that existed at that moment, so a device that appeared or took a new address after a read waited up to an hour or more. Now the alert rules run straight after each Intune read; the last read is kept and applied again after every scan and FortiGate read, so new devices are matched (and approved, when that is on) within the scan that finds them; and saving the settings starts a read. The default interval is 15 minutes, as for user networks (migration 000038 moves installs still at 60). People, Intune devices and Entra ID devices are read at the same time with one token.

**"invalid byte sequence for encoding UTF8: 0x00" fixed.** Some switches (SNMP port names), NetBIOS, DHCP and SMB answers carry NUL bytes, which PostgreSQL refuses, failing the whole batch they were in. Text from the scanner, the FortiGate, switches and Microsoft Graph is now cleaned of NUL, other control characters and invalid UTF-8 before it is stored.

**FortiGate CPU and memory read again.** Some FortiOS versions answer 400 to `resource/usage?resource=cpu,mem,session`. Live now asks for all resources at once without the list, and falls back to one request per resource.

**VPN users read correctly.** IPsec dial-up users who sign in with IKEv2 (FortiClient with EAP or SAML) are named in `username`, not `xauth_user`, so they showed no user and were left out of Live's VPN users. Both are read now. Tunnel addresses written as `a.b.c.d/255.255.255.255` and phase 2 status in capitals are understood, and a web-mode SSL session no longer shows an empty tunnel address. The ARP table, leases and both VPN lists are read in parallel.

**Servers are identified.** Server networks always have their ports checked, and Kerberos (88) and LDAP (389) were added to the ports checked. A host is named a Domain controller, Database server, Windows server or Linux or Unix server from its ports, Windows build and network. DF-Atlas's own server is recorded as "DF-Atlas server (this machine)" with its host name and MAC, even when it doesn't answer its own ping.

**No more "DHCP: not registered".** A DHCP address changes, so it is never registered: approving the device is the decision. The badge only repeated that on every floor device, so the Register column is now blank for them in Discovery and on segment pages, and the finding details leave the Register row out.

**Installed software over SSH** ([register.md](product/register.md#installed-software-read-over-ssh)). A server's details can list its installed software, read over SSH with a username and password typed for that read and never stored. Linux (dpkg, rpm, apk) and Windows (OpenSSH with PowerShell). The server's SSH key is trusted on the first read and checked after. New table `server_software` (migration 000039).

**FortiGate Live and Monitor are more resilient.** Live firewall responses are normalized at the browser boundary so malformed timestamps, arrays, counters, VPN rows or link matches show safe defaults instead of taking down both screens. The FortiGate test result is also rendered safely when an older proxy or API returns an unexpected error shape. Added regression coverage for both paths.

**Clearer errors and stronger browser protections.** Error panels now have useful titles, accessible announcements and more specific guidance for expired sessions, permissions, missing records, oversized uploads, FortiGate gateway failures and timeouts. The API, Nginx and Apache paths now send clickjacking and browser-capability protections (`X-Frame-Options` and `Permissions-Policy`). Invalid FortiGate status JSON is rejected clearly, and a partial auth configuration no longer panics while checking session status.

**Editing a segment saves again.** Saving a segment without a DHCP pool or gateway (for example, changing a DHCP network to Server) failed with "The values do not fit the selected segment or allowed format": the register check cast an empty pool or gateway to an address. Blank values are now skipped.

**Server networks are swept once a day by default** (was every 10 minutes; migration 000037 changes the setting only where it was still 10). "Seen recently" now follows the user-network interval alone (twice it, at least 10 minutes), so the daily server sweep doesn't stretch it to two days. Monitored servers are still checked every 5 minutes.

**The segment form says what stops it saving.** A list of each problem by field sits at the top of the form and scrolls into view, so an error on a field out of sight is never silent, and a DHCP pool left over after changing the type no longer blocks the save.

**FortiGate reads accept decimal numbers.** FortiOS sends interface speed as `1000.0` on some versions, which stopped the read ("cannot unmarshal number 0.0 ... speed"). Interface, tunnel and usage numbers are now read as whole numbers, decimals or quoted numbers.

**Setup's firewall table** lists every port the scanner uses: TCP 445, 3389 and 22 and SNMP were missing.

## 2026-12-02

**Microsoft Intune and Entra ID do more** ([discovery.md](product/discovery.md#microsoft-intune-optional-read-only)). Three new switches in System › Microsoft Intune, each off by default and each change audited as the system:
- **Approve Intune devices automatically.** Each alert rules run approves pending devices Intune lists with a primary user (matched by MAC or a unique computer name; compliance isn't required). Fills only blank fields: name, owner (primary user), department (their Entra ID department, when Departments has it), platform and type (Laptop, or Phone for iOS and Android). Rejected devices stay rejected; no address is registered.
- **Keep owners and departments in step.** An approved device whose Intune primary user changes takes the new owner, and their department.
- **Deactivate people disabled in Entra ID.** After each read, people whose Microsoft account is disabled lose access and are signed out.
- Each read now also lists Entra ID's people (`User.Read.All`) for departments and disabled accounts; System › Microsoft Intune shows their count, errors and how many were deactivated. The finding details show the user's department.

**Two new alerts** ([alerts.md](product/alerts.md#rules)): **Device left Intune** (an approved device missed the latest successful Intune read but is still on the network) and **Not compliant in Intune** (non-compliant or unencrypted). Both Medium, one per MAC.

**Add person** in Users and roles: a work email and a role before someone's first sign-in; their first Microsoft sign-in takes the account over, as with `make admin`. Nobody can give a role holding more than their own. New endpoint `POST /users`.

**Weekly summary email** ([alerts.md](product/alerts.md#email)), Monday at the daily summary's hour, to the team mailbox and everyone whose role can export reports (switch it off in Alerts › Email preferences): new devices, auto-approved and decided by people, still pending, people deactivated, alerts raised by kind, the ten fullest DHCP pools against the week before, and link contracts ending within 60 days for commercial viewers.

**Address use over time.** After each scan the day's peak per segment (register entries, addresses answering, DHCP pool use) is kept for two years (migration 000034, table `segment_usage`). Each segment page has an **Address use over time** chart (30 days, 90 days, a year; days at 90% of the pool in red, details on hover), there is an **Address use over time** report, and the weekly summary lists the fullest pools. New endpoint `GET /segments/{id}/usage`.

**Switches over SNMP** ([discovery.md](product/discovery.md#switches-over-snmp-optional-read-only)). New **System › Switches**: add switches with SNMPv3 or v2c read-only credentials (sealed with `SECRET_ENCRYPTION_KEY`, never returned), Test, Read now and a schedule (off by default, every 15 minutes). Reads the bridge MAC tables, port names, ARP tables and LLDP neighbours with GET and GETBULK only. Each device is placed on its edge port, leaving out uplinks; the switch, port and VLAN show in Discovery's device details, and layer 3 switches' ARP tables add evidence. Migration 000035 (table `switches`, `sightings.switch_*`). Library `github.com/gosnmp/gosnmp` v1.47.0. Not yet tried against the real switches.

**MAC addresses from a trunk port.** The scanner records at each scan whether the server has an address on each segment (migration 000036, `segments.on_link`), and each segment page says whether MACs are read directly. [setup.md](operations/setup.md#mac-addresses-from-a-trunk-port) shows the netplan VLAN setup for a trunk port.

**Laptop is the default device type.** The approve dialog, Add device, Discovery's suggestion for Windows devices and Firewall › Import › Devices suggest Laptop instead of PC.

Tests: database tests for the Intune automation, the new alerts, Add person, leavers, switch credentials and SNMP saving (`make test-db` now runs the SNMP package too); unit tests for reading Entra ID people, the weekly summary and placing MACs on switch ports. 23 tables now (18 core).

## 2026-12-01

**DF-Atlas 1.0.2** (`web/package.json`, `api/openapi.yaml`, the server's start-up log): the security fixes, Firewall › Live and the Monitor's firewall summary below.

**DF-Atlas 1.0.1** (`web/package.json`, `api/openapi.yaml`, the server's start-up log): the network map and the development mock FortiGate below.

**Network map** ([discovery.md](product/discovery.md#network-map)). Discovery has a **Map** tab: each segment hangs on what routes it (the FortiGate interface that is its gateway, with up or down, or the router whose MAC answers at the gateway), with every address the scanner saw on it as its device icon, coloured by state (known, not in the register, unknown device, open alerts, not answering). **By type** counts each segment's devices by kind. Window: connected now, 24 h or 7 days; up to 150 addresses per segment. Selecting an icon opens its finding. It is a logical map from scans, not cabling. Drawn as a tree from left to right (down on a phone), with search, segment type, and Needs attention only. New read-only endpoint `GET /discovery/map` (`inventory:view`); no schema change.

**Mock FortiGate for development** (`api/cmd/mockfortigate`, `make mock-fortigate`). A stand-in FortiGate 100F (FortiOS 7.4.4) with its own invented head office, so the Firewall, Import and Discovery screens can be seen working end to end. It answers every read-only call DF-Atlas makes, in FortiOS's format: the response envelope, the API token as a bearer header or `access_token`, GET only, the `root` VDOM, VLANs only with `include_vlan=true`, and 404 for anything else. The office: two internet lines, a trunk with 14 VLANs (four floors, staff and guest Wi-Fi, meeting rooms, printers, CCTV, network management, production and database servers, DMZ, backup), 8 DHCP servers with printer reservations, 54 address objects naming servers and network gear, 3 published servers, 4 IPsec tunnels and dial-up and SSL VPN users. 481 devices: about 200 staff with laptops (and most with a phone), desktops at the counters, guests, 28 servers and hypervisors, switches, 14 access points, UPSs, a leased-line router, 10 printers, 26 cameras and NVRs, and 14 TVs and video bars. Devices come and go every 10 minutes and staff devices keep Colombo working hours; byte counters grow with what is connected. With `APP_ENV=production` it needs `CONFIRM=yes`. Invented MACs have `df` as their fourth byte; `make mock-fortigate-clean` deletes the sightings, alerts and undecided devices it caused.

**Discovery: one Segments tab.** The Map tab is now part of Segments, so the same segments aren't shown in two tabs: **Cards / Map / By type**, each a path (`/discovery/segments`, `/discovery/segments/map`, `/discovery/segments/types`). Old addresses (`/discovery/map`, `?layout=map`, `?show=types`) open the right one.

**Tabs are paths, not query strings.** Firewall › Import's kinds are `/firewall/import/networks`, `/devices`, `/servers` and `/links` (was `?show=links`; old links still work). A page tab now stays highlighted on the paths under it.

**Database and security review** (no change in behaviour for people using the app).
- **Indexes on foreign keys** (migration 000032). Deleting or archiving a segment, device, address, reservation or environment no longer scans every alert or request to check its references.
- **Database timeouts.** Every connection has `statement_timeout` 120 s and `idle_in_transaction_session_timeout` 300 s, so a stuck background job (scanner, alert rules, email) can't hold a connection or its locks.
- **No database error text on screen.** System › FortiGate › Test connection and the network links import showed a raw database error if one happened; they now show the usual "Something went wrong" with a reference, and the detail goes to the server log. Firewall and token problems are still shown as before.
- **Checked, nothing to fix:** every transaction is rolled back or committed and every result set closed (no connection leaks); every table has row-level security; the app role can't change or delete audit rows and has no special powers; exports are protected against spreadsheet formulas; sign-in uses PKCE, a nonce and one-time state; `govulncheck` and `pnpm audit` find no known vulnerabilities.

**Screens that no longer vanish when they can't load.** The dashboard's Network links card shows loading rows, and a "Couldn't load" line with **Try again** on failure; so do the linked network links on segment and register pages, and the severity counts on Alerts. A Discovery link to a finding that no longer exists (`?finding=…`) says so instead of opening nothing.

**Fix: Firewall › Import › Servers offered DHCP reservations inside the pool, which then all failed** with "The request has invalid fields". The register refuses DHCP pool addresses however they are added (they change; the device is approved instead), so reservations inside the pool, such as printers reserved in a pool that covers their addresses, are now shown as **In the DHCP pool** with that reason and can't be ticked. Any refused item now shows the server's field-level reason (for example "This IP is inside the DHCP pool…"), on every Import tab. Unit test added.

**Firewall › Import: pages, Shift-click and Intune users.** Each tab (Networks, Devices, Servers, Network links) shows 25 at a time with page controls (50, 100 or 200 on request); Devices no longer stops at 300. Shift-click a checkbox to choose or clear every item between it and the last one clicked, across pages, as in a file manager; **Choose all** takes everything listed, not just the page. Devices show their Intune user (from Microsoft Entra ID, matched by MAC as in Discovery), and the search finds them by user. Tests for the range rule and the Intune user.

**Charts are true to the clock.** The Monitor's WAN traffic and each WAN line's chart in Firewall › Live spaced readings evenly by count, so a missed reading (a hidden browser tab pauses them, or the firewall didn't answer) squeezed time together, times were in the browser's zone, and the right edge said "now" however old the last reading was. Now each reading sits at the time the firewall gave it, over a fixed window of 15 minutes (on the Monitor and on each WAN line in Live) ending at the latest reading; missed readings leave a gap instead of a straight line; ticks fall on round Sri Lanka times; hover shows the nearest reading with its time (`web/src/lib/timeAxis.ts`, with tests).

**Monitor: each figure once.** Servers down, unknown devices, online devices, VPN users, links in service and tunnels up each appeared in two or three places. Now: servers down and monitored are the tile (Server health keeps how many checked servers answer and the bars by environment); online and unknown devices are tiles (Networks keeps registered of usable addresses); VPN users and tunnels up are in Firewall live only (the VPN tile became **New in the last hour**); the Network links panel drops its figure row (in service is the tile, the VPN kinds are in its type list); each WAN line appears once, with its rates and use, in Firewall live (no second list under the chart, which is taller instead).

**Monitor: fuller panels, less empty space.** Networks adds the address space (online now, unknown devices, new in the last hour, registered of usable addresses with a bar); Open alerts adds a breakdown by kind with how many opened in the last 24 hours (new `alertKinds` in `GET /dashboard`, one grouped query, database test); Server health adds monitored, up, down and not-checked figures and the share answering; Network links adds top providers and sites, and contracts ending in 90 days for commercial viewers; Firewall live adds each WAN line's use of its bandwidth, and its line list no longer cuts names short.

**Dashboard order:** the figures, then Servers by environment, IP register, Devices and Network links, then Networks and Open alerts, then DHCP networks, so the summary cards come first.

**Monitor: Firewall live tidied.** The speed axis splits into round steps (0, 200, 400, 600 Mbps; 1, 2 or 5 times a power of ten, `web/src/lib/scale.ts`, with tests) instead of halves of the busiest reading (320.9, 641.9 Mbps), with room for the labels. The summary beside the chart is compact so memory always shows: VPN users, WAN lines and tunnels up in one row, traffic now, then CPU and memory side by side with sessions under them.

**Monitor: Firewall live.** The WAN traffic panel became **Firewall live**: the traffic chart with each line's rates, beside VPN users online (SSL and IPsec), WAN lines and IPsec tunnels up, download and upload now, CPU, memory and sessions. Counts only, never names, as it is on a wall.

**Firewall › Live redesigned.** A live marker and six tiles at the top (WAN lines up, IPsec tunnels up, VPN users, CPU, memory, sessions); a card per WAN line with download and upload against its bandwidth and a chart of the last 15 minutes (hover for the reading); tunnels with down ones first and "partly up" named; other interfaces folded away. The chart's two colours are tokens (`--chart-down`, `--chart-up`), checked as a pair for colour-blind separation.

**No SD-WAN.** Dialog Finance has none, so Live no longer reads the firewall's SD-WAN health checks (`/monitor/virtual-wan/health-check`), shows no SD-WAN card, and never reports SD-WAN as something it couldn't read. The mock FortiGate stops answering it too.

**Locations are added only in Network setup.** The **+** button beside Source location (link form and Firewall › Import) is gone; the field chooses from the list in Network setup › Locations.

**Departments fill themselves in.** The seed, run on every start, adds IT, Cyber Security, HR, Finance, Marketing, Management, Operations, Credit, Recovery, Risk and Compliance, Legal, Internal Audit and Customer Service while the list is empty, so a new install, or a list someone emptied, has them. A department deleted from a full list stays deleted.

**Security fixes from the audit leads.**
- **The team mailbox no longer gets contract dates.** Contract end dates are commercial (`links:commercial_view`), but the daily summary sent to the team mailbox listed every contract ending soon, whoever set the address. The team summary now leaves contracts out; each person who may see link costs gets them in their own summary, with or without a team mailbox.
- **The team mailbox must be on a sign-in domain** (`AUTH_ALLOWED_EMAIL_DOMAINS`, `@dialogfinance.lk`), so alert, request and summary email can't be sent outside the company. An address saved before this stays until Settings are saved again.
- **FortiGate token removed when certificate checking is switched off.** It was only removed when the address changed. Without a new token, switching **Verify the firewall's certificate** off now removes the stored one too, so it is never sent over an unchecked connection unless someone enters it again knowingly; the form says so. Database test added.
- **Test email: once a minute per person.** The button could be pressed repeatedly to flood a mailbox or the mail server. It still works while email is switched off (that is when people test) and still shows the mail server's error, which the administrator needs.
- **PDF reports: a row taller than a page goes on over the next pages.** A cell with very long text (about 4,000 words) made a 356 mm row on a 210 mm page, and the text below the page was lost. Rows now continue on the next page with the table header repeated; nothing is cut. Wrapping stays fast (4 ms for that row).
- **Setup guide:** with `HOST_NETWORK=true` any program on the server can reach the API and PostgreSQL on loopback; run DF-Atlas on a host of its own, or leave `HOST_NETWORK` off ([setup.md](operations/setup.md)).
- **Deactivating someone ends their sessions.** Their sessions were refused while they were inactive but came back if they were reactivated within 10 hours. Deactivation now revokes every open session in the same transaction, with a database test.

**Fixes**
- **Firewall › Import › Network links crashed** ("This page ran into a problem") when an IPsec tunnel had nothing to note, such as a dial-up tunnel without phase 2 selectors: its notes came as `null` instead of an empty list. They are always a list now, with a test. The tab also shows a loading state while it reads.
- **Monitor said "No firewall connected" when the firewall was connected but couldn't be reached.** It now says it can't read the firewall, with the reason.
- **`make apache-up` failed with `image "docker.io/library/df-ipam-backend:local": already exists`.** The `migrate` and `backend` services both built the same image in parallel. Only `backend` builds it now; `migrate` uses it (`pull_policy: never`), and `make docker-migrate` builds it first.
- **Apache with `HOST_NETWORK=true`: the backend never became healthy** (`dial tcp 127.0.0.1:5432: connect: connection refused`). On the host network it reaches PostgreSQL on loopback, but only the dev setup published the database there. `docker-compose.apache-hostnet.yml` now publishes it on `127.0.0.1` (`POSTGRES_PORT`, default 5432), never on the LAN.
- **Database tests used the old "Head Office" location,** so five failed after the seed started loading the real locations. They use `DFHO - Head Office` now.
- **The Apache site file uses the real host name,** `df-atlas.dialogfinance.lk`, in place of the old `ipam.dialogfinance.lk` (`deploy/apache/df-ipam.conf`, and the config tests).

**Locations in Network setup.** A **Locations** tab (`/network-setup/locations`) lists where network links start, with add, rename and remove, each confirmed. Locations were a text box in the Network links tab; they are edited only here now. A new system starts with **DFHO - Head Office**, **BCP - Nugegoda** and **DFKA - Kandy** (the seed replaces the old single "Head Office" only while nobody has changed it); this system's list was set to those three, with an audit record. Firewall › Import › Network links gets the same **+ New location** as the link form, so a link can be imported when its location isn't listed yet.

**Link import / export moved to Network setup** (`/network-setup/link-import-export`), out of the Network Links menu. It still needs `links:import_export`: Network setup now opens for that permission or `network:manage`, and shows each person only the tabs they may use. The Import buttons on the links pages and the old address lead there.

**Local data cleared.** Everything except the admin account, roles, settings and the audit log (append-only) was deleted, after a full backup. The five default environments come back when the app starts.

## 2026-11-26

**Report PDFs and Excel files fit their content.**
- **PDF:** each column is as wide as its content needs, and long names wrap onto more lines instead of being cut off with "…". Short values (IPs, MACs, serials, emails) stay on one line. Reports with many columns use a smaller font, from 7.5 down to 6 pt, so they still fit. Every page has a DF-Atlas band, the report title and the column headers; the first page shows the description, range and row count; the footer reads "Page N of M".
- **Excel:** columns are sized from the header and the first 500 rows (8 to 60 characters), and the header is the brand blue, frozen and wrapped.

**DF-Atlas 1.0.0.** DF-IPAM is renamed **DF-Atlas**, and this is release 1.0.0 (`web/package.json`, `api/openapi.yaml`, the server's start-up log). The name is on the sign-in page, the menu, page titles, reports, PDFs and email; the tagline is "Dialog Finance · Network and IPAM", and the menu group for IP requests and reservations is **IPAM**. Unchanged so deployments keep working: the `X-Requested-With: DF-IPAM` header value, file, folder and volume names (`df-ipam-*`), the database and its roles (`dfipam`, `dfipam_app`), and the Go module.

**Email: only what needs someone** ([alerts.md](product/alerts.md#email))
- Critical alerts and request decisions go **at once**; High alerts and new IP requests are gathered into **one digest** every 30 minutes; a **daily summary** at 08:00 lists only what needs attention (open alerts, approvals waiting, networks 90% full, failing FortiGate, Intune or Entra ID reads and scans, link contracts ending within 30 days, your reservations expiring), by permission, and nothing on a quiet day. Medium and Low alerts, servers back up and discovery findings stay in the app.
- **Team mailbox**: alert and request email can go to one address (a distribution list) instead of to every handler.
- **Professional HTML email** with a plain-text copy, in the app's colours, every line linking into the app; **Send a test email** in Settings.
- System › Settings › Email shows what is sent when; Email preferences list the four kinds a person's role can get.
- Migration 000031: `notifications.email_mode` and `severity`, and team-mailbox notices with no user.

Fixes from a security audit (security-audit skill) and code-quality reviews of the API and web app.

**Access and sign-in**
- **Converting a reservation needs `inventory:edit` or `requests:approve`.** A Requester holds and releases addresses, but gets one assigned only through an IP request; reserving and then converting skipped the approver. The Reservations screen shows "Assign an address" only to people who may.
- **Reports need the screen's own permission.** The Audit log report now needs `audit:view`, and the network, device and request reports need `inventory:view`, besides `reports:export`. Before, any report exporter (Viewer, Requester, IT officer, Network engineer) could download the audit trail.
- **A user manager can't take away what they don't hold.** Editing a role checks removed permissions as well as added ones, so it can't strip access from people who hold more (`403 BEYOND_OWN_ACCESS`).
- **IDs in paths are lower-cased**, so `PUT /users/<own id in capitals>` no longer slips past the self-change rule.
- **On HTTPS only the `__Host-` session cookie signs in.** A plain `dfipam_session` cookie, which another host under the same domain could plant, is ignored. The sign-in attempt cookie is `__Host-dfipam_login` on HTTPS too, and sign-ins in progress are counted per IPv6 /64, like the rate limit.
- **Link change history hides contract and quotation file names** from people without `links:commercial_view`, as the audit log does.
- **Apache with `HOST_NETWORK=true`** adds `docker-compose.apache-hostnet.yml`: the backend trusts Apache on loopback, so each person keeps their own address for rate limits and the audit log.
- `TRUSTED_PROXIES` with an entry that isn't an address or network now stops the API at start, instead of being ignored silently. `APP_ENV` is read case-insensitively everywhere.

**Imports and data rules**
- **Spreadsheet imports keep at most 256 columns per row.** One cell in column XFD padded every row to 16,384 cells, so a 15 KB file could hold gigabytes in memory.
- **A /32 segment can hold its one address** (migration 000029: the checks use `<<=`).
- **Editing a register entry keeps the gateway rule:** the gateway stays type Network.
- **Approving a device** registers its address with the device's stored name and platform, and the segment's default environment.
- **Pasted segment lists follow the form's rules:** prefixes from /16 to /32 only, no gateway on the network or broadcast address, and long names cut by character.
- A reservation made for someone else takes their name, not the creator's.
- **Email retries back off** 1, 2, 4 then 8 minutes (migration 000030), and email isn't sent to deactivated people. Leading dots in emails are no longer doubled.

**Web app**
- The Add server and register entry dialogs no longer clear what was typed when lists refresh in the background, nor reset Type, Monitor and Critical by hand.
- FortiGate, Intune and System settings forms keep unsaved edits (including a pasted token) while the status refreshes.
- Server errors on fields without their own message (platform, services, type) show as a form message instead of nothing.
- A reservation's expiry badge counts calendar days: "Today" on its last day.
- Approve, reject, edit-reservation, convert and edit-user dialogs no longer show the previous record's error.
- "free" is gone from the Available addresses card and the address map legend.
- **Shared links to a device or register entry open its details** whatever page, tab or filter is showing: the record is fetched by id (`?id=` on `/devices` and `/ip-addresses`). Discovery's finding dialog uses the same query-string handling as the others, and closing a dialog goes back instead of adding a second copy of the list to the history.
- **Every time shows in Sri Lanka time**, with one formatter: the network links pages and the rest of the app no longer disagree.
- Brand colours, the dialog backdrop and the menu, dialog and pill shadows are tokens in `index.css`; the sign-in page uses the shared logo.

**Background work**
- After a restart the scan schedule keeps asking the database when segments were last swept, instead of taking a failed read as "never" and sweeping the whole network straight away.
- The network link import reads providers' circuit IDs once, not per row, and a database error is reported instead of being taken as "no match", which used to add a duplicate link.

**Dependencies** (Dependabot #18–#22)
- Kept: pgx 5.13.0 and `x/net` 0.63.0, the web dependencies (React Query, React Router, Lucide, Simple Icons, Vitest, Hook Form resolvers), Nginx 1.31, and `pnpm/action-setup` v6.
- Reverted: **Postgres stays on 16**. Postgres 19 can't open the existing `df-ipam-lite-db-data` volume, so the database wouldn't start; a major upgrade needs a dump and restore. The **Go image stays on 1.26.11**, matching `go.mod` and what CI tests, and **Node stays on 24**. Dependabot now leaves these majors alone.
- pnpm 11.12.0 → 11.29.0 (`web/package.json`). 11.12.0's self-installer fails in `pnpm/action-setup` v6, which broke the Web and Security CI jobs; fixed from 11.13.
- The complexity lint no longer fails on a fresh CI cache: Go's "downloading" messages were counted as findings.

## 2026-11-23

Fixes from a full review of the code (tech lead, security and dependency reviews), and the BCP site's links.

**Access**
- **Nobody hands out more than they hold.** Someone who manages users but isn't an Administrator can't add a permission they lack to any role, change their own role's permissions, give a role that holds more than theirs, or change a person who holds more. Refused with `403 BEYOND_OWN_ACCESS` or `409 SELF_CHANGE`. Changes to who can manage users are serialised, so two at once can't leave nobody able to.
- **Managing link costs brings seeing them.** A role saved with `links:commercial_manage` also gets `links:commercial_view` (migration 000028 adds it to existing roles). Without view, the link form was sent the costs blank and saving wiped them. The API now writes commercial fields only for people with both, and the form shows the Commercial tab only to them.
- **Sign-in** reads the person's sign-in name (UPN) before the email claim, which people can edit, and refuses Entra guest accounts. Each address can hold at most 5 sign-ins in progress, so one client can't push out everyone else's.
- **Exports and report downloads are audited** (action `export`, with the format and filters).

**Data rules**
- **Segment edits follow the register's rules:** a DHCP pool can't be moved over register entries, nor the gateway onto an entry that isn't network equipment. A segment a network link uses can't be deleted, and the message says so.
- **Converting a reservation** checks the address against the register's rules, audits the holds left either side, and keeps a reminder already sent.
- A save pointing at something that no longer exists answers `422`, not `409`.
- Devices can't be deleted by the app (they never were), so the ids in a link's connected devices stay valid.
- The **FortiGate token is removed when the address changes** without a new token, so it is never sent to a different host.

**Reliability**
- **Requests have a 55-second limit**, and cancelled or timed-out requests roll back. A slow import can no longer commit after the person was told it failed.
- **Excel uploads are capped** at 64 MB unpacked and 20,000 rows, so a small file can't fill memory. The backend's `/tmp` is 128 MB and its memory 1 GB (`BACKEND_MEM_LIMIT`).
- **Discovery sweeps only private networks** (10.x, 172.16–31.x, 192.168.x, 100.64–127.x). A floor or server segment with a public range says "Public range: not swept".
- **The scan schedule counts from the last finished sweep** (`segments.last_swept_at`, migration 000028), not from the newest ARP sighting, which the FortiGate reader writes too.
- The scanner and the FortiGate reader update sightings in the same order, so they can't deadlock.
- A change in the register waits at most 3 seconds for an alert evaluation already running, instead of holding the request until it ends.

**Network links**
- **Create the WAN subnet's segment from the link form.** When the WAN IP's network isn't a segment, people with `network:manage` get **Create segment 10.10.40.0/24**: a small dialog with the network filled in and the type set to **Cloud** (never swept). The new segment becomes the link's WAN subnet.
- The import says when a device or other name belongs to more than one record, instead of picking one, and a row can relate to a link added earlier in the same file.
- An export matching more than 20,000 links is refused with a message, not cut short.
- The overview's approximate rupee total names the currencies it leaves out.
- **Seeded:** the Head Office and BCP - Nugegoda links from the two site diagrams (14 links, 13 segments), through the import with audit records.

**Web**
- Several requests failing at once on an ended session give one message and one sign-out; the idle timer signs out once.
- Downloads start reliably before their file address is released.
- Marking a notification read says so. Unused `patch` helpers are removed.

**Engineering**
- **CI runs the database tests** in a new `API (database)` job with PostgreSQL, and fails if any skip.
- `make lint` checks the 200-line file and complexity-15 function rules (`make lint-size`), and so does CI.
- Base images are pinned by digest and watched by Dependabot. nginx 1.30, Alpine 3.24, `golang.org/x/crypto` 0.59.0.
- On the host network, the API no longer trusts `127.0.0.1` for the client address.

## 2026-11-20 · v0.4.0

- The app version is 0.4.0 (side panel and API description).

**Network links from more than one site, and addresses as the diagrams write them**
- **Source location** in the link dialog has a **+** for people with `network:manage`: a new location (such as "BCP - Nugegoda") is added to the list in Network setup > Network links and chosen for the link. Others are told who adds locations.
- **WAN IP and gateway** accept an address with its prefix or mask (`10.10.40.253 /24`, `122.255.4.226 255.255.255.248`) and keep the address. Leaving the WAN IP picks the matching segment as the WAN subnet, or says which network isn't a segment yet. **Public IP / range** accepts a dotted mask. The API and the import accept the same forms.
- **Import** sits beside Add network link on the Overview and All Network Links (for `links:import_export`). In the file, an empty **WAN Subnet** uses the WAN IP's prefix when that network is a segment, and the template's help sheet shows the accepted address forms.
- **More WAN addresses on one link**, such as head office DAP_ILL's two public `/32`s: **Add WAN address** under the main WAN IP, each a subnet then an address. Stored with their prefix in `network_links.extra_wan_ips` (migration 000027); searched, found from a register entry or segment, shown on the link page, in reports, and in the import and export column **More WAN IPs**.
- **Several connected devices, found by the scan.** **Connected devices** takes as many approved devices as the link has; `device_ids` replaces `device_id` (migration 000027 moves existing ones). The dialog asks `GET /network-links/seen-devices` which devices the scan saw in the last 30 days on the WAN addresses and gateway: on a new link the approved ones are added for you to check before saving, on an edit they are offered. Unapproved ones are named. The link page shows what the scan saw, apart from what is recorded. Import column **Connected Devices** (several, `;`); old **Connected Device** files still import.
- **Link page:** a **WAN subnets and addresses** card lists every WAN subnet (the segment, or the network when it isn't one) with the WAN addresses in it, the main one marked, each linked to its IP register entry when there is one. A **Connected devices** card shows each device's MAC, type, approval status and where and when the scan last saw it, devices kept as text, and other devices the scan saw on the link's addresses that aren't recorded on it.
- **A link can have several segments**, for any link type: the Technical tab's **Segments** field (a VPN's local subnets moved there from the VPN tab). Stored in the existing `network_link_segments`, so no migration. The import and export column is now **Segments**; files with **Local Subnets** still import. Excel's extra sheet is **Subnets**.
- **WAN subnet comes before WAN IP.** Once a subnet is chosen, the WAN IP is offered from the register addresses in it, and an address outside it is pointed out.
- **Segments can be `/31` or `/32`**, for WAN hand-offs and single addresses. A `/32` has no gateway or DHCP pool; text import keeps such lines instead of skipping them.

**FortiGate connection on or off, and deleting the token**
- **System > FortiGate** has a **Connection on** switch. Off, DF-IPAM doesn't contact the firewall at all: scheduled reads, Read now, Test connection, Firewall > Live and Firewall > Import stop, and the settings and token are kept. It is on unless switched off, so existing setups carry on. Saved through the usual confirmation and audit record.
- **Delete** beside the API token erases the stored token (`DELETE /integrations/fortigate/token`, `system:manage`) after a confirmation, and switches the scheduled read off. The address and other settings stay. Recorded in the audit log.

**Firewall Import** (was Review and import)
- Renamed to **Import** at `/firewall/import`; the old address redirects.
- One **Fetch from firewall** reads networks, devices, servers and network links together, from a start panel that explains the three steps.
- Tabs show how many items wait for a decision. Each list opens on **To review**, hiding what is already up to date, registered or approved, with **All** beside it, and has **Choose all**.
- One save bar, stuck to the bottom of the screen, shows how many are chosen, what is still missing, **Clear** and **Save N…**. The saved results can be dismissed.
- The Devices list fits the page without scrolling sideways.

**Review fixes**
- **Audit log:** people without `links:commercial_view` no longer see Network Links' commercial fields, or contract and quotation file names, in the audit log or its export, and can't find them by searching.
- **Register rules on the server:** registering by hand, approving a device with its address, and importing all refuse the network and broadcast addresses, DHCP pool addresses, the gateway (unless its type is Network) and held addresses. Imports say why each row was skipped. Approving a device no longer gets past a reservation.
- **Reservations** can't cover the network or broadcast address, the gateway or the DHCP pool.
- **Imports:** Critical with Monitor left blank turns monitoring on instead of rejecting the row.
- **Departments** must come from the list, matched without case and stored in the list's spelling, including in imports.
- **Sri Lanka time:** the database session uses Asia/Colombo, and date checks use Sri Lanka's calendar day. Reservation expiries end at midnight in Sri Lanka; migration 000026 moves existing ones from midnight UTC. Report and audit date ranges follow Sri Lankan days.
- **Expiring holds** on the dashboard and monitor count only holds still to expire in the next 7 days, matching the Expiring tab; overdue ones are under Expired.
- **Server checks:** an entry whose monitoring was turned off during a check stays Unknown.
- **Sign-in:** when many sign-ins are in progress, only the oldest is dropped, not others at random.
- **Approving a device:** leaving out owner or department keeps them; sending them blank clears them. The FortiGate device review no longer sends blank values.

**Default departments**
- New installs and existing databases start with IT, Finance, Marketing, Cyber Security, Management and HR (migration 000025). Added once, so a department someone deletes or renames does not come back.

**Monitor view fits one screen**
- The status in the top band is a single labelled strip: "Needs attention" followed by each problem with its count ("2 Servers down"), without the pulsing dot and loose pills. When nothing is wrong it reads "All systems normal".
- The monitor shows only summary charts. It no longer fetches the alert list or the list of servers down, and the Needs attention, Servers down, Waiting for someone and Busiest networks panels are gone (their counts stay in the tiles and charts).
- On a wide screen it fills exactly one screen and does not scroll. The page behind it is locked, so Chrome no longer scrolls past the monitor into empty space.

**Tables fit the page**
- The Devices, Servers and IP register tables no longer scroll sideways. They use fixed column widths, long text is cut short or wraps inside its cell, and less important columns still hide on narrow screens. Other tables are unchanged.

**Network Links** (new module, [network-links.md](product/network-links.md))
- A new menu section records the company's internet lines, broadband, VPN tunnels, MPLS, leased lines, 4G/5G, cloud connections and third-party links: **Overview**, **All Network Links**, **Add Network Link**, **Service Providers**, **Contract Renewals** and **Import / Export**. Records are administrative; nothing is polled or configured.
- Each link has basic, technical, VPN (for VPN types only), commercial and support details, related links (secondary, backup, or the underlying line a VPN runs over; never itself, one row per pair), remarks, attachments and a field-by-field change history. Link IDs are `DF-LNK-0001` onwards. Links are archived and restored, never deleted.
- **Commercial information** is hidden on the server from people without `links:commercial_view`: in lists, details, the overview, exports, history and contract or quotation files. Without `links:commercial_manage`, saving a link leaves its commercial fields alone. Totals stay per currency unless an approved LKR per USD rate is set; terminated links and links with no separate cost are left out.
- **Contract reminders** go to the responsible officer and everyone with `links:commercial_manage` at 90, 60, 30, 7 and 0 days (Sri Lanka time), once each per contract end. A later expiry date is recorded as a renewal and starts the reminders again.
- **Attachments** of up to 15 MB are kept on a new private Docker volume (`df-ipam-lite-link-files`), checked against their content, and downloaded only through the API. The encrypted backup now includes them.
- **Excel import** with a template, a dry run, duplicate detection by Link ID or provider and circuit ID, and updates only when confirmed; **export** of the filtered list with VPN subnet and related link sheets.
- Segment pages and register entry details list the links that use them. **Network setup > Network links** holds the link types, sites, reminder days and USD rate.
- A searchable dropdown (`SearchSelect`, `MultiSearchSelect`) joins the UI kit, and lists can offer their own rows-per-page choices.
- The link dialog keeps one size whatever tab is open, and attachments get a drop zone with file icons and checks before saving.
- **Add network link** and **Edit** open as centred dialogs over the list and the link's page, not as pages of their own, and Add isn't a menu item: the Overview and list have the button. The dialog has numbered tabs with Back and Next, red marks on tabs with problems, and takes **attachments**, uploaded when the link is saved. Support details are no longer entered per link: the service provider gives the support, and the link's page shows its contacts.
- **Reports** adds Network links, Network link costs and Network link contract renewals. A report can now also need permissions beyond `reports:export`: it is left out of the list for people without them, and refused if asked for directly. Forward-looking reports (renewals) take dates ahead and default to the next 90 days.
- Eight new permissions (`links:*`); the starting roles get the ones that fit them. Migration 000023 adds the five tables and the settings. Nginx and the Apache site allow 15 MB attachment uploads.
- Fixed: the backup script recorded its last success in a `system_settings` table that Lite doesn't have, so every backup ended in an error after writing the file.

**Firewall** ([firewall.md](product/firewall.md))
- **Firewall is its own menu section**: Live, and Review and import. The connection stays in System > FortiGate. Review and import now also brings in **networks** (LAN, DMZ and VLAN interfaces with their DHCP pools, and SSL VPN and dial-up IPsec address pools as VPN segments), **devices** (address table, DHCP leases and the firewall's device identification, approved with a suggested name, type and platform) and **servers** (single-host address objects, virtual IPs and DHCP reservations as register entries), each matched to what DF-IPAM has and saved only after confirmation through the normal routes. Live shows **VPN users**, and the Monitor counts them. Addresses moved to `/firewall/live`, `/firewall/links/review`, `/firewall/links/apply` and the new `/firewall/inventory`; old links redirect.
- **Firewall** (first version, under Network Links): a **Live** view of the FortiGate's interfaces (state and download and upload rates against the link's bandwidth), IPsec tunnels, SD-WAN health and CPU, memory and sessions, read every 10 seconds at most and never stored, each matched to its link; a live card on matching link pages. **Review and add** fetches the WAN interfaces and IPsec tunnels as proposals (new, up to date, or with differences), people fill in the business details and tick what to add or update, and confirming reads the firewall again before saving. Tunnels are linked to the line they run over. GET only.

**Monitor view and dashboard**
- **Monitor view** (`/monitor`, button on the Dashboard) for a TV: the DF-IPAM logo in a slim one-line top band naming each problem; compact text with an icon on every tile and panel; Network links and Waiting for someone panels (devices, requests, holds, pending links, contracts); networks by type (online, registered, usable) and the busiest networks as on the dashboard; status, clock, tiles, alerts by severity, server health, live WAN traffic, open issues, servers down and DHCP pools, full screen. The idle sign-out pauses on this page only. The **Dashboard** gains a status line and a Network links card.

**Code review**
- **Review fixes:** an index for open alerts by MAC (migration 000024), which the Devices list counts on every row; pages no longer ask every 10 seconds for a firewall that isn't connected; confirming many firewall updates reads the names lookup once instead of once per link; a firewall interface no longer matches a VPN link that shares its interface name; a scanner test that could never fail now can; unused scanner code removed. Static analysis, dependency audits (Go and web) and the complexity check were run: no vulnerabilities, and the remaining complexity is in older functions listed in status.md.

**Discovery**
- **Users from Entra ID.** Each Intune read also lists Entra ID's devices with their registered owner, for company devices that aren't enrolled in Intune. They match by computer name (Entra keeps no MAC); a re-joined PC's most recently signed-in copy counts. Discovery shows the owner when Intune has no user (Intune, then Entra ID, then VPN), the finding details add a Microsoft Entra ID section, search finds the owner, and the Device users report names "Entra ID" as the source. System > Microsoft Intune shows Entra ID's device count, matches and error on their own, so a missing permission doesn't stop the Intune read. Needs the Graph application permissions `Device.Read.All` and `User.Read.All`. Migration 000022 adds the `entra_*` columns to `sightings`.
- **Register and Approve start filled in from discovery.** From a Discovery row or its details, the register form now gets the user (Intune, then Entra ID, then VPN) as owner, the likely platform (filled in, not only offered), and a note with maker and model, serial, OS and domain; the approval gets the user as owner, the likely platform, a device type from the evidence (PC, laptop, phone, printer, camera, network device, server), and the register type for its IP. Both say the values came from discovery and should be checked. An approved device's own record still replaces these guesses in the register form, and anything the person typed stays.

## 2026-11-19

**Reports, audit and import**
- New report **Device users and management**: devices seen in the last 30 days with their user (Intune or VPN), domain or workgroup, Windows version and Intune record (serial, maker and model, OS, compliance, encryption, last check-in).
- New report **VPN sessions**: the latest session on each tunnel address in the date range, with user, VPN kind and origin. Earlier sessions on the same address are not kept: sightings hold the latest evidence only.
- **Unknown and pending devices** adds the domain or workgroup and whether Intune knows the device, the two quickest signs of a stranger's device. Segment usage includes VPN pools.
- Audit log filters now offer every action recorded: Stop scan (`scan_stop`), sign-in and sign-out, and the session record type. Saving the Intune connection and Read now are audited like the FortiGate's (`integration` / `intune`); the new scan settings are audited with the rest of System > Settings.
- Segment import accepts the VPN client pool type. Device and register import and export are unchanged: the new details are discovery evidence, not register or device fields, so they come from reports instead.

**Discovery: scanning sized for 1,000 users and 250 servers**
- One steady pace of **30 addresses a second** (System > Settings, 5 to 100), shared by every sweep and the server checks instead of 100 a second per sweep. If 5 pings fail to send, the scan halves its speed until it ends.
- **Empty addresses cost one ping.** An address that ignores ping only gets NetBIOS and the TCP presence check (445, 3389, 22) on server networks, where something was seen in the last 30 days or it is registered, or on one sweep an hour per segment (and on Scan now). Before, every empty address got all of these every scan, most of the traffic.
- **Separate schedules:** user networks every 15 minutes (was 10), server networks every 10 (new setting), monitored servers checked every 5 (was hourly). Only settings still at their old defaults change. Each kind waits out its own interval after a restart.
- **Full identification** is spread by up to an hour per address, so hosts found together aren't identified again together. **Port checks** run every 24 hours per host (new setting, 6 to 168) at most 20 connections a second (was 100).
- System > Settings shows the expected load for your segments: time per round and traffic. The Discovery scanner card shows both schedules and the speed.
- "Seen recently" follows the longer of the two scan intervals (30 minutes with the defaults). Migration 000021 adds the settings, `sightings.ports_checked_at`, and type checks for the new and Intune settings.

**Discovery**
- **VPN users** are now a proper field. The FortiGate read records each SSL and IPsec session's user, VPN kind (and IPsec tunnel) and public origin on its own, instead of inside the hostname (`SSL VPN: nimal from …`). Discovery shows `User: nimal@dialogfinance.lk (SSL VPN from 203.0.113.9)`, search finds VPN users, and a VPN session with a user counts as Known. VPN clients are never asked to be registered. Migration 000020 drops the old VPN sightings, which are read again within one FortiGate interval.
- **VPN client pools** are a new segment type (`vpn`) in the segment form, import, segment lists, dashboard and scan menu. They are never swept: the FortiGate's sessions show who is connected. They have no DHCP pool, environment or port checks, and no "No gateway" warning.
- **Macs and Linux PCs** enrolled in Intune now match by name too: "Nimal's MacBook Pro" in Intune matches `Nimals-MacBook-Pro.local` on the network.
- The SMB handshake ignores Samba's placeholder version (Linux, NAS, macOS file sharing), which would have shown as Windows 7. It still gives the full name and domain.
- Discovery shows the **workgroup or Windows domain** a device names over NetBIOS. The scanner already received it and threw it away. A personal laptop on `WORKGROUP` now stands out from company PCs.
- Discovery shows **Windows version, full DNS name and domain** for Windows hosts that answer file sharing (port 445). During full identification, the scanner starts an SMB2 connection and asks to sign in without credentials, then hangs up at the NTLM challenge, which carries those details. Nobody signs in. Only hosts that answered NetBIOS or have 445 open are asked.
- The Intune read now also brings each device's **serial number, maker and model, OS and version, compliance state, disk encryption and last check-in**, shown in a new "Windows and Intune" section of the finding details. Shared devices with no primary user are now matched too, for their details. Search also finds serial numbers, workgroups and domains. Migration 000019 adds the columns to `sightings`.
- Discovery now shows who uses a device, read from Microsoft Intune. **System > Microsoft Intune** (optional, off by default, permission `system:manage`, audited) reads Intune's managed devices through Microsoft Graph with the sign-in app's own credentials (application permission `DeviceManagementManagedDevices.Read.All`, granted once with admin consent) and matches each device's primary user to sightings by Wi-Fi or Ethernet MAC, or by a computer name only one Intune device has. The user appears in the Discovery row, the finding details and the search. It is evidence only: it never sets an owner. Users of devices that leave Intune are cleared on the next read. Migration 000018 adds the `intune_*` columns to `sightings`.
- DHCP pool addresses are never registered, only static ones. Discovery and the segment address map show them as "DHCP: not registered" with no Register button or menu item; an unapproved device there is still orange, and an approved one counts as Known.
- Registering an address whose device is approved fills in the type, name, platform, owner and department from the device, and links the entry to it (anything typed by hand stays). Without an approved device, the type is guessed from the evidence (camera, printer, access point, network device, PC).
- Editing a register entry no longer drops its link to the device: the form never sent `deviceId`, so each save cleared it.
- Devices with a recorded owner are listed as "Owner › name" in Discovery, Devices and the segment address map.
- The register form's monitoring hint said checks run every minute; they follow the server check schedule (hourly by default).
- Device types are recognised more often. Port checks now include camera ports (554, 8000, 37777), Google Cast (8008, 8009) and Apple's device sync port (62078, iPhone and iPad), and the icon and details read them. Network cards from makers that build whole devices name the device: cameras (Hikvision, Dahua, Uniview, Axis), and network gear (Huawei enterprise, HPE, Aruba, H3C, Cisco, Ubiquiti, MikroTik, Fortinet). UPnP Wi-Fi access points show as such.
- NetBIOS name queries now get answers from Windows PCs on other networks. The scanner asked for the wildcard name padded with spaces and flagged as a broadcast; Windows ignores that. It now sends the query exactly as `nbtstat -A` does (`*` padded with zero bytes, unicast). On routed networks such as other floors and Wi-Fi, Windows PCs now show their computer name and network card MAC without reverse DNS or the FortiGate.
- NetBIOS replies are now read correctly. A reply has no question section, but the reader always skipped one, so every real Windows reply was discarded as invalid and no name or MAC came from NetBIOS. A test now reads a Windows-style reply.
- UPnP descriptions declared as ISO-8859-1 (common on printers and routers) are now read. Go's XML reader refused them, so those devices showed no maker or model.
- The UPnP search sent to each device is now a proper unicast search: `HOST` names the device and there is no `MX`. Some printers, TVs and routers ignored the multicast-style search and so gave no maker or model.
- **Stop** next to Scan now ends a running scan (`POST /api/v1/discovery/stop`, permission `discovery:scan`, audited as `scan_stop`, after a confirmation). Segments already scanned keep their results and the alert rules still run; the segment in progress saves nothing and isn't marked as failed. The status line then says "Last scan stopped".

**IP register and reservations**
- An address held by an active reservation can't be registered by hand (409 `IP_RESERVED`) or by import (the row is skipped and reported). Before, it could, and the address ended up both assigned and still reserved. Convert the reservation instead. Approving a request already checked this.
- The message when a new reservation overlaps an address in use now gives the real rule: 30 days outside the DHCP pool, 24 hours inside it. It said 24 hours.

## 2026-11-17

**Sign-in: production only**
- The development sign-in is gone: no `AUTH_BYPASS` or `AUTH_BYPASS_EMAIL`, no `POST /api/v1/auth/bypass`, no button or warning banner. Microsoft Entra ID is the only way in, locally too.
- With `APP_ENV=production` the API refuses to start without `ENTRA_TENANT_ID`, `ENTRA_CLIENT_ID`, `ENTRA_CLIENT_SECRET` and an `https://` `APP_BASE_URL`.
- The sign-in page says plainly when sign-in isn't available. A new test covers a `make admin` pending account taken over by the first Microsoft sign-in.
- Remove `AUTH_BYPASS` and `AUTH_BYPASS_EMAIL` from your `api/.env`; they are ignored now.
- Plain `http://` is still allowed in production for `localhost`, `127.0.0.1` and `::1`, where it never crosses the network; any other host needs `https://`. The first rule stopped a local container started with `APP_ENV=production`.

**Security and dependencies**
- Go 1.26.11 (`go.mod`, `api/Dockerfile`), which fixes GO-2026-6859, a crash in `net/http`. `govulncheck` now reports nothing that the code calls.
- Web dependencies from Dependabot's #12 (React Query, React Hook Form and its resolvers, Lucide, Simple Icons, Tailwind, Vite and its React plugin), applied on `lite`. `@types/node` stays on 24 to match Node 24 in `web/Dockerfile`, not 26.

- The Entra ID setup now says to grant admin consent; without it Microsoft shows "Need admin approval".

**Web server (nginx)**
- Device, register and segment imports up to 5 MB get through: nginx refused anything over 2 MB with 413 before it reached the API.
- Files under `/assets/` keep the security headers (`nosniff`, CSP, and HSTS over HTTPS); a cache header added there had dropped them.

**Discovery and alerts**
- A static address seen in the last 30 days counts as in use (24 hours inside the DHCP pool, as before). A device switched off for a weekend or a leave is no longer offered as an Available candidate, and an approval or reservation can't take its address.
- On routed segments, a sighting without a MAC borrows the MAC last seen at its address only outside the DHCP pool. Inside it the address may belong to another device by now, which was credited to the old one and could raise a false "Rejected device is active".
- When a segment's scan fails, its alerts stay open until a scan succeeds, instead of closing as if resolved (migration 000015: `segments.scan_failed_at`). Segments too large to scan aren't counted as failed.
- Server checks that can't ping now skip servers without a check port, and log it, instead of counting failures until every one of them is Down.
- Monitored servers are checked every hour by default, not every 5 minutes (migration 000016 changes the setting only where it was still 5 minutes). With 3 failed checks before Down, an outage now shows after about 3 hours.

**Automatic scanning switches and slow servers**
- Settings › System has three switches: scan device segments automatically, scan server segments automatically, and check monitored servers automatically. They stop only scheduled work; Scan now still scans any segment. While a kind of segment isn't scanned automatically its alerts stay open, and while checks are off servers keep their last state.
- Each server check records how fast the server answered: the faster of two pings, or the check port's connect time. It shows next to the status on Servers and in the server's details.
- Discovery shows "Automatic scanning is off. Use Scan now." instead of a next scan time when both scan switches are off, and says when the next scan covers only device or only server segments.
- New **Slow server** alert (Medium) when a monitored server answers slower than the limit in Settings (default 200 ms). Migration 000017 adds `ip_addresses.response_ms` and the alert type.

**Microsoft sign-in fix**
- Sign-in failed with "didn't complete" for every account: Microsoft publishes its signing keys without `alg`, and the JWT library uses no key without one. Microsoft's RSA keys are now pinned to RS256 when fetched (never inferred), and the test's fake Microsoft publishes its keys the same way, so the test catches it.

**Text export**
- Every export (Devices, IP register, Servers, Audit log and Reports) can download tab-separated text (.txt) as well as CSV and Excel: one line per row, Windows line endings for Notepad, columns when pasted into a spreadsheet, and it imports back as is. A tab or line break inside a value becomes a space, and values that look like formulas are neutralised as in CSV.

**Commits**
- `94a8c01` remove the development sign-in; Entra ID only, and production needs it with HTTPS

## 2026-11-13 · v0.2.0

**Finding and identifying devices**
- Hosts that block ping (Windows by default, many servers) are found through NetBIOS and a TCP check of ports 445, 3389 and 22, and from the ARP table when nothing else answers. Only a completed connection counts.
- The ARP MAC wins over the NetBIOS one, which on hosts with several network cards is often another card's. This stops false "IP conflict" and "Server MAC changed" alerts.
- A sighting whose NetBIOS reply was missed joins the MAC last seen at that address, instead of being listed again without one.
- The NetBIOS computer name is chosen by name type, never a signed-in user's name. mDNS is asked even when DNS gives a name, so Apple models are found.
- Devices found in a segment become pending, and raise their alerts, as soon as that segment is scanned, not after the whole sweep.

**Steadier scanning**
- One ICMP socket per scan, replies matched by sequence number and sender; failed sends are reported on the segment.
- At most 100 TCP connections a second across a scan. Scan now identifies a host in full at most every 15 minutes, and full identification is remembered across restarts (migration 000014).

**Alerts and monitoring**
- On DHCP pool addresses, an IP conflict needs both MACs within one scan; DHCP handing an address on is no longer a conflict.
- Device alerts follow the MAC: a device that DHCP moves keeps its one alert.
- Server checks run every 5 minutes by default instead of once a day, with two pings before a failure counts. "Server back up" is sent only when it really is.
- A FortiGate DHCP lease counts as seen only when the firewall's ARP table confirms it.
- A DHCP network with no pool no longer marks every address static. Closed alerts are removed after a year.

**Efficiency**
- Alerts and server health are written in one statement each, not one per row. Discovery looks up home entries and alert counts for the shown page only. The segment list counts in one pass. "Seen recently" has one definition, `seen_window()`.

**Validation**
- Gateways and DHCP pools must use host addresses, not the network or broadcast address (form and API). A gateway inside the pool is allowed, with a note in the form, since many DHCP servers lease the whole range and exclude their own address.
- The segment form warns when a segment is too large to scan (over 4,096 addresses), and segment cards say so first.
- Dates are checked against the person's own calendar day.
- The Settings screen shows the seeded default for a setting without a saved value, instead of its minimum. The seed stays the one source of starting settings and environments, with a test that keeps them inside each setting's limits.

**Screens**
- Device icons come from the evidence in order of reliability: what a person recorded, the router mark for a gateway, what the device says it is, its model, DHCP vendor class or name, its open ports, a specific ping TTL (128 Windows, 255 network gear), then its maker. A TTL of 64 no longer shows Android, and the network card's maker is never used. Discovery, segment pages, Devices and the register all use the same rules.
- Discovery colours what needs attention: red for open alerts and rejected devices, orange for unknown devices and addresses that should be in the register. An approved device on a DHCP pool address stays plain.
- Discovery: a details link opens whatever page or filter is showing, the list pauses while a dialog is open, "Not answering · last seen …" replaces "Unavailable since …", and the default sort is labelled "Last seen, newest".
- The Platform field in the approve, device and register forms is a menu with each platform's mark instead of a native list, which some browsers closed or couldn't scroll inside a dialog.
- The dashboard's network tiles and "All segments" open Discovery › Segments, filtered to that type.
- The header shows the signed-in person's name from their work email (hasitha.wickramasinghe@… shows as Hasitha Wickramasinghe), with their initials in the avatar.
- The side panel shows the version and build, without the build date. Version 0.2.0.

**Sign-in: Supabase removed**
- Supabase is gone: its sign-in, bearer tokens, admin client, SQL bundle (`make sql`, `api/sql/`), test targets, settings and the `@supabase/supabase-js` package. PostgreSQL in Docker is the only database, and the API's session cookie is the only way a request is signed in.
- Microsoft Entra ID is the way in. A person's first Microsoft sign-in takes over a pending account made for their email, keeping its role.
- Development sign-in (`AUTH_BYPASS`, `AUTH_BYPASS_EMAIL`) for while there is no Entra ID app registration: one button, one named person, made an Administrator the first time. The API refuses it with `APP_ENV=production`, which the server compose files now fix, and every screen shows a warning while it is on.
- `make admin EMAIL=…` makes someone an Administrator, before or after their first sign-in. Audited.

**Documentation**
- Reorganised into `product/` (the specification), `engineering/`, `operations/`, `status.md` and this changelog. `new.md` is split across `product/`, and `plan.md` is retired now that Supabase is removed.

**Fixed during the day**
- Saving a sweep failed with a syntax error after the scan changes: a column in the insert was named `full`, a reserved word in PostgreSQL. Renamed, with a database test that saves a sweep end to end. It never reached a release.

**Local environment**
- The local database was cleared and rebuilt with all 14 migrations and the seed (five environments, default settings). `hasitha.wickramasinghe@dialogfinance.lk` was made an Administrator with `make admin`.
- `api/.env` no longer holds Supabase settings, and has the development sign-in on for that account.

**Commits**
- `22b8b7c` find and identify devices accurately without flooding the network
- `34d25c6` tighter segment validation, clearer Discovery and segment screens; v0.2.0
- `2edd836` remove Supabase; Entra ID sign-in, with a development sign-in until it is registered
- `091a425` restructure the documentation and describe sign-in without Supabase
- `e285411` save sightings again, and update devices as each segment finishes
- `31f4b42` correct device icons, attention colours, platform menu and names in the header

**Still to do**
- Fill in `ENTRA_TENANT_ID`, `ENTRA_CLIENT_ID` and `ENTRA_CLIENT_SECRET` from the Entra ID app registration, sign in with Microsoft (it takes over the pending Administrator account), then set `AUTH_BYPASS=false`.
- Delete the old Supabase project and its keys.
- Decide whether to keep the five starting roles besides Administrator (they come from migration 000012).
- Agree with the security team on the TCP presence check (22, 445, 3389) and on port checks for company segments.
- Build **Add person** in Users and roles, so roles can be given before someone's first sign-in from the screen.
- Push the commits.

## 2026-11-12

**Devices and servers**
- The Devices table shows current presence without the first-discovered timestamp; first-seen details remain in the device and Discovery dialogs.
- Label the device IP as the last-seen address and explain that DHCP can change it, separately from a deliberate IP register entry.
- The empty Servers view points to reviewed server imports and registering reviewed Discovery findings.
- Network setup shows full-width segment cards in the compact Discovery style; four cards fit across on wide screens. Cards focus on kind and subnet details, with scan/open actions, without pool utilization or zero-count activity summaries.
- Add/edit segment shows a live subnet preview: mask, broadcast, usable range, address counts and DHCP pool overlay.
- Dell is selectable as a device platform; Dell and HP hostname labels are recognized.

**Discovery**
- Counts above the findings that filter: Needs action, Open alerts, Undecided devices, Known, New in the last hour.
- A details dialog per address, with the device, its network card and its state in DF-IPAM; the main decision (Approve, Register) as a button on each row.
- The device is told apart from its network card: maker, model and kind from UPnP and mDNS, a likely system from the ping reply's TTL, the maker from the device's name. Migration 000009.
- Optional per-segment checks of about 25 common ports, showing the services behind them. Migration 000011.
- An approved device registered at another address shows "Registered elsewhere" and counts as known.
- Approving, registering or editing re-checks alerts at once, so warnings clear without waiting for a scan.

**Steady scanning**
- Port checks share 16 connections per scan; mDNS, UPnP and ports at most every 6 hours per device, or on Scan now.
- No rescan when the backend restarts; at least 5 minutes between scans; sightings unseen for 90 days are removed.
- A segment's gateway no longer raises "unregistered static" or "unknown server IP" alerts (the router on Wi-Fi did; every firewall interface would have).

**Network setup**
- Settings split into separate pages: Network setup (segments, environments, departments), Users and roles, Audit log, System (settings, FortiGate).
- Departments, picked from a list on device and register forms. Migration 000010.
- Segments screen: counts that filter, search, sorting, groups by type, usage, activity and discovery icons, an Addresses button. Segment pages link back to where they were opened from.
- The `dhcp` segment type is now called **DHCP network** (a floor or Wi-Fi), not "Floor"; the optional floor number stays.
- 71 server networks loaded from the two FortiGates' `show system interface` output (local database only, not in git).

**Imports**
- Every import is reviewed in a dry run before anything is saved.
- Text files (`.txt`, `.tsv`) as well as CSV and Excel; segments from FortiGate output or CIDR lines; servers on the Servers tab.
- Imports really take 5 MB (the body limit had been 1 MB).

**People and sign-in**
- Roles set up by administrators from twelve permissions, with six starting roles (Administrator, Network engineer, IT officer, Security auditor, Requester, Viewer). Nobody can lock out user management. Migration 000012.
- Microsoft Entra ID sign-in for `@dialogfinance.lk`, alongside Supabase: PKCE and nonce, pinned tenant, HttpOnly session cookie, CSRF header, audited. Migration 000013.
- The sign-in page leads with **Sign in with Microsoft**; email and password fold away below it, and open by themselves while Microsoft sign-in isn't set up.

**Interface**
- Devices, Servers and the IP register show what the scanner knows (maker, model, likely system, network card, open services, open alerts, where a device is registered, a MAC that doesn't match); clicking a device, server or address opens a details dialog with everything about it and its actions (`?device=`, `?entry=`, `?finding=` in the address).
- Dashboard rebuilt: headline figures; every network by type with the most active ones; latest alerts; DHCP networks; servers, the register and devices.
- Sidebar: collapse at the top, live counts beside Devices, Alerts and IP Requests, version and build at the bottom.
- Header: who is signed in (opens their details) and Sign out.
- The bell shows open alerts; every new alert is an in-app notification, and High and Critical ones also go by email.
- Settings edits list exactly what changes before saving; Save stays disabled until something changed.

**Deployment and docs**
- Apache can replace the web container: `deploy/apache/df-ipam.conf`, `make apache-up`, `make apache-web`.
- Documentation rewritten to describe Lite as built; enterprise-only documents removed.

**Commits**
- `56b0a21` richer discovery, departments, server import and steady scanning
- `4de9a6c` docs describe Lite as built; enterprise-only documents removed
- `f26fcec` roles, Microsoft sign-in, separated admin pages, reviewed imports, Apache
- `dfb6808` dashboard, details dialogs, DHCP network naming, Microsoft-first sign-in

**Still to do**
- Fill in `ENTRA_TENANT_ID`, `ENTRA_CLIENT_ID` and `ENTRA_CLIENT_SECRET` from the Entra ID app registration, then sign in with Microsoft and give that account the Administrator role.
- `make docker-up` to apply migrations 000012 and 000013 to the local database.
- Remove Supabase sign-in when Microsoft sign-in is confirmed on the real tenant.

## 2026-11-11

- DF-IPAM Lite planned and founded: one building, IPv4 only, 13 tables, three containers.
- Inventory: segments, the IP register with Available candidates, devices with approval, CSV and Excel import and export.
- The built-in scanner: ping, reverse DNS, NetBIOS, ARP table, mDNS and SSDP; server checks by ping or port.
- Alerts with deduplication and summaries, the notification bell and email outbox.
- One-step IP requests, reservations with reminders, nine reports in CSV, Excel and PDF, the audit screen.
- Discovery screen with segment overview, address maps and free ranges; gateways detected; cloud segments; optional read-only FortiGate.
- Optional alerts for private-MAC devices per segment; Discovery shows what is connected now by default.
