import type { LucideIcon } from 'lucide-react'
import type { ReactNode } from 'react'

export type Accent = 'brand' | 'low' | 'high' | 'ok' | 'warn' | 'idle'

export function StatCard({ icon: Icon, label, value, hint, accent = 'brand', children }: {
  icon: LucideIcon
  label: string
  value: ReactNode
  hint?: ReactNode
  accent?: Accent
  children?: ReactNode
}) {
  return (
    <div className={`card stat accent-${accent}`}>
      <div className="stat-top">
        <span className="stat-icon"><Icon size={19} aria-hidden="true" /></span>
        <dt>{label}</dt>
      </div>
      <dd>{value}</dd>
      {hint && <p className="stat-hint">{hint}</p>}
      {children}
    </div>
  )
}

export function PageHeading({ eyebrow, title, description, actions }: {
  eyebrow?: string
  title: string
  description?: ReactNode
  actions?: ReactNode
}) {
  return (
    <div className="page-heading">
      <div>
        {eyebrow && <p className="eyebrow">{eyebrow}</p>}
        <h1>{title}</h1>
        {description && <p className="muted">{description}</p>}
      </div>
      {actions && <div className="page-actions">{actions}</div>}
    </div>
  )
}

export function Panel({ title, subtitle, actions, children, className = '', id }: {
  title: string
  subtitle?: ReactNode
  actions?: ReactNode
  children: ReactNode
  className?: string
  id?: string
}) {
  const headingId = id ?? `panel-${title.toLowerCase().replace(/[^a-z0-9]+/g, '-')}`
  return (
    <section className={`card panel ${className}`} aria-labelledby={headingId}>
      <header className="panel-header">
        <div>
          <h2 id={headingId}>{title}</h2>
          {subtitle && <p className="muted card-subtitle">{subtitle}</p>}
        </div>
        {actions}
      </header>
      {children}
    </section>
  )
}

export function EmptyState({ icon: Icon, title, children }: { icon: LucideIcon; title: string; children?: ReactNode }) {
  return (
    <div className="empty">
      <span className="empty-icon"><Icon size={24} aria-hidden="true" /></span>
      <h3>{title}</h3>
      {children && <p className="muted">{children}</p>}
    </div>
  )
}

export function Skeleton({ lines = 3 }: { lines?: number }) {
  return (
    <div className="skeleton" aria-hidden="true">
      {Array.from({ length: lines }, (_, i) => <span key={i} style={{ width: `${90 - i * 15}%` }} />)}
    </div>
  )
}
