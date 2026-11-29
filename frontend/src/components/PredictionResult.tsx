import { Info } from 'lucide-react'
import { percent } from '../types/prediction'
import type { PredictionResult as Result } from '../types/prediction'
import { RiskBadge } from './Status'

export { RiskBadge } from './Status'

/** Continuous probability scale with the model threshold marked on it. */
export function RiskGauge({ probability, threshold }: { probability: number; threshold: number }) {
  const position = `${Math.min(100, Math.max(0, probability * 100))}%`
  return (
    <div className="gauge">
      <div className="gauge-track" aria-hidden="true">
        <span className="gauge-low" style={{ width: `${threshold * 100}%` }} />
        <span className="gauge-high" />
        <i className="gauge-threshold" style={{ left: `${threshold * 100}%` }} />
        <b className={`gauge-marker ${probability >= threshold ? 'is-high' : 'is-low'}`} style={{ left: position }} />
      </div>
      <div className="gauge-scale" aria-hidden="true">
        <span>0 %</span>
        <span style={{ left: `${threshold * 100}%` }} className="gauge-threshold-label">Umbral {percent.format(threshold)}</span>
        <span>100 %</span>
      </div>
    </div>
  )
}

export function PredictionResult({ result }: { result: Result }) {
  const probability = percent.format(result.probabilidad)
  const ratio = result.umbral > 0 ? result.probabilidad / result.umbral : 0
  return (
    <section className={`card result-card result-${result.clase_predicha}`} aria-labelledby="result-title">
      <header className="result-header">
        <div>
          <p className="eyebrow">Resultado de la evaluación</p>
          <h2 id="result-title">{result.interpretacion}</h2>
        </div>
        <RiskBadge risk={result.clase_predicha} />
      </header>
      <div className="result-probability">
        <strong>{probability}</strong>
        <p>probabilidad estimada de que el procedimiento quede desierto o se cancele</p>
      </div>
      <RiskGauge probability={result.probabilidad} threshold={result.umbral} />
      <p className="result-ratio" role="status">
        {ratio >= 1
          ? `La probabilidad es ${ratio.toFixed(1)} veces el umbral del modelo. Conviene revisar el procedimiento antes de convocarlo.`
          : `La probabilidad está por debajo del umbral del modelo (${percent.format(result.umbral)}).`}
      </p>
      <dl className="details-list result-details">
        <div><dt>Umbral del modelo</dt><dd>{percent.format(result.umbral)}</dd></div>
        <div><dt>Modelo</dt><dd>{result.modelo}</dd></div>
        <div className="full-width"><dt>ID de predicción</dt><dd><code>{result.id}</code></dd></div>
      </dl>
      <div className="alert notice"><Info size={18} aria-hidden="true" /><p>La estimación es probabilística y sirve como apoyo a la decisión. El resultado real del procedimiento puede diferir.</p></div>
    </section>
  )
}
