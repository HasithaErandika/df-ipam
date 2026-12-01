import { Router } from 'lucide-react'
import { Link } from 'react-router'
import { PlatformIcon } from '../../components/PlatformIcon'
import { cx } from '../../components/ui/cx'
import type { MapNode } from '../../lib/types'
import { nodeIcon, nodeState, type NodeState } from './mapModel'

export const stateText: Record<NodeState, string> = {
  alerting: 'Has open alerts', undecided: 'Unknown device: needs a decision', known: 'Known', unregistered: 'Not in the register',
}
const stateClass: Record<NodeState, string> = {
  alerting: 'border-danger bg-danger-soft', undecided: 'border-warn bg-warn-soft', known: 'border-line bg-surface', unregistered: 'border-line-strong bg-surface-2',
}
const gatewayClass = 'border-[var(--addr-gateway)] bg-[var(--addr-gateway)] text-white'

/** Whether a search matches this address: IP, MAC or name. */
export const nodeMatches = (n: MapNode, q: string) =>
  Boolean(q) && [n.ip, n.mac ?? '', n.name, n.hostname].some((v) => v.toLowerCase().includes(q))

/** One address seen on the network, as its device icon. Opens what was seen. */
export function NodeChip({ n, hit }: { n: MapNode; hit?: boolean }) {
  const icon = nodeIcon(n)
  const state = nodeState(n)
  const router = n.isGateway && !n.platform
  const text = [n.name || n.hostname || (n.isGateway ? 'Gateway' : 'No name'), n.ip, n.mac, router ? 'Gateway' : stateText[state], !n.online && 'Not answering now'].filter(Boolean).join(' · ')
  return (
    <Link to={`/discovery?seen=all&finding=${n.id}`} title={text} aria-label={text}
      className={cx('relative grid size-8 place-items-center rounded-[6px] border transition duration-150 hover:z-10 hover:-translate-y-0.5 hover:border-accent hover:shadow-md focus-visible:z-10',
        router ? gatewayClass : stateClass[state], !n.online && 'border-dashed opacity-45', hit && 'ring-2 ring-accent ring-offset-1')}>
      {router ? <Router size={15} strokeWidth={1.9} aria-hidden /> : <PlatformIcon platform={icon?.code ?? null} guessed={icon?.guessed} size={16} />}
      {state === 'alerting' && !router && <span aria-hidden className="absolute -top-1 -right-1 size-2.5 rounded-full border-2 border-surface bg-danger" />}
    </Link>
  )
}

export function MapLegend() {
  const items: [string, string][] = [
    ['border-line bg-surface', 'Known'], ['border-line-strong bg-surface-2', 'Not in the register'], ['border-warn bg-warn-soft', 'Unknown device'],
    ['border-danger bg-danger-soft', 'Open alerts'], ['border-dashed border-line-strong opacity-45', 'Not answering now'], [gatewayClass, 'Gateway'],
  ]
  return (
    <ul className="flex flex-wrap gap-x-4 gap-y-1.5 text-[12px] text-ink-3" aria-label="Legend">
      {items.map(([cls, text]) => <li key={text} className="flex items-center gap-1.5"><span aria-hidden className={cx('size-3.5 rounded-[3px] border', cls)} />{text}</li>)}
    </ul>
  )
}
