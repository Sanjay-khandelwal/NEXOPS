import { useState } from 'react'
import type { ManagedAgent, ManagedContainer, ManagedContainerPort } from '../../agents/api/agentsApi'
import { ContainerLifecycleActions } from './ContainerLifecycleActions'
import { ContainerLogsPanel } from './ContainerLogsPanel'
import { formatBytes } from '../metrics'

export function ContainerInventoryTable({
  containers,
  showHost = false,
}: {
  containers: Array<{ container: ManagedContainer; agent: ManagedAgent }>
  showHost?: boolean
}) {
  const [query, setQuery] = useState('')
  const [stateFilter, setStateFilter] = useState('all')
  const filtered = containers.filter(({ container }) => {
    const search = query.trim().toLowerCase()
    const matchesSearch =
      !search ||
      [container.name, container.image, container.id].some((value) =>
        value.toLowerCase().includes(search),
      )
    const matchesState =
      stateFilter === 'all' ||
      (stateFilter === 'running'
        ? container.state === 'running'
        : container.state !== 'running')
    return matchesSearch && matchesState
  })

  return (
    <section className="overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm">
      <div className="flex flex-col gap-3 border-b border-slate-200 p-4 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h2 className="font-semibold text-slate-950">Container inventory</h2>
          <p className="mt-1 text-xs text-slate-500">{filtered.length} shown · resource metrics sampled every 15 seconds</p>
        </div>
        <div className="flex flex-col gap-2 sm:flex-row">
          <label>
            <span className="sr-only">Search containers</span>
            <input
              className="min-h-10 rounded-lg border border-slate-300 px-3 text-sm outline-none placeholder:text-slate-400 focus:border-cyan-700 focus:ring-2 focus:ring-cyan-100"
              onChange={(event) => setQuery(event.target.value)}
              placeholder="Search name, image, ID"
              type="search"
              value={query}
            />
          </label>
          <label>
            <span className="sr-only">Filter by state</span>
            <select
              className="min-h-10 rounded-lg border border-slate-300 bg-white px-3 text-sm text-slate-700 outline-none focus:border-cyan-700 focus:ring-2 focus:ring-cyan-100"
              onChange={(event) => setStateFilter(event.target.value)}
              value={stateFilter}
            >
              <option value="all">All states</option>
              <option value="running">Running</option>
              <option value="stopped">Stopped / exited</option>
            </select>
          </label>
        </div>
      </div>
      {filtered.length === 0 ? (
        <p className="px-5 py-10 text-center text-sm text-slate-500">
          {containers.length === 0 ? 'No containers are reported by the selected hosts.' : 'No containers match these filters.'}
        </p>
      ) : (
        <div className="overflow-x-auto">
          <table className="w-full min-w-[1740px] border-collapse text-left text-sm">
            <thead className="bg-slate-50 text-[11px] font-semibold uppercase tracking-wide text-slate-500">
              <tr>
                <th className="px-4 py-3">Container</th>
                {showHost && <th className="px-4 py-3">Host</th>}
                <th className="px-4 py-3">Image</th>
                <th className="px-4 py-3">State</th>
                <th className="px-4 py-3 text-right">CPU usage / time</th>
                <th className="px-4 py-3">CPU limit / throttling</th>
                <th className="px-4 py-3">Memory</th>
                <th className="px-4 py-3">Ports</th>
                <th className="px-4 py-3">Network RX / TX</th>
                <th className="px-4 py-3">Disk I/O</th>
                <th className="px-4 py-3">Last started / restarts</th>
                <th className="px-4 py-3">Logs</th>
                <th className="px-4 py-3">Lifecycle</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {filtered.map(({ container, agent }) => (
                <tr className="align-top hover:bg-slate-50/70" key={`${agent.id}:${container.id}`}>
                  <td className="max-w-56 px-4 py-3">
                    <p className="break-all font-medium text-slate-900">{container.name || 'Unnamed container'}</p>
                    <p className="mt-1 break-all font-mono text-[11px] text-slate-400">{container.id.slice(0, 16)}</p>
                  </td>
                  {showHost && (
                    <td className="px-4 py-3 text-slate-700">{agent.name}</td>
                  )}
                  <td className="max-w-56 break-all px-4 py-3 text-xs text-slate-600">{container.image}</td>
                  <td className="px-4 py-3">
                    <span className={`inline-flex rounded-full px-2 py-1 text-xs font-medium capitalize ${
                      container.state === 'running'
                        ? 'bg-emerald-50 text-emerald-800'
                        : 'bg-slate-100 text-slate-700'
                    }`}>
                      {container.state || 'unknown'}
                    </span>
                    <p className="mt-1 max-w-40 text-xs text-slate-500">{container.status}</p>
                    {container.health_status && (
                      <p className={`mt-1 text-xs font-medium ${
                        container.health_status === 'healthy'
                          ? 'text-emerald-700'
                          : container.health_status === 'unhealthy'
                            ? 'text-rose-700'
                            : 'text-amber-700'
                      }`}>
                        Health: {container.health_status}
                      </p>
                    )}
                  </td>
                  <td className="px-4 py-3 text-right tabular-nums text-slate-700">
                    {container.metrics?.cpu?.sampled
                      ? (
                        <>
                          <p>{(container.metrics.cpu.utilization_percent ?? 0).toFixed(1)}%</p>
                          <p className="mt-1 text-[11px] text-slate-400">
                            User {formatDuration(container.metrics.cpu.user_time_seconds ?? 0)}
                            {' · '}System {formatDuration(container.metrics.cpu.system_time_seconds ?? 0)}
                          </p>
                        </>
                      )
                      : '—'}
                  </td>
                  <td className="px-4 py-3 text-xs text-slate-600">
                    <p>
                      Limit:{' '}
                      {container.metrics?.cpu?.limit_available
                        ? container.metrics.cpu.limit_cores
                          ? `${container.metrics.cpu.limit_cores} cores`
                          : 'No hard cap'
                        : '—'}
                    </p>
                    <p className="mt-1">
                      Throttled:{' '}
                      {container.metrics?.cpu?.throttling_available
                        ? `${(container.metrics.cpu.throttled_percent ?? 0).toFixed(1)}% of recent periods`
                        : '—'}
                    </p>
                    {container.metrics?.cpu?.throttling_available && (
                      <p className="mt-1 text-[11px] text-slate-400">
                        {formatDuration(container.metrics.cpu.throttled_time_seconds ?? 0)} cumulative
                      </p>
                    )}
                  </td>
                  <td className="whitespace-nowrap px-4 py-3 tabular-nums text-slate-700">
                    {container.metrics?.memory
                      ? `${formatBytes(container.metrics.memory.usage_bytes)} / ${formatBytes(container.metrics.memory.limit_bytes)}`
                      : '—'}
                  </td>
                  <td className="max-w-64 px-4 py-3">
                    {(container.ports ?? []).length === 0 ? (
                      <span className="text-xs text-slate-400">None published</span>
                    ) : (
                      <div className="flex flex-wrap gap-1">
                        {container.ports?.map((port) => (
                          <span className="rounded bg-slate-100 px-1.5 py-1 font-mono text-[11px] text-slate-700" key={portKey(port)}>
                            {formatPort(port)}
                          </span>
                        ))}
                      </div>
                    )}
                  </td>
                  <td className="whitespace-nowrap px-4 py-3 text-xs tabular-nums text-slate-600">
                    {container.metrics?.network && container.metrics.network.available !== false ? (
                      <>
                        <p>
                          RX/TX bytes: {formatBytes(container.metrics.network.received_bytes)} / {formatBytes(container.metrics.network.sent_bytes)}
                        </p>
                        <p className="mt-1">
                          Packets: {container.metrics.network.received_packets ?? '—'} / {container.metrics.network.sent_packets ?? '—'}
                        </p>
                        <p className="mt-1">
                          Errors: {container.metrics.network.received_errors ?? '—'} / {container.metrics.network.sent_errors ?? '—'}
                          {' · '}Dropped: {container.metrics.network.received_dropped ?? '—'} / {container.metrics.network.sent_dropped ?? '—'}
                        </p>
                        {(container.metrics.network.interfaces ?? []).length > 0 && (
                          <details className="mt-2">
                            <summary className="cursor-pointer text-cyan-800">Per-interface</summary>
                            <div className="mt-1 space-y-1">
                              {container.metrics.network.interfaces?.map((network) => (
                                <p key={network.name}>
                                  {network.name}: RX {formatBytes(network.received_bytes)} / TX {formatBytes(network.sent_bytes)}
                                </p>
                              ))}
                            </div>
                          </details>
                        )}
                      </>
                    ) : 'Not reported'}
                  </td>
                  <td className="whitespace-nowrap px-4 py-3 text-xs tabular-nums text-slate-600">
                    {container.metrics?.disk_io?.available ? (
                      <>
                        <p>
                          Read: {formatBytes(container.metrics.disk_io.read_bytes)}
                          {' · '}Write: {formatBytes(container.metrics.disk_io.write_bytes)}
                        </p>
                        <p className="mt-1 text-slate-400">
                          {container.metrics.disk_io.operations_available
                            ? `${container.metrics.disk_io.read_operations.toLocaleString()} reads · ${container.metrics.disk_io.write_operations.toLocaleString()} writes`
                            : 'Operation counts not reported'}
                        </p>
                        <p className="mt-1 text-[11px] text-slate-400">Cumulative since container start</p>
                      </>
                    ) : 'Not reported'}
                  </td>
                  <td className="whitespace-nowrap px-4 py-3 text-xs text-slate-600">
                    <p>{formatStartedAt(container.started_at)}</p>
                    <p className="mt-1 text-slate-400">{container.restart_count ?? '—'} restarts</p>
                  </td>
                  <td className="px-4 py-3">
                    <ContainerLogsPanel agent={agent} container={container} />
                  </td>
                  <td className="px-4 py-3">
                    <ContainerLifecycleActions agent={agent} container={container} />
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  )
}

function formatDuration(seconds: number): string {
  if (seconds < 60) {
    return `${seconds.toFixed(1)}s`
  }
  const minutes = Math.floor(seconds / 60)
  const remainingSeconds = Math.floor(seconds % 60)
  if (minutes < 60) {
    return `${minutes}m ${remainingSeconds}s`
  }
  const hours = Math.floor(minutes / 60)
  return `${hours}h ${minutes % 60}m`
}

function formatPort(port: ManagedContainerPort): string {
  const target = `${port.private_port}/${port.protocol}`
  return port.public_port
    ? `${port.ip || '0.0.0.0'}:${port.public_port} → ${target}`
    : `${target} (unpublished)`
}

function portKey(port: ManagedContainerPort): string {
  return `${port.ip ?? ''}:${port.public_port ?? ''}:${port.private_port}:${port.protocol}`
}

function formatStartedAt(value: string | undefined): string {
  if (!value || value.startsWith('0001-01-01')) {
    return '—'
  }
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? '—' : date.toLocaleString()
}
