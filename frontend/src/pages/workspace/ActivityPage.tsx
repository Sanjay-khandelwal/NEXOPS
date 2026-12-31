import { useState } from 'react'
import { WorkspaceLayout } from '../../components/layout/WorkspaceLayout'
import { WorkspaceHeaderActions } from '../../components/layout/WorkspaceHeaderActions'
import { ActivityTimeline } from '../../features/infrastructure/components/ActivityTimeline'
import { InfrastructurePageHeader } from '../../features/infrastructure/components/InfrastructurePageHeader'
import { EmptyState, LoadingState } from '../../features/infrastructure/components/InfrastructureStates'
import { useInfrastructure } from '../../features/infrastructure/state/InfrastructureContext'

export function WorkspaceActivityPage() {
  const { agents, isLoading, selectedOrganizationId, activity } = useInfrastructure()
  const [agentFilter, setAgentFilter] = useState('all')
  const filteredActivity =
    agentFilter === 'all' ? activity : activity.filter((event) => event.agentId === agentFilter)
  return (
    <WorkspaceLayout
      activeSection="activity"
      contentWidth="wide"
      headerActions={<WorkspaceHeaderActions />}
    >
      <div className="space-y-7">
        <InfrastructurePageHeader
          title="Live activity"
          description="Container and host state changes observed from the live inventory stream."
        />
        {isLoading ? (
          <LoadingState />
        ) : !selectedOrganizationId ? (
          <EmptyState title="No organization selected" description="This account is not linked to an active organization." />
        ) : agents.length === 0 ? (
          <EmptyState title="No Docker hosts" description="Connect a host to receive container lifecycle updates." />
        ) : (
          <section className="space-y-4">
            <div className="flex flex-col gap-3 rounded-xl border border-slate-200 bg-white p-4 sm:flex-row sm:items-center sm:justify-between">
              <div>
                <h2 className="font-semibold text-slate-900">Activity stream</h2>
                <p className="mt-1 text-sm text-slate-500">
                  Showing {filteredActivity.length} of {activity.length} observed changes.
                </p>
              </div>
              <label className="text-sm text-slate-600">
                <span className="sr-only">Filter activity by host</span>
                <select
                  className="min-h-10 rounded-lg border border-slate-300 bg-white px-3 text-sm text-slate-700 focus:border-cyan-700 focus:outline-none focus:ring-2 focus:ring-cyan-100"
                  onChange={(event) => setAgentFilter(event.target.value)}
                  value={agentFilter}
                >
                  <option value="all">All hosts</option>
                  {agents.map((agent) => <option key={agent.id} value={agent.id}>{agent.name}</option>)}
                </select>
              </label>
            </div>
            <ActivityTimeline
              events={filteredActivity}
              emptyTitle="Waiting for infrastructure changes"
              emptyDescription="Create, start, stop, rename, restart, or remove a container to see the observed change here."
            />
            <p className="text-xs text-slate-500">
              This feed is session-only and limited to the most recent 100 observed changes. It is not a persisted audit log.
            </p>
          </section>
        )}
      </div>
    </WorkspaceLayout>
  )
}
