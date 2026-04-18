import { BrowserRouter, Routes, Route } from 'react-router-dom'
import { Layout } from './components/Layout'
import { AuthContext, useAuthProvider } from './hooks/useAuth'
import { ServiceStatusPage } from './pages/ServiceStatusPage'
import { ServiceDetailPage } from './pages/ServiceDetailPage'
import { DomainStatusPage } from './pages/DomainStatusPage'
import { DomainDetailPage } from './pages/DomainDetailPage'
import { DomainManagePage } from './pages/admin/DomainManagePage'
import { ServiceManagePage } from './pages/admin/ServiceManagePage'
import { IncidentManagePage } from './pages/admin/IncidentManagePage'
import { SubscriptionPage } from './pages/admin/SubscriptionPage'
import { ImportPage } from './pages/admin/ImportPage'

export default function App() {
  const auth = useAuthProvider()

  return (
    <AuthContext.Provider value={auth}>
      <BrowserRouter>
        <Routes>
          <Route element={<Layout />}>
            {/* Public pages */}
            <Route path="/" element={<ServiceStatusPage />} />
            <Route path="/services/:id" element={<ServiceDetailPage />} />
            <Route path="/domains" element={<DomainStatusPage />} />
            <Route path="/domains/:id" element={<DomainDetailPage />} />

            {/* Authenticated pages */}
            <Route path="/admin/domains" element={<DomainManagePage />} />
            <Route path="/admin/services" element={<ServiceManagePage />} />
            <Route path="/admin/incidents" element={<IncidentManagePage />} />
            <Route path="/admin/subscriptions" element={<SubscriptionPage />} />
            <Route path="/admin/import" element={<ImportPage />} />
          </Route>
        </Routes>
      </BrowserRouter>
    </AuthContext.Provider>
  )
}
