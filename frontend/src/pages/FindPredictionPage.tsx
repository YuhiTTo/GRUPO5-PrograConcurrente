import { FileSearch, FileText, Search } from 'lucide-react'
import { useRef, useState } from 'react'
import type { FormEvent } from 'react'
import { useSearchParams } from 'react-router'
import { PageHeading } from '../components/Cards'
import { PredictionResult } from '../components/PredictionResult'
import { errorMessage, findPrediction } from '../services/predictions'
import { objectIdPattern, predictionFields } from '../types/prediction'
import type { PredictionInput, PredictionResult as Result, SavedPrediction } from '../types/prediction'

const dateFormat = new Intl.DateTimeFormat('es-PE', { dateStyle: 'medium', timeStyle: 'short', timeZone: 'America/Lima' })

export function FindPredictionPage({ onResult }: { onResult: (result: Result) => void }) {
  const [params] = useSearchParams()
  return <SearchForm key={params.get('id') ?? ''} initialId={params.get('id') ?? ''} onResult={onResult} />
}

function SearchForm({ initialId, onResult }: { initialId: string; onResult: (result: Result) => void }) {
  const [id, setId] = useState(initialId)
  const [saved, setSaved] = useState<SavedPrediction | null>(null)
  const [pending, setPending] = useState(false)
  const [error, setError] = useState('')
  const submitting = useRef(false)
  const idField = useRef<HTMLInputElement>(null)

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (submitting.current) return

    const value = id.trim()
    setSaved(null)
    if (!objectIdPattern.test(value)) {
      setError('Ingresa un ID de 24 caracteres hexadecimales, del 0 al 9 o de la A a la F.')
      idField.current?.focus()
      return
    }

    submitting.current = true
    setPending(true)
    setError('')
    try {
      const prediction = await findPrediction(value)
      setSaved(prediction)
      onResult(prediction.result)
    } catch (cause) {
      setError(errorMessage(cause))
    } finally {
      submitting.current = false
      setPending(false)
    }
  }

  return (
    <>
      <PageHeading eyebrow="MongoDB" title="Consultar predicciones" description="Recupera una evaluación guardada mediante su identificador. También puedes abrirla desde el panel de control." />
      <section className="card search-card" aria-labelledby="search-title">
        <div className="section-heading">
          <span className="metric-icon"><FileSearch size={20} aria-hidden="true" /></span>
          <h2 id="search-title">Buscar por identificador</h2>
        </div>
        <form onSubmit={submit} aria-busy={pending}>
          <div className="search-controls">
            <label className="field">ID de predicción
              <input ref={idField} value={id} onChange={(event) => setId(event.target.value)} autoComplete="off" spellCheck={false} placeholder="Ej. 6b0298af4e67977777dc8cbe" disabled={pending} />
            </label>
            <button className="button primary" disabled={pending}><Search size={16} aria-hidden="true" />{pending ? 'Buscando…' : 'Buscar predicción'}</button>
          </div>
          {error && <p className="alert error form-error" role="alert">{error}</p>}
        </form>
      </section>
      {saved && (
        <div className="evaluation-grid lookup-grid">
          <section className="card" aria-labelledby="saved-title">
            <div className="section-heading">
              <span className="metric-icon"><FileText size={20} aria-hidden="true" /></span>
              <div><h2 id="saved-title">Contratación registrada</h2><p className="muted card-subtitle">Evaluada el {dateFormat.format(new Date(saved.date))} (Lima)</p></div>
            </div>
            <dl className="details-list">
              {(Object.keys(predictionFields) as (keyof PredictionInput)[]).map((key) => (
                <div key={key} className={key === 'titulo' || key === 'descripcion' ? 'full-width' : ''}>
                  <dt>{predictionFields[key]}</dt><dd>{saved.input[key] || 'Sin información'}</dd>
                </div>
              ))}
            </dl>
          </section>
          <PredictionResult result={saved.result} />
        </div>
      )}
    </>
  )
}
