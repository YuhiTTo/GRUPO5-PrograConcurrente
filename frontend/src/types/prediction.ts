export interface PredictionInput {
  ocid: string
  metodo: string
  categoria: string
  fecha_publicacion: string
  buyer_id: string
  metodo_detalle: string
  titulo: string
  descripcion: string
}

export interface PredictionResult {
  id: string
  ocid: string
  probabilidad: number
  clase_predicha: 0 | 1
  umbral: number
  interpretacion: string
  modelo: string
}

export interface SavedPrediction {
  input: PredictionInput
  result: PredictionResult
  date: string
}

export const objectIdPattern = /^[a-f0-9]{24}$/i

export const riskLabels = {
  0: 'Menor riesgo',
  1: 'Mayor riesgo',
} as const

export const predictionFields = {
  ocid: 'Código OCID',
  metodo: 'Método de contratación',
  categoria: 'Categoría',
  fecha_publicacion: 'Fecha de publicación',
  buyer_id: 'ID de la entidad compradora',
  metodo_detalle: 'Detalle del método',
  titulo: 'Título del procedimiento',
  descripcion: 'Descripción',
} satisfies Record<keyof PredictionInput, string>

export const percent = new Intl.NumberFormat('es-PE', {
  style: 'percent',
  maximumFractionDigits: 2,
})
