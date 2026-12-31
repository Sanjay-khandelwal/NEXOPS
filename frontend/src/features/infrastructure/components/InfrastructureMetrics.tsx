import type { ReactNode } from 'react'

export function MetricCard({
  label,
  value,
  detail,
  tone = 'default',
}: {
  label: string
  value: string
  detail?: string
  tone?: 'default' | 'good' | 'warning'
}) {
  const tones = {
    default: 'border-slate-200',
    good: 'border-emerald-200',
    warning: 'border-amber-200',
  }
  return (
    <article className={`rounded-xl border bg-white p-4 shadow-sm ${tones[tone]}`}>
      <p className="text-xs font-semibold uppercase tracking-wide text-slate-500">{label}</p>
      <p className="mt-2 text-2xl font-semibold tracking-tight text-slate-950">{value}</p>
      {detail && <p className="mt-1 text-xs leading-5 text-slate-500">{detail}</p>}
    </article>
  )
}

export function SectionHeading({
  title,
  description,
  action,
}: {
  title: string
  description?: string
  action?: ReactNode
}) {
  return (
    <div className="flex flex-col gap-2 sm:flex-row sm:items-end sm:justify-between">
      <div>
        <h2 className="text-base font-semibold text-slate-950">{title}</h2>
        {description && <p className="mt-1 text-sm text-slate-500">{description}</p>}
      </div>
      {action}
    </div>
  )
}

export function AgentStatusBadge({ status }: { status: string }) {
  const styles: Record<string, string> = {
    online: 'bg-emerald-50 text-emerald-800 ring-emerald-200',
    pending: 'bg-amber-50 text-amber-800 ring-amber-200',
    offline: 'bg-slate-100 text-slate-700 ring-slate-200',
    revoked: 'bg-rose-50 text-rose-800 ring-rose-200',
  }
  return (
    <span className={`inline-flex rounded-full px-2.5 py-1 text-xs font-semibold capitalize ring-1 ring-inset ${styles[status] ?? styles.offline}`}>
      {status}
    </span>
  )
}

export function DockerConnectionBadge({ status }: { status: string }) {
  const styles: Record<string, string> = {
    connected: 'bg-emerald-50 text-emerald-800 ring-emerald-200',
    unreachable: 'bg-rose-50 text-rose-800 ring-rose-200',
  }
  const label =
    status === 'connected'
      ? 'Docker connected'
      : status === 'unreachable'
        ? 'Docker unreachable'
        : 'Waiting for check-in'
  return (
    <span className={`inline-flex rounded-full px-2.5 py-1 text-xs font-semibold ring-1 ring-inset ${styles[status] ?? 'bg-slate-100 text-slate-700 ring-slate-200'}`}>
      {label}
    </span>
  )
}
