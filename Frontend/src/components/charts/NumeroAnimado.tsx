import { useEffect, useRef, useState } from 'react'

const sinMovimiento = () =>
  typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches

/** El primer número de un texto ya formateado ("S/ 46,472.50", "98%", "1.2 mil"): con sus separadores. */
const NUMERO = /-?\d[\d,]*(?:\.\d+)?/

/**
 * Un número que cuenta hasta su valor al aparecer (y desde el anterior cuando cambia). Recibe el texto ya formateado
 * y solo anima la parte numérica: "S/ " y "%" quedan quietos, y se respetan los decimales y la coma de miles del
 * original. Un texto sin número se muestra tal cual.
 */
export function NumeroAnimado({ texto, duracion = 900 }: { texto: string; duracion?: number }) {
  const m = texto.match(NUMERO)
  const crudo = m?.[0] ?? ''
  const objetivo = m ? Number(crudo.replace(/,/g, '')) : 0
  const decimales = crudo.includes('.') ? crudo.split('.')[1].length : 0
  const conMiles = crudo.includes(',')

  const [valor, setValor] = useState(() => (sinMovimiento() ? objetivo : 0))
  const desde = useRef(valor)

  useEffect(() => {
    if (!m || sinMovimiento()) {
      desde.current = objetivo
      setValor(objetivo)
      return
    }
    const inicio = performance.now()
    const origen = desde.current
    let cuadro = 0
    const paso = (ahora: number) => {
      const t = Math.min(1, (ahora - inicio) / duracion)
      // Rápido al principio y suave al llegar.
      const suave = 1 - Math.pow(1 - t, 3)
      const actual = origen + (objetivo - origen) * suave
      desde.current = actual
      setValor(actual)
      if (t < 1) cuadro = requestAnimationFrame(paso)
    }
    cuadro = requestAnimationFrame(paso)
    return () => cancelAnimationFrame(cuadro)
    // Solo cuando cambia el número que hay que mostrar.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [objetivo, duracion])

  if (!m) return <>{texto}</>

  const formateado = conMiles
    ? valor.toLocaleString('en-US', { minimumFractionDigits: decimales, maximumFractionDigits: decimales })
    : valor.toFixed(decimales)

  return (
    <>
      {texto.slice(0, m.index)}
      {formateado}
      {texto.slice((m.index ?? 0) + crudo.length)}
    </>
  )
}
