/**
 * Round axis ticks from 0 to just above max: steps of 1, 2 or 5 times a power
 * of ten (0, 200, 400, 600 Mbps), about `count` of them, so the axis reads
 * cleanly instead of splitting the busiest value into odd figures.
 */
export function niceTicks(max: number, count = 4): number[] {
  if (!(max > 0)) return [0, 1]
  const raw = max / count
  const power = 10 ** Math.floor(Math.log10(raw))
  const step = [1, 2, 5, 10].map((m) => m * power).find((s) => s >= raw)!
  const top = Math.ceil(max / step) * step
  const out: number[] = []
  for (let v = 0; v <= top + step / 2; v += step) out.push(Math.round(v / power) * power)
  return out
}

/** Bits a second for an axis: short and round, 0, 500 kbps, 200 Mbps, 1.5 Gbps. */
export function formatAxisRate(bps: number): string {
  const trim = (n: number) => String(Number(n.toFixed(1)))
  if (bps === 0) return '0'
  if (bps >= 1e9) return `${trim(bps / 1e9)} Gbps`
  if (bps >= 1e6) return `${trim(bps / 1e6)} Mbps`
  if (bps >= 1e3) return `${trim(bps / 1e3)} kbps`
  return `${trim(bps)} bps`
}
