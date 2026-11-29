// WebSocket connection to /api/v1/ws with exponential reconnection backoff.
import { createContext, useContext, useEffect, useState } from 'react'
import type { ReactNode } from 'react'
import { baseUrl, isObject } from '../services/http'
import type { ClusterStatus, LogEntry, RealtimeMessage, TrainingJob } from '../types/api'

export type ConnectionState = 'conectando' | 'conectado' | 'reconectando' | 'desconectado'

export interface MetricSample {
  hora: number
  cpu: number
  p95: number
  memoria: number
  workers: number
}

export interface LivePrediction {
  id: string
  ocid: string
  titulo: string
  probabilidad: number
  clase_predicha: 0 | 1
  hora: string
}

interface RealtimeState {
  connection: ConnectionState
  metrics: ClusterStatus | null
  samples: MetricSample[]
  predictions: LivePrediction[]
  job: TrainingJob | null
  jobSeen: boolean
  logs: LogEntry[]
}

const initialState: RealtimeState = {
  connection: 'conectando', metrics: null, samples: [], predictions: [], job: null, jobSeen: false, logs: [],
}

const RealtimeContext = createContext<RealtimeState>(initialState)

const maxSamples = 90
const maxItems = 50

function socketUrl(token: string) {
  const origin = baseUrl || window.location.origin
  const url = new URL('/api/v1/ws', origin)
  url.protocol = url.protocol === 'https:' ? 'wss:' : 'ws:'
  url.searchParams.set('token', token)
  return url.toString()
}

function isMessage(value: unknown): value is RealtimeMessage {
  return isObject(value) && typeof value.tipo === 'string' && 'datos' in value
}

function reduce(state: RealtimeState, message: RealtimeMessage): RealtimeState {
  switch (message.tipo) {
    case 'metricas': {
      const data = message.datos
      const sample: MetricSample = {
        hora: Date.parse(message.hora) || Date.now(),
        cpu: data.api?.cpu_porcentaje ?? 0,
        p95: data.api?.latencia_ms?.p95 ?? 0,
        memoria: data.api?.memoria_mb ?? 0,
        workers: data.coordinador?.workers?.length ?? 0,
      }
      return {
        ...state,
        metrics: data,
        samples: [...state.samples, sample].slice(-maxSamples),
        logs: Array.isArray(data.logs) && data.logs.length > 0 ? data.logs.slice(-maxItems) : state.logs,
        job: data.coordinador?.trabajo ?? state.job,
      }
    }
    case 'prediccion': {
      const item = { ...message.datos, hora: message.hora }
      return { ...state, predictions: [item, ...state.predictions.filter((p) => p.id !== item.id)].slice(0, maxItems) }
    }
    case 'entrenamiento':
      return { ...state, job: message.datos, jobSeen: true }
    case 'log':
      return { ...state, logs: [...state.logs, message.datos].slice(-maxItems) }
    default:
      return state
  }
}

export function RealtimeProvider({ token, children }: { token: string; children: ReactNode }) {
  const [state, setState] = useState<RealtimeState>(initialState)

  useEffect(() => {
    let socket: WebSocket | null = null
    let retry = 0
    let timer: number | undefined
    let closed = false

    function connect() {
      setState((previous) => ({ ...previous, connection: retry === 0 ? 'conectando' : 'reconectando' }))
      socket = new WebSocket(socketUrl(token))
      socket.onopen = () => {
        retry = 0
        setState((previous) => ({ ...previous, connection: 'conectado' }))
      }
      socket.onmessage = (event) => {
        try {
          const message: unknown = JSON.parse(String(event.data))
          if (isMessage(message)) setState((previous) => reduce(previous, message))
        } catch {
          // Ignore malformed frames; the next metrics tick refreshes the state.
        }
      }
      socket.onclose = () => {
        if (closed) return
        retry += 1
        setState((previous) => ({ ...previous, connection: retry > 6 ? 'desconectado' : 'reconectando' }))
        const delay = Math.min(15_000, 500 * 2 ** Math.min(retry, 5))
        timer = window.setTimeout(connect, delay)
      }
    }

    connect()
    return () => {
      closed = true
      window.clearTimeout(timer)
      socket?.close(1000, 'cierre de sesión')
    }
  }, [token])

  return <RealtimeContext.Provider value={state}>{children}</RealtimeContext.Provider>
}

export function useRealtime() {
  return useContext(RealtimeContext)
}
