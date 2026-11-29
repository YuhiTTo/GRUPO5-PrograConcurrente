import { Activity, BrainCircuit, ChartColumn, ChartLine, Cpu, Grid2x2Check, Network, Play, Rocket, Timer, Workflow } from 'lucide-react'
import { useState } from 'react'
import type { FormEvent } from 'react'
import { BarChart, ConfusionMatrix, LineChart, ProgressBar } from '../components/Charts'
import { EmptyState, PageHeading, Panel, Skeleton, StatCard } from '../components/Cards'
import { StatusPill } from '../components/Status'
import { useRealtime } from '../context/realtime'
import { useSession } from '../context/session'
import { useResource } from '../hooks/useResource'
import { errorMessage } from '../services/http'
import { getBenchmark, getModel, launchTraining } from '../services/platform'
import type { TrainingJob } from '../types/api'
import { percent } from '../types/prediction'

const integer = new Intl.NumberFormat('es-PE')
const decimal = new Intl.NumberFormat('es-PE', { maximumFractionDigits: 3 })
const ms = (value: number) => (value >= 1000 ? `${decimal.format(value / 1000)} s` : `${Math.round(value)} ms`)

function jobTone(job: TrainingJob) {
  if (job.error || job.estado === 'error') return { tone: 'danger' as const, label: 'Error' }
  if (job.estado === 'completado' || job.progreso >= 100) return { tone: 'ok' as const, label: 'Completado' }
  return { tone: 'info' as const, label: 'Entrenando' }
}

function JobProgress({ job }: { job: TrainingJob }) {
  const status = jobTone(job)
  return (
    <div className="job">
      <div className="job-head">
        <div><strong>Trabajo {job.id}</strong><small className="muted">{job.epocas} épocas · lote {integer.format(job.lote)}</small></div>
        <StatusPill tone={status.tone} label={status.label} spin={status.tone === 'info'} />
      </div>
      <ProgressBar value={job.progreso / 100} label="Progreso del entrenamiento" />
      <dl className="job-meta">
        <div><dt>Progreso</dt><dd>{percent.format(job.progreso / 100)}</dd></div>
        <div><dt>Época</dt><dd>{job.epoca}/{job.epocas}</dd></div>
        <div><dt>Mini-lote</dt><dd>{integer.format(job.lote_actual)}/{integer.format(job.total_lotes)}</dd></div>
        <div><dt>Duración</dt><dd>{ms(job.duracion_ms)}</dd></div>
      </dl>
      {job.error && <p className="alert error" role="alert">{job.error}</p>}
    </div>
  )
}

function LaunchForm() {
  const [pending, setPending] = useState(false)
  const [message, setMessage] = useState<{ kind: 'ok' | 'error'; text: string } | null>(null)

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    const values = new FormData(event.currentTarget)
    const epocas = Number(values.get('epocas'))
    const lote = Number(values.get('lote'))
    if (!Number.isInteger(epocas) || epocas < 1 || epocas > 5 || !Number.isInteger(lote) || lote < 256 || lote > 65536) {
      setMessage({ kind: 'error', text: 'Usa entre 1 y 5 épocas y un mini-lote entre 256 y 65 536.' })
      return
    }
    setPending(true)
    setMessage(null)
    try {
      const { trabajo_id } = await launchTraining(epocas, lote)
      setMessage({ kind: 'ok', text: `Trabajo ${trabajo_id} enviado al coordinador. El progreso aparece abajo en tiempo real.` })
    } catch (cause) {
      setMessage({ kind: 'error', text: errorMessage(cause) })
    } finally {
      setPending(false)
    }
  }

  return (
    <form className="launch-form" onSubmit={submit} aria-busy={pending}>
      <label className="field">Épocas
        <input name="epocas" type="number" min={1} max={5} defaultValue={1} required />
        <small>Entre 1 y 5. PC3 eligió 2 épocas.</small>
      </label>
      <label className="field">Tamaño del mini-lote
        <select name="lote" defaultValue="8192">
          {[2048, 4096, 8192, 16384, 32768].map((v) => <option key={v} value={v}>{integer.format(v)} registros</option>)}
        </select>
        <small>Cada mini-lote se reparte entre los workers conectados.</small>
      </label>
      <button className="button primary" disabled={pending}><Play size={16} aria-hidden="true" />{pending ? 'Enviando…' : 'Iniciar entrenamiento distribuido'}</button>
      {message && <p className={`alert ${message.kind === 'ok' ? 'success' : 'error'}`} role={message.kind === 'ok' ? 'status' : 'alert'}>{message.text}</p>}
    </form>
  )
}

