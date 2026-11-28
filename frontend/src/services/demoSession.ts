const sessionKey = 'sircp.demo.usuario'

export function readDemoUser() {
  return sessionStorage.getItem(sessionKey)
}

export async function signInDemo(username: string, password: string) {
  // La pausa permite mostrar el estado de carga de la experiencia de demostración.
  await new Promise<void>((resolve) => setTimeout(resolve, 350))

  if (username.trim().toLowerCase() !== 'analista' || password !== 'sircp-demo') {
    throw new Error('Usa el usuario y la contraseña de demostración indicados.')
  }

  sessionStorage.setItem(sessionKey, 'analista')
  return 'analista'
}

export function signOutDemo() {
  sessionStorage.removeItem(sessionKey)
}
