import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Alert } from '../components/ui/Alert'
import { AuthLayout } from '../components/layout/AuthLayout'
import { Button } from '../components/ui/Button'
import { useAuth } from '../features/auth/state/AuthContext'
import { Link } from 'react-router-dom'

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

      <section className="mt-5 rounded-2xl border border-cyan-200 bg-cyan-50 p-5">
        <p className="text-xs font-semibold uppercase tracking-[0.14em] text-cyan-800">
          Get started
        </p>
        <h2 className="mt-2 text-lg font-semibold text-slate-950">
          Connect an infrastructure agent
        </h2>
        <p className="mt-2 text-sm leading-6 text-slate-600">
          Choose an agent runtime and follow the host installation steps.
        </p>
        <Link
          className="mt-4 inline-flex min-h-11 items-center justify-center rounded-xl bg-slate-950 px-4 py-2 text-sm font-semibold text-white transition hover:bg-slate-800 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-cyan-600"
          to="/workspace/agents/install"
        >
          Set up an agent
        </Link>
      </section>

      <div className="mt-6">
        <Button loading={isLoggingOut} onClick={() => void handleLogout()} type="button">
          {isLoggingOut ? 'Signing out…' : 'Sign out'}
        </Button>
      </div>
    </AuthLayout>
  )
}
