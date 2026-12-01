import { describe, expect, it } from 'vitest'
import { nearest, runs, tickClock, timeTicks } from './timeAxis'

describe('time axis', () => {
  it('ticks on round minutes in Sri Lanka time', () => {
    const start = Date.UTC(2026, 11, 1, 8, 31, 40) // 14:01:40 in Colombo
    const ticks = timeTicks(start, start + 5 * 60_000, 60_000)
    expect(ticks.map((t) => tickClock.format(t))).toEqual(['14:02', '14:03', '14:04', '14:05', '14:06'])
  })

  it('breaks the line where readings were missed, instead of drawing across the gap', () => {
    const t0 = 1_000_000
    const times = [t0, t0 + 10_000, t0 + 20_000, t0 + 90_000, t0 + 100_000]
    const parts = runs(times, [1, 2, 3, 4, 5], 25_000)
    expect(parts.map((r) => r.map((p) => p.v))).toEqual([[1, 2, 3], [4, 5]])
  })

  it('skips readings with no value (the first reading has no rate yet)', () => {
    expect(runs([0, 10_000, 20_000], [null, 2, 3], 25_000).map((r) => r.length)).toEqual([2])
  })

  it('finds the reading nearest a time', () => {
    expect(nearest([0, 10_000, 20_000, 90_000], 60_000)).toBe(3)
    expect(nearest([0, 10_000, 20_000], 14_000)).toBe(1)
  })
})
