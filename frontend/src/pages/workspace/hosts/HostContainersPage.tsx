import { ContainerInventoryTable } from '../../../features/infrastructure/components/ContainerInventoryTable'
import type { ManagedAgent } from '../../../features/agents/api/agentsApi'
import { useOutletContext } from 'react-router-dom'

export function HostContainersPage() {
  const agent = useOutletContext<ManagedAgent>()
  const containers = (agent.containers ?? []).map((container) => ({ agent, container }))
  return (
    <section className="space-y-4">
      <div>
        <h2 className="text-base font-semibold text-slate-950">Containers</h2>
        <p className="mt-1 text-sm text-slate-500">
          Select a container to inspect its metrics, logs, and lifecycle actions.
        </p>
      </div>
      <ContainerInventoryTable containers={containers} />
    </section>
  )
}
