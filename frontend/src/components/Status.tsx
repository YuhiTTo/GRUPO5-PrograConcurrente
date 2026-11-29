// Status indicators: every state combines color, icon shape and a text label.
import { AlertTriangle, CircleCheck, CircleDashed, Loader2, OctagonX, ShieldAlert, ShieldCheck } from 'lucide-react'
import type { LucideIcon } from 'lucide-react'
import { riskLabels } from '../types/prediction'

export type Tone = 'ok' | 'info' | 'warn' | 'danger' | 'idle'

const toneIcons: Record<Tone, LucideIcon> = {
  ok: CircleCheck,
  info: Loader2,
  warn: AlertTriangle,
  danger: OctagonX,
  idle: CircleDashed,
}

export function StatusPill({ tone, label, spin = false }: { tone: Tone; label: string; spin?: boolean }) {
  const Icon = toneIcons[tone]
  return (
    <span className={`status-pill tone-${tone}`}>
      <Icon size={14} aria-hidden="true" className={spin ? 'spin' : undefined} />
      {label}
    </span>
  )
}

export function RiskBadge({ risk, size = 'md' }: { risk: 0 | 1; size?: 'sm' | 'md' }) {
  const Icon = risk === 1 ? ShieldAlert : ShieldCheck
  return (
    <span className={`risk-badge risk-${risk} risk-${size}`}>
      <Icon size={size === 'sm' ? 13 : 15} aria-hidden="true" />
      {riskLabels[risk]}
    </span>
  )
}

export function Dot({ tone }: { tone: Tone }) {
  return <span className={`dot tone-${tone}`} aria-hidden="true" />
}
