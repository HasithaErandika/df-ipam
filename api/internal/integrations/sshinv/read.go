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

// Package is one installed piece of software. Kind says where it was found:
// package (the package manager), program (Windows' installed programs, as
// in Settings > Apps), snap, flatpak, manual (a folder in /opt or
// /usr/local, installed by hand) or role (a Windows Server role).
type Package struct {
	Name      string `json:"name"`
	Version   string `json:"version"`
	Publisher string `json:"publisher,omitempty"`
	Kind      string `json:"kind"`
}

// sections are the kinds a "@@kind" line starts.
var sections = map[string]bool{"snap": true, "flatpak": true, "manual": true, "role": true}

// Inventory is what one read found.
type Inventory struct {
	OS       string    `json:"os"`
	Source   string    `json:"source"` // dpkg, rpm, apk or windows
	Packages []Package `json:"packages"`
	HostKey  string    `json:"hostKey"`
	// Facts are what the system says about itself: os, kernel, arch,
	// hostname, domain (Windows), cpus, memoryMb and uptimeSeconds.
	Facts map[string]string `json:"facts"`
}

// factKeys are the facts kept; anything else a server prints is ignored.
var factKeys = map[string]bool{"os": true, "kernel": true, "arch": true, "hostname": true, "domain": true, "cpus": true, "memoryMb": true, "uptimeSeconds": true}

// Read signs in, works out whether the server is Unix-like or Windows, and
// lists its software.
func Read(ctx context.Context, ip netip.Addr, in Login) (Inventory, error) {
	ctx, cancel := context.WithTimeout(ctx, Timeout)
	defer cancel()
	if in.Method == MethodWinRM || in.Method == MethodWinRMHTTPS {
		return readWinRM(ctx, ip, in)
	}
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

// parse reads the script's output: OS and fact lines, the mark, the source,
// then packages.
func parse(out string) Inventory {
	head, body, _ := strings.Cut(strings.ReplaceAll(out, "\r", ""), mark)
	head, facts := splitFacts(head)
	inv := Inventory{OS: osName(head), Packages: []Package{}, Facts: facts}
	if os := facts["os"]; os != "" {
		inv.OS = os
	}
	lines := strings.Split(strings.TrimSpace(body), "\n")
	if len(lines) > 0 {
		inv.Source, lines = text.Clean(lines[0]), lines[1:]
	}
	if inv.Source == "none" {
		inv.Source = ""
	}
	kind := "package"
	if inv.Source == "windows" {
		kind = "program"
	}
	seen := map[string]bool{}
	for _, l := range lines {
		if k, ok := strings.CutPrefix(strings.TrimSpace(l), "@@"); ok {
			if sections[k] {
				kind = k
			}
			continue
		}
		p := parseLine(inv.Source, l)
		p.Kind = kind
		if p.Version == "-" {
			p.Version = ""
		}
		key := kind + "\t" + p.Name + "\t" + p.Version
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

// splitFacts takes the fact:key=value lines out of the head.
func splitFacts(head string) (string, map[string]string) {
	facts := map[string]string{}
	var rest []string
	for _, l := range strings.Split(head, "\n") {
		k, v, ok := strings.Cut(strings.TrimPrefix(l, "fact:"), "=")
		if !strings.HasPrefix(l, "fact:") || !ok {
			rest = append(rest, l)
			continue
		}
		if v = clip(v); factKeys[k] && v != "" {
			facts[k] = v
		}
	}
	return strings.Join(rest, "\n"), facts
}

func parseLine(source, line string) Package {
	f := strings.Split(line, "\t")
	if source == "apk" && len(f) == 1 && !strings.Contains(line, " ") {
		f = splitAPK(f[0])
	}
	p := Package{Name: clip(f[0])}
	if len(f) > 1 {
		p.Version = clip(f[1])
	}
	if len(f) > 2 {
		p.Publisher = clip(strings.TrimRight(f[2], "*✓")) // snap marks verified publishers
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
