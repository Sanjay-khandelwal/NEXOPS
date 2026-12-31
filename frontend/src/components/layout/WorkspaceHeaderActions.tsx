import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAuth } from '../../features/auth/state/AuthContext'
import { useInfrastructure } from '../../features/infrastructure/state/InfrastructureContext'

export function WorkspaceHeaderActions({ dark = true }: { dark?: boolean }) {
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
          className={`min-h-9 w-28 rounded-lg border px-2 text-xs focus:outline-none focus:ring-2 sm:w-44 sm:text-sm ${
            dark
              ? 'border-slate-700 bg-[#11182a] text-slate-200 focus:border-cyan-500 focus:ring-cyan-900'
              : 'border-slate-300 bg-white text-slate-700 focus:border-cyan-700 focus:ring-cyan-100'
          }`}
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
      {error && <span className={`text-xs ${dark ? 'text-rose-300' : 'text-rose-700'}`} role="alert">{error}</span>}
      <span className={`hidden text-sm sm:block ${dark ? 'text-slate-400' : 'text-slate-500'}`}>{session?.user.email}</span>
      <button
        className={`rounded-lg border px-3 py-2 text-sm font-medium transition disabled:opacity-50 ${
          dark
            ? 'border-slate-700 text-slate-200 hover:bg-[#11182a]'
            : 'border-slate-300 text-slate-700 hover:bg-slate-50'
        }`}
        disabled={isLoggingOut}
        onClick={() => void handleLogout()}
        type="button"
      >
        {isLoggingOut ? 'Signing out…' : 'Sign out'}
      </button>
    </div>
  )
}
