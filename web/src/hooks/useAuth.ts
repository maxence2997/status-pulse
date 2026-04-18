import { createContext, useContext, useEffect, useState } from 'react'

const USE_MOCK = import.meta.env.VITE_MOCK === 'true'

interface AuthState {
  email: string | null
  isAdmin: boolean
  loading: boolean
  login: () => void
  logout: () => void
}

export const AuthContext = createContext<AuthState>({
  email: null,
  isAdmin: false,
  loading: true,
  login: () => {},
  logout: () => {},
})

export function useAuth() {
  return useContext(AuthContext)
}

export function useAuthProvider(): AuthState {
  const [email, setEmail] = useState<string | null>(USE_MOCK ? 'admin@example.com' : null)
  const [isAdmin, setIsAdmin] = useState(USE_MOCK)
  const [loading, setLoading] = useState(!USE_MOCK)

  useEffect(() => {
    if (USE_MOCK) return
    fetch('/api/auth/me')
      .then((r) => (r.ok ? r.json() : null))
      .then((data) => {
        setEmail(data?.email ?? null)
        setIsAdmin(data?.is_admin ?? false)
      })
      .catch(() => {
        setEmail(null)
        setIsAdmin(false)
      })
      .finally(() => setLoading(false))
  }, [])

  return {
    email,
    isAdmin,
    loading,
    login: () => {
      if (USE_MOCK) { setEmail('admin@example.com'); setIsAdmin(true); return }
      window.location.href = '/api/auth/google'
    },
    logout: () => {
      if (USE_MOCK) { setEmail(null); setIsAdmin(false); return }
      fetch('/api/auth/logout', { method: 'POST' }).then(() => {
        setEmail(null)
        setIsAdmin(false)
        window.location.href = '/'
      })
    },
  }
}
