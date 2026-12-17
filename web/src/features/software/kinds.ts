import type { SoftwareKind } from '../../lib/types'

/** Where an item was found, in words. */
export const kindNames: Record<SoftwareKind, string> = {
  package: 'Package', program: 'Installed program', snap: 'Snap', flatpak: 'Flatpak', manual: 'Installed by hand', role: 'Windows Server role',
}

export const kindHints: Record<SoftwareKind, string> = {
  package: 'From the package manager (dpkg, rpm or apk)',
  program: "From Windows' installed programs, as in Settings › Apps (machine-wide and the signed-in account's)",
  snap: 'A snap package', flatpak: 'A Flatpak app',
  manual: 'A folder in /opt or /usr/local: software installed outside the package manager',
  role: 'A role installed on Windows Server (IIS, DNS, Active Directory and so on)',
}

export const sourceNames: Record<string, string> = { dpkg: 'Debian packages (dpkg)', rpm: 'RPM packages', apk: 'Alpine packages (apk)', windows: 'Windows installed programs' }

/** Older reads have no kind: everything in them came from the package manager or Windows' list. */
export const kindOf = (k: SoftwareKind | '' | undefined, source: string): SoftwareKind => (k || (source === 'windows' ? 'program' : 'package'))

/** The ways in, with their usual port. */
export const methods: { value: 'ssh' | 'winrm' | 'winrm-https'; text: string; port: number; hint: string }[] = [
  { value: 'ssh', text: 'SSH', port: 22, hint: 'Linux, or Windows with OpenSSH' },
  { value: 'winrm', text: 'WinRM', port: 5985, hint: "Windows without OpenSSH: Windows Remote Management over HTTP. NTLM sign-in, and every message is encrypted, so the password isn't sent" },
  { value: 'winrm-https', text: 'WinRM over HTTPS', port: 5986, hint: "Windows Remote Management over HTTPS: the server's certificate is trusted on the first read and checked after, like an SSH key" },
]

export const methodName = (m: string | null | undefined) => methods.find((x) => x.value === m)?.text ?? 'SSH'

/** Category tones: what needs a look first stands out. */
export const categoryTone = (c: string | undefined): 'accent' | 'ok' | 'warn' | 'neutral' =>
  c === 'Security and antivirus' ? 'ok' : c === 'Remote access' ? 'warn' : c === 'Other' || c === 'Operating system and libraries' || !c ? 'neutral' : 'accent'