export function TrainingPage() {
  const session = useSession()
  const { job } = useRealtime()
  const model = useResource(getModel)
  const bench = useResource(getBenchmark)
  const m = model.data
  const b = bench.data
  const isAdmin = session.rol === 'admin'

  return (
    <>
      <PageHeading
        eyebrow="Modelo y clúster"
        title="Entrenamiento y resultados"
        description="Regresión logística con validación temporal, entrenada en paralelo con goroutines (PC3) y distribuida en un clúster TCP (PC4)."
      />
      {(model.error || bench.error) && <p className="alert error" role="alert">{model.error || bench.error}</p>}

      <dl className="stats-grid">
        <StatCard icon={BrainCircuit} label="AUC-ROC validación 2024" value={m ? decimal.format(m.auc_validacion) : '—'} hint={m ? `Prueba 2025: ${decimal.format(m.auc_prueba)}` : undefined} />
        <StatCard icon={Activity} accent="high" label="Recall en 2025" value={m ? percent.format(m.prueba.recall) : '—'} hint="Desiertos o cancelados detectados" />
        <StatCard icon={Timer} accent="ok" label="Aceleración con 8 goroutines" value={b?.paralelo.length ? `${decimal.format(b.paralelo[b.paralelo.length - 1].aceleracion)}×` : '—'} hint={b?.paralelo.length ? `Eficiencia ${percent.format(b.paralelo[b.paralelo.length - 1].eficiencia)}` : undefined} />
        <StatCard icon={Network} accent="idle" label="Registros de entrenamiento" value={m ? integer.format(m.registros_entrenamiento) : '—'} hint={m ? `${m.anio_inicio_entrenamiento}–${m.anio_fin_entrenamiento}` : undefined} />
      </dl>

      <div className="dashboard-grid">
        <Panel icon={Workflow} title="Entrenamiento distribuido" subtitle={isAdmin ? 'Configura y lanza un trabajo en el clúster TCP' : 'Seguimiento en tiempo real del clúster'}>
          {isAdmin && <LaunchForm />}
          {job ? <JobProgress job={job} /> : (
            <EmptyState icon={Cpu} title="Sin trabajos en curso">
              {isAdmin ? 'Configura los parámetros e inicia un entrenamiento.' : 'Un administrador puede lanzar un entrenamiento; verás su progreso aquí.'}
            </EmptyState>
          )}
        </Panel>
        <Panel icon={ChartLine} title="Curva de validación" subtitle={m ? `AUC-ROC y pérdida por época en validación 2024. PC3 eligió la época ${m.historial.reduce((best, h) => (h.auc_roc_validacion > best.auc_roc_validacion ? h : best), m.historial[0]).epoca}.` : undefined}>
          {!m ? <Skeleton lines={4} /> : (
            <LineChart
              title="AUC y pérdida de validación por época"
              labels={m.historial.map((h) => `É${h.epoca}`)}
              yMin={0.4}
              yMax={0.7}
              format={(v) => decimal.format(v)}
              series={[
                { label: 'AUC-ROC', color: 'var(--chart-1)', values: m.historial.map((h) => h.auc_roc_validacion) },
                { label: 'Pérdida', color: 'var(--chart-2)', values: m.historial.map((h) => h.loss_validacion), dashed: true },
              ]}
            />
          )}
        </Panel>
      </div>

      <div className="dashboard-grid">
        <Panel icon={Grid2x2Check} title="Matriz de confusión · validación 2024" subtitle={m ? `Umbral ${percent.format(m.umbral)} · precisión ${percent.format(m.validacion.precision)} · F1 ${decimal.format(m.validacion.f1)}` : undefined}>
          {!m ? <Skeleton lines={4} /> : <ConfusionMatrix {...m.validacion} />}
        </Panel>
        <Panel icon={Grid2x2Check} title="Matriz de confusión · prueba 2025" subtitle={m ? `Precisión ${percent.format(m.prueba.precision)} · recall ${percent.format(m.prueba.recall)} · F1 ${decimal.format(m.prueba.f1)}` : undefined}>
          {!m ? <Skeleton lines={4} /> : <ConfusionMatrix {...m.prueba} />}
        </Panel>
      </div>

      <div className="dashboard-grid">
        <Panel icon={Rocket} title="Aceleración con goroutines (PC3)" subtitle="Speedup real frente al ideal lineal, mismo modelo y misma pérdida final">
          {!b ? <Skeleton lines={4} /> : (
            <LineChart
              title="Aceleración por número de workers"
              labels={b.paralelo.map((p) => `${p.workers} w`)}
              format={(v) => `${decimal.format(v)}×`}
              series={[
                { label: 'Aceleración medida', color: 'var(--chart-1)', values: b.paralelo.map((p) => p.aceleracion) },
                { label: 'Ideal lineal', color: 'var(--chart-3)', values: b.paralelo.map((p) => p.workers), dashed: true },
              ]}
            />
          )}
        </Panel>
        <Panel icon={ChartColumn} title="Clúster TCP (PC4)" subtitle="Tiempo promedio por mini-lote en Docker. Con más nodos domina el costo de serializar los pesos.">
          {!b ? <Skeleton lines={4} /> : (
            <BarChart
              title="Tiempo promedio por número de workers TCP"
              format={ms}
              data={b.cluster.map((c, i) => ({ label: `${c.workers} worker${c.workers > 1 ? 's' : ''}`, value: c.tiempo_ms_promedio, color: i === 0 ? 'var(--chart-3)' : 'var(--chart-2)' }))}
            />
          )}
        </Panel>
      </div>
    </>
  )
}
