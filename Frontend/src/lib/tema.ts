import { useEffect, useSyncExternalStore } from 'react'

/** Lo que elige la persona: claro, oscuro, o lo que diga su equipo (el modo del sistema operativo). */
export type Tema = 'claro' | 'oscuro' | 'sistema'

const CLAVE = 'distribuidora.tema'
const CONSULTA_OSCURO = '(prefers-color-scheme: dark)'

const leer = (): Tema => {
  try {
    const t = localStorage.getItem(CLAVE)
    return t === 'oscuro' || t === 'sistema' ? t : 'claro'
  } catch {
    return 'claro'
  }
}

let actual: Tema = typeof window === 'undefined' ? 'claro' : leer()
const escuchas = new Set<() => void>()

/** Pone en <html> el tema que de verdad se ve (`data-tema="oscuro"`): de ahí cuelgan los colores (theme.css). */
function aplicar() {
  if (typeof document === 'undefined') return
  const oscuro = actual === 'oscuro' || (actual === 'sistema' && window.matchMedia(CONSULTA_OSCURO).matches)
  document.documentElement.dataset.tema = oscuro ? 'oscuro' : 'claro'
}

/** Se llama una vez al arrancar (main.tsx), antes de pintar: así no se ve un destello blanco en el modo oscuro. */
export function iniciarTema() {
  aplicar()
  // Con "Sistema", el panel sigue al equipo si cambia de modo (de día a noche) sin recargar.
  window.matchMedia(CONSULTA_OSCURO).addEventListener('change', () => {
    if (actual === 'sistema') aplicar()
  })
}

export function cambiarTema(tema: Tema) {
  actual = tema
  try {
    localStorage.setItem(CLAVE, tema)
  } catch {
    // Modo privado: rige en esta sesión, solo no se recuerda.
  }
  aplicar()
  escuchas.forEach((e) => e())
}

/** El tema elegido y cómo cambiarlo. Es uno solo para todo el panel (se recuerda en este navegador). */
export function useTema(): [Tema, (tema: Tema) => void] {
  const tema = useSyncExternalStore(
    (e) => {
      escuchas.add(e)
      return () => escuchas.delete(e)
    },
    () => actual,
  )
  // Por si el panel se montó antes de iniciarTema (pruebas, recargas en caliente).
  useEffect(aplicar, [])
  return [tema, cambiarTema]
}
