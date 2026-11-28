import { ArrowRight, ClipboardCheck, ClipboardList, Plus, TrendingDown, TrendingUp } from 'lucide-react'
import { Link } from 'react-router'
import { ApiStatus } from '../components/ApiStatus'
import { RiskBadge } from '../components/PredictionResult'
import { percent, riskLabels } from '../types/prediction'
import type { PredictionResult } from '../types/prediction'

export function DashboardPage({ history }: { history: PredictionResult[] }) {
  const low = history.filter((entry) => entry.clase_predicha === 0).length
  const high = history.length - low
  const metrics = [
    { label: 'Evaluaciones', value: history.length, icon: ClipboardCheck, style: 'blue' },
    { label: riskLabels[0], value: low, icon: TrendingDown, style: 'green' },
    { label: riskLabels[1], value: high, icon: TrendingUp, style: 'red' },
  ]

  return (
    <>
      <div className="page-heading dashboard-heading">
        <div>
          <h1>Panel de control</h1>
          <p className="muted">Hola, analista. Revisa las evaluaciones de esta sesión.</p>
        </div>
        <Link className="button primary" to="/predicciones/nueva"><Plus size={19} aria-hidden="true" />Nueva predicción</Link>
      </div>
      <ApiStatus />
      <dl className="metrics">
        {metrics.map(({ label, value, icon: Icon, style }) => (
          <div className="card metric" key={label}>
            <span className={`metric-icon ${style}-icon`}><Icon size={21} aria-hidden="true" /></span>
            <div><dt>{label}</dt><dd>{value}</dd></div>
          </div>
        ))}
      </dl>
      <div className="dashboard-grid">
        <section className="card" aria-labelledby="distribution-title">
          <h2 id="distribution-title">Distribución de resultados</h2>
          <p className="muted card-subtitle">Por nivel de riesgo de la API</p>
          {history.length === 0 ? (
            <div className="distribution-empty">
              {([0, 1] as const).map((risk) => (
                <div className="distribution-row" key={risk}>
                  <RiskBadge risk={risk} /><span>—</span><div className="distribution-track" aria-hidden="true" />
                </div>
              ))}
            </div>
          ) : (
            <div className="distribution">
              {([0, 1] as const).map((risk) => {
                const share = (risk === 0 ? low : high) / history.length
                return (
                  <div className="distribution-row" key={risk}>
                    <RiskBadge risk={risk} /><strong>{percent.format(share)}</strong>
                    <div className="distribution-track" aria-hidden="true"><span className={`bar-${risk}`} style={{ width: `${share * 100}%` }} /></div>
                  </div>
                )
              })}
            </div>
          )}
        </section>
        <section className="card" aria-labelledby="recent-title">
          <div className="recent-heading">
            <div><h2 id="recent-title">Últimas evaluaciones</h2><p className="muted card-subtitle">Creadas o consultadas en esta sesión</p></div>
            <Link className="text-link" to="/predicciones/consulta">Consultar <ArrowRight size={16} aria-hidden="true" /></Link>
          </div>
          {history.length === 0 ? (
            <div className="empty table-empty">
              <ClipboardList size={29} aria-hidden="true" />
              <h3>Aún no hay evaluaciones</h3>
              <p className="muted">Crea una predicción o consulta un ID existente.</p>
            </div>
          ) : (
            <ul className="recent-list">
              {history.slice(0, 5).map((entry) => (
                <li key={entry.id}>
                  <Link to={`/predicciones/consulta?id=${entry.id}`} className="recent-id">
                    <strong>{entry.ocid || 'Contratación sin OCID'}</strong><code>{entry.id}</code>
                  </Link>
                  <RiskBadge risk={entry.clase_predicha} />
                  <strong className="recent-percent">{percent.format(entry.probabilidad)}</strong>
                </li>
              ))}
            </ul>
          )}
        </section>
      </div>
    </>
  )
}
