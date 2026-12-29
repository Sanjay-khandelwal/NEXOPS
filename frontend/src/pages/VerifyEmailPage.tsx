import { useEffect, useRef, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { Alert } from '../components/ui/Alert'
import { AuthLayout } from '../components/layout/AuthLayout'
import { verifyEmail } from '../features/auth/api/authApi'

type VerificationStatus = 'loading' | 'success' | 'error'

export function VerifyEmailPage() {
  const [searchParams] = useSearchParams()
  const token = searchParams.get('token')
  const requestedToken = useRef<string | null>(null)
  const [status, setStatus] = useState<VerificationStatus>('loading')
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    if (!token || requestedToken.current === token) {
      return
    }

    requestedToken.current = token
    setStatus('loading')
    setError(null)

    void verifyEmail(token)
      .then(() => {
        if (requestedToken.current === token) {
          setStatus('success')
        }
      })
      .catch((verificationError: unknown) => {
        if (requestedToken.current === token) {
          setError(
            verificationError instanceof Error
              ? verificationError.message
              : 'Email verification could not be completed. Please try again.',
          )
          setStatus('error')
        }
      })
  }, [token])

  const visibleStatus = token ? status : 'error'

  return (
    <AuthLayout>
      <div className="mb-6">
        <p className="mb-3 text-xs font-semibold uppercase tracking-[0.16em] text-cyan-700">
          Account security
        </p>
        <h1 className="text-3xl font-semibold tracking-tight text-slate-950 sm:text-4xl">
          Verify your email
        </h1>
      </div>

      <div className="space-y-6">
        {visibleStatus === 'loading' && (
          <p aria-live="polite" className="text-sm leading-6 text-slate-600" role="status">
            Verifying your email address…
          </p>
        )}
        {visibleStatus === 'success' && (
          <Alert tone="success">
            Your email address is verified and your default organization is
            ready. Sign in to continue.
          </Alert>
        )}
        {visibleStatus === 'error' && (
          <Alert tone="error">
            {token
              ? error ??
                'Email verification could not be completed. Please try again.'
              : 'This verification link is missing its token.'}
          </Alert>
        )}
        {visibleStatus !== 'loading' && (
          <Link
            className="inline-flex min-h-12 w-full items-center justify-center rounded-xl bg-slate-950 px-5 py-3 text-sm font-semibold text-white transition hover:bg-slate-800 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-cyan-600"
            to={visibleStatus === 'success' ? '/login' : '/register'}
          >
            {visibleStatus === 'success' ? 'Continue to sign in' : 'Go to registration'}
          </Link>
        )}
      </div>
    </AuthLayout>
  )
}
