import { useState } from 'react'
import { Link } from 'react-router-dom'
import type { ManagedAgent, ManagedContainer } from '../../agents/api/agentsApi'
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
          <p className="mt-1 text-xs text-slate-500">
            {filtered.length} shown · metrics sampled every 15 seconds
          </p>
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
          {containers.length === 0
            ? 'No containers are reported by the selected hosts.'
            : 'No containers match these filters.'}
        </p>
      ) : (
        <div className="overflow-x-auto">
          <table className="w-full min-w-[980px] border-collapse text-left text-sm">
            <thead className="bg-slate-50 text-[11px] font-semibold uppercase tracking-wide text-slate-500">
              <tr>
                <th className="px-4 py-3">Container</th>
                {showHost && <th className="px-4 py-3">Host</th>}
                <th className="px-4 py-3">Image</th>
                <th className="px-4 py-3">State</th>
                <th className="px-4 py-3">CPU</th>
                <th className="px-4 py-3">Memory</th>
                <th className="px-4 py-3">Network RX / TX</th>
                <th className="px-4 py-3">Details</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {filtered.map(({ container, agent }) => (
                <tr className="hover:bg-slate-50/70" key={`${agent.id}:${container.id}`}>
                  <td className="max-w-56 px-4 py-3">
                    <Link
                      className="font-medium text-slate-900 hover:text-cyan-800"
                      to={`/workspace/containers/${encodeURIComponent(agent.id)}/${encodeURIComponent(container.id)}`}
                    >
                      {container.name || 'Unnamed container'}
                    </Link>
                    <p className="mt-1 break-all font-mono text-[11px] text-slate-400">
                      {container.id.slice(0, 16)}
                    </p>
                  </td>
                  {showHost && (
                    <td className="px-4 py-3 text-slate-700">
                      <Link className="hover:text-cyan-800" to={`/workspace/hosts/${encodeURIComponent(agent.id)}`}>
                        {agent.name}
                      </Link>
                    </td>
                  )}
                  <td className="max-w-56 break-all px-4 py-3 text-xs text-slate-600">{container.image}</td>
                  <td className="px-4 py-3">
                    <StateBadge state={container.state} />
                    {container.health_status && (
                      <p className={`mt-1 text-xs ${
                        container.health_status === 'healthy'
                          ? 'text-emerald-700'
                          : container.health_status === 'unhealthy'
                            ? 'text-rose-700'
                            : 'text-amber-700'
                      }`}>
                        {container.health_status}
                      </p>
                    )}
                  </td>
                  <td className="whitespace-nowrap px-4 py-3 tabular-nums text-slate-700">
                    {container.metrics?.cpu?.sampled
                      ? `${(container.metrics.cpu.utilization_percent ?? 0).toFixed(1)}%`
                      : '—'}
                  </td>
                  <td className="whitespace-nowrap px-4 py-3 tabular-nums text-slate-700">
                    {container.metrics?.memory
                      ? `${formatBytes(container.metrics.memory.usage_bytes)} / ${formatBytes(container.metrics.memory.limit_bytes)}`
                      : '—'}
                  </td>
                  <td className="whitespace-nowrap px-4 py-3 text-xs tabular-nums text-slate-600">
                    {container.metrics?.network && container.metrics.network.available !== false
                      ? `${formatBytes(container.metrics.network.received_bytes)} / ${formatBytes(container.metrics.network.sent_bytes)}`
                      : '—'}
                  </td>
                  <td className="px-4 py-3">
                    <Link
                      className="inline-flex min-h-8 items-center rounded-md border border-slate-300 px-2.5 text-xs font-medium text-slate-700 hover:bg-slate-100"
                      to={`/workspace/containers/${encodeURIComponent(agent.id)}/${encodeURIComponent(container.id)}`}
                    >
                      View details
                    </Link>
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

function StateBadge({ state }: { state: string }) {
  const isRunning = state === 'running'
  return (
    <span className={`inline-flex rounded-full px-2 py-1 text-xs font-medium capitalize ${
      isRunning ? 'bg-emerald-50 text-emerald-800' : 'bg-slate-100 text-slate-700'
    }`}>
      {state || 'unknown'}
    </span>
  )
}
