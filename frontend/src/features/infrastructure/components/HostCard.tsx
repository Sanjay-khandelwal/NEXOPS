import { Link } from 'react-router-dom'
import type { ManagedAgent } from '../../agents/api/agentsApi'
import { AgentStatusBadge, DockerConnectionBadge } from './InfrastructureMetrics'
import { formatBytes, getAgentMetrics } from '../metrics'

export function HostCard({ agent }: { agent: ManagedAgent }) {
  const metrics = getAgentMetrics(agent)
  return (
    <article className="rounded-xl border border-slate-200 bg-white p-5 shadow-sm transition hover:border-cyan-300 hover:shadow-md">
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <p className="text-xs font-semibold uppercase tracking-wide text-slate-400">Docker host</p>
          <h3 className="mt-1 break-words text-base font-semibold text-slate-950">{agent.name}</h3>
          <p className="mt-1 break-all font-mono text-[11px] text-slate-400">{agent.id}</p>
        </div>
        <AgentStatusBadge status={agent.status} />
      </div>
      <div className="mt-4 flex flex-wrap gap-2">
        <DockerConnectionBadge status={agent.runtime_status} />
        <span className="inline-flex rounded-full bg-slate-100 px-2.5 py-1 text-xs font-medium capitalize text-slate-600">
          {agent.runtime}
        </span>
      </div>
      <dl className="mt-5 grid grid-cols-2 gap-4 border-t border-slate-100 pt-4 text-xs">
        <div>
          <dt className="text-slate-500">Running containers</dt>
          <dd className="mt-1 font-semibold tabular-nums text-slate-900">
            {metrics.runningContainers} / {metrics.totalContainers}
          </dd>
        </div>
        <div>
          <dt className="text-slate-500">Host CPU utilization</dt>
          <dd className="mt-1 font-semibold tabular-nums text-slate-900">
            {metrics.cpuCapacity > 0 ? `${metrics.cpuPercent.toFixed(1)}%` : '—'}
          </dd>
        </div>
        <div>
          <dt className="text-slate-500">Container memory</dt>
          <dd className="mt-1 font-semibold tabular-nums text-slate-900">
            {metrics.sampledContainers > 0 ? formatBytes(metrics.memoryUsage) : '—'}
          </dd>
        </div>
        <div>
          <dt className="text-slate-500">Last check-in</dt>
          <dd className="mt-1 font-medium text-slate-700">
            {agent.last_seen_at ? new Date(agent.last_seen_at).toLocaleString() : '—'}
          </dd>
        </div>
      </dl>
      <Link
        className="mt-5 inline-flex min-h-9 items-center text-sm font-semibold text-cyan-800 hover:text-cyan-950"
        to={`/workspace/hosts/${encodeURIComponent(agent.id)}`}
      >
        View host details <span aria-hidden="true" className="ml-1">→</span>
      </Link>
    </article>
  )
}
