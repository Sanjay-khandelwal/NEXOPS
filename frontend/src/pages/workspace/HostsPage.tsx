import { Link } from 'react-router-dom'
import { WorkspaceLayout } from '../../components/layout/WorkspaceLayout'
import { WorkspaceHeaderActions } from '../../components/layout/WorkspaceHeaderActions'
import { HostCard } from '../../features/infrastructure/components/HostCard'
import { InfrastructurePageHeader } from '../../features/infrastructure/components/InfrastructurePageHeader'
import { EmptyState, LoadingState } from '../../features/infrastructure/components/InfrastructureStates'
import { useInfrastructure } from '../../features/infrastructure/state/InfrastructureContext'
import { getScopedAgents } from '../../features/infrastructure/metrics'

export function WorkspaceHostsPage() {
  const { agents, isLoading, selectedOrganizationId, selectedAgentId } = useInfrastructure()
  const scopedAgents = getScopedAgents(agents, selectedAgentId)
  return (
    <WorkspaceLayout
      activeSection="hosts"
      contentWidth="wide"
      headerActions={<WorkspaceHeaderActions />}
    >
      <div className="space-y-7">
        <InfrastructurePageHeader
          title="Docker hosts"
          description="Fleet status, Docker connectivity, and current resource summaries for each enrolled host."
          action={
            <Link
              className="inline-flex min-h-10 items-center rounded-lg bg-slate-950 px-4 text-sm font-semibold text-white transition hover:bg-slate-800"
              to="/workspace/agents/install"
            >
              Connect host
            </Link>
          }
        />
        {isLoading ? (
          <LoadingState />
        ) : !selectedOrganizationId ? (
          <EmptyState title="No organization selected" description="This account is not linked to an active organization." />
        ) : scopedAgents.length === 0 ? (
          <EmptyState
            title="No Docker hosts"
            description="Enroll a Docker host to see connection health and container metrics here."
            action={<Link className="font-semibold text-cyan-800" to="/workspace/agents/install">Connect a host</Link>}
          />
        ) : (
          <div className="grid gap-4 xl:grid-cols-2">
            {scopedAgents.map((agent) => <HostCard agent={agent} key={agent.id} />)}
          </div>
        )}
      </div>
    </WorkspaceLayout>
  )
}
