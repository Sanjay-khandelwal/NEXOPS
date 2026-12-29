import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Alert } from '../components/ui/Alert'
import { AuthLayout } from '../components/layout/AuthLayout'
import { Button } from '../components/ui/Button'
import { useAuth } from '../features/auth/state/AuthContext'

export function WorkspacePage() {
  const { logout, session } = useAuth()
  const navigate = useNavigate()
  const [error, setError] = useState<string | null>(null)
  const [isLoggingOut, setIsLoggingOut] = useState(false)

  if (!session) {
    return null
  }

  async function handleLogout() {
    setError(null)
    setIsLoggingOut(true)
    try {
      await logout()
      navigate('/login', { replace: true })
    } catch (logoutError) {
      setError(
        logoutError instanceof Error
          ? logoutError.message
          : 'Logout could not be completed.',
      )
    } finally {
      setIsLoggingOut(false)
    }
  }

  return (
    <AuthLayout>
      <div className="mb-8">
        <p className="mb-3 text-xs font-semibold uppercase tracking-[0.16em] text-cyan-700">
          Organization workspace
        </p>
        <h1 className="text-3xl font-semibold tracking-tight text-slate-950 sm:text-4xl">
          Welcome, {session.user.full_name}
        </h1>
        <p className="mt-3 text-sm leading-6 text-slate-600">
          Signed in as {session.user.email}.
        </p>
      </div>

      {error && <Alert tone="error">{error}</Alert>}

      <section className="rounded-2xl border border-slate-200 bg-white p-5">
        <h2 className="text-sm font-semibold text-slate-900">
          Default organization
        </h2>
        <p className="mt-2 break-all text-sm text-slate-600">
          {session.user.default_organization_id ??
            'No default organization is linked to this account.'}
        </p>
      </section>

      <div className="mt-6">
        <Button loading={isLoggingOut} onClick={() => void handleLogout()} type="button">
          {isLoggingOut ? 'Signing out…' : 'Sign out'}
        </Button>
      </div>
    </AuthLayout>
  )
}
