// Dependency-free SVG charts. Each chart has a text alternative for screen readers.
import { percent } from '../types/prediction'

const number = new Intl.NumberFormat('es-PE', { maximumFractionDigits: 2 })

export interface Series {
  label: string
  color: string
  values: number[]
  dashed?: boolean
}

function niceMax(value: number) {
  if (value <= 0) return 1
  const power = 10 ** Math.floor(Math.log10(value))
  const scaled = value / power
  const step = scaled <= 1 ? 1 : scaled <= 2 ? 2 : scaled <= 5 ? 5 : 10
  return step * power
}

/** Line chart with shared x labels, horizontal grid and legend. */
export function LineChart({ labels, series, height = 220, format = (v: number) => number.format(v), title, yMax, yMin = 0 }: {
  labels: (string | number)[]
  series: Series[]
  height?: number
  format?: (value: number) => string
  title: string
  yMax?: number
  yMin?: number
}) {
  const width = 560
  const pad = { top: 16, right: 16, bottom: 30, left: 52 }
  const all = series.flatMap((s) => s.values)
  const max = yMax ?? niceMax(Math.max(...all, 0))
  const innerW = width - pad.left - pad.right
  const innerH = height - pad.top - pad.bottom
  const x = (i: number) => pad.left + (labels.length <= 1 ? innerW / 2 : (i * innerW) / (labels.length - 1))
  const span = max - yMin || 1
  const y = (v: number) => pad.top + innerH - ((Math.min(Math.max(v, yMin), max) - yMin) / span) * innerH
  const ticks = [0, 0.25, 0.5, 0.75, 1].map((t) => yMin + t * span)

  return (
    <figure className="chart">
      <svg viewBox={`0 0 ${width} ${height}`} role="img" aria-label={title}>
        {ticks.map((t) => (
          <g key={t}>
            <line x1={pad.left} x2={width - pad.right} y1={y(t)} y2={y(t)} className="grid" />
            <text x={pad.left - 8} y={y(t) + 4} textAnchor="end" className="axis">{format(t)}</text>
          </g>
        ))}
        {labels.map((label, i) => (
          <text key={i} x={x(i)} y={height - 8} textAnchor="middle" className="axis">{label}</text>
        ))}
        {series.map((s) => (
          <g key={s.label}>
            <polyline
              fill="none" stroke={s.color} strokeWidth={2.5} strokeLinejoin="round" strokeLinecap="round"
              strokeDasharray={s.dashed ? '6 5' : undefined}
              points={s.values.map((v, i) => `${x(i)},${y(v)}`).join(' ')}
            />
            {s.values.map((v, i) => (
              <circle key={i} cx={x(i)} cy={y(v)} r={4} fill="var(--surface)" stroke={s.color} strokeWidth={2.5}>
                <title>{`${s.label} · ${labels[i]}: ${format(v)}`}</title>
              </circle>
            ))}
          </g>
        ))}
      </svg>
      <figcaption className="legend">
        {series.map((s) => (
          <span key={s.label}><i style={{ background: s.color }} className={s.dashed ? 'dashed' : undefined} />{s.label}</span>
        ))}
      </figcaption>
    </figure>
  )
}

/** Compact trend line for live metrics. */
export function Sparkline({ values, color = 'var(--brand)', label }: { values: number[]; color?: string; label: string }) {
  const width = 160
  const height = 40
  if (values.length < 2) return <div className="sparkline-empty" aria-hidden="true" />
  const max = Math.max(...values, 0.0001)
  const min = Math.min(...values, 0)
  const span = max - min || 1
  const points = values.map((v, i) => `${(i / (values.length - 1)) * width},${height - 3 - ((v - min) / span) * (height - 6)}`)
  return (
    <svg className="sparkline" viewBox={`0 0 ${width} ${height}`} preserveAspectRatio="none" role="img" aria-label={label}>
      <polygon points={`0,${height} ${points.join(' ')} ${width},${height}`} fill={color} opacity={0.12} />
      <polyline points={points.join(' ')} fill="none" stroke={color} strokeWidth={2} vectorEffect="non-scaling-stroke" />
    </svg>
  )
}

