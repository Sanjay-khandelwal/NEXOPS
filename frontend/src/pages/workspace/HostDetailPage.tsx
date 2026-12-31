import { Link, NavLink, Outlet, useParams } from 'react-router-dom'
import { useEffect } from 'react'
import { WorkspaceLayout } from '../../components/layout/WorkspaceLayout'
import { WorkspaceHeaderActions } from '../../components/layout/WorkspaceHeaderActions'
import type { ManagedAgent } from '../../features/agents/api/agentsApi'
import { DockerConnectionBadge, AgentStatusBadge } from '../../features/infrastructure/components/InfrastructureMetrics'
import { InfrastructurePageHeader } from '../../features/infrastructure/components/InfrastructurePageHeader'
import { EmptyState, LoadingState } from '../../features/infrastructure/components/InfrastructureStates'
import { useInfrastructure } from '../../features/infrastructure/state/InfrastructureContext'

export function WorkspaceHostDetailPage() {
  const { agentId } = useParams()
  const { agents, isLoading, selectedOrganizationId, selectedAgentId, selectAgent } = useInfrastructure()
  const agent = agents.find((item) => item.id === agentId)

  useEffect(() => {
    if (agent && selectedAgentId !== agent.id) {
      selectAgent(agent.id)
    }
  }, [agent, selectedAgentId, selectAgent])

  return (
    <WorkspaceLayout
      activeSection="hosts"
      contentWidth="wide"
      headerActions={<WorkspaceHeaderActions />}
    >
      <div className="space-y-6">
        <InfrastructurePageHeader
          eyebrow="INFRASTRUCTURE / HOST"
          title={agent?.name ?? 'Host details'}
          description={agent ? `${agent.runtime} host · ${agent.id}` : 'Host status and operations.'}
          action={
            <Link
              className="inline-flex min-h-10 items-center rounded-lg border border-slate-300 bg-white px-4 text-sm font-semibold text-slate-700 hover:bg-slate-50"
              to="/workspace/hosts"
            >
              All hosts
            </Link>
          }
        />
        {isLoading ? (
          <LoadingState />
        ) : !selectedOrganizationId ? (
          <EmptyState title="No organization selected" description="This account is not linked to an active organization." />
        ) : !agent ? (
          <EmptyState title="Host not found" description="This host may have been removed or may belong to another organization." />
        ) : (
          <>
            <section className="flex flex-col gap-4 rounded-xl border border-slate-200 bg-white p-4 shadow-sm sm:flex-row sm:items-center sm:justify-between">
              <div className="flex flex-wrap gap-2">
                <AgentStatusBadge status={agent.status} />
                <DockerConnectionBadge status={agent.runtime_status} />
              </div>
              <p className="text-xs text-slate-500">
                Last check-in: {agent.last_seen_at ? new Date(agent.last_seen_at).toLocaleString() : 'Not reported'}
              </p>
            </section>
            <nav aria-label="Host sections" className="flex gap-2 overflow-x-auto border-b border-slate-200">
              <HostTab end to=".">Overview</HostTab>
              <HostTab to="containers">Containers</HostTab>
              <HostTab to="activity">Activity</HostTab>
              <HostTab to="settings">Settings</HostTab>
            </nav>
            <Outlet context={agent} />
          </>
        )}
      </div>
    </WorkspaceLayout>
  )
}

function HostTab({
  children,
  end = false,
  to,
}: {
  children: string
  end?: boolean
  to: string
}) {
  return (
    <NavLink
      end={end}
      to={to}
      className={({ isActive }) => `whitespace-nowrap border-b-2 px-3 py-2.5 text-sm font-medium ${
        isActive
          ? 'border-cyan-700 text-slate-950'
          : 'border-transparent text-slate-500 hover:text-slate-800'
      }`}
    >
      {children}
    </NavLink>
  )
}
