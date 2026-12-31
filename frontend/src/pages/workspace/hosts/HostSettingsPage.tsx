import { useOutletContext } from 'react-router-dom'
import type { ManagedAgent } from '../../../features/agents/api/agentsApi'
import { ContainerControlPermission } from '../../../features/infrastructure/components/ContainerControlPermission'
import { useInfrastructure } from '../../../features/infrastructure/state/InfrastructureContext'

export function HostSettingsPage() {
  const agent = useOutletContext<ManagedAgent>()
  const { setContainerControlEnabled } = useInfrastructure()

  return (
    <section className="max-w-3xl space-y-4">
      <div>
        <h2 className="text-base font-semibold text-slate-950">Host settings</h2>
        <p className="mt-1 text-sm text-slate-500">
          Manage capabilities for this Docker agent.
        </p>
      </div>
      <ContainerControlPermission
        enabled={agent.container_control_enabled}
        onChange={(enabled) => setContainerControlEnabled(agent.id, enabled)}
      />
    </section>
  )
}
