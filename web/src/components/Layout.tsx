import { NavLink, Outlet } from 'react-router-dom'
import { useAuth } from '../hooks/useAuth'
import { useTheme } from '../hooks/useTheme'

export function Layout() {
  const { email, isAdmin, loading, login, logout } = useAuth()
  const { theme, toggle: toggleTheme } = useTheme()

  return (
    <div className="min-h-screen bg-bg-primary">
      <header className="border-b border-border-default bg-bg-card">
        <div className="mx-auto max-w-5xl px-6 py-4 flex items-center justify-between">
          <div className="flex items-center gap-8">
            <NavLink to="/" className="text-lg font-semibold tracking-tight text-text-primary">
              StatusPulse
            </NavLink>
            <nav className="flex gap-5 text-sm">
              <NavItem to="/" end>Services</NavItem>
              <NavItem to="/domains">Domains</NavItem>
              {isAdmin && (
                <>
                  <span className="text-border-default">|</span>
                  <NavItem to="/admin/services">Manage Services</NavItem>
                  <NavItem to="/admin/domains">Manage Domains</NavItem>
                  <NavItem to="/admin/incidents">Incidents</NavItem>
                  <NavItem to="/admin/import">Import</NavItem>
                </>
              )}
            </nav>
          </div>
          <div className="flex items-center gap-3 text-sm">
            <button
              onClick={toggleTheme}
              className="p-1.5 rounded-md hover:bg-bg-secondary transition-colors text-text-secondary hover:text-text-primary"
              aria-label={theme === 'dark' ? 'Switch to light mode' : 'Switch to dark mode'}
            >
              {theme === 'dark' ? (
                <svg className="w-4.5 h-4.5 transition-transform duration-300" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
                  <path strokeLinecap="round" strokeLinejoin="round" d="M12 3v1m0 16v1m8.66-13.66l-.71.71M4.05 19.95l-.71.71M21 12h-1M4 12H3m16.66 7.66l-.71-.71M4.05 4.05l-.71-.71M16 12a4 4 0 11-8 0 4 4 0 018 0z" />
                </svg>
              ) : (
                <svg className="w-4.5 h-4.5 transition-transform duration-300" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
                  <path strokeLinecap="round" strokeLinejoin="round" d="M20.354 15.354A9 9 0 018.646 3.646 9.005 9.005 0 0012 21a9.005 9.005 0 008.354-5.646z" />
                </svg>
              )}
            </button>
            {loading ? null : email ? (
              <div className="flex items-center gap-3">
                <span className="text-text-secondary">{email}</span>
                <button onClick={logout} className="text-accent hover:underline">Logout</button>
              </div>
            ) : (
              <button onClick={login} className="text-accent hover:underline">Login with Google</button>
            )}
          </div>
        </div>
      </header>

      <main className="mx-auto max-w-5xl px-6 py-8">
        <Outlet />
      </main>
    </div>
  )
}

function NavItem({ to, end, children }: { to: string; end?: boolean; children: React.ReactNode }) {
  return (
    <NavLink
      to={to}
      end={end}
      className={({ isActive }) =>
        isActive
          ? 'text-text-primary font-medium'
          : 'text-text-secondary hover:text-text-primary transition-colors'
      }
    >
      {children}
    </NavLink>
  )
}
