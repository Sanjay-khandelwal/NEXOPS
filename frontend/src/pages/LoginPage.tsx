import { AuthLayout } from '../components/layout/AuthLayout'
import { LoginForm } from '../features/auth/components/LoginForm'

export function LoginPage() {
  return (
    <AuthLayout>
      <div className="mb-6">
        <p className="mb-3 text-xs font-semibold uppercase tracking-[0.16em] text-cyan-700">
          Welcome back
        </p>
        <h1 className="text-3xl font-semibold tracking-tight text-slate-950 sm:text-4xl">
          Sign in to NexOps
        </h1>
        <p className="mt-3 text-sm leading-6 text-slate-600">
          Sign in to continue to your organization workspace.
        </p>
      </div>
      <LoginForm />
    </AuthLayout>
  )
}
