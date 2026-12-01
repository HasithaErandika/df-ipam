import { PageHeader, PathTabs } from '../../components/ui'
import { useMe } from '../../lib/session'
import { useRouteTab } from '../../lib/tabs'
import { DepartmentsTab } from './DepartmentsTab'
import { EnvironmentsTab } from './EnvironmentsTab'
import { LocationsTab } from './LocationsTab'
import { ImportExportPage } from '../links/ImportExportPage'
import { LinkSettingsTab } from '../links/LinkSettingsTab'
import { SegmentsTab } from './SegmentsTab'

const manage = 'network:manage'
// Each tab needs its own permission: setting up the network, or moving links in and out of Excel.
const tabs = [
  { key: 'network-setup', label: 'Segments', view: SegmentsTab, need: manage },
  { key: 'environments', label: 'Environments', view: EnvironmentsTab, need: manage },
  { key: 'departments', label: 'Departments', view: DepartmentsTab, need: manage },
  { key: 'locations', label: 'Locations', view: LocationsTab, need: manage },
  { key: 'network-links', label: 'Network links', view: LinkSettingsTab, need: manage },
  { key: 'link-import-export', label: 'Link import / export', view: ImportExportPage, need: 'links:import_export' },
]

/** The shape of the network: segments, the environments servers belong to, departments and locations. */
export function NetworkSetupPage() {
  const held = useMe().permissions
  const mine = tabs.filter((t) => held.includes(t.need))
  const key = useRouteTab(mine.map((t) => t.key))
  const Current = mine.find((t) => t.key === key)?.view ?? (() => null)
  return (
    <>
      <PageHeader title="Network setup" description="Segments (DHCP, server and cloud networks), the environments servers belong to, departments, the locations links start from, the lists network links choose from, and moving links in and out of Excel." />
      <PathTabs base="/network-setup" tabs={mine.map(({ key: k, label }) => ({ key: k, label }))} />
      <Current />
    </>
  )
}
