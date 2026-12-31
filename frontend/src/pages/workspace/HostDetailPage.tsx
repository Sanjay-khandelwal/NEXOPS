import { Link, useParams } from 'react-router-dom'
import { WorkspaceLayout } from '../../components/layout/WorkspaceLayout'
import { WorkspaceHeaderActions } from '../../components/layout/WorkspaceHeaderActions'
import type { ManagedAgent } from '../../features/agents/api/agentsApi'
import { ActivityTimeline } from '../../features/infrastructure/components/ActivityTimeline'
import { ContainerControlPermission } from '../../features/infrastructure/components/ContainerControlPermission'
import { ContainerInventoryTable } from '../../features/infrastructure/components/ContainerInventoryTable'
import { DockerConnectionBadge, AgentStatusBadge, MetricCard, SectionHeading } from '../../features/infrastructure/components/InfrastructureMetrics'
import { InfrastructurePageHeader } from '../../features/infrastructure/components/InfrastructurePageHeader'
import { EmptyState, LoadingState } from '../../features/infrastructure/components/InfrastructureStates'
import type { InfrastructureActivity } from '../../features/infrastructure/activity'
import { formatBytes, getAgentMetrics } from '../../features/infrastructure/metrics'
import { useInfrastructure } from '../../features/infrastructure/state/InfrastructureContext'

export function WorkspaceHostDetailPage() {
  const { agentId } = useParams()
  const {
    agents,
    isLoading,
    selectedOrganizationId,
    activity,
    setContainerControlEnabled,
  } = useInfrastructure()
  const agent = agents.find((item) => item.id === agentId)

  return (
    <WorkspaceLayout
      activeSection="hosts"
      contentWidth="wide"
      headerActions={<WorkspaceHeaderActions />}
    >
      <div className="space-y-7">
        <InfrastructurePageHeader
          eyebrow="INFRASTRUCTURE / HOST"
          title={agent?.name ?? 'Host details'}
          description={agent ? `Docker host · ${agent.id}` : 'Host health and container telemetry.'}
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
          <HostDetail
            agent={agent}
            activity={activity.filter((event) => event.agentId === agent.id)}
            onContainerControlChange={(enabled) => setContainerControlEnabled(agent.id, enabled)}
          />
        )}
      </div>
    </WorkspaceLayout>
  )
}

function HostDetail({
  agent,
  activity,
  onContainerControlChange,
}: {
  agent: ManagedAgent
  activity: InfrastructureActivity[]
  onContainerControlChange: (enabled: boolean) => Promise<void>
}) {
  const metrics = getAgentMetrics(agent)
  const containerRows = (agent.containers ?? []).map((container) => ({ agent, container }))
  return (
    <>
      <section className="rounded-xl border border-slate-200 bg-white p-5 shadow-sm">
        <div className="flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
          <div>
            <p className="text-xs font-semibold uppercase tracking-wide text-slate-400">Host connection</p>
            <div className="mt-2 flex flex-wrap gap-2">
              <AgentStatusBadge status={agent.status} />
              <DockerConnectionBadge status={agent.runtime_status} />
            </div>
          </div>
          <dl className="grid gap-3 text-xs sm:grid-cols-2">
            <div>
              <dt className="text-slate-500">Last agent check-in</dt>
              <dd className="mt-1 font-medium text-slate-800">
                {agent.last_seen_at ? new Date(agent.last_seen_at).toLocaleString() : '—'}
              </dd>
            </div>
            <div>
              <dt className="text-slate-500">Inventory snapshot</dt>
              <dd className="mt-1 font-medium text-slate-800">
                {agent.container_inventory_at ? new Date(agent.container_inventory_at).toLocaleString() : 'Waiting for first report'}
              </dd>
            </div>
          </dl>
        </div>
      </section>
      <section aria-label="Host metrics" className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
        <MetricCard label="Running containers" value={`${metrics.runningContainers} / ${metrics.totalContainers}`} />
        <MetricCard
          label="Aggregate CPU"
          value={metrics.sampledContainers > 0 ? `${metrics.cpuPercent.toFixed(1)}%` : '—'}
          detail={metrics.cpuCapacity > 0 ? `of ${metrics.cpuCapacity}% host capacity` : 'No current samples'}
        />
        <MetricCard
          label="Container memory"
          value={metrics.sampledContainers > 0 ? formatBytes(metrics.memoryUsage) : '—'}
          detail={`${metrics.sampledContainers} running containers sampled`}
        />
        <MetricCard label="Agent version" value={agent.version || '—'} detail={`Runtime: ${agent.runtime}`} />
      </section>
      <ContainerControlPermission
        enabled={agent.container_control_enabled}
        onChange={onContainerControlChange}
      />
      <section className="space-y-4">
        <SectionHeading
          title="Containers on this host"
          description="Current inventory with per-container resource usage and port mappings."
        />
        <ContainerInventoryTable containers={containerRows} />
      </section>
      <section className="space-y-4">
        <SectionHeading title="Recent live activity" description="Observed changes from this host during this dashboard session." />
        <ActivityTimeline events={activity.slice(0, 10)} />
      </section>
    </>
  )
}
