import { Link } from 'react-router-dom'
import type { ReactNode } from 'react'
import { WorkspaceLayout } from '../components/layout/WorkspaceLayout'
import { WorkspaceHeaderActions } from '../components/layout/WorkspaceHeaderActions'
import { ActivityTimeline } from '../features/infrastructure/components/ActivityTimeline'
import { HostCard } from '../features/infrastructure/components/HostCard'
import { InfrastructurePageHeader } from '../features/infrastructure/components/InfrastructurePageHeader'
import { MetricCard, SectionHeading } from '../features/infrastructure/components/InfrastructureMetrics'
import { useInfrastructure } from '../features/infrastructure/state/InfrastructureContext'
import { formatBytes, getInfrastructureMetrics } from '../features/infrastructure/metrics'

export function WorkspacePage() {
  const { agents, isLoading, selectedOrganizationId, activity } = useInfrastructure()
  const metrics = getInfrastructureMetrics(agents)

  return (
    <WorkspaceLayout
      activeSection="overview"
      contentWidth="wide"
      headerActions={<WorkspaceHeaderActions />}
    >
      <div className="space-y-7">
        <InfrastructurePageHeader
          title="Infrastructure overview"
          description="Live health and resource visibility for the Docker hosts connected to this organization."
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
        ) : agents.length === 0 ? (
          <EmptyState
            title="No infrastructure connected"
            description="Connect a Docker host to begin monitoring container health and resource usage."
            action={<Link className="font-semibold text-cyan-800 hover:text-cyan-950" to="/workspace/agents/install">Connect a Docker host</Link>}
          />
        ) : (
          <>
            <section aria-label="Organization metrics" className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
              <MetricCard
                label="Connected hosts"
                value={`${metrics.connectedHosts} / ${metrics.totalHosts}`}
                detail="agent online and Docker reachable"
                tone={metrics.connectedHosts === metrics.totalHosts ? 'good' : 'warning'}
              />
              <MetricCard
                label="Running containers"
                value={`${metrics.runningContainers} / ${metrics.totalContainers}`}
                detail="across connected Docker hosts"
              />
              <MetricCard
                label="Container CPU"
                value={metrics.sampledContainers > 0 ? `${metrics.cpuPercent.toFixed(1)}%` : '—'}
                detail={
                  metrics.cpuCapacity > 0
                    ? `of ${metrics.cpuCapacity}% across sampled hosts`
                    : `${metrics.sampledContainers} current samples`
                }
              />
              <MetricCard
                label="Container memory"
                value={metrics.sampledContainers > 0 ? formatBytes(metrics.memoryUsage) : '—'}
                detail={`${metrics.sampledContainers} running containers sampled`}
              />
            </section>

            <section className="space-y-4">
              <SectionHeading
                title="Docker hosts"
                description="Host availability and current resource summary."
                action={
                  <Link className="text-sm font-semibold text-cyan-800 hover:text-cyan-950" to="/workspace/hosts">
                    View all hosts →
                  </Link>
                }
              />
              <div className="grid gap-4 xl:grid-cols-2">
                {agents.slice(0, 4).map((agent) => <HostCard agent={agent} key={agent.id} />)}
              </div>
              {agents.length > 4 && (
                <p className="text-sm text-slate-500">
                  Showing 4 of {agents.length} hosts. Use Hosts to view the full fleet.
                </p>
              )}
            </section>

            <section className="space-y-4">
              <SectionHeading
                title="Live activity"
                description="Changes observed while this dashboard session is open."
                action={
                  <Link className="text-sm font-semibold text-cyan-800 hover:text-cyan-950" to="/workspace/activity">
                    Open activity →
                  </Link>
                }
              />
              <ActivityTimeline events={activity.slice(0, 5)} />
            </section>
          </>
        )}
      </div>
    </WorkspaceLayout>
  )
}

export function LoadingState() {
  return (
    <div className="rounded-xl border border-slate-200 bg-white px-5 py-10 text-center text-sm text-slate-500" role="status">
      Loading infrastructure data…
    </div>
  )
}

export function EmptyState({
  title,
  description,
  action,
}: {
  title: string
  description: string
  action?: ReactNode
}) {
  return (
    <div className="rounded-xl border border-dashed border-slate-300 bg-white px-6 py-12 text-center">
      <h2 className="font-semibold text-slate-900">{title}</h2>
      <p className="mx-auto mt-2 max-w-lg text-sm leading-6 text-slate-500">{description}</p>
      {action && <div className="mt-4 text-sm">{action}</div>}
    </div>
  )
}
