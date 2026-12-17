# Discovery

The backend scans every swept segment every `scan.interval_minutes` (default 10, at least 5), and on **Scan now**. **Discovery is evidence only:** it writes `sightings`, one row per IP and MAC. It never writes the register, devices' decisions or ownership. People decide.

**Stop** ends a running scan, for anyone who may start one, and is recorded in the audit log. Segments already scanned keep their results and the alert rules still run on them. The segment being scanned saves nothing and isn't counted as a failed scan; the next scan covers it. Server checks are separate and carry on.

## What the scanner asks

Every question goes to one host's own address and changes nothing on it.

| Protocol | How | What it gets | When |
| --- | --- | --- | --- |
| ICMP ping | One echo per address, over one socket per scan; replies matched by sequence number and sender | Whether it answers; the reply's TTL hints at the system (64 Linux, Android or Apple; 128 Windows; 255 network gear) | Every scan |
| NetBIOS | One status query, UDP 137 | Windows computer name, its workgroup or domain, and often the MAC, even across routers | Every scan |
| Windows details (SMB) | TCP 445: SMB2 negotiate, then an NTLM sign-in request with no credentials, closed at the challenge | Windows version and build, full DNS name, domain | Full identification (every 6 hours), for hosts that answered NetBIOS or have 445 open |
| TCP 445, 3389, 22 | Connect then close, nothing sent; only to addresses that don't answer ping | Finds Windows PCs and servers that block ping. Only a completed connection counts | Every scan |
| ARP | Reads the server's own ARP table after the sweep. Sends no ARP | IP ↔ MAC where the server shares the network; also hosts that answered nothing else | Every scan |
| Reverse DNS | One lookup | Hostname | Every scan |
| mDNS | Unicast question to UDP 5353 on that host only | Name; model for Apple devices (`MacBookPro18,1`) | Full identification |
| SSDP / UPnP | UDP 1900, then the device's own description over HTTP, from that address only | Maker, model and kind (TV, printer, router, camera) | Full identification |
| TCP connect | About 30 common ports (SSH, HTTP/S, RDP, SMB, databases, printers, camera video and SDK ports 554, 8000 and 37777, Google Cast 8008 and 8009, Apple's device sync port 62078) | Open ports and their usual service | Full identification, on segments that ask |

**Full identification** happens at most every 6 hours per host, or every 15 minutes on Scan now. When it last happened is stored with the sighting, so a backend restart doesn't identify every host again at once. One that is cut short is retried on the next scan.

## Identifying devices

- **The MAC** comes from the ARP table when the server shares the network, otherwise from NetBIOS. ARP wins when both answer: NetBIOS reports the first network card, which on a host with several (VMs, VPN adapters, docks) is often not the one at that address.
- **A sighting without a MAC** (NetBIOS missed its reply) is joined to the MAC last seen at that address within a day, so the same host isn't listed twice.
- **The workgroup or domain** is the NetBIOS group name of type 0x00. A company PC shows the company's domain; a personal laptop usually shows `WORKGROUP` or a home name, which marks it as a device to look at.
- **Windows details** come from the NTLM challenge a Windows host sends when a file-sharing connection starts: version and build (`10.0.22631` is Windows 11 23H2), full DNS name and DNS domain. Samba (Linux, NAS boxes, macOS file sharing) answers the same way with a placeholder version, which is ignored: it gives the full name and domain only. No credentials are sent and no sign-in is completed, so nothing is logged as a failed logon and nothing changes on the host. A host whose firewall blocks port 445 gives none.
- **The computer name** is the NetBIOS workstation (0x00) or server (0x20) name, never another unique name such as a signed-in user's (0x03). A DNS name comes first when there is one.
- **The network card's maker** comes from the MAC's first half, using a built-in copy of the IEEE register (`cmd/ouigen`). It is kept apart from the **device's** maker: an ASUS laptop with an Intel Wi-Fi card shows "ASUS" with "card: Intel". When the device says nothing, its maker is read from its name (ASUS-Q533MJ), and open ports sharpen the guess (RDP means Windows, 9100 a printer, 554, 8000 or 37777 a camera, 8008 or 8009 a Google Cast TV, 62078 an iPhone or iPad). The card's maker stands for the device's only for makers that build whole devices, not cards for other makers' PCs: camera makers (Hikvision, Dahua, Uniview, Axis) and network gear (HUAWEI TECHNOLOGIES, Hewlett Packard Enterprise, Aruba, H3C, Cisco, Ubiquiti, MikroTik, Fortinet). Plain Hewlett Packard names only the maker, as HP also makes PCs and printers; Huawei's phones register as Huawei Device, and are not counted.
- **The icon** follows the most reliable evidence: what a person recorded, the router mark for a gateway, what the device says it is (printer, TV, camera, router), its model, DHCP vendor class or name, its open ports, a camera maker's network card, a specific ping TTL (128 Windows, 255 network gear; 64 is shared by Linux, Android and Apple, so it picks nothing), the device's maker, then a network gear maker's card. A guess shows faded, with its reason on hover.
- **Colours:** red for open alerts and rejected devices; orange for unknown devices and addresses that should be in the register (static, or on a server or cloud network). **DHCP pool addresses are never registered:** their address changes, so the decision is approving the device. Their Register column is left blank, with no Register action, and an approved device there counts as Known. A device with a recorded owner is listed as "Owner › name".
- **Servers are named from what they answer.** Server networks always have their ports checked (they are swept once a day), and floors when the segment asks. Kerberos and LDAP together (88 and 389) mark a **Domain controller**; a database port (1433, 1521, 3306, 5432, 6379, 27017) a **Database server**; a Windows host with WinRM (5985), the Windows Server 2022 build, or remote desktop or file sharing on a server network a **Windows server**; a non-Windows host with SSH on a server network, or SSH beside a web, mail or DNS port anywhere, a **Linux or Unix server**. What a device says about itself over UPnP wins. SSH alone on a floor is not enough.
- **DF-Atlas's own server** is recorded as itself ("DF-Atlas server (this machine)", with its host name and MAC) on any swept network it has an address on, even when it doesn't answer its own ping. This needs `HOST_NETWORK=true`: in a bridged container the scanner only sees the container's addresses.
- **Text from the network is cleaned** before it is stored: NUL bytes, other control characters and invalid UTF-8 (which some NetBIOS, DHCP and SNMP answers carry) are dropped, so one bad name can't fail a whole scan or read.
- **Platform** is set by people. Forms offer "Use likely platform" from the evidence but never fill it in by themselves.

## Keeping the network steady

| Limit | Value |
| --- | --- |
| Speed | 30 addresses a second by default (5 to 100), one steady pace shared by every sweep and the server checks, so they never add up to a burst. Halved for the rest of a scan once 5 pings fail to send |
| Schedules | User networks every 15 minutes, server networks every 10, monitored servers checked every 5. Each kind waits out its own interval |
| Empty addresses | An address that ignores ping gets more questions (NetBIOS, then TCP 445, 3389 and 22) only on server networks, if something was seen there in the last 30 days or it is registered, or once an hour per segment, so a new device that blocks ping is still found. Otherwise it costs one ping |
| TCP connections | At most 20 a second across the whole scan, and port checks at most 16 in flight |
| Scans | One at a time. Manual scans at least a minute apart, and they ask every silent address |
| Full identification | Every 6 hours per host, less up to an hour fixed per address so hosts don't all fall due together; every 15 minutes on Scan now |
| Port checks | Where a segment asks for them, every 24 hours per host by default (6 to 168) |
| Restart | Each kind waits until its interval since its last sweep has passed |
| Sizing | About 3,000 addresses (1,000 users and 250 servers) take about 100 seconds a round at 30 a second, under 0.1 Mbit/s. System > Settings shows the estimate for your segments |
| Segment size | More than 4,096 addresses is skipped: split it |
| Retention | Sightings unseen for 90 days, and alerts closed for a year, are removed |

If pings can't be sent (for example the kernel runs out of buffers), the segment's scan status says how many, so incomplete results aren't mistaken for an empty network.

## Network map

**Discovery › Segments** shows every segment as **Cards** (`/discovery/segments`), as a **Map** (`/discovery/segments/map`) or **By type** (`/discovery/segments/types`). Each is a path, and filters in the query string carry over; the 1.0.1 addresses (`/discovery/map`, `?layout=map`, `?show=types`) open the right one. The map draws the network as the scanner sees it, from `GET /discovery/map`, as a tree from left to right: what routes each segment, the segment, then its devices (on a phone the tree runs down). A long branch keeps its root in view while scrolling. It is a logical map, not cabling: the scanner never asks switches (no SNMP, LLDP or CDP), so it can't show which port a device is plugged into.

- **What routes each segment.** A segment whose gateway address is one of the connected FortiGate's interface addresses hangs on the firewall, with that interface's name and whether it is up (a down interface draws its branch dashed red). Otherwise segments hang on the router whose MAC answers at their gateway, so segments that share one gateway MAC share one router. Segments with no gateway seen are grouped apart. Without a FortiGate, only the gateway MAC groups them.
- **Every address seen** on each segment, as its device icon (see [Identifying devices](#identifying-devices)), gateway first, in the chosen window: **Connected now** (default), 24 h or 7 days. Up to 150 per segment are drawn; the rest are counted and the segment's page lists them. Each icon opens its finding.
- **State as colour, apart from the icon:** known, not in the register, unknown device (orange), open alerts (red), not answering now (faded, dashed), gateway (dark).
- **By type** counts each segment's devices by icon, orange where some need attention.
- Each segment shows its interface (up or down), how many were seen, and how many are unknown or alerting. A busy segment shows 48 icons first, and the rest on request.
- **Find** a segment, IP, MAC or name: matching segments stay and matching icons are ringed. Filters by segment type and **Needs attention only**; counts of unknown devices and open alerts open the matching findings.

The map reads `sightings` with the register, devices and alerts beside them in two queries, and changes nothing.

## MAC addresses

A MAC is only visible from the devices' own network. NetBIOS gives MACs for many Windows PCs across routers; for everything else the scanner must share the network. `HOST_NETWORK=true` in `api/.env` runs the backend on the host's network (Linux), so it reads the host's ARP table. The API then listens only on loopback and the Docker gateway. See [setup.md](../operations/setup.md#mac-addresses-and-host-networking).

**From a trunk port.** Give the server a trunk port carrying the floor VLANs and an address on each (Ubuntu netplan `vlans:`, see [setup.md](../operations/setup.md#mac-addresses-from-a-trunk-port)), with `HOST_NETWORK=true`. The ping sweep then fills the server's own ARP table for every address that answers ARP, which every device on the VLAN does even when its firewall drops ping and every port. Each segment's page says whether the server is on that network (**MAC addresses: Read directly**) or not (**Not directly**: MACs come only from the FortiGate or switches), checked at every scan.

## Switches over SNMP (optional, read-only)

**System › Switches** lists switches to read over SNMP: SNMPv3 (SHA, SHA256 or SHA512 with AES or AES256; preferred) or SNMPv2c with a read-only community. Credentials are encrypted with `SECRET_ENCRYPTION_KEY`, never returned, and kept when an edit leaves them blank. Only GET and GETBULK requests are sent; nothing on a switch changes.

- **Switch port per device.** The bridge MAC table (Q-BRIDGE with VLANs, or BRIDGE-MIB) with port names says where each MAC was learned. Every switch on the path learns a MAC, so each MAC is placed on the port with the fewest MACs, leaving out uplinks (a port with an LLDP neighbour and more than 8 MACs). A MAC seen only on ports carrying more than 32 MACs isn't placed. The switch, port and VLAN show in the device's details in Discovery. A place stays while its switch fails to answer, and goes when the switch no longer has the MAC.
- **ARP tables** of layer 3 switches add evidence like the FortiGate's, for addresses inside a known segment: MACs across routed networks.
- **LLDP neighbours** are listed under each switch.
- Cisco switches without Q-BRIDGE keep one MAC table per VLAN; with a plain community only the default VLAN is read.
- **Test** asks the switch its name. **Read now** reads every enabled switch, four at a time; one that doesn't answer doesn't stop the others and shows its error.

Off by default, read every 15 minutes when on (5 to 1440). "Read now" works before the schedule is on.

## FortiGate (optional, read-only)

**System > FortiGate** stores the address (`https://` only), VDOM, TLS verification, read interval and a REST API token, encrypted with `SECRET_ENCRYPTION_KEY` and never returned or logged. DF-Atlas sends only GET requests, reading:

- **The ARP table:** a device seen now.
- **DHCP leases**, with the DHCP vendor class (which hints at the OS). A lease lasts hours or days after a device leaves, so **a lease counts as seen now only when the ARP table confirms it.** Other leases only add their name and vendor class to evidence already held.
- **SSL and IPsec VPN sessions:** the tunnel address, the **user** the FortiGate signed in (for IPsec dial-up, the XAuth user or, for IKEv2 with EAP or SAML as FortiClient uses, the IKE user name) (an `@dialogfinance.lk` email with Entra SAML sign-in, otherwise the account name), the kind of VPN (with the IPsec tunnel's name) and the public address the session came from. Add the client pool as a **VPN** segment so sessions are grouped there. A VPN client is never asked to be registered; one with a user counts as Known. When an address goes to another session, its user is replaced, not kept.

The ARP table, leases and both VPN lists are read at the same time. Off by default. "Test connection" and "Read now" work before the schedule is on.

## Microsoft Intune (optional, read-only)

**System > Microsoft Intune** names the person who uses each device. It reads Intune's managed devices through Microsoft Graph (GET only), with the same Entra app registration and secret as sign-in, so nothing new is stored. The app needs the Graph **application** permission `DeviceManagementManagedDevices.Read.All`, granted once by a tenant administrator with admin consent.

- Macs and Linux PCs enrolled in Intune match too. A Mac called "Nimal's MacBook Pro" in Intune announces itself as `Nimals-MacBook-Pro.local`, so names are compared with apostrophes removed and spaces and punctuation as hyphens. Macs often use a private Wi-Fi address, so the name is usually what matches them.
- Each Intune device (its **primary user**'s sign-in email and display name, and its serial number, maker, model, OS and version, compliance state, disk encryption and last check-in) is matched to sightings by its Wi-Fi or Ethernet MAC, or by computer name when only one Intune device has that name. A MAC match wins over a name match.
- The user is evidence, shown in the Discovery row, the finding details and the search. It never sets a register entry's or device's owner.
- **Department.** Each read also lists Entra ID's people (`User.Read.All`): the primary user's department is shown in the details, and used below when Departments has one by that name (any case).
- **Automatic approval (optional, off by default).** With **Approve Intune devices automatically** on, a pending device that Intune lists with a primary user (matched by MAC or a unique computer name, compliant or not) is approved straight after the Intune read that lists it, or after the scan or FortiGate read that finds it. Only blank fields are filled: the name from the Intune device name, the owner from its primary user, the department from their Entra ID department, the platform from its OS, and the type, **Laptop** (Phone for iOS and Android). Rejected and already approved devices aren't touched, and it never registers an address. Each approval is in the audit log as the system, with the reason. - **Keep owners and departments in step (optional, off by default).** An approved device whose Intune primary user changes (a laptop given to someone else) takes the new person as owner, and their Entra ID department when Departments has it. An owner recorded as the person's email or display name counts as the same person. Each change is audited as the system.
- **Deactivate people disabled in Entra ID (optional, off by default).** After each read, DF-Atlas people whose Microsoft account is disabled are deactivated and signed out, audited as the system. An Admin turns them back on in Users and roles. `make admin` also reactivates.
- These three switches are the only places Intune or Entra ID change DF-Atlas, because an Admin chose it.
- **Alerts.** An approved device that left Intune but is still on the network raises **Device left Intune**; a device Intune calls non-compliant or unencrypted raises **Not compliant in Intune** ([alerts.md](alerts.md#rules)). Each successful read stamps the devices it listed, so a device that misses the latest read has left.
- A device that leaves Intune loses these details on the next successful read. Shared devices with no primary user keep their details and show no user.
- A device that isn't in Intune, such as a personal phone or laptop, shows no user. It is still found by the scan and flagged as an unknown device. A network scan can't read who is signed in to a device that DF-Atlas doesn't manage.

Off by default, read every 15 minutes when on (15 to 1440), as often as user networks are scanned; migration 000038 moved installs still at the old 60. Saving the settings with the schedule on starts a read. People, Intune devices and Entra ID devices are read at the same time with one token, and the alert rules run straight after each read, so approvals don't wait for the next scan. **Between reads, the last good read is applied again after every scan and FortiGate read** (without calling Graph), so a device that appears or moves to a new address is matched within that scan; a read older than a day is no longer applied. "Read now" works before the schedule is on.

### Microsoft Entra ID (read with Intune)

Not every company device is enrolled in Intune. Each Intune read also lists Entra ID's devices (joined, hybrid joined or registered) with their **registered owner**, through the same Graph connection (GET only). The app needs two more Graph **application** permissions, `Device.Read.All` and `User.Read.All`, with admin consent. Without them Intune is still read and System > Microsoft Intune shows the Entra ID error on its own.

- Entra ID keeps no MAC addresses, so a device matches only by computer name, compared the same way as Intune names. When Entra holds several copies of a name (a PC joined again), the one that signed in most recently counts. Disabled devices and devices with no owner are skipped.
- Discovery shows the owner as the user when Intune has none (Intune, then Entra ID, then VPN), marked "(Entra ID)", with the Entra name, join type and last sign-in in the finding details. Search finds Entra owners, and the Device users report names the source.
- PCs joined from the office domain (hybrid joined) often have no registered owner in Entra ID, so they give no user this way.
- Evidence only, like Intune: it never sets an owner, and a device that leaves Entra ID loses these details on the next successful read.
