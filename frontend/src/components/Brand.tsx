import { useId } from 'react'

/**
 * SIRCP product mark: a public-sector shield (indigo, brand) holding three rising
 * bars; the tallest bar is the orange risk accent. Mirrored in public/favicon.svg.
 */
export function LogoMark({ size = 36, title }: { size?: number; title?: string }) {
  const id = useId()
  const shield = `${id}-shield`
  const risk = `${id}-risk`
  return (
    <svg className="logo-mark" width={size} height={size} viewBox="0 0 32 32" role={title ? 'img' : undefined} aria-hidden={title ? undefined : true} aria-label={title}>
      <defs>
        <linearGradient id={shield} x1="6" y1="3" x2="26" y2="29" gradientUnits="userSpaceOnUse">
          <stop offset="0" stopColor="#6474FF" />
          <stop offset="1" stopColor="#3E4FD6" />
        </linearGradient>
        <linearGradient id={risk} x1="0" y1="9" x2="0" y2="23" gradientUnits="userSpaceOnUse">
          <stop offset="0" stopColor="#FF9248" />
          <stop offset="1" stopColor="#D4580B" />
        </linearGradient>
      </defs>
      <path d="M16 2.2 27.4 6.4v8.4c0 7-4.7 12.2-11.4 14.9C9.3 27 4.6 21.8 4.6 14.8V6.4L16 2.2Z" fill={`url(#${shield})`} stroke="#FFFFFF" strokeOpacity="0.22" strokeWidth="1" />
      <rect x="9.4" y="16.6" width="3.4" height="6.4" rx="1.2" fill="#FFFFFF" fillOpacity="0.72" />
      <rect x="14.3" y="13.4" width="3.4" height="9.6" rx="1.2" fill="#FFFFFF" />
      <rect x="19.2" y="9" width="3.4" height="14" rx="1.2" fill={`url(#${risk})`} stroke="#FFFFFF" strokeWidth="0.8" />
    </svg>
  )
}

export function Brand() {
  return (
    <div className="brand">
      <LogoMark size={38} />
      <span className="brand-text"><strong>SIRCP</strong><small>Riesgo en compras públicas</small></span>
    </div>
  )
}
