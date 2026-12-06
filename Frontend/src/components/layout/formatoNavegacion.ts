import { useCallback, useEffect, useState } from 'react'

/** Cómo se navega: el menú lateral, la barra fija de abajo o la barra de arriba. */
export type FormatoNavegacion = 'lateral' | 'barra' | 'superior'

/** Ancho de celular: ahí la navegación es siempre la barra de módulos de abajo, como en la app. */
const CONSULTA_CELULAR = '(max-width: 767px)'

const esCelular = () => typeof window !== 'undefined' && window.matchMedia(CONSULTA_CELULAR).matches

/** Si la pantalla tiene ancho de celular; cambia al girar el teléfono o achicar la ventana. */
export function useEsCelular() {
  const [celular, setCelular] = useState(esCelular)
  useEffect(() => {
    const consulta = window.matchMedia(CONSULTA_CELULAR)
    const alCambiar = () => setCelular(consulta.matches)
    consulta.addEventListener('change', alCambiar)
    return () => consulta.removeEventListener('change', alCambiar)
  }, [])
  return celular
}

/** De qué lado de la pantalla va el menú lateral. */
export type LadoNavegacion = 'izquierda' | 'derecha'

const leer = (clave: string): FormatoNavegacion => {
  try {
    const guardado = localStorage.getItem(clave)
    return guardado === 'barra' || guardado === 'superior' ? guardado : 'lateral'
  } catch {
    return 'lateral'
  }
}

/**
 * El formato de navegación que eligió la persona, recordado en este navegador bajo `clave` (con su id: al cambiar de
 * cuenta se lee el de la otra, no se mezclan).
 */
export function useFormatoNavegacion(clave: string): [FormatoNavegacion, (formato: FormatoNavegacion) => void] {
  const [estado, setEstado] = useState(() => ({ clave, formato: leer(clave) }))

  // Otra cuenta en el mismo navegador: se lee su preferencia, no la de la anterior.
  if (estado.clave !== clave) setEstado({ clave, formato: leer(clave) })

  const cambiar = useCallback(
    (formato: FormatoNavegacion) => {
      setEstado({ clave, formato })
      try {
        localStorage.setItem(clave, formato)
      } catch {
        // Modo privado: rige en esta sesión, solo no se recuerda.
      }
    },
    [clave],
  )

  return [estado.formato, cambiar]
}

const leerLado = (clave: string): LadoNavegacion => {
  try {
    return localStorage.getItem(clave) === 'derecha' ? 'derecha' : 'izquierda'
  } catch {
    return 'izquierda'
  }
}

/**
 * El lado del menú lateral que eligió la persona, recordado en este navegador bajo `clave` (con su id: al cambiar de
 * cuenta se lee el de la otra, no se mezclan).
 */
export function useLadoNavegacion(clave: string): [LadoNavegacion, (lado: LadoNavegacion) => void] {
  const [estado, setEstado] = useState(() => ({ clave, lado: leerLado(clave) }))

  // Otra cuenta en el mismo navegador: se lee su preferencia, no la de la anterior.
  if (estado.clave !== clave) setEstado({ clave, lado: leerLado(clave) })

  const cambiar = useCallback(
    (lado: LadoNavegacion) => {
      setEstado({ clave, lado })
      try {
        localStorage.setItem(clave, lado)
      } catch {
        // Modo privado: rige en esta sesión, solo no se recuerda.
      }
    },
    [clave],
  )

  return [estado.lado, cambiar]
}
