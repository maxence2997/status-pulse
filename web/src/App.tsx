import { BrowserRouter, Routes, Route } from 'react-router-dom'
import { Layout } from './components/Layout'

function DomainStatusPage() {
  return (
    <div>
      <h1 className="text-2xl font-semibold mb-4">Domain Status</h1>
      <p className="text-text-secondary">Domain certificate monitoring overview.</p>
    </div>
  )
}

function ServiceStatusPage() {
  return (
    <div>
      <h1 className="text-2xl font-semibold mb-4">Service Status</h1>
      <p className="text-text-secondary">Service health check overview.</p>
    </div>
  )
}

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route element={<Layout />}>
          <Route path="/" element={<ServiceStatusPage />} />
          <Route path="/domains" element={<DomainStatusPage />} />
        </Route>
      </Routes>
    </BrowserRouter>
  )
}
