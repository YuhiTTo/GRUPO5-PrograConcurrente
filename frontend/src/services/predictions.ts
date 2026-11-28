import { objectIdPattern, predictionFields } from '../types/prediction'
import type { PredictionInput, PredictionResult, SavedPrediction } from '../types/prediction'

const baseUrl = (import.meta.env.VITE_API_BASE_URL ?? '').trim().replace(/\/+$/, '')
const endpoint = '/api/v1/predicciones'
const unexpected = 'La API devolvió una respuesta inesperada.'

function isObject(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function isProportion(value: unknown): value is number {
  return typeof value === 'number' && value >= 0 && value <= 1
}

export function isPredictionResult(value: unknown): value is PredictionResult {
  return isObject(value)
    && typeof value.id === 'string' && objectIdPattern.test(value.id)
    && typeof value.ocid === 'string'
    && isProportion(value.probabilidad)
    && (value.clase_predicha === 0 || value.clase_predicha === 1)
    && isProportion(value.umbral)
    && typeof value.interpretacion === 'string'
    && typeof value.modelo === 'string'
}

function isPredictionInput(value: unknown): value is PredictionInput {
  return isObject(value) && Object.keys(predictionFields).every((key) => typeof value[key] === 'string')
}

export function errorMessage(error: unknown) {
  return error instanceof Error ? error.message : unexpected
}

async function request(path: string, init?: RequestInit): Promise<unknown> {
  const timeout = AbortSignal.timeout(12_000)
  const signal = init?.signal ? AbortSignal.any([init.signal, timeout]) : timeout
  let response: Response
  try {
    response = await fetch(`${baseUrl}${path}`, {
      ...init,
      signal,
      headers: { Accept: 'application/json', ...init?.headers },
      cache: 'no-store',
    })
  } catch (error) {
    if (error instanceof DOMException && error.name === 'TimeoutError') {
      throw new Error('La API tardó demasiado en responder.', { cause: error })
    }
    throw new Error('No se pudo conectar con la API. Comprueba que esté en ejecución.', { cause: error })
  }

  const body: unknown = await response.json().catch(() => undefined)
  if (response.ok) {
    if (body === undefined) throw new Error(unexpected)
    return body
  }

  const detail = isObject(body) && typeof body.error === 'string' && body.error.trim()
  switch (response.status) {
    case 400: throw new Error(detail || 'Revisa el formato de los datos enviados.')
    case 404: throw new Error(detail || 'No se encontró el recurso solicitado.')
    case 503: throw new Error(detail || 'La API no está disponible en este momento.')
    case 500:
      if (body === undefined) throw new Error('No se pudo conectar con la API. Comprueba que esté en ejecución.')
      throw new Error('La API encontró un error interno.')
    case 502:
    case 504: throw new Error('No se pudo obtener una respuesta de la API.')
    default: throw new Error(`La API devolvió un error HTTP ${response.status}.`)
  }
}

export async function checkApi(signal: AbortSignal) {
  const response = await request('/health', { signal })
  if (!isObject(response) || response.estado !== 'ok' || typeof response.servicio !== 'string') {
    throw new Error(unexpected)
  }
}

export async function createPrediction(input: PredictionInput) {
  const response = await request(endpoint, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
  if (!isPredictionResult(response)) throw new Error(unexpected)
  return response
}

export async function findPrediction(id: string): Promise<SavedPrediction> {
  const response = await request(`${endpoint}/${encodeURIComponent(id)}`)
  if (!isObject(response) || !isObject(response.prediccion)) throw new Error(unexpected)

  const document = response.prediccion
  const result = { ...document, id: response.id }
  if (!isPredictionInput(document) || !isPredictionResult(result)
      || result.id.toLowerCase() !== id.toLowerCase()
      || typeof document.fecha_consulta !== 'string' || !Number.isFinite(Date.parse(document.fecha_consulta))) {
    throw new Error(unexpected)
  }

  return {
    input: document,
    result: {
      id: result.id,
      ocid: result.ocid,
      probabilidad: result.probabilidad,
      clase_predicha: result.clase_predicha,
      umbral: result.umbral,
      interpretacion: result.interpretacion,
      modelo: result.modelo,
    },
    date: document.fecha_consulta,
  }
}
