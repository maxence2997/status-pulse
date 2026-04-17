import { NavLink, Outlet } from 'react-router-dom'
import { useAuth } from '../hooks/useAuth'

export function Layout() {
  const { email, loading, login, logout } = useAuth()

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
              {email && (
                <>
                  <span className="text-border-default">|</span>
                  <NavItem to="/admin/services">Manage Services</NavItem>
                  <NavItem to="/admin/domains">Manage Domains</NavItem>
                  <NavItem to="/admin/incidents">Incidents</NavItem>
                  <NavItem to="/admin/subscriptions">Subscriptions</NavItem>
                  <NavItem to="/admin/import">Import</NavItem>
                </>
              )}
            </nav>
          </div>
          <div className="text-sm">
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
