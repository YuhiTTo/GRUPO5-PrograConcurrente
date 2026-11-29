import { Boxes, Cpu, Database, Gauge, HardDrive, History, Network, ScrollText, Server, SquareTerminal, Timer, Zap } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { ProgressBar, Sparkline } from '../components/Charts'
import { EmptyState, PageHeading, Panel, Skeleton, StatCard } from '../components/Cards'
import { Dot, StatusPill } from '../components/Status'
import type { Tone } from '../components/Status'
import { useRealtime } from '../context/realtime'
import { useResource } from '../hooks/useResource'
import { getCluster } from '../services/platform'
import type { CoordinatorState } from '../types/api'
import { percent } from '../types/prediction'

const decimal = new Intl.NumberFormat('es-PE', { maximumFractionDigits: 2 })
const integer = new Intl.NumberFormat('es-PE')
const clock = new Intl.DateTimeFormat('es-PE', { timeStyle: 'medium', timeZone: 'America/Lima' })
const dateTime = new Intl.DateTimeFormat('es-PE', { dateStyle: 'short', timeStyle: 'medium', timeZone: 'America/Lima' })

const coordinatorStatus: Record<CoordinatorState, { tone: Tone; label: string }> = {
  esperando: { tone: 'idle', label: 'Esperando workers' },
  listo: { tone: 'ok', label: 'Listo' },
  entrenando: { tone: 'info', label: 'Entrenando' },
  error: { tone: 'danger', label: 'Error' },
}

const levelTone: Record<string, Tone> = { error: 'danger', advertencia: 'warn', warn: 'warn', info: 'info' }

function latencyTone(value: number): Tone {
  if (value < 50) return 'ok'
  if (value < 100) return 'warn'
  return 'danger'
}

