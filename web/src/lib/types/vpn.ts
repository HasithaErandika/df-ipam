/** One VPN session from the history: who, from where, to which address, when and for how long. */
export interface VPNSession {
  id: string; user: string; kind: 'ssl' | 'ipsec'; tunnel: string
  from: string | null; tunnelIp: string | null
  startedAt: string; lastSeenAt: string; endedAt: string | null; active: boolean; seconds: number
  bytesIn: number; bytesOut: number
  personName: string; department: string; devices: number; compliant: boolean | null
  account: string | null; segment: string | null
}

export interface VPNSummary {
  active: number; activeSsl: number; activeIpsec: number
  peopleToday: number; sessionsToday: number; people7d: number; sessions7d: number; avgMinutes7d: number
  oldest: string | null; everyMinutes: number
  reader: { lastRun: string | null; lastOk: string | null; error: string; open: number }
}

export interface VPNPersonDevice {
  device: string; maker: string; model: string; os: string; serial: string; compliance: string; encrypted: boolean | null
  lastSync: string | null; ip: string; mac: string | null; lastSeen: string; segment: string | null; deviceId: string | null; status: string | null
}

export interface VPNPerson {
  user: string; personName: string; department: string
  account: { email: string; displayName: string; active: boolean; lastLoginAt: string | null } | null
  devices: VPNPersonDevice[]
  stats: { sessions30d: number; hours30d: number; addresses30d: number; lastConnected: string | null; firstSeen: string | null }
  recent: VPNSession[]
  addresses: { ip: string; sessions: number; lastAt: string }[]
}
