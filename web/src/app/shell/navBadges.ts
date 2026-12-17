import { useQuery } from '@tanstack/react-query'
import { get, list } from '../../lib/api'
import { countOptions } from '../../lib/counts'
import { useCan } from '../../lib/session'

/** Counts beside menu items: open alerts (not yet acknowledged), devices waiting for a decision, and requests waiting for approval. */
export function useNavBadges(): Record<'alerts' | 'devices' | 'requests', number> {
  const canView = useCan('inventory:view')
  const canApprove = useCan('requests:approve')
  const alerts = useQuery({ queryKey: ['/alerts/summary'], queryFn: () => get<{ open: number }>('/alerts/summary'), enabled: canView, ...countOptions })
  const devices = useQuery({ queryKey: ['/devices', 'pending-count'], queryFn: () => list('/devices?status=pending&pageSize=1'), enabled: canView, ...countOptions })
  const requests = useQuery({ queryKey: ['/ip-requests', 'pending-count'], queryFn: () => list('/ip-requests?status=pending&pageSize=1'), enabled: canApprove, ...countOptions })
  return { alerts: alerts.data?.open ?? 0, devices: devices.data?.meta.total ?? 0, requests: requests.data?.meta.total ?? 0 }
}