function uptime(since: string) {
  const seconds = Math.max(0, (Date.now() - Date.parse(since)) / 1000)
  if (!Number.isFinite(seconds)) return '—'
  const h = Math.floor(seconds / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  return h > 0 ? `${h} h ${m} min` : `${m} min`
}

export function ClusterPage() {
  const realtime = useRealtime()
  // The REST snapshot covers the first paint; WebSocket metrics replace it every 2 s.
  const snapshot = useResource(getCluster, realtime.metrics ? 0 : 5000, [Boolean(realtime.metrics)])
  const data = realtime.metrics ?? snapshot.data
  const [follow, setFollow] = useState(true)
  const logEnd = useRef<HTMLDivElement>(null)

  useEffect(() => {
    if (follow) logEnd.current?.scrollIntoView({ block: 'nearest' })
  }, [realtime.logs, follow])

  if (!data) {
    return (
      <>
        <PageHeading eyebrow="Administración" title="Administración del clúster" />
        {snapshot.error ? <p className="alert error" role="alert">{snapshot.error}</p> : <Skeleton lines={6} />}
      </>
    )
  }

  const { coordinador: c, api } = data
  const status = c.disponible ? coordinatorStatus[c.estado] ?? coordinatorStatus.esperando : { tone: 'danger' as Tone, label: 'Coordinador no disponible' }
  const samples = realtime.samples
  const cacheTotal = api.cache.aciertos + api.cache.fallos
  const logs = realtime.logs.length > 0 ? realtime.logs : data.logs

  return (
    <>
      <PageHeading
        eyebrow="Administración"
        title="Administración del clúster"
        description="Estado del coordinador TCP, de sus workers y de la API concentradora. Se actualiza por WebSocket cada 2 segundos."
        actions={<StatusPill tone={status.tone} label={status.label} spin={status.tone === 'info'} />}
      />

      <dl className="stats-grid">
        <StatCard icon={Network} label="Nodos conectados" value={integer.format(c.workers.length)} hint={c.disponible ? 'Workers registrados en el coordinador' : 'Sin conexión con el coordinador'}>
          <Sparkline values={samples.map((s) => s.workers)} label="Evolución de nodos conectados" color="var(--chart-1)" />
        </StatCard>
        <StatCard icon={Cpu} accent="warn" label="CPU de la API" value={`${decimal.format(api.cpu_porcentaje)} %`} hint={`${api.goroutines} goroutines activas`}>
          <Sparkline values={samples.map((s) => s.cpu)} label="Evolución del uso de CPU" color="var(--warn)" />
        </StatCard>
        <StatCard icon={Timer} accent={latencyTone(api.latencia_ms.p95) === 'ok' ? 'ok' : 'high'} label="Latencia p95" value={`${decimal.format(api.latencia_ms.p95)} ms`} hint={<>p50 {decimal.format(api.latencia_ms.p50)} ms · p99 {decimal.format(api.latencia_ms.p99)} ms · meta &lt; 100 ms</>}>
          <Sparkline values={samples.map((s) => s.p95)} label="Evolución de la latencia p95" color="var(--ok)" />
        </StatCard>
        <StatCard icon={HardDrive} accent="idle" label="Memoria de la API" value={`${decimal.format(api.memoria_mb)} MB`} hint={`Activa desde hace ${uptime(api.inicio)}`}>
          <Sparkline values={samples.map((s) => s.memoria)} label="Evolución de la memoria" color="var(--idle)" />
        </StatCard>
      </dl>

      <div className="dashboard-grid wide-left">
        <Panel icon={Boxes} title="Workers" subtitle="Tiempo de respuesta de cada nodo al devolver su gradiente parcial">
          {c.workers.length === 0 ? (
            <EmptyState icon={Server} title={c.disponible ? 'Ningún worker conectado' : 'Coordinador fuera de línea'}>
              {c.disponible ? 'Inicia los contenedores worker para registrarlos.' : 'Comprueba que el servicio coordinador esté en ejecución.'}
            </EmptyState>
          ) : (
            <ul className="nodes">
              {c.workers.map((w) => {
                const tone: Tone = c.estado === 'entrenando' ? 'info' : 'ok'
                return (
                  <li key={w.id} className="node">
                    <div className="node-head">
                      <span className="node-icon"><Server size={18} aria-hidden="true" /></span>
                      <div><strong>{w.id}</strong><code>{w.direccion}</code></div>
                      <StatusPill tone={tone} label={tone === 'info' ? 'Calculando' : 'En espera'} spin={tone === 'info'} />
                    </div>
                    <dl className="node-meta">
                      <div><dt>Lotes</dt><dd>{integer.format(w.lotes)}</dd></div>
                      <div><dt>Último</dt><dd>{decimal.format(w.ultimo_ms)} ms</dd></div>
                      <div><dt>Promedio</dt><dd>{decimal.format(w.promedio_ms)} ms</dd></div>
                      <div><dt>Conectado</dt><dd>{uptime(w.conectado_desde)}</dd></div>
                    </dl>
                  </li>
                )
              })}
            </ul>
          )}
          {c.trabajo && (
            <div className="node-job">
              <div className="job-head"><strong>Trabajo {c.trabajo.id}</strong><span className="muted">época {c.trabajo.epoca}/{c.trabajo.epocas} · lote {c.trabajo.lote_actual}/{c.trabajo.total_lotes}</span></div>
              <ProgressBar value={c.trabajo.progreso / 100} label="Progreso del trabajo" />
            </div>
          )}
        </Panel>

        <Panel icon={Server} title="API concentradora" subtitle="Indicadores del servidor HTTP en Go">
          <dl className="kv">
            <div><dt><Zap size={16} aria-hidden="true" />Solicitudes atendidas</dt><dd>{integer.format(api.solicitudes)}</dd></div>
            <div><dt><Gauge size={16} aria-hidden="true" />Latencia p50 / p95 / p99</dt><dd><Dot tone={latencyTone(api.latencia_ms.p95)} />{decimal.format(api.latencia_ms.p50)} / {decimal.format(api.latencia_ms.p95)} / {decimal.format(api.latencia_ms.p99)} ms</dd></div>
            <div><dt><Database size={16} aria-hidden="true" />Aciertos de Redis</dt><dd>{cacheTotal ? `${percent.format(api.cache.aciertos / cacheTotal)} (${integer.format(api.cache.aciertos)}/${integer.format(cacheTotal)})` : 'Sin consultas'}</dd></div>
            <div><dt><Cpu size={16} aria-hidden="true" />Goroutines</dt><dd>{api.goroutines}</dd></div>
          </dl>
          <h3 className="sub-heading"><History size={16} aria-hidden="true" />Trabajos anteriores</h3>
          {c.historial.length === 0 ? <p className="muted">Todavía no se ejecutaron trabajos en esta sesión del coordinador.</p> : (
            <ul className="history">
              {c.historial.slice(-5).reverse().map((h) => (
                <li key={h.id}><Dot tone="ok" /><span><strong>{h.id}</strong><small>{h.workers} workers · {h.epocas} épocas · lote {integer.format(h.lote)}</small></span><span className="num">{decimal.format(h.duracion_ms / 1000)} s</span></li>
              ))}
            </ul>
          )}
        </Panel>
      </div>

      <Panel
        icon={SquareTerminal}
        title="Registro de eventos"
        subtitle="Logs de la API y del coordinador en tiempo real"
        actions={<label className="toggle"><input type="checkbox" checked={follow} onChange={(e) => setFollow(e.target.checked)} />Seguir</label>}
      >
        {logs.length === 0 ? <EmptyState icon={ScrollText} title="Sin eventos" /> : (
          <div className="console" role="log" aria-live="off" tabIndex={0}>
            {logs.map((l, i) => (
              <div key={`${l.hora}-${i}`} className={`log-line tone-${levelTone[l.nivel.toLowerCase()] ?? 'idle'}`}>
                <time>{clock.format(new Date(l.hora))}</time>
                <span className="log-level">{l.nivel}</span>
                <span className="log-origin">{l.origen}</span>
                <span className="log-message">{l.mensaje}</span>
              </div>
            ))}
            <div ref={logEnd} />
          </div>
        )}
        <p className="muted small">Última actualización: {samples.length ? dateTime.format(new Date(samples[samples.length - 1].hora)) : 'instantánea REST'}</p>
      </Panel>
    </>
  )
}
