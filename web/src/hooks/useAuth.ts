import { createContext, useContext, useEffect, useState } from 'react'

const USE_MOCK = import.meta.env.VITE_MOCK === 'true'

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
  const [email, setEmail] = useState<string | null>(USE_MOCK ? 'admin@example.com' : null)
  const [loading, setLoading] = useState(!USE_MOCK)

  useEffect(() => {
    if (USE_MOCK) return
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
      if (USE_MOCK) { setEmail('admin@example.com'); return }
      window.location.href = '/api/auth/google'
    },
    logout: () => {
      if (USE_MOCK) { setEmail(null); return }
      fetch('/api/auth/logout', { method: 'POST' }).then(() => {
        setEmail(null)
        window.location.href = '/'
      })
    },
  }
}
