interface Props {
  total: number
  limit: number
  offset: number
  onPageChange: (offset: number) => void
  onLimitChange: (limit: number) => void
}

const LIMIT_OPTIONS = [10, 15, 20, 30]

export function Pagination({ total, limit, offset, onPageChange, onLimitChange }: Props) {
  const totalPages = Math.ceil(total / limit)
  const currentPage = Math.floor(offset / limit) + 1

  if (total <= 0) return null

  return (
    <div className="flex items-center justify-between mt-6 text-sm text-text-secondary">
      <div className="flex items-center gap-2">
        <span>Show</span>
        <select
          value={limit}
          onChange={(e) => onLimitChange(Number(e.target.value))}
          className="border border-border-default rounded px-2 py-1 bg-bg-card text-text-primary text-sm"
        >
          {LIMIT_OPTIONS.map((n) => (
            <option key={n} value={n}>{n}</option>
          ))}
        </select>
        <span>per page</span>
      </div>

      <div className="flex items-center gap-2">
        <span>{total} total</span>
        <button
          disabled={currentPage <= 1}
          onClick={() => onPageChange(offset - limit)}
          className="px-3 py-1 border border-border-default rounded hover:bg-bg-secondary disabled:opacity-40 disabled:cursor-not-allowed"
        >
          Prev
        </button>
        <span>{currentPage} / {totalPages}</span>
        <button
          disabled={currentPage >= totalPages}
          onClick={() => onPageChange(offset + limit)}
          className="px-3 py-1 border border-border-default rounded hover:bg-bg-secondary disabled:opacity-40 disabled:cursor-not-allowed"
        >
          Next
        </button>
      </div>
    </div>
  )
}
