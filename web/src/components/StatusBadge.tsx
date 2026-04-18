import type { ServiceStatus } from '../types'

const statusConfig: Record<ServiceStatus, { label: string; className: string }> = {
  healthy: { label: 'Healthy', className: 'bg-green-100 dark:bg-status-healthy/15 text-green-800 dark:text-green-400 border-green-300 dark:border-status-healthy/30' },
  need_verify: { label: 'Need Verify', className: 'bg-yellow-100 dark:bg-status-need-verify/15 text-yellow-800 dark:text-yellow-400 border-yellow-300 dark:border-status-need-verify/30' },
  degraded: { label: 'Degraded', className: 'bg-orange-100 dark:bg-status-degraded/15 text-orange-800 dark:text-orange-400 border-orange-300 dark:border-status-degraded/30' },
  unhealthy: { label: 'Unhealthy', className: 'bg-red-100 dark:bg-status-unhealthy/15 text-red-800 dark:text-red-400 border-red-300 dark:border-status-unhealthy/30' },
}

export function StatusBadge({ status }: { status: ServiceStatus }) {
  const config = statusConfig[status] ?? statusConfig.unhealthy
  return (
    <span className={`inline-flex items-center px-2 py-0.5 text-xs font-medium rounded-full border ${config.className}`}>
      <span className="w-1.5 h-1.5 rounded-full mr-1.5" style={{ backgroundColor: `var(--color-status-${status.replace('_', '-')})` }} />
      {config.label}
    </span>
  )
}

export function CertStatusBadge({ status }: { status: string }) {
  const configs: Record<string, { label: string; className: string }> = {
    normal: { label: 'Valid', className: 'bg-green-100 dark:bg-status-healthy/15 text-green-800 dark:text-green-400 border-green-300 dark:border-status-healthy/30' },
    expiring_soon: { label: 'Expiring Soon', className: 'bg-yellow-100 dark:bg-status-need-verify/15 text-yellow-800 dark:text-yellow-400 border-yellow-300 dark:border-status-need-verify/30' },
    critical: { label: 'Critical', className: 'bg-red-100 dark:bg-status-unhealthy/15 text-red-800 dark:text-red-400 border-red-300 dark:border-status-unhealthy/30' },
    expired: { label: 'Expired', className: 'bg-red-200 dark:bg-red-900/40 text-red-900 dark:text-red-300 border-red-400 dark:border-red-700' },
    error: { label: 'Error', className: 'bg-red-100 dark:bg-red-900/50 text-red-700 dark:text-red-300 border-red-300 dark:border-red-600' },
  }
  const config = configs[status] ?? configs.error
  return (
    <span className={`inline-flex items-center px-2 py-0.5 text-xs font-medium rounded-full border ${config.className}`}>
      {config.label}
    </span>
  )
}
