import { useEffect, useState } from 'react'
import { isPredictionResult } from '../services/predictions'
import type { PredictionResult } from '../types/prediction'

const key = 'sircp.demo.evaluaciones'

function readHistory(): PredictionResult[] {
  try {
    const raw: unknown = JSON.parse(sessionStorage.getItem(key) ?? '[]')
    return Array.isArray(raw) ? raw.filter(isPredictionResult) : []
  } catch {
    return []
  }
}

export function clearPredictionHistory() {
  sessionStorage.removeItem(key)
}

export function usePredictionHistory() {
  const [history, setHistory] = useState(readHistory)

  useEffect(() => {
    try {
      sessionStorage.setItem(key, JSON.stringify(history))
    } catch {
      // El historial sigue disponible en memoria si el navegador agotó la cuota.
    }
  }, [history])

  function record(result: PredictionResult) {
    setHistory((previous) => [
      result,
      ...previous.filter((entry) => entry.id.toLowerCase() !== result.id.toLowerCase()),
    ])
  }

  return { history, record }
}
