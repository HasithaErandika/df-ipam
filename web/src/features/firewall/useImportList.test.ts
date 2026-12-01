import { describe, expect, it } from 'vitest'
import { rangeOf } from './useImportList'

const rows = ['a', 'b', 'c', 'd', 'e']
const key = (s: string) => s
const open = (s: string) => s !== 'c' // c is already recorded: it can't be chosen

describe('shift-click ranges in Import lists', () => {
  it('without Shift changes only the clicked row', () => {
    expect(rangeOf(rows, key, open, null, 'd')).toEqual(['d'])
  })
  it('with Shift changes every open row from the last one clicked, either way round', () => {
    expect(rangeOf(rows, key, open, 'b', 'e')).toEqual(['b', 'd', 'e'])
    expect(rangeOf(rows, key, open, 'e', 'a')).toEqual(['a', 'b', 'd', 'e'])
  })
  it('falls back to one row when the last one clicked is no longer listed', () => {
    expect(rangeOf(rows, key, open, 'gone', 'b')).toEqual(['b'])
  })
})
