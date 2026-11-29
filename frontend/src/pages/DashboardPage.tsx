import {
  ArrowRight, ClipboardCheck, ClipboardList, Gauge, HeartHandshake, Layers, Plus, Radio, ShieldAlert, ShieldCheck, TableProperties, Target, Workflow, Zap,
} from 'lucide-react'
import { Link } from 'react-router'
import { RiskSplitBars } from '../components/Charts'
import { EmptyState, PageHeading, Panel, Skeleton, StatCard } from '../components/Cards'
import { RiskBadge } from '../components/Status'
import { useRealtime } from '../context/realtime'
import { useSession } from '../context/session'
import { useResource } from '../hooks/useResource'
import { getModel, getStatistics, listPredictions } from '../services/platform'
import { percent } from '../types/prediction'

const integer = new Intl.NumberFormat('es-PE')
const time = new Intl.DateTimeFormat('es-PE', { timeStyle: 'medium', timeZone: 'America/Lima' })
const dateTime = new Intl.DateTimeFormat('es-PE', { dateStyle: 'short', timeStyle: 'short', timeZone: 'America/Lima' })

const categoryLabels: Record<string, string> = { goods: 'Bienes', services: 'Servicios', works: 'Obras', '': 'Sin categoría' }
const methodLabels: Record<string, string> = { open: 'Abierto', selective: 'Selectivo', limited: 'Limitado', direct: 'Directo', '': 'Sin método' }

