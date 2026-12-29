import {
  useCallback,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from 'react'
import {
  loginUser,
  logoutUser,
  refreshTokens,
  type LoginRequest,
} from '../api/authApi'
import { AuthContext } from './AuthContext'
import {
  clearAuthSession,
  readAuthSession,
  saveAuthSession,
  type AuthSession,
} from '../model/session'

interface AuthProviderProps {
  children: ReactNode
}

export function AuthProvider({ children }: AuthProviderProps) {
  const [storedSession] = useState(readAuthSession)
  const [session, setSession] = useState<AuthSession | null>(storedSession)
  const [isReady, setIsReady] = useState(storedSession === null)

  useEffect(() => {
    let active = true
    if (!storedSession) {
      return
    }

    void refreshTokens(storedSession.refresh_token)
      .then((tokens) => {
        if (!active) {
          return
        }
        const refreshedSession: AuthSession = {
          ...tokens,
          user: tokens.user ?? storedSession.user,
        }
        saveAuthSession(refreshedSession)
        setSession(refreshedSession)
      })
      .catch(() => {
        if (active) {
          clearAuthSession()
          setSession(null)
        }
      })
      .finally(() => {
        if (active) {
          setIsReady(true)
        }
      })

    return () => {
      active = false
    }
  }, [storedSession])

  const login = useCallback(async (request: LoginRequest) => {
    const result = await loginUser(request)
    saveAuthSession(result)
    setSession(result)
  }, [])

  const logout = useCallback(async () => {
    try {
      if (session) {
        await logoutUser(session.refresh_token)
      }
    } finally {
      clearAuthSession()
      setSession(null)
    }
  }, [session])

  const value = useMemo(
    () => ({ session, isReady, login, logout }),
    [session, isReady, login, logout],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}
