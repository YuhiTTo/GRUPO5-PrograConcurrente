// Authentication, analytics and cluster endpoints of the Go API.
import { isObject, readStoredSession, request, storeSession, unexpected } from './http'
import type {
  Benchmark, ClusterStatus, ModelInfo, PredictionSummary, Role, Session, Statistics,
} from '../types/api'

function isRole(value: unknown): value is Role {
  return value === 'analista' || value === 'admin'
}

function isSession(value: unknown): value is Session {
  return isObject(value)
    && typeof value.token === 'string' && value.token.split('.').length === 3
    && typeof value.usuario === 'string'
    && isRole(value.rol)
    && typeof value.expira === 'string' && Number.isFinite(Date.parse(value.expira))
}

/** Returns the stored session while it has not expired. */
export function activeSession(): Session | null {
  const stored = readStoredSession()
  if (!isSession(stored) || Date.parse(stored.expira) <= Date.now()) {
    storeSession(null)
    return null
  }
  return stored
}

export async function signIn(usuario: string, clave: string): Promise<Session> {
  const response = await request('/api/v1/auth/login', {
    method: 'POST', json: { usuario, clave }, auth: false,
  })
  if (!isSession(response)) throw new Error(unexpected)
  storeSession(response)
  return response
}

export function signOut() {
  storeSession(null)
}

function expectObject<T>(value: unknown, key: string): T {
  if (!isObject(value) || !(key in value)) throw new Error(unexpected)
  return value as T
}

export async function listPredictions(limit = 20, signal?: AbortSignal) {
  const body = expectObject<{ predicciones: PredictionSummary[] }>(
    await request(`/api/v1/predicciones?limite=${limit}`, { signal }), 'predicciones',
  )
  return Array.isArray(body.predicciones) ? body.predicciones : []
}

export async function getStatistics(signal?: AbortSignal) {
  return expectObject<Statistics>(await request('/api/v1/estadisticas', { signal }), 'total')
}

export async function getModel(signal?: AbortSignal) {
  return expectObject<ModelInfo>(await request('/api/v1/modelo', { signal }), 'validacion')
}

export async function getBenchmark(signal?: AbortSignal) {
  return expectObject<Benchmark>(await request('/api/v1/entrenamiento/benchmark', { signal }), 'paralelo')
}

export async function getCluster(signal?: AbortSignal) {
  return expectObject<ClusterStatus>(await request('/api/v1/cluster', { signal }), 'coordinador')
}

export async function launchTraining(epocas: number, lote: number) {
  return expectObject<{ trabajo_id: string }>(
    await request('/api/v1/entrenamiento', { method: 'POST', json: { epocas, lote } }), 'trabajo_id',
  )
}
