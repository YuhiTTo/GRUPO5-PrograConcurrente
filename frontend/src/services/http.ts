// Shared HTTP client: base URL, bearer token, timeouts and error messages.

export const baseUrl = (import.meta.env.VITE_API_BASE_URL ?? '').trim().replace(/\/+$/, '')
export const unexpected = 'La API devolvió una respuesta inesperada.'

const tokenKey = 'sircp.sesion'
let unauthorizedHandler: (() => void) | null = null

export class ApiError extends Error {
  readonly status: number
  constructor(message: string, status: number) {
    super(message)
    this.status = status
  }
}

export function isObject(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

export function errorMessage(error: unknown) {
  return error instanceof Error ? error.message : unexpected
}

export function readStoredSession(): unknown {
  try {
    return JSON.parse(sessionStorage.getItem(tokenKey) ?? 'null')
  } catch {
    return null
  }
}

export function storeSession(session: unknown) {
  if (session === null) sessionStorage.removeItem(tokenKey)
  else sessionStorage.setItem(tokenKey, JSON.stringify(session))
}

export function currentToken(): string | null {
  const session = readStoredSession()
  return isObject(session) && typeof session.token === 'string' ? session.token : null
}

/** Registers the callback that runs when the API rejects the session (HTTP 401). */
export function onUnauthorized(handler: (() => void) | null) {
  unauthorizedHandler = handler
}

interface RequestOptions extends RequestInit {
  auth?: boolean
  json?: unknown
}

export async function request(path: string, options: RequestOptions = {}): Promise<unknown> {
  const { auth = true, json, ...init } = options
  const timeout = AbortSignal.timeout(12_000)
  const signal = init.signal ? AbortSignal.any([init.signal, timeout]) : timeout
  const headers: Record<string, string> = { Accept: 'application/json' }
  if (json !== undefined) headers['Content-Type'] = 'application/json'
  const token = auth ? currentToken() : null
  if (token) headers.Authorization = `Bearer ${token}`

  let response: Response
  try {
    response = await fetch(`${baseUrl}${path}`, {
      ...init,
      body: json !== undefined ? JSON.stringify(json) : init.body,
      signal,
      headers: { ...headers, ...(init.headers as Record<string, string> | undefined) },
      cache: 'no-store',
    })
  } catch (error) {
    if (error instanceof DOMException && error.name === 'TimeoutError') {
      throw new Error('La API tardó demasiado en responder.', { cause: error })
    }
    if (error instanceof DOMException && error.name === 'AbortError') throw error
    throw new Error('No se pudo conectar con la API. Comprueba que esté en ejecución.', { cause: error })
  }

  const body: unknown = await response.json().catch(() => undefined)
  if (response.ok) {
    if (body === undefined) throw new Error(unexpected)
    return body
  }

  const detail = isObject(body) && typeof body.error === 'string' ? body.error.trim() : ''
  switch (response.status) {
    case 400: throw new ApiError(detail || 'Revisa el formato de los datos enviados.', 400)
    case 401:
      if (auth && token) unauthorizedHandler?.()
      throw new ApiError(detail || 'Tu sesión expiró. Vuelve a iniciar sesión.', 401)
    case 403: throw new ApiError(detail || 'Tu rol no tiene permiso para esta acción.', 403)
    case 404: throw new ApiError(detail || 'No se encontró el recurso solicitado.', 404)
    case 409: throw new ApiError(detail || 'La operación entra en conflicto con otra en curso.', 409)
    case 429: throw new ApiError(detail || 'Demasiados intentos. Espera un minuto e inténtalo de nuevo.', 429)
    case 503: throw new ApiError(detail || 'El servicio no está disponible en este momento.', 503)
    case 500:
      if (body === undefined) throw new ApiError('No se pudo conectar con la API. Comprueba que esté en ejecución.', 500)
      throw new ApiError('La API encontró un error interno.', 500)
    case 502:
    case 504: throw new ApiError('No se pudo obtener una respuesta de la API.', response.status)
    default: throw new ApiError(`La API devolvió un error HTTP ${response.status}.`, response.status)
  }
}
