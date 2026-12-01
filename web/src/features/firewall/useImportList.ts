import { useRef, useState } from 'react'
import type { PageMeta } from '../../lib/api'

export const importPageSizes = [25, 50, 100, 200]

/**
 * Paging and range choosing for an Import list. rows is the filtered list in
 * the order shown. Shift-click chooses (or clears) every open row from the last
 * one clicked to this one, across pages, as a file manager does.
 */
export function useImportList<T>(rows: T[], keyOf: (t: T) => string, isOpen: (t: T) => boolean, setOn: (items: T[], on: boolean) => void) {
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(importPageSizes[0])
  const last = useRef<string | null>(null)
  const totalPages = Math.max(1, Math.ceil(rows.length / pageSize))
  const current = Math.min(page, totalPages) // a shorter list (filter, search, save) never leaves an empty page
  const meta: PageMeta = { page: current, pageSize, total: rows.length, totalPages, hasNext: current < totalPages, hasPrev: current > 1 }
  const toggle = (row: T, on: boolean, shift: boolean) => {
    setOn(rangeOf(rows, keyOf, isOpen, shift ? last.current : null, row), on)
    last.current = keyOf(row)
  }
  return {
    shown: rows.slice((current - 1) * pageSize, current * pageSize),
    pager: rows.length > importPageSizes[0] ? { meta, onPage: setPage, onPageSize: (n: number) => { setPageSize(n); setPage(1) }, pageSizes: importPageSizes } : null,
    toggle,
    /** Whether a checkbox change came with Shift held. */
    shift: (e: React.ChangeEvent<HTMLInputElement>) => Boolean((e.nativeEvent as MouseEvent).shiftKey),
  }
}

/**
 * The rows a click changes: just the clicked one, or with an anchor (the last
 * row clicked, Shift held) every open row between the two, either way round.
 */
export function rangeOf<T>(rows: T[], keyOf: (t: T) => string, isOpen: (t: T) => boolean, anchor: string | null, row: T): T[] {
  const from = anchor === null ? -1 : rows.findIndex((r) => keyOf(r) === anchor)
  const to = rows.indexOf(row)
  if (from < 0 || to < 0) return [row]
  return rows.slice(Math.min(from, to), Math.max(from, to) + 1).filter(isOpen)
}