/** Horizontal bars split into lower and higher risk. */
export function RiskSplitBars({ rows }: { rows: { label: string; total: number; high: number }[] }) {
  const max = Math.max(...rows.map((r) => r.total), 1)
  return (
    <ul className="split-bars">
      {rows.map((row) => {
        const share = row.total ? row.high / row.total : 0
        return (
          <li key={row.label}>
            <div className="split-label"><span>{row.label}</span><small>{row.total} · {percent.format(share)} mayor riesgo</small></div>
            <div className="split-track" style={{ width: `${(row.total / max) * 100}%` }} aria-hidden="true">
              <span className="split-low" style={{ flexGrow: row.total - row.high }} />
              <span className="split-high" style={{ flexGrow: row.high }} />
            </div>
          </li>
        )
      })}
    </ul>
  )
}

/** Vertical bars, used for speedup comparisons. */
export function BarChart({ data, title, format = (v: number) => number.format(v), reference }: {
  data: { label: string; value: number; color?: string }[]
  title: string
  format?: (value: number) => string
  reference?: { value: number; label: string }
}) {
  const width = 560
  const height = 220
  const pad = { top: 22, right: 16, bottom: 30, left: 44 }
  const max = niceMax(Math.max(...data.map((d) => d.value), reference?.value ?? 0))
  const innerW = width - pad.left - pad.right
  const innerH = height - pad.top - pad.bottom
  const band = innerW / Math.max(data.length, 1)
  const y = (v: number) => pad.top + innerH - (v / max) * innerH
  return (
    <figure className="chart">
      <svg viewBox={`0 0 ${width} ${height}`} role="img" aria-label={title}>
        {[0, 0.5, 1].map((t) => (
          <g key={t}>
            <line x1={pad.left} x2={width - pad.right} y1={y(t * max)} y2={y(t * max)} className="grid" />
            <text x={pad.left - 8} y={y(t * max) + 4} textAnchor="end" className="axis">{format(t * max)}</text>
          </g>
        ))}
        {data.map((d, i) => {
          const bw = Math.min(56, band * 0.6)
          const bx = pad.left + band * i + (band - bw) / 2
          return (
            <g key={d.label}>
              <rect x={bx} y={y(d.value)} width={bw} height={innerH + pad.top - y(d.value)} rx={6} fill={d.color ?? 'var(--chart-1)'} />
              <text x={bx + bw / 2} y={y(d.value) - 6} textAnchor="middle" className="value">{format(d.value)}</text>
              <text x={bx + bw / 2} y={height - 8} textAnchor="middle" className="axis">{d.label}</text>
            </g>
          )
        })}
        {reference && (
          <g>
            <line x1={pad.left} x2={width - pad.right} y1={y(reference.value)} y2={y(reference.value)} className="reference" />
            <text x={width - pad.right} y={y(reference.value) - 6} textAnchor="end" className="axis">{reference.label}</text>
          </g>
        )}
      </svg>
    </figure>
  )
}

/** 2x2 confusion matrix: correct cells in the brand tint, errors in the risk tint. */
export function ConfusionMatrix({ vp, vn, fp, fn }: { vp: number; vn: number; fp: number; fn: number }) {
  const total = vp + vn + fp + fn || 1
  const cell = (value: number, label: string, kind: 'hit' | 'miss') => (
    <div className={`cm-cell cm-${kind}`}>
      <strong>{value.toLocaleString('es-PE')}</strong>
      <span>{label}</span>
      <small>{percent.format(value / total)}</small>
    </div>
  )
  return (
    <div className="confusion" role="table" aria-label="Matriz de confusión">
      <div className="cm-corner" />
      <div className="cm-head">Predicho: menor riesgo</div>
      <div className="cm-head">Predicho: mayor riesgo</div>
      <div className="cm-side">Real: sin desierto</div>
      {cell(vn, 'Verdaderos negativos', 'hit')}
      {cell(fp, 'Falsos positivos', 'miss')}
      <div className="cm-side">Real: desierto o cancelado</div>
      {cell(fn, 'Falsos negativos', 'miss')}
      {cell(vp, 'Verdaderos positivos', 'hit')}
    </div>
  )
}

export function ProgressBar({ value, label }: { value: number; label: string }) {
  const clamped = Math.max(0, Math.min(1, value))
  return (
    <div className="progress" role="progressbar" aria-label={label} aria-valuemin={0} aria-valuemax={100} aria-valuenow={Math.round(clamped * 100)}>
      <span style={{ width: `${clamped * 100}%` }} />
    </div>
  )
}
