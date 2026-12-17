import { useQueryClient } from '@tanstack/react-query'
import { useEffect, useRef, useState } from 'react'
import { toast } from '../../components/ui'

/** What a reader reports about its last run. */
export interface ReadStatus { running: boolean; lastRun: string | null; error?: string; entraError?: string; usersError?: string }

/** How long to wait for a queued read to finish before saying nothing more. */
const giveUpAfter = 5 * 60_000

/**
 * "Read now" only queues a read, so saying "done" at once was wrong when the
 * read then failed: people saw success and an error together. This waits for
 * the read to finish (the status's last run changes and it stops running),
 * asking every 3 seconds, and then says once how it ended: success, or the
 * error.
 */
export function useReadOutcome(status: ReadStatus | undefined, queryKey: string, what: string) {
  const qc = useQueryClient()
  const [from, setFrom] = useState<{ lastRun: string | null; at: number } | null>(null)
  const timer = useRef<number | undefined>(undefined)
  useEffect(() => {
    if (!from) return
    timer.current = window.setInterval(() => void qc.invalidateQueries({ queryKey: [queryKey] }), 3_000)
    return () => window.clearInterval(timer.current)
  }, [from, qc, queryKey])
  useEffect(() => {
    if (!from || !status) return
    if (Date.now() - from.at > giveUpAfter) { setFrom(null); return }
    if (status.running || status.lastRun === from.lastRun) return
    const errors = [status.error, status.entraError, status.usersError].filter(Boolean)
    if (errors.length) toast.error(`${what} failed: ${errors.join(' · ')}.`)
    else toast.success(`${what} finished.`)
    setFrom(null)
  }, [status, from, what])
  return {
    /** Call when "Read now" was accepted. */
    started: () => setFrom({ lastRun: status?.lastRun ?? null, at: Date.now() }),
    waiting: from !== null,
  }
}
