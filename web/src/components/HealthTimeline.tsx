import { useState } from 'react'
import type { HealthCheck, ServiceStatus } from '../types'

const statusColor: Record<ServiceStatus, string> = {
  healthy: 'var(--color-status-healthy)',
  need_verify: 'var(--color-status-need-verify)',
  degraded: 'var(--color-status-degraded)',
  unhealthy: 'var(--color-status-unhealthy)',
}

const statusLabel: Record<ServiceStatus, string> = {
  healthy: 'Healthy',
  need_verify: 'Need Verify',
  degraded: 'Degraded',
  unhealthy: 'Unhealthy',
}

export function HealthTimeline({ checks }: { checks: HealthCheck[] }) {
  const [hoveredIdx, setHoveredIdx] = useState<number | null>(null)

  if (checks.length === 0) {
    return <span className="text-xs text-text-muted">No checks yet</span>
  }

  // Display newest on the right — reverse to chronological order.
  const ordered = [...checks].reverse()
  const hovered = hoveredIdx !== null ? ordered[hoveredIdx] : null

  return (
    <div className="flex items-center gap-2">
      {/* Tooltip area */}
      <div className="relative flex gap-px items-end" onMouseLeave={() => setHoveredIdx(null)}>
        {ordered.map((check, i) => (
          <div
            key={check.ID}
            className="w-1.5 h-4 rounded-sm cursor-crosshair transition-opacity duration-100"
            style={{
              backgroundColor: statusColor[check.EffectiveStatus] ?? statusColor.unhealthy,
              opacity: hoveredIdx !== null && hoveredIdx !== i ? 0.35 : 1,
            }}
            onMouseEnter={() => setHoveredIdx(i)}
          />
        ))}

        {/* Tooltip */}
        {hovered && (
          <div className="absolute bottom-full left-1/2 -translate-x-1/2 mb-2 px-2.5 py-1.5 bg-gray-900 text-white text-[11px] rounded shadow-lg whitespace-nowrap z-50 pointer-events-none">
            <div className="flex items-center gap-1.5">
              <span
                className="w-2 h-2 rounded-full inline-block"
                style={{ backgroundColor: statusColor[hovered.EffectiveStatus] }}
              />
              <span className="font-medium">{statusLabel[hovered.EffectiveStatus] ?? hovered.EffectiveStatus}</span>
            </div>
            <div className="text-gray-300 mt-0.5">{new Date(hovered.CheckedAt).toLocaleString()}</div>
            <div className="absolute top-full left-1/2 -translate-x-1/2 border-4 border-transparent border-t-gray-900" />
          </div>
        )}
      </div>
    </div>
  )
}
