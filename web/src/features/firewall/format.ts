/** Bits a second as people read them: 850 kbps, 12.4 Mbps, 1.2 Gbps. */
export function formatRate(bps: number | null | undefined): string {
  if (bps == null) return '—'
  if (bps >= 1e9) return `${(bps / 1e9).toFixed(2)} Gbps`
  if (bps >= 1e6) return `${(bps / 1e6).toFixed(1)} Mbps`
  if (bps >= 1e3) return `${Math.round(bps / 1e3)} kbps`
  return `${Math.round(bps)} bps`
}

/** A rate as a share of the link's bandwidth (in Mbps), 0 to 100. */
export const share = (bps: number | null, mbps: number | null | undefined) => (bps == null || !mbps ? null : Math.min(100, (bps / (mbps * 1e6)) * 100))

/** Field names in a firewall difference, as people read them. */
export const firewallFields: Record<string, string> = {
  interface: 'Interface', wanIp: 'WAN IP', gatewayIp: 'Gateway IP', vlan: 'VLAN', downMbps: 'Download (Mbps)', upMbps: 'Upload (Mbps)',
  vpnTunnel: 'Tunnel name', localPeer: 'Local peer', remotePeer: 'Remote peer', remoteSubnets: 'Remote subnets',
}

export function shown(v: unknown): string {
  if (v === null || v === undefined || v === '') return 'none'
  if (Array.isArray(v)) return v.length ? v.join(', ') : 'none'
  return String(v)
}

/** Bytes as people read them: 820 KB, 14.2 MB, 1.3 GB. */
export function formatBytes(n: number | null | undefined): string {
  if (n == null || !Number.isFinite(n) || n <= 0) return '—'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let i = 0
  let v = n
  while (v >= 1000 && i < units.length - 1) { v /= 1000; i++ }
  return `${v >= 100 || i === 0 ? Math.round(v) : v.toFixed(1)} ${units[i]}`
}

/** A length of time: "45 s", "12 min", "3 h 05 min", "2 d 4 h". */
export function formatDuration(seconds: number | null | undefined): string {
  if (seconds == null || !Number.isFinite(seconds) || seconds < 0) return '—'
  const s = Math.floor(seconds)
  if (s < 60) return `${s} s`
  const m = Math.floor(s / 60)
  if (m < 60) return `${m} min`
  const h = Math.floor(m / 60)
  if (h < 24) return `${h} h ${String(m % 60).padStart(2, '0')} min`
  return `${Math.floor(h / 24)} d ${h % 24} h`
}

/** Seconds since a moment, or null when there is none. */
export const secondsSince = (iso: string | null | undefined, now = Date.now()) => (iso ? Math.max(0, (now - Date.parse(iso)) / 1000) : null)
