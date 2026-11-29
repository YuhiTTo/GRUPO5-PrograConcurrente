// Authenticated session shared by the workspace.
import { createContext, useContext } from 'react'
import type { Session } from '../types/api'

export const SessionContext = createContext<Session | null>(null)

export function useSession(): Session {
  const session = useContext(SessionContext)
  if (!session) throw new Error('useSession requires an authenticated workspace')
  return session
}

export const roleLabels = { analista: 'Analista', admin: 'Administrador' } as const
