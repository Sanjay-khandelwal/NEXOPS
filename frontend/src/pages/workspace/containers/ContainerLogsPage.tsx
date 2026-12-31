import { useOutletContext } from 'react-router-dom'
import type { ContainerDetailContext } from '../../../features/infrastructure/containerDetail'
import { ContainerLogsPanel } from '../../../features/infrastructure/components/ContainerLogsPanel'

export function ContainerLogsPage() {
  const { agent, container } = useOutletContext<ContainerDetailContext>()
  return (
    <section className="max-w-5xl space-y-4">
      <div>
        <h2 className="text-base font-semibold text-slate-950">Container logs</h2>
        <p className="mt-1 text-sm text-slate-500">
          Fetch a bounded tail directly from Docker when needed. Output is not retained by NEXOPS.
        </p>
      </div>
      <ContainerLogsPanel agent={agent} container={container} />
    </section>
  )
}
