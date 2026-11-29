import { isObject, request, unexpected } from './http'
import { objectIdPattern, predictionFields } from '../types/prediction'
import type { PredictionInput, PredictionResult, SavedPrediction } from '../types/prediction'
import type { Health } from '../types/api'

export { errorMessage } from './http'

const endpoint = '/api/v1/predicciones'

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

export async function checkApi(signal: AbortSignal): Promise<Health> {
  const response = await request('/health', { signal, auth: false })
  if (!isObject(response) || response.estado !== 'ok' || typeof response.servicio !== 'string') {
    throw new Error(unexpected)
  }
  return response as unknown as Health
}

export async function createPrediction(input: PredictionInput) {
  const response = await request(endpoint, { method: 'POST', json: input })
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
