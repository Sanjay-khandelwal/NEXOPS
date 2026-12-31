import type { ReactNode } from 'react'
import { useOutletContext } from 'react-router-dom'
import type { ContainerDetailContext } from '../../../features/infrastructure/containerDetail'
import { formatBytes, formatDuration } from '../../../features/infrastructure/metrics'
import { MetricCard } from '../../../features/infrastructure/components/InfrastructureMetrics'
import { MetricAvailabilityPanel } from '../../../features/infrastructure/components/MetricAvailabilityPanel'
import type { MetricAvailabilityItem } from '../../../features/infrastructure/components/MetricAvailabilityPanel'
import { getContainerMetricAvailability } from '../../../features/infrastructure/metricAvailability'

export function ContainerMetricsPage() {
  const { agent, container } = useOutletContext<ContainerDetailContext>()
  const metrics = container.metrics
  const cpu = metrics?.cpu
  const memory = metrics?.memory
  const network = metrics?.network
  const disk = metrics?.disk_io
  const availabilityItems: MetricAvailabilityItem[] = [
    { label: 'CPU', availability: getContainerMetricAvailability('cpu', agent, container) },
    { label: 'Memory', availability: getContainerMetricAvailability('memory', agent, container) },
    { label: 'Network totals', availability: getContainerMetricAvailability('network', agent, container) },
    { label: 'Live network rates', availability: getContainerMetricAvailability('networkRates', agent, container) },
    {
      label: 'Per-interface network stats',
      availability: getContainerMetricAvailability('networkInterfaces', agent, container),
    },
    {
      label: 'Packet errors and drops',
      availability: getContainerMetricAvailability('networkErrors', agent, container),
    },
    { label: 'Disk bytes', availability: getContainerMetricAvailability('disk', agent, container) },
    {
      label: 'Disk operation counts',
      availability: getContainerMetricAvailability('diskOperations', agent, container),
    },
    {
      label: 'Application request failures',
      availability: getContainerMetricAvailability('applicationRequests', agent, container),
    },
    {
      label: 'Distributed traces',
      availability: getContainerMetricAvailability('distributedTraces', agent, container),
    },
    {
      label: 'Root-cause analysis',
      availability: getContainerMetricAvailability('rootCauseAnalysis', agent, container),
    },
  ]

  return (
    <div className="space-y-6">
      <section className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
        <MetricCard
          label="CPU utilization"
          value={cpu?.sampled ? `${(cpu.utilization_percent ?? 0).toFixed(1)}%` : 'Not sampled'}
          detail={`User ${formatDuration(cpu?.user_time_seconds)} · System ${formatDuration(cpu?.system_time_seconds)}`}
        />
        <MetricCard
          label="Memory"
          value={memory ? formatBytes(memory.usage_bytes) : 'Not reported'}
          detail={memory ? `Limit ${formatBytes(memory.limit_bytes)}` : undefined}
        />
        <MetricCard
          label="Network traffic"
          value={network && network.available !== false
            ? `${formatBytes(network.received_bytes)} / ${formatBytes(network.sent_bytes)}`
            : 'Not reported'}
          detail="RX / TX bytes, cumulative"
        />
        <MetricCard
          label="Disk I/O"
          value={disk?.available
            ? `${formatBytes(disk.read_bytes)} / ${formatBytes(disk.write_bytes)}`
            : 'Not reported'}
          detail="Read / write bytes, cumulative"
        />
      </section>

      <section className="grid gap-4 xl:grid-cols-2">
        <MetricSection title="CPU details">
          <DetailRow label="CPU limit" value={
            cpu?.limit_available
              ? cpu.limit_cores
                ? `${cpu.limit_cores} cores`
                : 'No hard limit'
              : 'Not reported'
          } />
          <DetailRow label="Recent throttled periods" value={
            cpu?.throttling_available
              ? `${cpu.throttled_periods ?? 0} / ${cpu.periods ?? 0} (${(cpu.throttled_percent ?? 0).toFixed(1)}%)`
              : 'Not reported'
          } />
          <DetailRow label="Throttled time" value={cpu?.throttling_available
            ? formatDuration(cpu.throttled_time_seconds)
            : 'Not reported'} />
        </MetricSection>

        <MetricSection title="Network counters">
          <DetailRow label="Packets RX / TX" value={network && network.available !== false
            ? `${formatCount(network.received_packets)} / ${formatCount(network.sent_packets)}`
            : 'Not reported'} />
          <DetailRow label="Errors RX / TX" value={network && network.available !== false
            ? `${formatCount(network.received_errors)} / ${formatCount(network.sent_errors)}`
            : 'Not reported'} />
          <DetailRow label="Dropped RX / TX" value={network && network.available !== false
            ? `${formatCount(network.received_dropped)} / ${formatCount(network.sent_dropped)}`
            : 'Not reported'} />
        </MetricSection>
      </section>

      <MetricAvailabilityPanel items={availabilityItems} />

      <section className="overflow-hidden rounded-xl border border-slate-200 bg-white">
        <div className="border-b border-slate-200 px-5 py-4">
          <h2 className="font-semibold text-slate-950">Network interfaces</h2>
          <p className="mt-1 text-sm text-slate-500">Counters reported per interface by Docker Engine.</p>
        </div>
        {(network?.interfaces ?? []).length === 0 ? (
          <p className="px-5 py-6 text-sm text-slate-500">No per-interface counters were reported.</p>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full min-w-[720px] text-left text-sm">
              <thead className="bg-slate-50 text-xs font-medium uppercase text-slate-500">
                <tr>
                  <th className="px-5 py-3">Interface</th>
                  <th className="px-5 py-3">RX / TX bytes</th>
                  <th className="px-5 py-3">RX / TX packets</th>
                  <th className="px-5 py-3">Errors RX / TX</th>
                  <th className="px-5 py-3">Drops RX / TX</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {network?.interfaces?.map((item) => (
                  <tr key={item.name}>
                    <td className="px-5 py-3 font-mono text-xs text-slate-800">{item.name}</td>
                    <td className="px-5 py-3 text-xs tabular-nums text-slate-700">
                      {formatBytes(item.received_bytes)} / {formatBytes(item.sent_bytes)}
                    </td>
                    <td className="px-5 py-3 text-xs tabular-nums text-slate-700">
                      {formatCount(item.received_packets)} / {formatCount(item.sent_packets)}
                    </td>
                    <td className="px-5 py-3 text-xs tabular-nums text-slate-700">
                      {formatCount(item.received_errors)} / {formatCount(item.sent_errors)}
                    </td>
                    <td className="px-5 py-3 text-xs tabular-nums text-slate-700">
                      {formatCount(item.received_dropped)} / {formatCount(item.sent_dropped)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>

      <section className="rounded-xl border border-slate-200 bg-white p-5">
        <h2 className="font-semibold text-slate-950">Disk counters</h2>
        <p className="mt-1 text-sm text-slate-500">
          Docker exposes cumulative block I/O. Availability and operation counts depend on the host cgroup and storage driver.
        </p>
        <div className="mt-4 grid gap-3 sm:grid-cols-2">
          <MetricCard label="Read operations" value={
            disk?.available && disk.operations_available ? formatCount(disk.read_operations) : 'Not reported'
          } />
          <MetricCard label="Write operations" value={
            disk?.available && disk.operations_available ? formatCount(disk.write_operations) : 'Not reported'
          } />
        </div>
      </section>
    </div>
  )
}

function MetricSection({ children, title }: { children: ReactNode; title: string }) {
  return (
    <section className="rounded-xl border border-slate-200 bg-white p-5">
      <h2 className="font-semibold text-slate-950">{title}</h2>
      <dl className="mt-3 divide-y divide-slate-100">{children}</dl>
    </section>
  )
}

function DetailRow({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex items-start justify-between gap-4 py-3">
      <dt className="text-sm text-slate-500">{label}</dt>
      <dd className="text-right text-sm font-medium tabular-nums text-slate-900">{value}</dd>
    </div>
  )
}

function formatCount(value: number | undefined): string {
  return value === undefined ? '—' : value.toLocaleString()
}

