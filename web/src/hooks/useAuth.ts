import { createContext, useContext, useEffect, useState } from 'react'

interface AuthState {
  email: string | null
  loading: boolean
  login: () => void
  logout: () => void
}

export const AuthContext = createContext<AuthState>({
  email: null,
  loading: true,
  login: () => {},
  logout: () => {},
})

export function useAuth() {
  return useContext(AuthContext)
}

export function useAuthProvider(): AuthState {
  const [email, setEmail] = useState<string | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    fetch('/api/auth/me')
      .then((r) => (r.ok ? r.json() : null))
      .then((data) => setEmail(data?.email ?? null))
      .catch(() => setEmail(null))
      .finally(() => setLoading(false))
  }, [])

  return {
    email,
    loading,
    login: () => {
      window.location.href = '/api/auth/google'
    },
    logout: () => {
      fetch('/api/auth/logout', { method: 'POST' }).then(() => {
        setEmail(null)
        window.location.href = '/'
      })
    },
  }
}
