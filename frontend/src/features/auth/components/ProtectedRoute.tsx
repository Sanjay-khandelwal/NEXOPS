import { Navigate, Outlet } from 'react-router-dom'
import { useAuth } from '../state/AuthContext'

export function ProtectedRoute() {
  const { isReady, session } = useAuth()

  if (!isReady) {
    return (
      <main
        aria-live="polite"
        className="flex min-h-screen items-center justify-center text-sm text-slate-600"
        role="status"
      >
        Restoring your session…
      </main>
    )
  }

  return session ? <Outlet /> : <Navigate replace to="/login" />
}
