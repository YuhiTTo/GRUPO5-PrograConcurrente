import { ChartNoAxesCombined } from 'lucide-react'

export function Brand() {
  return (
    <div className="brand">
      <span className="brand-mark"><ChartNoAxesCombined size={22} aria-hidden="true" /></span>
      <span><strong>SIRCP</strong><small>Compras públicas</small></span>
    </div>
  )
}