export function DashboardPage() {
  const session = useSession()
  const { predictions: live } = useRealtime()
  // Refresh aggregates whenever a new prediction arrives over WebSocket.
  const stats = useResource(getStatistics, 15_000, [live.length])
  const recent = useResource((signal) => listPredictions(8, signal), 15_000, [live.length])
  const model = useResource(getModel)

  const s = stats.data
  const recall = model.data?.prueba.recall ?? 0
  const highShare = s && s.total ? s.alto_riesgo / s.total : 0

  return (
    <>
      <PageHeading
        eyebrow={`Hola, ${session.usuario}`}
        title="Panel de control"
        description="Resumen de las evaluaciones guardadas en MongoDB y de lo que el modelo permite anticipar."
        actions={<Link className="button primary" to="/predicciones/nueva"><Plus size={16} aria-hidden="true" />Nueva predicción</Link>}
      />

      {stats.error && <p className="alert error" role="alert">{stats.error}</p>}

      <dl className="stats-grid">
        <StatCard icon={ClipboardCheck} label="Evaluaciones guardadas" value={s ? integer.format(s.total) : '—'} hint={s ? `${integer.format(s.ultimas_24h)} en las últimas 24 h` : 'Cargando…'} />
        <StatCard icon={ShieldAlert} accent="high" label="Mayor riesgo" value={s ? integer.format(s.alto_riesgo) : '—'} hint={s ? `${percent.format(highShare)} del total` : undefined} />
        <StatCard icon={ShieldCheck} accent="low" label="Menor riesgo" value={s ? integer.format(s.bajo_riesgo) : '—'} hint={s ? `${percent.format(1 - highShare)} del total` : undefined} />
        <StatCard icon={Gauge} accent="idle" label="Probabilidad promedio" value={s ? percent.format(s.probabilidad_promedio) : '—'} hint={model.data ? `Umbral del modelo: ${percent.format(model.data.umbral)}` : undefined} />
      </dl>

      <section className="impact card" aria-labelledby="impact-title">
        <div className="impact-main">
          <span className="impact-icon"><HeartHandshake size={22} aria-hidden="true" /></span>
          <div>
            <p className="eyebrow">Impacto social</p>
            <h2 id="impact-title">
              {model.data
                ? `De cada 100 procedimientos que quedarían desiertos o se cancelarían, el modelo alerta ${Math.round(recall * 100)} antes de convocarlos.`
                : 'Calculando el impacto del modelo…'}
            </h2>
            <p className="muted">
              Un procedimiento desierto obliga a convocar de nuevo y retrasa la entrega de medicinas, obras y servicios a la ciudadanía.
              El dato sale de la prueba exploratoria de 2025 ({model.data ? integer.format(model.data.prueba.total ?? 0) : '—'} procedimientos, recall {percent.format(recall)}).
              El historial del OECE supera los 2,7 millones de procedimientos.
            </p>
          </div>
        </div>
        <div className="impact-figure">
          <strong>{model.data ? Math.round(recall * 100) : '—'}<small> / 100</small></strong>
          <span>alertas anticipadas</span>
          <Link className="text-link" to="/entrenamiento">Ver métricas <ArrowRight size={16} aria-hidden="true" /></Link>
        </div>
      </section>

      <div className="dashboard-grid">
        <Panel icon={Layers} title="Riesgo por categoría" subtitle="Evaluaciones guardadas, separadas por clase predicha">
          {!s ? <Skeleton /> : s.por_categoria.length === 0 ? (
            <EmptyState icon={Target} title="Sin datos todavía">Crea una predicción para ver la distribución.</EmptyState>
          ) : (
            <>
              <RiskSplitBars rows={s.por_categoria.map((g) => ({ label: categoryLabels[g.clave] ?? g.clave, total: g.total, high: g.alto_riesgo }))} />
              <div className="legend"><span><i className="swatch-low" />Menor riesgo</span><span><i className="swatch-high" />Mayor riesgo</span></div>
            </>
          )}
        </Panel>
        <Panel icon={Workflow} title="Riesgo por método" subtitle="Qué tipo de procedimiento concentra más alertas">
          {!s ? <Skeleton /> : s.por_metodo.length === 0 ? (
            <EmptyState icon={Target} title="Sin datos todavía" />
          ) : (
            <RiskSplitBars rows={s.por_metodo.map((g) => ({ label: methodLabels[g.clave] ?? g.clave, total: g.total, high: g.alto_riesgo }))} />
          )}
        </Panel>
      </div>

      <div className="dashboard-grid wide-left">
        <Panel
          icon={TableProperties}
          title="Últimas evaluaciones"
          subtitle="Guardadas en MongoDB"
          actions={<Link className="text-link" to="/predicciones/consulta">Consultar <ArrowRight size={16} aria-hidden="true" /></Link>}
        >
          {!recent.data ? <Skeleton lines={5} /> : recent.data.length === 0 ? (
            <EmptyState icon={ClipboardList} title="Aún no hay evaluaciones">Crea una predicción para empezar.</EmptyState>
          ) : (
            <div className="table-wrap">
              <table className="data-table">
                <thead><tr><th>Procedimiento</th><th>Categoría</th><th>Riesgo</th><th className="num">Prob.</th><th>Fecha</th></tr></thead>
                <tbody>
                  {recent.data.map((p) => (
                    <tr key={p.id}>
                      <td><Link to={`/predicciones/consulta?id=${p.id}`} className="cell-title"><strong>{p.titulo || p.ocid || 'Sin título'}</strong><code>{p.id}</code></Link></td>
                      <td>{categoryLabels[p.categoria] ?? p.categoria}</td>
                      <td><RiskBadge risk={p.clase_predicha} size="sm" /></td>
                      <td className="num"><strong>{percent.format(p.probabilidad)}</strong></td>
                      <td className="muted">{dateTime.format(new Date(p.fecha_consulta))}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </Panel>
        <Panel icon={Zap} accent="high" title="En vivo" subtitle="Predicciones recibidas por WebSocket" actions={<Radio size={18} className="pulse" aria-hidden="true" />}>
          {live.length === 0 ? (
            <EmptyState icon={Radio} title="Esperando eventos">Cuando alguien evalúe un procedimiento aparecerá aquí al instante.</EmptyState>
          ) : (
            <ul className="live-feed" aria-live="polite">
              {live.slice(0, 8).map((p) => (
                <li key={p.id} className={`live-${p.clase_predicha}`}>
                  <RiskBadge risk={p.clase_predicha} size="sm" />
                  <div><strong>{p.titulo || p.ocid || 'Sin título'}</strong><small>{time.format(new Date(p.hora))} · {percent.format(p.probabilidad)}</small></div>
                </li>
              ))}
            </ul>
          )}
        </Panel>
      </div>
    </>
  )
}
