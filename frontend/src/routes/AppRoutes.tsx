import { useCallback, useEffect, useState } from 'react'
import { Navigate, Route, Routes } from 'react-router'
import { RealtimeProvider } from '../context/realtime'
import { SessionContext } from '../context/session'
import { clearPredictionHistory, usePredictionHistory } from '../hooks/usePredictionHistory'
import { AppLayout } from '../layouts/AppLayout'
import { ClusterPage } from '../pages/ClusterPage'
import { DashboardPage } from '../pages/DashboardPage'
import { FindPredictionPage } from '../pages/FindPredictionPage'
import { LoginPage } from '../pages/LoginPage'
import { NewPredictionPage } from '../pages/NewPredictionPage'
import { TrainingPage } from '../pages/TrainingPage'
import { onUnauthorized } from '../services/http'
import { activeSession, signOut } from '../services/platform'
import type { Session } from '../types/api'

function Workspace({ session, onSignOut }: { session: Session; onSignOut: () => void }) {
  const { record } = usePredictionHistory()
  return (
    <SessionContext.Provider value={session}>
      <RealtimeProvider token={session.token}>
        <Routes>
          <Route element={<AppLayout onSignOut={onSignOut} />}>
            <Route index element={<DashboardPage />} />
            <Route path="predicciones/nueva" element={<NewPredictionPage onResult={record} />} />
            <Route path="predicciones/consulta" element={<FindPredictionPage onResult={record} />} />
            <Route path="entrenamiento" element={<TrainingPage />} />
            <Route path="cluster" element={session.rol === 'admin' ? <ClusterPage /> : <Navigate to="/" replace />} />
            <Route path="*" element={<Navigate to="/" replace />} />
          </Route>
        </Routes>
      </RealtimeProvider>
    </SessionContext.Provider>
  )
}

export function AppRoutes() {
  const [session, setSession] = useState<Session | null>(activeSession)
  const [notice, setNotice] = useState('')

  const logout = useCallback((reason = '') => {
    clearPredictionHistory()
    signOut()
    setNotice(reason)
    setSession(null)
  }, [])

  useEffect(() => {
    onUnauthorized(() => logout('Tu sesión expiró. Vuelve a iniciar sesión.'))
    return () => onUnauthorized(null)
  }, [logout])

  // Sign out automatically when the token expires.
  useEffect(() => {
    if (!session) return
    const remaining = Date.parse(session.expira) - Date.now()
    const timer = window.setTimeout(() => logout('Tu sesión expiró. Vuelve a iniciar sesión.'), Math.max(0, remaining))
    return () => window.clearTimeout(timer)
  }, [session, logout])

  return (
    <Routes>
      <Route path="/inicio-sesion" element={session ? <Navigate to="/" replace /> : <LoginPage notice={notice} onSignIn={(value) => { setNotice(''); setSession(value) }} />} />
      <Route path="*" element={session ? <Workspace session={session} onSignOut={() => logout()} /> : <Navigate to="/inicio-sesion" replace />} />
    </Routes>
  )
}
