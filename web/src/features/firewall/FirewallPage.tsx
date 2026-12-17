import { Navigate, useParams } from 'react-router'
import { PageHeader } from '../../components/ui'
import { useRouteTab } from '../../lib/tabs'
import { FirewallImport } from './FirewallImport'
import { LiveView } from './LiveView'
import { VpnView } from './VpnView'

/**
 * The connected FortiGate, its own section: what it reports now (Live), and
 * bringing what it knows into DF-Atlas after review (Import). DF-Atlas only ever
 * reads the firewall.
 */
export function FirewallPage() {
  const tab = useRouteTab(['live', 'vpn', 'import'])
  const { tab: raw } = useParams()
  if (!raw) return <Navigate to="/firewall/live" replace />
  if (raw === 'review') return <Navigate to="/firewall/import" replace />
  if (tab === 'live') {
    return <>
      <PageHeader title="Firewall · Live" description="What the FortiGate reports now, read every 10 seconds and never stored. DF-Atlas never changes the firewall." />
      <LiveView />
    </>
  }
  if (tab === 'vpn') {
    return <>
      <PageHeader title="Firewall · VPN" description="Who is connected over VPN now, and every session before it: the person, the public address they came from, the tunnel address they were given, when, for how long and how much traffic. Each person is linked to their Microsoft Intune devices and to Discovery." />
      <VpnView />
    </>
  }
  return <>
    <PageHeader title="Firewall · Import" description="Bring networks, devices, servers and network links from the FortiGate into DF-Atlas. Nothing is saved until you confirm." />
    <FirewallImport />
  </>
}
