import { AuthLayout } from '../components/layout/AuthLayout'
import { RegisterForm } from '../features/auth/components/RegisterForm'

export function RegistrationPage() {
  return (
    <AuthLayout>
      <div className="mb-6">
        <p className="mb-3 text-xs font-semibold uppercase tracking-[0.16em] text-cyan-700">
          Create your NexOps account
        </p>
        <h1 className="text-3xl font-semibold tracking-tight text-slate-950 sm:text-4xl">
          Create your account
        </h1>
        <p className="mt-3 text-sm leading-6 text-slate-600">
          Start with your work email. Verify your address to bring your
          organization into one clear view.
        </p>
      </div>

      <RegisterForm />
    </AuthLayout>
  )
}
