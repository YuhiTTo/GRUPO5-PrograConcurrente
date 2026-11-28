import { useState } from 'react'
import { Navigate, Route, Routes } from 'react-router'
import { clearPredictionHistory, usePredictionHistory } from '../hooks/usePredictionHistory'
import { DashboardPage } from '../pages/DashboardPage'
import { FindPredictionPage } from '../pages/FindPredictionPage'
import { NewPredictionPage } from '../pages/NewPredictionPage'
import { AppLayout } from '../layouts/AppLayout'
import { LoginPage } from '../pages/LoginPage'
import { PendingPage } from '../pages/PendingPage'
import { readDemoUser, signOutDemo } from '../services/demoSession'

function WorkspaceRoutes({ user, onSignOut }: { user: string; onSignOut: () => void }) {
  const { history, record } = usePredictionHistory()
  return (
    <Routes>
      <Route element={<AppLayout user={user} onSignOut={onSignOut} />}>
        <Route index element={<DashboardPage history={history} />} />
        <Route path="predicciones/nueva" element={<NewPredictionPage onResult={record} />} />
        <Route path="predicciones/consulta" element={<FindPredictionPage onResult={record} />} />
        <Route path="entrenamiento" element={<PendingPage title="Entrenamiento y resultados" description="Aquí se mostrarán las métricas y resultados del entrenamiento del modelo." />} />
        <Route path="cluster" element={<PendingPage title="Administración del clúster" description="Aquí se podrá consultar el estado del coordinador y de los trabajadores." />} />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Route>
    </Routes>
  )
}

export function AppRoutes() {
  const [user, setUser] = useState(readDemoUser)

  function logout() {
    clearPredictionHistory()
    signOutDemo()
    setUser(null)
  }

  return (
    <Routes>
      <Route path="/inicio-sesion" element={user ? <Navigate to="/" replace /> : <LoginPage onSignIn={setUser} />} />
      <Route path="*" element={user ? <WorkspaceRoutes user={user} onSignOut={logout} /> : <Navigate to="/inicio-sesion" replace />} />
    </Routes>
  )
}
