import { createContext, useContext } from 'react'
import type { LoginRequest } from '../api/authApi'
import type { AuthSession } from '../model/session'

export interface AuthContextValue {
  session: AuthSession | null
  isReady: boolean
  login(request: LoginRequest): Promise<void>
  logout(): Promise<void>
}

export const AuthContext = createContext<AuthContextValue | null>(null)

export function useAuth(): AuthContextValue {
  const context = useContext(AuthContext)
  if (!context) {
    throw new Error('useAuth must be used within AuthProvider')
  }
  return context
}
