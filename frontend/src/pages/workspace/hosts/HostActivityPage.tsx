import { useOutletContext } from 'react-router-dom'
import type { ManagedAgent } from '../../../features/agents/api/agentsApi'
import { ActivityTimeline } from '../../../features/infrastructure/components/ActivityTimeline'
import { useInfrastructure } from '../../../features/infrastructure/state/InfrastructureContext'

export function HostActivityPage() {
  const agent = useOutletContext<ManagedAgent>()
  const { activity } = useInfrastructure()
  const hostActivity = activity.filter((event) => event.agentId === agent.id)

  return (
    <section className="space-y-4">
      <div>
        <h2 className="text-base font-semibold text-slate-950">Live host activity</h2>
        <p className="mt-1 text-sm text-slate-500">
          Observed changes during this dashboard session. This is not a persisted audit log.
        </p>
      </div>
      <ActivityTimeline events={hostActivity} />
    </section>
  )
}
