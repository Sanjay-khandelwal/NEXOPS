import { useState, type FormEvent } from 'react'
import { Link } from 'react-router-dom'
import { Alert } from '../../../components/ui/Alert'
import { Button } from '../../../components/ui/Button'
import { PasswordField } from '../../../components/ui/PasswordField'
import { TextField } from '../../../components/ui/TextField'
import { registerUser } from '../api/authApi'

interface RegistrationFormState {
  fullName: string
  email: string
  password: string
  confirmPassword: string
}

const initialForm: RegistrationFormState = {
  fullName: '',
  email: '',
  password: '',
  confirmPassword: '',
}

export function RegisterForm() {
  const [form, setForm] = useState(initialForm)
  const [error, setError] = useState<string | null>(null)
  const [registeredEmail, setRegisteredEmail] = useState<string | null>(null)
  const [isSubmitting, setIsSubmitting] = useState(false)
  const passwordsMismatch =
    form.confirmPassword.length > 0 && form.password !== form.confirmPassword

  function updateField(field: keyof RegistrationFormState, value: string) {
    setForm((current) => ({ ...current, [field]: value }))
    setError(null)
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setError(null)

    if (passwordsMismatch) {
      return
    }

    setIsSubmitting(true)
    try {
      await registerUser({
        email: form.email.trim(),
        full_name: form.fullName.trim(),
        password: form.password,
      })
      setRegisteredEmail(form.email.trim())
    } catch (submitError) {
      setError(
        submitError instanceof Error
          ? submitError.message
          : 'Registration could not be completed. Please try again.',
      )
    } finally {
      setIsSubmitting(false)
    }
  }

  if (registeredEmail) {
    return (
      <div className="space-y-6">
        <Alert tone="success">
          Your account has been created. A verification request was queued for{' '}
          <strong>{registeredEmail}</strong>.
        </Alert>
        <div>
          <h2 className="text-xl font-semibold tracking-tight text-slate-950">
            Check your inbox
          </h2>
          <p className="mt-2 text-sm leading-6 text-slate-600">
            The email service will deliver the verification link when its Kafka
            consumer is running. The link can be used once and expires after 24
            hours.
          </p>
        </div>
        <Link
          className="inline-flex min-h-12 w-full items-center justify-center rounded-xl border border-slate-200 px-5 py-3 text-sm font-semibold text-slate-800 transition hover:bg-slate-50"
          to="/login"
        >
          Continue to sign in after verification
        </Link>
        <Button
          onClick={() => {
            setForm(initialForm)
            setRegisteredEmail(null)
          }}
          type="button"
        >
          Register another account
        </Button>
      </div>
    )
  }

  return (
    <form className="space-y-3" onSubmit={handleSubmit}>
      {error && <Alert tone="error">{error}</Alert>}

      <TextField
        autoComplete="name"
        id="full-name"
        label="Full name"
        maxLength={150}
        name="full_name"
        onChange={(event) => updateField('fullName', event.target.value)}
        placeholder="Jane Smith"
        required
        value={form.fullName}
      />

      <TextField
        autoComplete="email"
        id="email"
        label="Work email"
        maxLength={255}
        name="email"
        onChange={(event) => updateField('email', event.target.value)}
        placeholder="jane@company.com"
        required
        type="email"
        value={form.email}
      />

      <PasswordField
        autoComplete="new-password"
        id="password"
        label="Password"
        maxLength={72}
        minLength={8}
        name="password"
        onChange={(event) => updateField('password', event.target.value)}
        required
        value={form.password}
      />

      <PasswordField
        autoComplete="new-password"
        id="confirm-password"
        label="Confirm password"
        maxLength={72}
        minLength={8}
        name="confirm_password"
        onChange={(event) => updateField('confirmPassword', event.target.value)}
        error={passwordsMismatch ? 'Passwords do not match.' : undefined}
        required
        value={form.confirmPassword}
      />

      <div className="pt-1">
        <Button loading={isSubmitting} type="submit">
          {isSubmitting ? 'Creating your account…' : 'Create account'}
          {!isSubmitting && (
            <svg
              aria-hidden="true"
              className="size-4"
              fill="none"
              viewBox="0 0 20 20"
            >
              <path
                d="M4 10h12m-5-5 5 5-5 5"
                stroke="currentColor"
                strokeLinecap="round"
                strokeLinejoin="round"
                strokeWidth="1.7"
              />
            </svg>
          )}
        </Button>
      </div>
      <p className="text-center text-xs leading-5 text-slate-500">
        Your password is hashed before it is stored. We never include it in
        the verification email request.
      </p>
    </form>
  )
}
