import { describe, expect, it } from 'vitest'
import { formatAxisRate, niceTicks } from './scale'

describe('nice axis ticks', () => {
  it('splits a busy line into round steps', () => {
    expect(niceTicks(641.9e6).map(formatAxisRate)).toEqual(['0', '200 Mbps', '400 Mbps', '600 Mbps', '800 Mbps'])
  })
  it('works for slow lines too', () => {
    expect(niceTicks(650e3).map(formatAxisRate)).toEqual(['0', '200 kbps', '400 kbps', '600 kbps', '800 kbps'])
    expect(niceTicks(1.3e9).map(formatAxisRate)).toEqual(['0', '500 Mbps', '1 Gbps', '1.5 Gbps'])
  })
  it('always covers the busiest value', () => {
    for (const max of [1, 7, 99, 101, 333e6, 2.01e9]) {
      const t = niceTicks(max)
      expect(t[t.length - 1]).toBeGreaterThanOrEqual(max)
      expect(t[0]).toBe(0)
    }
  })
  it('has a usable axis with no traffic', () => {
    expect(niceTicks(0)).toEqual([0, 1])
  })
})
