import { RefreshCw } from 'lucide-react'
import { useEffect, useState } from 'react'
import { checkApi, errorMessage } from '../services/predictions'

type Status = { kind: 'checking' | 'online' | 'offline'; detail?: string }

export function ApiStatus() {
  const [attempt, setAttempt] = useState(0)
  const [status, setStatus] = useState<Status>({ kind: 'checking' })

  useEffect(() => {
    const controller = new AbortController()
    async function check() {
      try {
        await checkApi(controller.signal)
        if (!controller.signal.aborted) setStatus({ kind: 'online' })
      } catch (error) {
        if (!controller.signal.aborted) setStatus({ kind: 'offline', detail: errorMessage(error) })
      }
    }
    void check()
    return () => controller.abort()
  }, [attempt])

  const label = { checking: 'Comprobando conexión', online: 'API disponible', offline: 'API no disponible' }[status.kind]

  return (
    <div className="api-status">
      <div role="status">
        <strong className={`api-${status.kind}`}><span aria-hidden="true" />{label}</strong>
        {status.detail && <small>{status.detail}</small>}
      </div>
      <button className="icon-button" type="button" aria-label="Volver a comprobar la API" title="Volver a comprobar la API" disabled={status.kind === 'checking'} onClick={() => {
        setStatus({ kind: 'checking' })
        setAttempt((value) => value + 1)
      }}><RefreshCw size={17} aria-hidden="true" /></button>
    </div>
  )
}
