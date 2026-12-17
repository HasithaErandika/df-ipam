package sshinv

// The fixed, read-only commands a software read runs. Nothing a person typed
// is ever part of them.

const mark = "---DFATLAS-PACKAGES---"

// unixScript prints facts about the system as fact:key=value lines, then
// each package as name<TAB>version from whichever package manager the server
// has. It only reads.
const unixScript = `uname -s; echo "fact:kernel=$(uname -r)"; echo "fact:arch=$(uname -m)"; echo "fact:hostname=$(hostname 2>/dev/null || uname -n)";
. /etc/os-release 2>/dev/null && echo "$PRETTY_NAME" && echo "fact:os=$PRETTY_NAME";
echo "fact:cpus=$(getconf _NPROCESSORS_ONLN 2>/dev/null)";
awk '/^MemTotal:/ {print "fact:memoryMb=" int($2/1024)}' /proc/meminfo 2>/dev/null;
echo "fact:uptimeSeconds=$(cut -d. -f1 /proc/uptime 2>/dev/null)"; echo '` + mark + `';
if command -v dpkg-query >/dev/null 2>&1; then echo dpkg; dpkg-query -W -f='${Package}\t${Version}\n';
elif command -v rpm >/dev/null 2>&1; then echo rpm; rpm -qa --qf '%{NAME}\t%{VERSION}-%{RELEASE}\n';
elif command -v apk >/dev/null 2>&1; then echo apk; apk info -v; else echo none; fi;
if command -v snap >/dev/null 2>&1; then echo '@@snap'; snap list 2>/dev/null | awk 'NR > 1 {print $1 "\t" $2 "\t" $5}'; fi;
if command -v flatpak >/dev/null 2>&1; then echo '@@flatpak'; flatpak list --app --columns=name,version,origin 2>/dev/null; fi;
echo '@@manual'; for d in /opt/*/ /usr/local/*/; do case "$d" in */bin/|*/sbin/|*/lib/|*/lib64/|*/include/|*/share/|*/etc/|*/src/|*/man/|*/games/|*/libexec/) continue;; esac; [ -d "$d" ] && printf '%s\t-\t%s\n' "$(basename "$d")" "$(dirname "$d")"; done`

// windowsScript prints the same facts, then lists the uninstall registry,
// 64- and 32-bit, as name<TAB>version<TAB>publisher. Sent encoded, so no
// shell quoting applies.
const windowsScript = `$ErrorActionPreference='SilentlyContinue'; $o = Get-CimInstance Win32_OperatingSystem; $c = Get-CimInstance Win32_ComputerSystem;
$o.Caption; 'fact:os=' + $o.Caption; 'fact:kernel=' + $o.Version; 'fact:arch=' + $o.OSArchitecture; 'fact:hostname=' + $env:COMPUTERNAME;
'fact:domain=' + $c.Domain; 'fact:cpus=' + $c.NumberOfLogicalProcessors; 'fact:memoryMb=' + [int]($c.TotalPhysicalMemory / 1MB);
'fact:uptimeSeconds=' + [int]((Get-Date) - $o.LastBootUpTime).TotalSeconds; '` + mark + `'; 'windows';
Get-ItemProperty 'HKLM:\Software\Microsoft\Windows\CurrentVersion\Uninstall\*','HKLM:\Software\Wow6432Node\Microsoft\Windows\CurrentVersion\Uninstall\*','HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\*' |
 Where-Object { $_.DisplayName -and -not $_.SystemComponent -and -not $_.ParentKeyName } | ForEach-Object { $_.DisplayName + "` + "`t" + `" + $_.DisplayVersion + "` + "`t" + `" + $_.Publisher };
if (Get-Command Get-WindowsFeature -ErrorAction SilentlyContinue) { '@@role'; Get-WindowsFeature | Where-Object { $_.Installed -and $_.FeatureType -eq 'Role' } | ForEach-Object { $_.DisplayName + "` + "`t-`t" + `Windows Server role" } }`
