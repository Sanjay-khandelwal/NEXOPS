import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAuth } from '../../features/auth/state/AuthContext'
import { useInfrastructure } from '../../features/infrastructure/state/InfrastructureContext'

export function WorkspaceHeaderActions() {
  const { logout, session } = useAuth()
  const { agents, selectedAgentId, selectAgent } = useInfrastructure()
  const navigate = useNavigate()
  const [isLoggingOut, setIsLoggingOut] = useState(false)
  const [error, setError] = useState<string | null>(null)

  async function handleLogout() {
    setIsLoggingOut(true)
    setError(null)
    try {
      await logout()
      navigate('/login', { replace: true })
    } catch (logoutError) {
      setError(logoutError instanceof Error ? logoutError.message : 'Logout could not be completed.')
    } finally {
      setIsLoggingOut(false)
    }
  }

  return (
    <div className="flex items-center gap-3">
      <label className="flex items-center gap-1.5">
        <span className="hidden text-xs font-medium text-slate-500 md:inline">Scope</span>
        <select
          aria-label="Filter workspace by host"
          className="min-h-9 w-28 rounded-lg border border-slate-300 bg-white px-2 text-xs text-slate-700 focus:border-cyan-700 focus:outline-none focus:ring-2 focus:ring-cyan-100 sm:w-44 sm:text-sm"
          onChange={(event) => selectAgent(event.target.value)}
          value={selectedAgentId}
        >
          <option value="">All hosts</option>
          {agents.map((agent) => (
            <option key={agent.id} value={agent.id}>
              {agent.name} · {agent.runtime}
            </option>
          ))}
        </select>
      </label>
      {error && <span className="text-xs text-rose-700" role="alert">{error}</span>}
      <span className="hidden text-sm text-slate-500 sm:block">{session?.user.email}</span>
      <button
        className="rounded-lg border border-slate-300 px-3 py-2 text-sm font-medium text-slate-700 transition hover:bg-slate-50 disabled:opacity-50"
        disabled={isLoggingOut}
        onClick={() => void handleLogout()}
        type="button"
      >
        {isLoggingOut ? 'Signing out…' : 'Sign out'}
      </button>
    </div>
  )
}
