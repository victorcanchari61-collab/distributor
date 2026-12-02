import { useCallback, useEffect, useState } from 'react'
import { ApiError } from '../../lib/apiClient'
import { useRealtime } from '../../lib/realtime'
import { catalogoApi } from './catalogoApi'
import type { CatalogoResponse } from './catalogoApi'

/** Lo que mueve el catálogo: un producto, su precio, su categoría o marca, o si queda stock. */
const MODULOS_CATALOGO = ['productos', 'listasprecio', 'categorias', 'marcas', 'stock']

/**
 * Carga el catálogo público: lo mismo que ve cualquiera con el enlace. Con `enVivo` (la vista del panel, con sesión)
 * se pone al día solo cuando alguien cambia un producto o un precio; la página pública no abre la conexión en vivo.
 */
export function useCatalogo(enVivo = false) {
  const [datos, setDatos] = useState<CatalogoResponse | null>(null)
  const [cargando, setCargando] = useState(true)
  const [error, setError] = useState('')

  // En silencio: lo que está en pantalla se queda hasta que llega lo nuevo.
  const recargar = useCallback(() => {
    catalogoApi
      .obtener()
      .then(setDatos)
      .catch(() => {})
  }, [])
  useRealtime(enVivo ? MODULOS_CATALOGO : [], recargar)

  useEffect(() => {
    let vigente = true
    catalogoApi
      .obtener()
      .then((r) => vigente && setDatos(r))
      .catch((e) => vigente && setError(e instanceof ApiError ? e.message : 'No se pudo cargar el catálogo'))
      .finally(() => vigente && setCargando(false))
    return () => {
      vigente = false
    }
  }, [])

  return { datos, cargando, error }
}
