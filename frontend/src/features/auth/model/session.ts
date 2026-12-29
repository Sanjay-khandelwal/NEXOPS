import type { AuthUser, TokenPairResponse } from '../api/authApi'

const sessionStorageKey = 'nexops.auth-session'

export interface AuthSession extends Omit<TokenPairResponse, 'user'> {
  user: AuthUser
}

export function readAuthSession(): AuthSession | null {
  const storedValue = sessionStorage.getItem(sessionStorageKey)
  if (!storedValue) {
    return null
  }

  try {
    const parsed: unknown = JSON.parse(storedValue)
    if (isAuthSession(parsed)) {
      return parsed
    }
  } catch {
    clearAuthSession()
    return null
  }

  clearAuthSession()
  return null
}

export function saveAuthSession(session: AuthSession): void {
  sessionStorage.setItem(sessionStorageKey, JSON.stringify(session))
}

export function clearAuthSession(): void {
  sessionStorage.removeItem(sessionStorageKey)
}

function isAuthSession(value: unknown): value is AuthSession {
  if (typeof value !== 'object' || value === null) {
    return false
  }

  const session = value as Partial<AuthSession>
  return (
    typeof session.access_token === 'string' &&
    typeof session.refresh_token === 'string' &&
    typeof session.token_type === 'string' &&
    typeof session.access_expires_at === 'string' &&
    typeof session.refresh_expires_at === 'string' &&
    typeof session.user === 'object' &&
    session.user !== null &&
    typeof session.user.id === 'string' &&
    typeof session.user.email === 'string'
  )
}
