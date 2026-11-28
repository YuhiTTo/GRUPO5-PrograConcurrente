import { useState } from 'react'
import { Navigate, Route, Routes } from 'react-router'
import { AppLayout } from '../layouts/AppLayout'
import { LoginPage } from '../pages/LoginPage'
import { PendingPage } from '../pages/PendingPage'
import { readDemoUser, signOutDemo } from '../services/demoSession'

export function AppRoutes() {
  const [user, setUser] = useState(readDemoUser)

  function logout() {
    signOutDemo()
    setUser(null)
  }

  return (
    <Routes>
      <Route path="/inicio-sesion" element={user ? <Navigate to="/" replace /> : <LoginPage onSignIn={setUser} />} />
      <Route element={user ? <AppLayout user={user} onSignOut={logout} /> : <Navigate to="/inicio-sesion" replace />}>
        <Route index element={<h1>Panel de control</h1>} />
        <Route path="predicciones/nueva" element={<h1>Nueva predicción</h1>} />
        <Route path="predicciones/consulta" element={<h1>Consultar predicciones</h1>} />
        <Route path="entrenamiento" element={<PendingPage title="Entrenamiento y resultados" description="Aquí se mostrarán las métricas y resultados del entrenamiento del modelo." />} />
        <Route path="cluster" element={<PendingPage title="Administración del clúster" description="Aquí se podrá consultar el estado del coordinador y de los trabajadores." />} />
      </Route>
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}
