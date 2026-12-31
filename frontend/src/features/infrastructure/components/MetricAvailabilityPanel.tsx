import { Link } from 'react-router-dom'
import type { MetricAvailability } from '../metricAvailability'

export interface MetricAvailabilityItem {
  label: string
  availability: MetricAvailability
}

export function MetricAvailabilityPanel({
  items,
  title = 'Telemetry availability',
}: {
  items: MetricAvailabilityItem[]
  title?: string
}) {
  return (
    <section aria-label={title} className="space-y-3">
      <div>
        <h2 className="text-sm font-semibold text-slate-950">{title}</h2>
        <p className="mt-1 text-xs text-slate-500">
          See what the agent reports, why a signal may be missing, and the next setup step.
        </p>
      </div>
      <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
        {items.map((item) => (
          <MetricAvailabilityNotice
            availability={item.availability}
            key={item.label}
            title={item.label}
          />
        ))}
      </div>
    </section>
  )
}

export function MetricAvailabilityNotice({
  availability,
  title,
}: {
  availability: MetricAvailability
  title: string
}) {
  const styles = {
    available: {
      border: 'border-emerald-500/30',
      dot: 'bg-emerald-400',
      status: 'text-emerald-300',
      label: 'Available',
    },
    waiting: {
      border: 'border-amber-500/30',
      dot: 'bg-amber-400 motion-safe:animate-pulse',
      status: 'text-amber-300',
      label: 'Waiting',
    },
    unavailable: {
      border: 'border-rose-500/30',
      dot: 'bg-rose-400',
      status: 'text-rose-300',
      label: 'Unavailable',
    },
  }[availability.state]

  return (
    <article className={`rounded-xl border bg-[#0b1020] p-4 ${styles.border}`}>
      <div className="flex items-start justify-between gap-3">
        <h3 className="text-sm font-semibold text-slate-100">{title}</h3>
        <span className={`inline-flex shrink-0 items-center gap-1.5 text-[11px] font-semibold ${styles.status}`}>
          <span aria-hidden="true" className={`size-1.5 rounded-full ${styles.dot}`} />
          {styles.label}
        </span>
      </div>
      <p className="mt-2 text-xs leading-5 text-slate-400">{availability.reason}</p>
      <details className="mt-3 border-t border-slate-800 pt-2">
        <summary className="cursor-pointer text-xs font-medium text-cyan-300">
          {availability.state === 'available' ? 'Collection details' : 'How to make this available'}
        </summary>
        <p className="mt-2 text-xs leading-5 text-slate-400">{availability.setup}</p>
        {availability.action && (
          <Link
            className="mt-3 inline-flex text-xs font-semibold text-cyan-300 hover:text-cyan-200"
            to={availability.action.href}
          >
            {availability.action.label} →
          </Link>
        )}
      </details>
    </article>
  )
}
