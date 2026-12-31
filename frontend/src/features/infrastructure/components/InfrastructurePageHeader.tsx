import type { ReactNode } from 'react'
import { useInfrastructure } from '../state/InfrastructureContext'

interface InfrastructurePageHeaderProps {
  eyebrow?: string
  title: string
  description: string
  action?: ReactNode
}

export function InfrastructurePageHeader({
  eyebrow = 'OBSERVABILITY',
  title,
  description,
  action,
}: InfrastructurePageHeaderProps) {
  const {
    organizationIds,
    selectedOrganizationId,
    selectOrganization,
    liveUpdatesConnected,
    liveUpdateError,
    error,
  } = useInfrastructure()

  return (
    <>
      <header className="flex flex-col gap-5 border-b border-slate-200 pb-6 lg:flex-row lg:items-end lg:justify-between">
        <div className="min-w-0">
          <p className="text-xs font-semibold tracking-[0.16em] text-cyan-800">{eyebrow}</p>
          <h1 className="mt-2 text-3xl font-semibold tracking-tight text-slate-950">{title}</h1>
          <p className="mt-2 max-w-3xl text-sm leading-6 text-slate-600">{description}</p>
        </div>
        <div className="flex flex-wrap items-center gap-3">
          {organizationIds.length > 1 && (
            <label>
              <span className="sr-only">Organization</span>
              <select
                className="min-h-10 rounded-lg border border-slate-300 bg-white px-3 text-sm text-slate-800 focus:border-cyan-700 focus:outline-none focus:ring-2 focus:ring-cyan-100"
                onChange={(event) => selectOrganization(event.target.value)}
                value={selectedOrganizationId}
              >
                {organizationIds.map((id) => (
                  <option key={id} value={id}>
                    Organization {id}
                  </option>
                ))}
              </select>
            </label>
          )}
          <span
            className={`inline-flex min-h-10 items-center gap-2 rounded-lg border px-3 text-sm font-medium ${
              liveUpdatesConnected
                ? 'border-emerald-200 bg-emerald-50 text-emerald-800'
                : 'border-amber-200 bg-amber-50 text-amber-800'
            }`}
            role="status"
          >
            <span className={`h-2 w-2 rounded-full ${liveUpdatesConnected ? 'bg-emerald-500' : 'bg-amber-500'}`} />
            {liveUpdatesConnected ? 'Live stream connected' : 'Live stream reconnecting'}
          </span>
          {action}
        </div>
      </header>
      {error && (
        <div className="mt-5 rounded-lg border border-rose-200 bg-rose-50 px-4 py-3 text-sm text-rose-800" role="alert">
          {error}
        </div>
      )}
      {liveUpdateError && (
        <div className="mt-3 rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-900" role="status">
          {liveUpdateError} The dashboard will reconnect automatically.
        </div>
      )}
    </>
  )
}
