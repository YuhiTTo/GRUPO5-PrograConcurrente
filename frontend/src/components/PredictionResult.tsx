import { Gauge, Info } from 'lucide-react'
import { percent, riskLabels } from '../types/prediction'
import type { PredictionResult as Result } from '../types/prediction'

export function RiskBadge({ risk }: { risk: Result['clase_predicha'] }) {
  return <span className={`risk-badge risk-${risk}`}><span aria-hidden="true" />{riskLabels[risk]}</span>
}

export function PredictionResult({ result }: { result: Result }) {
  const probability = percent.format(result.probabilidad)
  return (
    <section className="card result-card" aria-labelledby="result-title">
      <div className="section-heading">
        <span className="metric-icon blue-icon"><Gauge size={21} aria-hidden="true" /></span>
        <h2 id="result-title">Resultado de la evaluación</h2>
      </div>
      <div className="result-probability">
        <p>Probabilidad de desierto o cancelación</p>
        <strong>{probability}</strong>
        <meter min={0} max={1} value={result.probabilidad} aria-label="Probabilidad de desierto o cancelación">{probability}</meter>
      </div>
      <div className="result-labels"><RiskBadge risk={result.clase_predicha} /><span>Clase {result.clase_predicha}</span></div>
      <p role="status">{result.interpretacion}</p>
      <dl className="details-list result-details">
        <div><dt>Umbral del modelo</dt><dd>{percent.format(result.umbral)}</dd></div>
        <div><dt>Modelo</dt><dd>{result.modelo}</dd></div>
        <div className="full-width"><dt>ID de predicción</dt><dd><code>{result.id}</code></dd></div>
      </dl>
      <div className="alert notice"><Info size={18} aria-hidden="true" /><p>La estimación es probabilística y sirve como apoyo a la toma de decisiones. El resultado del procedimiento puede diferir.</p></div>
    </section>
  )
}
