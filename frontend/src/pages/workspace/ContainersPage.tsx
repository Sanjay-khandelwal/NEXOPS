import { WorkspaceLayout } from '../../components/layout/WorkspaceLayout'
import { WorkspaceHeaderActions } from '../../components/layout/WorkspaceHeaderActions'
import { ContainerInventoryTable } from '../../features/infrastructure/components/ContainerInventoryTable'
import { InfrastructurePageHeader } from '../../features/infrastructure/components/InfrastructurePageHeader'
import { EmptyState, LoadingState } from '../../features/infrastructure/components/InfrastructureStates'
import { getContainerEntries, getScopedAgents } from '../../features/infrastructure/metrics'
import { useInfrastructure } from '../../features/infrastructure/state/InfrastructureContext'

export function WorkspaceContainersPage() {
  const { agents, isLoading, selectedOrganizationId, selectedAgentId } = useInfrastructure()
  const scopedAgents = getScopedAgents(agents, selectedAgentId)
  const containers = getContainerEntries(scopedAgents)
  return (
    <WorkspaceLayout
      activeSection="containers"
      contentWidth="wide"
      headerActions={<WorkspaceHeaderActions />}
    >
      <div className="space-y-7">
        <InfrastructurePageHeader
          title="Containers"
          description="Searchable inventory across connected Docker hosts, with current status, ports, resource use, and restart details."
        />
        {isLoading ? (
          <LoadingState />
        ) : !selectedOrganizationId ? (
          <EmptyState title="No organization selected" description="This account is not linked to an active organization." />
        ) : scopedAgents.length === 0 ? (
          <EmptyState title="No Docker hosts" description="Connect a host before container inventory can be shown." />
        ) : (
          <ContainerInventoryTable containers={containers} showHost />
        )}
      </div>
    </WorkspaceLayout>
  )
}
