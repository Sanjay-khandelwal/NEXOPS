import type { InfrastructureActivity } from '../activity'

export function ActivityTimeline({
  events,
  emptyTitle = 'No live activity yet',
  emptyDescription = 'Container and host changes will appear here while this dashboard is open.',
}: {
  events: InfrastructureActivity[]
  emptyTitle?: string
  emptyDescription?: string
}) {
  if (events.length === 0) {
    return (
      <div className="rounded-xl border border-dashed border-slate-300 bg-white px-6 py-10 text-center">
        <p className="font-medium text-slate-800">{emptyTitle}</p>
        <p className="mx-auto mt-2 max-w-lg text-sm leading-6 text-slate-500">{emptyDescription}</p>
        <p className="mt-3 text-xs font-medium text-slate-400">Live session only · history clears when you leave this page</p>
      </div>
    )
  }

  return (
    <ol className="divide-y divide-slate-100 rounded-xl border border-slate-200 bg-white">
      {events.map((event) => (
        <li className="flex gap-4 px-4 py-4 sm:px-5" key={event.id}>
          <span
            aria-hidden="true"
            className={`mt-1.5 h-2.5 w-2.5 shrink-0 rounded-full ${
              event.title.includes('stopped') || event.title.includes('unreachable')
                ? 'bg-amber-500'
                : event.category === 'host'
                  ? 'bg-cyan-600'
                  : 'bg-emerald-500'
            }`}
          />
          <div className="min-w-0 flex-1">
            <div className="flex flex-col gap-1 sm:flex-row sm:items-start sm:justify-between">
              <div>
                <p className="font-medium text-slate-900">{event.title}</p>
                <p className="mt-0.5 text-sm text-slate-600">
                  {event.containerName ? `${event.containerName} · ` : ''}{event.agentName}
                </p>
              </div>
              <time className="shrink-0 text-xs text-slate-500" dateTime={event.observedAt}>
                {new Date(event.observedAt).toLocaleTimeString()}
              </time>
            </div>
            <p className="mt-2 break-words text-sm leading-5 text-slate-500">{event.description}</p>
            {event.containerId && (
              <p className="mt-1 break-all font-mono text-[11px] text-slate-400">{event.containerId}</p>
            )}
          </div>
        </li>
      ))}
    </ol>
  )
}
