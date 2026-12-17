package sshinv

import (
	"context"
	"encoding/base64"
	"net/netip"
	"sort"
	"strings"
	"unicode/utf16"

	"dfipam/api/internal/platform/text"
)

// MaxPackages caps one server's list.
const MaxPackages = 20000

// Package is one installed piece of software.
type Package struct {
	Name      string `json:"name"`
	Version   string `json:"version"`
	Publisher string `json:"publisher,omitempty"`
}

// Inventory is what one read found.
type Inventory struct {
	OS       string    `json:"os"`
	Source   string    `json:"source"` // dpkg, rpm, apk or windows
	Packages []Package `json:"packages"`
	HostKey  string    `json:"hostKey"`
}

const mark = "---DFATLAS-PACKAGES---"

// unixScript prints the OS name, then each package as name<TAB>version from
// whichever package manager the server has. It only reads.
const unixScript = `uname -s; . /etc/os-release 2>/dev/null && echo "$PRETTY_NAME"; echo '` + mark + `';
if command -v dpkg-query >/dev/null 2>&1; then echo dpkg; dpkg-query -W -f='${Package}\t${Version}\n';
elif command -v rpm >/dev/null 2>&1; then echo rpm; rpm -qa --qf '%{NAME}\t%{VERSION}-%{RELEASE}\n';
elif command -v apk >/dev/null 2>&1; then echo apk; apk info -v; fi`

// windowsScript lists the uninstall registry, 64- and 32-bit, as
// name<TAB>version<TAB>publisher. Sent encoded, so no shell quoting applies.
const windowsScript = `$ErrorActionPreference='SilentlyContinue'; (Get-CimInstance Win32_OperatingSystem).Caption; '` + mark + `'; 'windows';
Get-ItemProperty 'HKLM:\Software\Microsoft\Windows\CurrentVersion\Uninstall\*','HKLM:\Software\Wow6432Node\Microsoft\Windows\CurrentVersion\Uninstall\*' |
 Where-Object { $_.DisplayName } | ForEach-Object { $_.DisplayName + "` + "`t" + `" + $_.DisplayVersion + "` + "`t" + `" + $_.Publisher }`

// Read signs in, works out whether the server is Unix-like or Windows, and
// lists its software.
func Read(ctx context.Context, ip netip.Addr, in Login) (Inventory, error) {
	ctx, cancel := context.WithTimeout(ctx, Timeout)
	defer cancel()
	s, err := connect(ctx, ip, in)
	if err != nil {
		return Inventory{}, err
	}
	defer s.client.Close()
	out, err := s.run(unixScript)
	if err != nil || !strings.Contains(out, mark) {
		out, err = s.run("powershell -NoProfile -NonInteractive -EncodedCommand " + encode(windowsScript))
	}
	if err != nil {
		return Inventory{}, err
	}
	inv := parse(out)
	inv.HostKey = s.key
	return inv, nil
}

// encode is PowerShell's -EncodedCommand form: UTF-16LE, then base64.
func encode(script string) string {
	u := utf16.Encode([]rune(script))
	b := make([]byte, 2*len(u))
	for i, r := range u {
		b[2*i], b[2*i+1] = byte(r), byte(r>>8)
	}
	return base64.StdEncoding.EncodeToString(b)
}

// parse reads the script's output: OS lines, the mark, the source, packages.
func parse(out string) Inventory {
	head, body, _ := strings.Cut(strings.ReplaceAll(out, "\r", ""), mark)
	inv := Inventory{OS: osName(head), Packages: []Package{}}
	lines := strings.Split(strings.TrimSpace(body), "\n")
	if len(lines) > 0 {
		inv.Source, lines = text.Clean(lines[0]), lines[1:]
	}
	seen := map[string]bool{}
	for _, l := range lines {
		p := parseLine(inv.Source, l)
		key := p.Name + "\t" + p.Version
		if p.Name == "" || seen[key] || len(inv.Packages) >= MaxPackages {
			continue
		}
		seen[key] = true
		inv.Packages = append(inv.Packages, p)
	}
	sort.Slice(inv.Packages, func(i, j int) bool {
		return strings.ToLower(inv.Packages[i].Name) < strings.ToLower(inv.Packages[j].Name)
	})
	return inv
}

func parseLine(source, line string) Package {
	f := strings.Split(line, "\t")
	if source == "apk" && len(f) == 1 {
		f = splitAPK(f[0])
	}
	p := Package{Name: clip(f[0])}
	if len(f) > 1 {
		p.Version = clip(f[1])
	}
	if len(f) > 2 {
		p.Publisher = clip(f[2])
	}
	return p
}

// splitAPK reads apk's "musl-1.2.4-r2" as musl and 1.2.4-r2.
func splitAPK(s string) []string {
	for i := 0; i+1 < len(s); i++ {
		if s[i] == '-' && s[i+1] >= '0' && s[i+1] <= '9' {
			return []string{s[:i], s[i+1:]}
		}
	}
	return []string{s}
}

// osName is the friendliest line: PRETTY_NAME or the Windows caption, else uname.
func osName(head string) string {
	var lines []string
	for _, l := range strings.Split(head, "\n") {
		if l = text.Clean(l); l != "" {
			lines = append(lines, l)
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return clip(lines[len(lines)-1])
}

func clip(s string) string {
	s = text.Clean(s)
	if r := []rune(s); len(r) > 200 {
		s = string(r[:200])
	}
	return s
}
