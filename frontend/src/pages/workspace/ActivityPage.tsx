import { WorkspaceLayout } from '../../components/layout/WorkspaceLayout'
import { WorkspaceHeaderActions } from '../../components/layout/WorkspaceHeaderActions'
import { ActivityTimeline } from '../../features/infrastructure/components/ActivityTimeline'
import { InfrastructurePageHeader } from '../../features/infrastructure/components/InfrastructurePageHeader'
import { EmptyState, LoadingState } from '../../features/infrastructure/components/InfrastructureStates'
import { useInfrastructure } from '../../features/infrastructure/state/InfrastructureContext'

export function WorkspaceActivityPage() {
  const { agents, isLoading, selectedOrganizationId, selectedAgentId, activity } = useInfrastructure()
  const selectedAgent = agents.find((agent) => agent.id === selectedAgentId)
  const filteredActivity = selectedAgentId
    ? activity.filter((event) => event.agentId === selectedAgentId)
    : activity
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
              <p className="text-sm text-slate-500">
                Scope: {selectedAgent?.name ?? 'All hosts'}
              </p>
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
