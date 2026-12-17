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
