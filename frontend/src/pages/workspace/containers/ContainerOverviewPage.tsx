import { useOutletContext } from 'react-router-dom'
import type { ContainerDetailContext } from '../../../features/infrastructure/containerDetail'
import { formatBytes } from '../../../features/infrastructure/metrics'
import { ContainerNetworkRatePanel } from '../../../features/infrastructure/components/ContainerNetworkRatePanel'

export function ContainerOverviewPage() {
  const { agent, container } = useOutletContext<ContainerDetailContext>()
  const fields: Array<[string, string]> = [
    ['Container ID', container.id],
    ['Image', container.image],
    ['Host', agent.name],
    ['State', container.state],
    ['Health', container.health_status ?? 'Not configured'],
    ['Started', formatDate(container.started_at)],
    ['Restart count', container.restart_count?.toLocaleString() ?? 'Not reported'],
    [
      'CPU utilization',
      container.metrics?.cpu?.sampled
        ? `${(container.metrics.cpu.utilization_percent ?? 0).toFixed(1)}%`
        : 'Not sampled',
    ],
    [
      'Memory',
      container.metrics?.memory
        ? `${formatBytes(container.metrics.memory.usage_bytes)} / ${formatBytes(container.metrics.memory.limit_bytes)}`
        : 'Not reported',
    ],
    [
      'Network RX / TX',
      container.metrics?.network && container.metrics.network.available !== false
        ? `${formatBytes(container.metrics.network.received_bytes)} / ${formatBytes(container.metrics.network.sent_bytes)}`
        : 'Not reported',
    ],
    [
      'Disk read / write',
      container.metrics?.disk_io?.available
        ? `${formatBytes(container.metrics.disk_io.read_bytes)} / ${formatBytes(container.metrics.disk_io.write_bytes)}`
        : 'Not reported',
    ],
    ['Latest metrics sample', formatDate(container.metrics?.sampled_at)],
  ]

  return (
    <div className="space-y-5">
      <section className="overflow-hidden rounded-xl border border-slate-200 bg-white">
        <div className="border-b border-slate-200 px-5 py-4">
          <h2 className="font-semibold text-slate-950">Container overview</h2>
          <p className="mt-1 text-sm text-slate-500">Identity and latest state reported by Docker.</p>
        </div>
        <dl className="grid gap-x-8 divide-y divide-slate-100 px-5 sm:grid-cols-2 sm:divide-y-0">
          {fields.map(([label, value]) => (
            <div className="border-b border-slate-100 py-4" key={label}>
              <dt className="text-xs font-medium uppercase tracking-wide text-slate-500">{label}</dt>
              <dd className={`mt-1 text-sm text-slate-900 ${label === 'Container ID' ? 'break-all font-mono' : ''}`}>
                {value}
              </dd>
            </div>
          ))}
        </dl>
        <div className="border-t border-slate-200 px-5 py-4">
          <h3 className="text-xs font-medium uppercase tracking-wide text-slate-500">Published ports</h3>
          {(container.ports ?? []).length === 0 ? (
            <p className="mt-2 text-sm text-slate-500">No published ports.</p>
          ) : (
            <ul className="mt-2 flex flex-wrap gap-2">
              {container.ports?.map((port) => (
                <li
                  className="rounded-md bg-slate-100 px-2.5 py-1.5 font-mono text-xs text-slate-700"
                  key={`${port.ip ?? ''}:${port.public_port ?? ''}:${port.private_port}:${port.protocol}`}
                >
                  {port.public_port
                    ? `${port.ip || '0.0.0.0'}:${port.public_port} → ${port.private_port}/${port.protocol}`
                    : `${port.private_port}/${port.protocol}`}
                </li>
              ))}
            </ul>
          )}
        </div>
      </section>
      <ContainerNetworkRatePanel agent={agent} container={container} />
    </div>
  )
}

function formatDate(value: string | undefined): string {
  if (!value || value.startsWith('0001-01-01')) {
    return 'Not reported'
  }
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? 'Not reported' : date.toLocaleString()
}
