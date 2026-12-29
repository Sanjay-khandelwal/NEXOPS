import { useState, type FormEvent } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { Alert } from '../../../components/ui/Alert'
import { Button } from '../../../components/ui/Button'
import { PasswordField } from '../../../components/ui/PasswordField'
import { TextField } from '../../../components/ui/TextField'
import { useAuth } from '../state/AuthContext'

export function LoginForm() {
  const { login } = useAuth()
  const navigate = useNavigate()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [isSubmitting, setIsSubmitting] = useState(false)

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setError(null)
    setIsSubmitting(true)

    try {
      await login({ email: email.trim(), password })
      navigate('/workspace', { replace: true })
    } catch (submitError) {
      setError(
        submitError instanceof Error
          ? submitError.message
          : 'Login could not be completed. Please try again.',
      )
    } finally {
      setIsSubmitting(false)
    }
  }

  return (
    <form className="space-y-4" onSubmit={handleSubmit}>
      {error && <Alert tone="error">{error}</Alert>}

      <TextField
        autoComplete="email"
        id="login-email"
        label="Work email"
        maxLength={255}
        name="email"
        onChange={(event) => setEmail(event.target.value)}
        placeholder="jane@company.com"
        required
        type="email"
        value={email}
      />

      <PasswordField
        autoComplete="current-password"
        id="login-password"
        label="Password"
        maxLength={72}
        name="password"
        onChange={(event) => setPassword(event.target.value)}
        required
        value={password}
      />

      <Button loading={isSubmitting} type="submit">
        {isSubmitting ? 'Signing in…' : 'Sign in'}
      </Button>

      <p className="text-center text-sm text-slate-600">
        New to NexOps?{' '}
        <Link className="font-semibold text-cyan-800 hover:underline" to="/register">
          Create an account
        </Link>
      </p>
    </form>
  )
}
