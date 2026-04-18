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

function formatShortTime(iso: string): string {
  return new Date(iso).toLocaleString([], {
    month: 'numeric', day: 'numeric',
    hour: '2-digit', minute: '2-digit',
  })
}

export function HealthTimeline({ checks, showTimeLabels = false }: { checks: HealthCheck[]; showTimeLabels?: boolean }) {
  const [hoveredIdx, setHoveredIdx] = useState<number | null>(null)

  if (checks.length === 0) {
    return <span className="text-xs text-text-muted">No checks yet</span>
  }

  // Sort chronologically: oldest on the left, newest on the right.
  const ordered = [...checks].sort((a, b) => new Date(a.CheckedAt).getTime() - new Date(b.CheckedAt).getTime())
  const hovered = hoveredIdx !== null ? ordered[hoveredIdx] : null
  const oldest = ordered[0]
  const newest = ordered[ordered.length - 1]

  return (
    <div className="w-full">
      {/* Time labels above the bar */}
      {showTimeLabels && (
        <div className="flex justify-between mb-1">
          <span className="text-[10px] text-text-muted">{formatShortTime(oldest.CheckedAt)}</span>
          <span className="text-[10px] text-text-muted">{formatShortTime(newest.CheckedAt)}</span>
        </div>
      )}

      {/* Bar with tooltip */}
      <div className="relative flex gap-px items-stretch w-full" onMouseLeave={() => setHoveredIdx(null)}>
        {ordered.map((check, i) => (
          <div
            key={check.ID}
            className="flex-1 h-7 rounded-sm cursor-crosshair transition-opacity duration-100 min-w-[2px]"
            style={{
              backgroundColor: statusColor[check.EffectiveStatus] ?? statusColor.unhealthy,
              opacity: hoveredIdx !== null && hoveredIdx !== i ? 0.35 : 1,
            }}
            onMouseEnter={() => setHoveredIdx(i)}
          />
        ))}

        {/* Tooltip */}
        {hovered && hoveredIdx !== null && (
          <div
            className="absolute bottom-full mb-2 px-2.5 py-1.5 bg-gray-900 text-white text-[11px] rounded shadow-lg whitespace-nowrap z-50 pointer-events-none"
            style={{
              left: `${(hoveredIdx / ordered.length) * 100}%`,
              transform: hoveredIdx < ordered.length * 0.2 ? 'translateX(0)' :
                         hoveredIdx > ordered.length * 0.8 ? 'translateX(-100%)' : 'translateX(-50%)',
            }}
          >
            <div className="flex items-center gap-1.5">
              <span
                className="w-2 h-2 rounded-full inline-block"
                style={{ backgroundColor: statusColor[hovered.EffectiveStatus] }}
              />
              <span className="font-medium">{statusLabel[hovered.EffectiveStatus] ?? hovered.EffectiveStatus}</span>
              {hovered.ResponseTimeMs > 0 && (
                <span className="text-gray-400 ml-1">{hovered.ResponseTimeMs}ms</span>
              )}
            </div>
            <div className="text-gray-300 mt-0.5">{new Date(hovered.CheckedAt).toLocaleString()}</div>
          </div>
        )}
      </div>
    </div>
  )
}
