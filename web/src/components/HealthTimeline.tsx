import type { HealthCheck, ServiceStatus } from '../types'

const statusColor: Record<ServiceStatus, string> = {
  healthy: 'var(--color-status-healthy)',
  need_verify: 'var(--color-status-need-verify)',
  degraded: 'var(--color-status-degraded)',
  unhealthy: 'var(--color-status-unhealthy)',
}

export function HealthTimeline({ checks }: { checks: HealthCheck[] }) {
  if (checks.length === 0) {
    return <span className="text-xs text-text-muted">No checks yet</span>
  }

  // Display newest on the right — reverse to chronological order.
  const ordered = [...checks].reverse()

  return (
    <div className="flex gap-px items-end" title={`${checks.length} checks`}>
      {ordered.map((check) => (
        <div
          key={check.ID}
          className="w-1.5 h-4 rounded-sm"
          style={{ backgroundColor: statusColor[check.EffectiveStatus] ?? statusColor.unhealthy }}
          title={`${check.EffectiveStatus} — ${new Date(check.CheckedAt).toLocaleString()}`}
        />
      ))}
    </div>
  )
}
