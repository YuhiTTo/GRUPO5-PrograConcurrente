import { ArrowRight, Cpu, Eye, EyeOff, KeyRound, Radio, ShieldCheck } from 'lucide-react'
import { useRef, useState } from 'react'
import type { FormEvent } from 'react'
import { Brand } from '../components/Brand'
import { errorMessage } from '../services/http'
import { signIn } from '../services/platform'
import type { Session } from '../types/api'

const highlights = [
  { icon: ShieldCheck, title: 'Acceso con JWT', text: 'Tokens firmados con HS256 y roles de analista y administrador.' },
  { icon: Cpu, title: 'Clúster TCP en Go', text: 'Entrenamiento distribuido con un coordinador y varios workers.' },
  { icon: Radio, title: 'Tiempo real', text: 'Las métricas y las predicciones llegan por WebSocket.' },
]

export function LoginPage({ onSignIn, notice }: { onSignIn: (session: Session) => void; notice?: string }) {
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [visible, setVisible] = useState(false)
  const [pending, setPending] = useState(false)
  const [error, setError] = useState('')
  const submitting = useRef(false)

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (submitting.current) return
    if (!username.trim() || !password) {
      setError('Completa el usuario y la contraseña.')
      return
    }
    submitting.current = true
    setPending(true)
    setError('')
    try {
      onSignIn(await signIn(username.trim(), password))
    } catch (cause) {
      setError(errorMessage(cause))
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
          <p className="eyebrow light">OECE · más de 2,7 millones de procedimientos</p>
          <h1>Anticipa qué contrataciones públicas quedarán desiertas o se cancelarán</h1>
          <p>Cuando un procedimiento queda desierto o se cancela, una escuela, un hospital o una obra esperan meses más. SIRCP estima ese riesgo antes de convocar.</p>
        </div>
        <ul className="login-highlights">
          {highlights.map(({ icon: Icon, title, text }) => (
            <li key={title}><span><Icon size={18} aria-hidden="true" /></span><div><strong>{title}</strong><small>{text}</small></div></li>
          ))}
        </ul>
        <p className="login-credit">Programación Concurrente y Distribuida · UPC · Grupo 5</p>
      </section>
      <section className="login-content" aria-labelledby="login-title">
        <div className="login-form-wrap">
          <span className="stat-icon login-key"><KeyRound size={20} aria-hidden="true" /></span>
          <h2 id="login-title">Iniciar sesión</h2>
          <p className="muted">Ingresa con tu cuenta de analista o de administrador.</p>
          {notice && <p className="alert warn" role="status">{notice}</p>}
          <form noValidate onSubmit={submit} className="stack">
            <label htmlFor="username">Usuario</label>
            <input id="username" autoComplete="username" value={username} onChange={(event) => setUsername(event.target.value)} required disabled={pending} autoFocus />
            <label htmlFor="password">Contraseña</label>
            <div className="password-field">
              <input id="password" type={visible ? 'text' : 'password'} autoComplete="current-password" value={password} onChange={(event) => setPassword(event.target.value)} required disabled={pending} />
              <button type="button" className="icon-button" aria-label={visible ? 'Ocultar contraseña' : 'Mostrar contraseña'} onClick={() => setVisible(!visible)}>
                {visible ? <EyeOff size={18} /> : <Eye size={18} />}
              </button>
            </div>
            {error && <p className="alert error" role="alert">{error}</p>}
            <button className="button primary login-submit" disabled={pending}>
              {pending ? 'Verificando…' : 'Ingresar'}
              <ArrowRight size={18} aria-hidden="true" />
            </button>
          </form>
          <p className="login-foot muted">Las credenciales se configuran en el archivo <code>.env</code> del despliegue.</p>
        </div>
      </section>
    </main>
  )
}
