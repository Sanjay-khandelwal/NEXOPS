import { useState } from 'react'
import { useAuth } from '../../auth/state/AuthContext'
import { getManagedContainerLogs, type ManagedAgent, type ManagedContainer } from '../../agents/api/agentsApi'
import { useInfrastructure } from '../state/InfrastructureContext'

export function ContainerLogsPanel({
  agent,
  container,
}: {
  agent: ManagedAgent
  container: ManagedContainer
}) {
  const { session } = useAuth()
  const { selectedOrganizationId } = useInfrastructure()
  const [open, setOpen] = useState(false)
  const [loaded, setLoaded] = useState(false)
  const [loading, setLoading] = useState(false)
  const [logs, setLogs] = useState('')
  const [error, setError] = useState<string | null>(null)

  async function loadLogs() {
    if (!session || !selectedOrganizationId) {
      setError('Select an organization before viewing container logs.')
      return
    }
    setLoading(true)
    setError(null)
    try {
      setLogs(await getManagedContainerLogs(
        session.access_token,
        selectedOrganizationId,
        agent.id,
        container.id,
      ))
      setLoaded(true)
    } catch (loadError: unknown) {
      setError(loadError instanceof Error ? loadError.message : 'Could not load container logs.')
      setLoaded(false)
    } finally {
      setLoading(false)
    }
  }

  function toggle() {
    const nextOpen = !open
    setOpen(nextOpen)
    if (nextOpen && !loaded && !loading) {
      void loadLogs()
    }
  }

  return (
    <div className="min-w-52">
      <button
        className="min-h-8 rounded-md border border-slate-300 px-2 text-xs font-medium text-slate-700 hover:bg-slate-100 disabled:cursor-not-allowed disabled:opacity-50"
        disabled={agent.status !== 'online' || agent.runtime_status !== 'connected' || loading}
        onClick={toggle}
        type="button"
      >
        {loading ? 'Loading logs…' : open ? 'Hide logs' : 'Recent logs'}
      </button>
      {open && (
        <div className="mt-2 min-w-72 max-w-xl rounded-lg border border-slate-200 bg-slate-950 p-3 text-slate-100">
          <p className="mb-2 text-[11px] text-slate-400">
            Latest 100 stdout/stderr lines · fetched on demand · not retained
          </p>
          {error ? (
            <div className="space-y-2">
              <p className="text-xs text-rose-300" role="alert">{error}</p>
              <button
                className="rounded border border-slate-600 px-2 py-1 text-xs hover:bg-slate-800"
                onClick={() => void loadLogs()}
                type="button"
              >
                Retry
              </button>
            </div>
          ) : loaded && logs === '' ? (
            <p className="text-xs text-slate-400">No log output was returned.</p>
          ) : (
            <pre className="max-h-80 overflow-auto whitespace-pre-wrap break-all font-mono text-[11px] leading-5">
              {logs || 'Loading…'}
            </pre>
          )}
        </div>
      )}
    </div>
  )
}
