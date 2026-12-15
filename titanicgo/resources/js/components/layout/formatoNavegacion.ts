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

/** Dónde van las pestañas con la barra de abajo: en la franja de arriba o en una columna flotante a un costado. */
export type PosicionPestanas = 'arriba' | 'izquierda' | 'derecha'

const leerPosicion = (clave: string): PosicionPestanas => {
  try {
    const guardado = localStorage.getItem(clave)
    return guardado === 'arriba' || guardado === 'derecha' ? guardado : 'izquierda'
  } catch {
    return 'izquierda'
  }
}

/**
 * Dónde quiere la persona las pestañas cuando navega con la barra de abajo, recordado en este navegador bajo `clave`.
 * Por defecto van en la columna de la izquierda: la barra de abajo ya ocupa alto, así la de arriba no se lo come.
 */
export function usePosicionPestanas(clave: string): [PosicionPestanas, (posicion: PosicionPestanas) => void] {
  const [estado, setEstado] = useState(() => ({ clave, posicion: leerPosicion(clave) }))

  if (estado.clave !== clave) setEstado({ clave, posicion: leerPosicion(clave) })

  const cambiar = useCallback(
    (posicion: PosicionPestanas) => {
      setEstado({ clave, posicion })
      try {
        localStorage.setItem(clave, posicion)
      } catch {
        // Modo privado: rige en esta sesión, solo no se recuerda.
      }
    },
    [clave],
  )

  return [estado.posicion, cambiar]
}

/**
 * Si algo se esconde solo (la barra de abajo o la columna de pestañas) y vuelve al acercar el mouse al borde,
 * recordado en este navegador bajo `clave`.
 */
export function useAutoOcultar(clave: string, porDefecto = false): [boolean, (ocultar: boolean) => void] {
  const leerOcultar = (c: string) => {
    try {
      const guardado = localStorage.getItem(c)
      return guardado === null ? porDefecto : guardado === 'si'
    } catch {
      return porDefecto
    }
  }
  const [estado, setEstado] = useState(() => ({ clave, ocultar: leerOcultar(clave) }))

  if (estado.clave !== clave) setEstado({ clave, ocultar: leerOcultar(clave) })

  const cambiar = useCallback(
    (ocultar: boolean) => {
      setEstado({ clave, ocultar })
      try {
        localStorage.setItem(clave, ocultar ? 'si' : 'no')
      } catch {
        // Modo privado: rige en esta sesión, solo no se recuerda.
      }
    },
    [clave],
  )

  return [estado.ocultar, cambiar]
}

/** Cómo quiere ver el sistema cada persona: se elige en Preferencias (menú de la cuenta). */
export interface PreferenciasNavegacion {
  formato: FormatoNavegacion
  onFormato: (formato: FormatoNavegacion) => void
  lado: LadoNavegacion
  onLado: (lado: LadoNavegacion) => void
  ocultarBarra: boolean
  onOcultarBarra: (ocultar: boolean) => void
  posPestanas: PosicionPestanas
  onPosPestanas: (posicion: PosicionPestanas) => void
  ocultarPestanas: boolean
  onOcultarPestanas: (ocultar: boolean) => void
}
