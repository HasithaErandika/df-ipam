/** One installed item: from the package manager, Windows' installed programs, snap, Flatpak, a folder installed by hand, or a Windows Server role. */
export interface SoftwareItem { name: string; version: string; publisher?: string; kind?: SoftwareKind; category?: string }
export type SoftwareKind = 'package' | 'program' | 'snap' | 'flatpak' | 'manual' | 'role'

export interface SoftwareChanges {
  since?: string
  added?: SoftwareItem[]; removed?: SoftwareItem[]; changed?: { name: string; from: string; to: string }[]
}

/** A server's last software read. */
export interface SoftwareRead {
  os: string; source: string; packages: SoftwareItem[]; packageCount: number
  sshUser: string; sshPort: number; method: ReadMethod; hostKey: string; readAt: string; readBy: string
  facts: Partial<Record<'os' | 'kernel' | 'arch' | 'hostname' | 'domain' | 'cpus' | 'memoryMb' | 'uptimeSeconds', string>>
  changes: SoftwareChanges
}

/** A server that can be read, with its last read. */
export interface SoftwareServer {
  id: string; ip: string; name: string; segment: string; environment: string | null; environmentColour: string | null; platform: string
  hostname: string; deviceKind: string; sshOpen: boolean | null; winrmOpen: boolean | null; lastSeen: string | null
  os: string | null; packageCount: number | null; readAt: string | null; readBy: string | null; sshUser: string | null; sshPort: number | null; method: ReadMethod | null
  added: number; removed: number; changed: number
  /** Security software found at the last read, named; empty when none. */
  security: string
}

export interface SoftwareSummary { servers: number; read: number; stale: number; changed: number; packages: number; lastRead: string | null }

/** One package found on one server. */
export interface SoftwareHit { name: string; version: string; publisher: string; kind: SoftwareKind | ''; category: string; id: string; ip: string; server: string; os: string; readAt: string }

/** How a server is reached: SSH (Linux, or Windows with OpenSSH), or WinRM for Windows without OpenSSH. */
export type ReadMethod = 'ssh' | 'winrm' | 'winrm-https'

/** Items and servers in one software category. */
export interface SoftwareCategory { category: string; items: number; servers: number }
