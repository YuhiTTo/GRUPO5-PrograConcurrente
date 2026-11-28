import { Plug } from 'lucide-react'

export function PendingPage({ title, description }: { title: string; description: string }) {
  return (
    <>
      <h1>{title}</h1>
      <section className="card empty">
        <Plug size={29} aria-hidden="true" />
        <h2>Pendiente de integración</h2>
        <p className="muted">{description}</p>
      </section>
    </>
  )
}
