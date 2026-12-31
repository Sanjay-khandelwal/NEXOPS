import { Link, NavLink, Outlet, useParams } from 'react-router-dom'
import { useEffect } from 'react'
import { WorkspaceLayout } from '../../components/layout/WorkspaceLayout'
import { WorkspaceHeaderActions } from '../../components/layout/WorkspaceHeaderActions'
import type { ContainerDetailContext } from '../../features/infrastructure/containerDetail'
import { InfrastructurePageHeader } from '../../features/infrastructure/components/InfrastructurePageHeader'
import { AgentStatusBadge, DockerConnectionBadge } from '../../features/infrastructure/components/InfrastructureMetrics'
import { EmptyState, LoadingState } from '../../features/infrastructure/components/InfrastructureStates'
import { useInfrastructure } from '../../features/infrastructure/state/InfrastructureContext'

export function WorkspaceContainerDetailPage() {
  const { agentId, containerId } = useParams()
  const { agents, isLoading, selectedOrganizationId, selectedAgentId, selectAgent } = useInfrastructure()
  const agent = agents.find((item) => item.id === agentId)
  const container = agent?.containers?.find((item) => item.id === containerId)

  useEffect(() => {
    if (agent && selectedAgentId !== agent.id) {
      selectAgent(agent.id)
    }
  }, [agent, selectedAgentId, selectAgent])

  return (
    <WorkspaceLayout
      activeSection="containers"
      contentWidth="wide"
      headerActions={<WorkspaceHeaderActions />}
    >
      <div className="space-y-6">
        <InfrastructurePageHeader
          eyebrow="INFRASTRUCTURE / CONTAINER"
          title={container?.name || 'Container details'}
          description={container ? `${container.image} · ${container.id}` : 'Container telemetry and operations.'}
          action={
            <Link
              className="inline-flex min-h-10 items-center rounded-lg border border-slate-300 bg-white px-4 text-sm font-semibold text-slate-700 hover:bg-slate-50"
              to="/workspace/containers"
            >
              All containers
            </Link>
          }
        />
        {isLoading ? (
          <LoadingState />
        ) : !selectedOrganizationId ? (
          <EmptyState title="No organization selected" description="This account is not linked to an active organization." />
        ) : !agent || !container ? (
          <EmptyState title="Container not found" description="It may have been removed or may no longer be present in the latest inventory." />
        ) : (
          <>
            <section className="flex flex-col gap-3 rounded-xl border border-slate-200 bg-white p-4 shadow-sm sm:flex-row sm:items-center sm:justify-between">
              <div>
                <p className="text-sm font-semibold text-slate-900">Host: {agent.name}</p>
                <p className="mt-1 text-xs text-slate-500">Container state: {container.state}</p>
              </div>
              <div className="flex flex-wrap gap-2">
                <AgentStatusBadge status={agent.status} />
                <DockerConnectionBadge status={agent.runtime_status} />
              </div>
            </section>
            <nav aria-label="Container sections" className="flex gap-2 overflow-x-auto border-b border-slate-200">
              <ContainerTab end to=".">Overview</ContainerTab>
              <ContainerTab to="metrics">Metrics</ContainerTab>
              <ContainerTab to="logs">Logs</ContainerTab>
              <ContainerTab to="controls">Lifecycle controls</ContainerTab>
            </nav>
            <Outlet context={{ agent, container } satisfies ContainerDetailContext} />
          </>
        )}
      </div>
    </WorkspaceLayout>
  )
}

function ContainerTab({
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
