import { ArrowRight, Eye, EyeOff, FlaskConical, Info } from 'lucide-react'
import { useRef, useState } from 'react'
import type { FormEvent } from 'react'
import { Brand } from '../components/Brand'
import { signInDemo } from '../services/demoSession'

export function LoginPage({ onSignIn }: { onSignIn: (user: string) => void }) {
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [visible, setVisible] = useState(false)
  const [pending, setPending] = useState(false)
  const [error, setError] = useState('')
  const submitting = useRef(false)

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (submitting.current) return

    if (!username.trim() || !password.trim()) {
      setError('Completa el usuario y la contraseña de demostración.')
      return
    }

    submitting.current = true
    setPending(true)
    setError('')
    try {
      onSignIn(await signInDemo(username, password))
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : 'No se pudo iniciar la sesión.')
    } finally {
      submitting.current = false
      setPending(false)
    }
  }

  return (
    <main className="login">
      <section className="login-identity" aria-label="Sistema Inteligente de Riesgo en Compras Públicas">
        <Brand />
        <div className="login-intro">
          <h1>Analítica predictiva para contrataciones públicas</h1>
          <p>Evalúa el riesgo de desierto o cancelación de un procedimiento de contratación.</p>
        </div>
        <p className="login-credit">Prototipo académico · UPC · Grupo 5</p>
      </section>
      <section className="login-content" aria-labelledby="login-title">
        <div className="login-form-wrap">
          <span className="demo-label"><FlaskConical size={16} aria-hidden="true" /> Acceso de demostración</span>
          <h2 id="login-title">Iniciar sesión</h2>
          <p className="muted">Ingresa con las credenciales de demostración para acceder al panel.</p>
          <form noValidate onSubmit={submit} className="stack">
            <label htmlFor="username">Usuario</label>
            <input id="username" autoComplete="username" value={username} onChange={(event) => setUsername(event.target.value)} required disabled={pending} />
            <label htmlFor="password">Contraseña</label>
            <div className="password-field">
              <input id="password" type={visible ? 'text' : 'password'} autoComplete="off" value={password} onChange={(event) => setPassword(event.target.value)} required disabled={pending} />
              <button type="button" className="icon-button" aria-label={visible ? 'Ocultar contraseña' : 'Mostrar contraseña'} onClick={() => setVisible(!visible)}>
                {visible ? <EyeOff size={19} /> : <Eye size={19} />}
              </button>
            </div>
            {error && <p className="alert error" role="alert">{error}</p>}
            <button className="button primary login-submit" disabled={pending}>
              {pending ? 'Ingresando…' : 'Iniciar sesión'}
              <ArrowRight size={18} aria-hidden="true" />
            </button>
          </form>
          <div className="alert demo-help">
            <Info size={18} aria-hidden="true" />
            <div><strong>Credenciales de demostración</strong><br />Usuario <code>analista</code> · Contraseña <code>sircp-demo</code></div>
          </div>
        </div>
      </section>
    </main>
  )
}
