import {
  Activity, ClipboardList, GraduationCap, Landmark, LayoutDashboard, LogOut, Menu, Moon, Search, Server, Sun, X,
} from 'lucide-react'
import { useState } from 'react'
import { NavLink, Outlet } from 'react-router'
import { Brand } from '../components/Brand'
import { StatusPill } from '../components/Status'
import type { Tone } from '../components/Status'
import { roleLabels, useSession } from '../context/session'
import { useRealtime } from '../context/realtime'
import type { ConnectionState } from '../context/realtime'
import { useTheme } from '../hooks/useTheme'

const work = [
  { to: '/', label: 'Panel de control', icon: LayoutDashboard },
  { to: '/predicciones/nueva', label: 'Nueva predicción', icon: ClipboardList },
  { to: '/predicciones/consulta', label: 'Consultar predicciones', icon: Search },
  { to: '/entrenamiento', label: 'Entrenamiento y resultados', icon: Activity },
]

const admin = [{ to: '/cluster', label: 'Administración del clúster', icon: Server }]

const connectionTone: Record<ConnectionState, Tone> = {
  conectando: 'info', conectado: 'ok', reconectando: 'warn', desconectado: 'danger',
}
const connectionLabel: Record<ConnectionState, string> = {
  conectando: 'Conectando', conectado: 'Tiempo real activo', reconectando: 'Reconectando', desconectado: 'Sin tiempo real',
}

export function AppLayout({ onSignOut }: { onSignOut: () => void }) {
  const [expanded, setExpanded] = useState(false)
  const session = useSession()
  const { connection } = useRealtime()
  const { theme, toggle } = useTheme()
  const close = () => setExpanded(false)

  return (
    <div className="app">
      <a href="#contenido" className="skip-link">Saltar al contenido</a>
      <aside id="navigation" className={expanded ? 'sidebar expanded' : 'sidebar'}>
        <Brand />
        <nav aria-label="Navegación principal">
          <div className="nav-group">
            <p>Análisis</p>
            {work.map(({ to, label, icon: Icon }) => (
              <NavLink end={to === '/'} key={to} to={to} onClick={close}><Icon size={18} aria-hidden="true" />{label}</NavLink>
            ))}
          </div>
          {session.rol === 'admin' && (
            <div className="nav-group">
              <p>Administración</p>
              {admin.map(({ to, label, icon: Icon }) => (
                <NavLink key={to} to={to} onClick={close}><Icon size={18} aria-hidden="true" />{label}</NavLink>
              ))}
            </div>
          )}
        </nav>
        <div className="sidebar-footer">
          <span className="sidebar-footer-icon"><GraduationCap size={18} aria-hidden="true" /></span>
          <span><strong>CC65 · UPC</strong><small>Grupo 5 · Caso 4: compras públicas</small></span>
        </div>
      </aside>
      {expanded && <button type="button" className="scrim" aria-label="Cerrar menú" onClick={close} />}
      <div className="app-body">
        <header className="topbar">
          <button type="button" className="icon-button mobile-menu" aria-label={expanded ? 'Cerrar menú' : 'Abrir menú'} aria-expanded={expanded} aria-controls="navigation" onClick={() => setExpanded(!expanded)}>
            {expanded ? <X size={18} aria-hidden="true" /> : <Menu size={18} aria-hidden="true" />}
          </button>
          <span className="topbar-title"><Landmark size={16} aria-hidden="true" />Sistema Inteligente de Riesgo en Compras Públicas</span>
          <div className="topbar-actions">
            <StatusPill tone={connectionTone[connection]} label={connectionLabel[connection]} spin={connection === 'conectando' || connection === 'reconectando'} />
            <button type="button" className="icon-button" onClick={toggle} aria-label={theme === 'dark' ? 'Usar tema claro' : 'Usar tema oscuro'} title={theme === 'dark' ? 'Tema claro' : 'Tema oscuro'}>
              {theme === 'dark' ? <Sun size={18} aria-hidden="true" /> : <Moon size={18} aria-hidden="true" />}
            </button>
            <div className="account">
              <span className="avatar" aria-hidden="true">{session.usuario.charAt(0).toUpperCase()}</span>
              <div className="account-name"><strong>{session.usuario}</strong><small>{roleLabels[session.rol]}</small></div>
              <button type="button" className="icon-button" title="Cerrar sesión" aria-label="Cerrar sesión" onClick={onSignOut}><LogOut size={18} aria-hidden="true" /></button>
            </div>
          </div>
        </header>
        <main className="workspace" id="contenido" tabIndex={-1}><Outlet /></main>
      </div>
    </div>
  )
}
