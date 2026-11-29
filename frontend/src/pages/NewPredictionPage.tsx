import { ArrowRight, ClipboardList, Gauge, RotateCcw, Sparkles } from 'lucide-react'
import { useRef, useState } from 'react'
import type { FormEvent } from 'react'
import { Link } from 'react-router'
import { PageHeading } from '../components/Cards'
import { PredictionResult } from '../components/PredictionResult'
import { createPrediction, errorMessage } from '../services/predictions'
import { predictionFields } from '../types/prediction'
import type { PredictionInput, PredictionResult as Result } from '../types/prediction'

const methods = [
  ['open', 'Abierto'],
  ['selective', 'Selectivo'],
  ['limited', 'Limitado'],
  ['direct', 'Directo'],
]

const categories = [
  ['goods', 'Bienes'],
  ['services', 'Servicios'],
  ['works', 'Obras'],
]

const samples: PredictionInput[] = [
  {
    ocid: 'ocds-dgv273-demo-obra', metodo: 'open', categoria: 'works', fecha_publicacion: '2025-03-14',
    buyer_id: 'PE-RUC-20131370998', metodo_detalle: 'Licitación Pública',
    titulo: 'Mejoramiento del servicio educativo en la I.E. N.° 30001', descripcion: 'Ejecución de la obra de infraestructura educativa con aulas, servicios higiénicos y cerco perimétrico.',
  },
  {
    ocid: 'ocds-dgv273-demo-bien', metodo: 'selective', categoria: 'goods', fecha_publicacion: '2025-06-02',
    buyer_id: 'PE-RUC-20100030595', metodo_detalle: 'Adjudicación Simplificada',
    titulo: 'Adquisición de medicamentos para el hospital regional', descripcion: 'Suministro de medicamentos e insumos médicos para el primer semestre.',
  },
]

const minDate = '2004-01-01'
const maxDate = '2026-12-31'

function validDate(date: string) {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(date) || date < minDate || date > maxDate) return false
  const timestamp = Date.parse(date)
  return Number.isFinite(timestamp) && new Date(timestamp).toISOString().startsWith(date)
}

export function NewPredictionPage({ onResult }: { onResult: (result: Result) => void }) {
  const [result, setResult] = useState<Result | null>(null)
  const [pending, setPending] = useState(false)
  const [error, setError] = useState('')
  const submitting = useRef(false)
  const dateField = useRef<HTMLInputElement>(null)
  const form = useRef<HTMLFormElement>(null)
  const sampleIndex = useRef(0)

  function fillSample() {
    const sample = samples[sampleIndex.current % samples.length]
    sampleIndex.current += 1
    for (const [key, value] of Object.entries(sample)) {
      const field = form.current?.elements.namedItem(key)
      if (field instanceof HTMLInputElement || field instanceof HTMLTextAreaElement || field instanceof HTMLSelectElement) field.value = value
    }
    setError('')
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (submitting.current) return

    const values = new FormData(event.currentTarget)
    const input: PredictionInput = {
      ocid: String(values.get('ocid')).trim(),
      metodo: String(values.get('metodo')).trim(),
      categoria: String(values.get('categoria')).trim(),
      fecha_publicacion: String(values.get('fecha_publicacion')),
      buyer_id: String(values.get('buyer_id')).trim(),
      metodo_detalle: String(values.get('metodo_detalle')).trim(),
      titulo: String(values.get('titulo')).trim(),
      descripcion: String(values.get('descripcion')).trim(),
    }

    if (!validDate(input.fecha_publicacion)) {
      setError('Ingresa una fecha de publicación válida entre 2004 y 2026.')
      dateField.current?.focus()
      return
    }

    submitting.current = true
    setPending(true)
    setError('')
    setResult(null)
    try {
      const prediction = await createPrediction(input)
      setResult(prediction)
      onResult(prediction)
    } catch (cause) {
      setError(errorMessage(cause))
    } finally {
      submitting.current = false
      setPending(false)
    }
  }

  return (
    <>
      <PageHeading
        eyebrow="Simulación"
        title="Nueva predicción"
        description="Ingresa los datos de un procedimiento antes de convocarlo y estima su riesgo de quedar desierto o cancelarse."
        actions={<button type="button" className="button secondary" onClick={fillSample}><Sparkles size={17} aria-hidden="true" />Cargar ejemplo</button>}
      />
      <div className="evaluation-grid">
        <section className="card" aria-labelledby="input-title">
          <div className="section-heading">
            <span className="metric-icon blue-icon"><ClipboardList size={21} aria-hidden="true" /></span>
            <div><h2 id="input-title">Datos de la contratación</h2><p className="muted">La fecha de publicación es obligatoria.</p></div>
          </div>
          <form ref={form} noValidate onSubmit={submit} onReset={() => { setResult(null); setError('') }} aria-busy={pending}>
            <fieldset className="form-grid" disabled={pending} aria-label="Datos de la contratación">
              <label className="field">{predictionFields.ocid}<input name="ocid" placeholder="Ej. ocds-demo-001" /></label>
              <label className="field">{predictionFields.fecha_publicacion}
                <input ref={dateField} name="fecha_publicacion" type="date" min={minDate} max={maxDate} required aria-describedby="date-hint" />
                <small id="date-hint">Años admitidos por el modelo: 2004–2026.</small>
              </label>
              <label className="field">{predictionFields.metodo}
                <select name="metodo" defaultValue="">
                  <option value="">Sin especificar</option>
                  {methods.map(([code, label]) => <option value={code} key={code}>{label}</option>)}
                </select>
              </label>
              <label className="field">{predictionFields.categoria}
                <select name="categoria" defaultValue="">
                  <option value="">Sin especificar</option>
                  {categories.map(([code, label]) => <option value={code} key={code}>{label}</option>)}
                </select>
              </label>
              <label className="field">{predictionFields.buyer_id}<input name="buyer_id" placeholder="Ej. ENTIDAD-DEMO" /></label>
              <label className="field">{predictionFields.metodo_detalle}<input name="metodo_detalle" placeholder="Ej. Licitación Pública" /></label>
              <label className="field full-width">{predictionFields.titulo}<input name="titulo" placeholder="Ej. Adquisición de equipos informáticos" /></label>
              <label className="field full-width">{predictionFields.descripcion}<textarea name="descripcion" placeholder="Describe el objeto de la contratación" rows={3} /></label>
            </fieldset>
            {error && <p className="alert error form-error" role="alert">{error}</p>}
            <div className="form-actions">
              <button className="button secondary" type="reset" disabled={pending}><RotateCcw size={17} aria-hidden="true" />Limpiar</button>
              <button className="button primary" disabled={pending}><Gauge size={19} aria-hidden="true" />{pending ? 'Evaluando…' : 'Evaluar riesgo'}</button>
            </div>
          </form>
        </section>
        <div className="evaluation-side">
          {result ? (
            <>
              <PredictionResult result={result} />
              <Link className="text-link result-link" to={`/predicciones/consulta?id=${result.id}`}>Consultar ficha guardada <ArrowRight size={16} aria-hidden="true" /></Link>
            </>
          ) : (
            <section className="card empty result-empty" aria-live="polite">
              <span className="metric-icon blue-icon"><Gauge size={25} aria-hidden="true" /></span>
              <h2>{pending ? 'Evaluación en curso' : 'Resultado de la evaluación'}</h2>
              <p className="muted">{pending ? 'Esperando la respuesta de la API.' : 'Aquí aparecerán la probabilidad de riesgo y la clasificación cuando envíes el formulario.'}</p>
            </section>
          )}
        </div>
      </div>
    </>
  )
}
