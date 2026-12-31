import { MetricCard } from '../../../features/infrastructure/components/InfrastructureMetrics'
import { formatBytes, getAgentMetrics } from '../../../features/infrastructure/metrics'
import type { ManagedAgent } from '../../../features/agents/api/agentsApi'
import { useOutletContext } from 'react-router-dom'
import { MetricAvailabilityPanel } from '../../../features/infrastructure/components/MetricAvailabilityPanel'
import type { MetricAvailabilityItem } from '../../../features/infrastructure/components/MetricAvailabilityPanel'
import { getAgentMetricAvailability } from '../../../features/infrastructure/metricAvailability'

export function HostOverviewPage() {
  const agent = useOutletContext<ManagedAgent>()
  const metrics = getAgentMetrics(agent)
  const availabilityItems: MetricAvailabilityItem[] = [
    { label: 'CPU', availability: getAgentMetricAvailability('cpu', agent) },
    { label: 'Memory', availability: getAgentMetricAvailability('memory', agent) },
    { label: 'Network totals', availability: getAgentMetricAvailability('network', agent) },
    {
      label: 'Per-interface network stats',
      availability: getAgentMetricAvailability('networkInterfaces', agent),
    },
    { label: 'Disk bytes', availability: getAgentMetricAvailability('disk', agent) },
    {
      label: 'Disk operation counts',
      availability: getAgentMetricAvailability('diskOperations', agent),
    },
  ]

  return (
    <section aria-label="Host summary" className="space-y-4">
      <h2 className="text-base font-semibold text-slate-950">Host summary</h2>
      <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
        <MetricCard
          label="Running containers"
          value={`${metrics.runningContainers} / ${metrics.totalContainers}`}
          detail="Current inventory"
        />
        <MetricCard
          label="Host CPU utilization"
          value={metrics.cpuCapacity > 0 ? `${metrics.cpuPercent.toFixed(1)}%` : '—'}
          detail={metrics.cpuCapacity > 0 ? `of ${metrics.cpuCapacity} host cores` : 'No current samples'}
        />
        <MetricCard
          label="Container memory"
          value={metrics.sampledContainers > 0 ? formatBytes(metrics.memoryUsage) : '—'}
          detail={`${metrics.sampledContainers} running containers sampled`}
        />
        <MetricCard label="Agent version" value={agent.version || '—'} detail={`Runtime: ${agent.runtime}`} />
      </div>
      <section className="rounded-xl border border-slate-200 bg-white p-5">
        <h3 className="text-sm font-semibold text-slate-900">Inventory freshness</h3>
        <p className="mt-1 text-sm text-slate-500">
          {agent.container_inventory_at
            ? `Last inventory update ${new Date(agent.container_inventory_at).toLocaleString()}.`
            : 'Waiting for the first Docker inventory report.'}
        </p>
      </section>
      <MetricAvailabilityPanel items={availabilityItems} title="Host telemetry sources" />
    </section>
  )
}
