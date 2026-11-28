import { Activity, ClipboardList, LayoutDashboard, LogOut, Menu, Search, Server, X } from 'lucide-react'
import { useState } from 'react'
import { NavLink, Outlet } from 'react-router'
import { Brand } from '../components/Brand'

const links = [
  { to: '/', label: 'Panel de control', icon: LayoutDashboard },
  { to: '/predicciones/nueva', label: 'Nueva predicción', icon: ClipboardList },
  { to: '/predicciones/consulta', label: 'Consultar predicciones', icon: Search },
]

const integrationLinks = [
  { to: '/entrenamiento', label: 'Entrenamiento', icon: Activity },
  { to: '/cluster', label: 'Administración del clúster', icon: Server },
]

export function AppLayout({ user, onSignOut }: { user: string; onSignOut: () => void }) {
  const [expanded, setExpanded] = useState(false)

  return (
    <div className="app">
      <a href="#contenido" className="skip-link">Saltar al contenido</a>
      <aside id="navigation" className={expanded ? 'sidebar expanded' : 'sidebar'}>
        <Brand />
        <nav aria-label="Navegación principal">
          <div className="nav-group">
            <p>Área de trabajo</p>
            {links.map(({ to, label, icon: Icon }) => (
              <NavLink end key={to} to={to} onClick={() => setExpanded(false)}><Icon size={19} aria-hidden="true" />{label}</NavLink>
            ))}
          </div>
          <div className="nav-group">
            <p>Integraciones pendientes</p>
            {integrationLinks.map(({ to, label, icon: Icon }) => (
              <NavLink key={to} to={to} onClick={() => setExpanded(false)}><Icon size={19} aria-hidden="true" />{label}</NavLink>
            ))}
          </div>
        </nav>
        <div className="sidebar-footer">Prototipo académico<br /><small>UPC · Grupo 5</small></div>
      </aside>
      <div className="app-body">
        <header className="topbar">
          <button type="button" className="icon-button mobile-menu" aria-label={expanded ? 'Cerrar menú' : 'Abrir menú'} aria-expanded={expanded} aria-controls="navigation" onClick={() => setExpanded(!expanded)}>
            {expanded ? <X size={22} /> : <Menu size={22} />}
          </button>
          <span className="topbar-title">Sistema Inteligente de Riesgo en Compras Públicas</span>
          <div className="account">
            <span className="avatar" aria-hidden="true">{user.charAt(0).toUpperCase()}</span>
            <div className="account-name"><strong>{user}</strong><small>Sesión de demostración</small></div>
            <button type="button" className="icon-button sign-out" title="Cerrar sesión" aria-label="Cerrar sesión" onClick={onSignOut}><LogOut size={19} aria-hidden="true" /></button>
          </div>
        </header>
        <main className="workspace" id="contenido" tabIndex={-1}><Outlet /></main>
      </div>
    </div>
  )
}
