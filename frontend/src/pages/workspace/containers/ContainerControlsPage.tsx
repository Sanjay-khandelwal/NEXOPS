import { useOutletContext } from 'react-router-dom'
import type { ContainerDetailContext } from '../../../features/infrastructure/containerDetail'
import { ContainerLifecycleActions } from '../../../features/infrastructure/components/ContainerLifecycleActions'

export function ContainerControlsPage() {
  const { agent, container } = useOutletContext<ContainerDetailContext>()
  return (
    <section className="max-w-3xl space-y-4">
      <div>
        <h2 className="text-base font-semibold text-slate-950">Lifecycle controls</h2>
        <p className="mt-1 text-sm text-slate-500">
          Control is authorized by your organization membership and this host’s lifecycle permission.
          Removing a container keeps its Docker volumes.
        </p>
      </div>
      <div className="rounded-xl border border-slate-200 bg-white p-5">
        <ContainerLifecycleActions agent={agent} container={container} />
      </div>
    </section>
  )
}
