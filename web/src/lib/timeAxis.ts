import { timeZone } from './format'

/** Hours and minutes in Sri Lanka, as chart ticks read: 14:05. */
export const tickClock = new Intl.DateTimeFormat('en-GB', { timeZone, hour: '2-digit', minute: '2-digit', hourCycle: 'h23' })

/** Hours, minutes and seconds in Sri Lanka, for a hover readout: 14:05:30. */
export const readoutClock = new Intl.DateTimeFormat('en-GB', { timeZone, hour: '2-digit', minute: '2-digit', second: '2-digit', hourCycle: 'h23' })

/**
 * Tick times between start and end, on whole multiples of step (a minute, five
 * minutes), so the labels fall on round times whatever the window.
 */
export function timeTicks(start: number, end: number, step: number): number[] {
  const out: number[] = []
  for (let t = Math.ceil(start / step) * step; t <= end; t += step) out.push(t)
  return out
}

/**
 * Splits a series into runs of readings that follow on without a gap. A gap
 * longer than maxGap (a missed reading, a hidden tab, the firewall unreachable)
 * breaks the line instead of drawing a straight line across time nobody saw.
 */
export function runs(times: number[], values: (number | null)[], maxGap: number): { t: number; v: number }[][] {
  const out: { t: number; v: number }[][] = []
  let run: { t: number; v: number }[] = []
  times.forEach((t, i) => {
    const v = values[i]
    const prev = run[run.length - 1]
    if (v == null || (prev && t - prev.t > maxGap)) {
      if (run.length) out.push(run)
      run = []
    }
    if (v != null) run.push({ t, v })
  })
  if (run.length) out.push(run)
  return out
}

/** The index of the reading nearest to time t. */
export function nearest(times: number[], t: number): number {
  let best = 0
  times.forEach((x, i) => { if (Math.abs(x - t) < Math.abs(times[best] - t)) best = i })
  return best
}
