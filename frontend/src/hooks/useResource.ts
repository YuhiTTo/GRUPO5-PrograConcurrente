import { useEffect, useRef, useState } from 'react'
import { errorMessage } from '../services/http'

export interface Resource<T> {
  data: T | null
  error: string
  loading: boolean
  reload: () => void
}

/** Loads a value from the API, optionally refreshing it every `intervalMs`. */
export function useResource<T>(load: (signal: AbortSignal) => Promise<T>, intervalMs = 0, deps: unknown[] = []): Resource<T> {
  const [data, setData] = useState<T | null>(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const [attempt, setAttempt] = useState(0)
  const loader = useRef(load)
  const depsKey = JSON.stringify(deps)

  useEffect(() => {
    loader.current = load
  })

  useEffect(() => {
    const controller = new AbortController()
    let timer: number | undefined

    async function run() {
      try {
        const value = await loader.current(controller.signal)
        if (controller.signal.aborted) return
        setData(value)
        setError('')
      } catch (cause) {
        if (controller.signal.aborted) return
        setError(errorMessage(cause))
      } finally {
        if (!controller.signal.aborted) {
          setLoading(false)
          if (intervalMs > 0) timer = window.setTimeout(run, intervalMs)
        }
      }
    }

    void run()
    return () => {
      controller.abort()
      window.clearTimeout(timer)
    }
  }, [depsKey, intervalMs, attempt])

  return { data, error, loading, reload: () => { setLoading(true); setAttempt((value) => value + 1) } }
}
