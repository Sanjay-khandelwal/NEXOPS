import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { useAuth } from '../../features/auth/state/AuthContext'

export function WorkspaceHeaderActions() {
  const { logout, session } = useAuth()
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
