import { AlarmClock, ArrowDownRight, HeartHandshake, MessagesSquare, TrendingDown } from 'lucide-react'
import {
  BarChart,
  DonutChart,
  HBarChart,
  Kpi,
  Marco,
  PALETA,
  SEMAFORO,
  diaCorto,
  diaLargo,
  moneda,
} from '../../components/charts'
import { dashboardApi } from './dashboardApi'
import { Encabezado, FilaKpi, rejilla, useBloque, useTablero } from './comun'

const entero = (n: number) => n.toLocaleString('es-PE', { maximumFractionDigits: 0 })

/** Los colores de las categorías se guardan por nombre (los mismos de CategoriaBadge). */
const COLOR_CATEGORIA: Record<string, string> = {
  sky: '#0284c7',
  emerald: '#059669',
  amber: '#d97706',
  orange: '#ea580c',
  violet: '#7c3aed',
  slate: '#64748b',
  rose: '#e11d48',
}

const COLOR_CAIDA: Record<string, string> = {
  Crítico: SEMAFORO.mal,
  'En riesgo': '#ea580c',
  'En seguimiento': SEMAFORO.alerta,
  Normal: SEMAFORO.bien,
}

const COLOR_RESULTADO: Record<string, string> = {
  Oportunidad: SEMAFORO.bien,
  Seguimiento: PALETA[0],
  'Con objeciones': SEMAFORO.alerta,
  'Sin respuesta': SEMAFORO.neutro,
  'No recuperable': SEMAFORO.mal,
}

/** El trabajo con los clientes: cuánto se gestiona, qué queda pendiente y quiénes compran menos. */
export function CrmDashboard() {
  const t = useTablero()
  const b = useBloque(() => dashboardApi.crm(t.desde, t.hasta), [t.desde, t.hasta, t.version])
  const r = b.datos
  const vacio = (sinDatos: boolean) => !b.cargando && !b.error && sinDatos

  const serie = r?.serie ?? []
  const conCaida = r?.estadosCaida != null
  const conVendedores = r?.vendedoresCaida != null
  const conCategorias = r?.porCategoria != null

  return (
    <div className="space-y-5">
      <Encabezado
        icono={<HeartHandshake size={20} />}
        titulo="Resumen de CRM"
        descripcion={
          r?.soloPropio
            ? 'Tus clientes: gestiones, seguimientos pendientes y quiénes compran menos.'
            : 'Gestiones, seguimientos pendientes y clientes que compran menos.'
        }
        tablero={t}
      />

      <FilaKpi cargando={b.cargando}>
        {r && (
          <>
            <Kpi
              titulo="Gestiones del período"
              valor={entero(r.gestiones)}
              color={PALETA[0]}
              icono={<MessagesSquare size={15} />}
              nota={`${entero(r.clientesGestionados)} ${r.clientesGestionados === 1 ? 'cliente' : 'clientes'}`}
            />
            <Kpi
              titulo="Seguimientos vencidos"
              valor={entero(r.seguimientosVencidos)}
              color={r.seguimientosVencidos > 0 ? SEMAFORO.mal : SEMAFORO.bien}
              icono={<AlarmClock size={15} />}
              nota={`${entero(r.seguimientosHoy)} para hoy`}
            />
            {conCaida && (
              <Kpi
                titulo="Clientes en caída"
                valor={entero(r.clientesEnCaida ?? 0)}
                color={(r.clientesEnCaida ?? 0) > 0 ? '#ea580c' : SEMAFORO.bien}
                icono={<TrendingDown size={15} />}
                nota={`${moneda(r.montoEnRiesgo ?? 0)} en riesgo`}
              />
            )}
            {conCategorias && (
              <Kpi
                titulo="Bajaron de categoría"
                valor={entero(r.bajaron ?? 0)}
                color={(r.bajaron ?? 0) > 0 ? SEMAFORO.alerta : SEMAFORO.bien}
                icono={<ArrowDownRight size={15} />}
                nota={`${entero(r.subieron ?? 0)} subieron en el último cálculo`}
              />
            )}
          </>
        )}
      </FilaKpi>

      <div className={rejilla(3)}>
        <Marco
          className="lg:col-span-2"
          titulo="Gestiones por día"
          subtitulo="Llamadas, mensajes y visitas registradas"
          cargando={b.cargando}
          error={b.error}
          vacio={vacio(serie.every((d) => d.gestiones === 0))}
          mensajeVacio="Sin gestiones en el período"
          alto={240}
        >
          <BarChart
            alto={240}
            apilado
            etiquetas={serie.map((d) => diaCorto(d.fecha))}
            etiquetasLargas={serie.map((d) => diaLargo(d.fecha))}
            series={[
              { id: 'opo', nombre: 'Oportunidades', color: SEMAFORO.bien, valores: serie.map((d) => d.oportunidades) },
              {
                id: 'otras',
                nombre: 'Otras gestiones',
                color: PALETA[0],
                valores: serie.map((d) => d.gestiones - d.oportunidades),
              },
            ]}
            formato={entero}
            formatoEje={entero}
          />
        </Marco>

        <Marco
          titulo="Cómo terminaron"
          subtitulo="El resultado de cada gestión"
          cargando={b.cargando}
          error={b.error}
          vacio={vacio(!r?.gestiones)}
          mensajeVacio="Sin gestiones en el período"
          alto={240}
        >
          <DonutChart
            porciones={(r?.porResultado ?? [])
              .filter((x) => x.valor > 0)
              .map((x) => ({ nombre: x.nombre, valor: x.valor, color: COLOR_RESULTADO[x.nombre] }))}
            formato={entero}
            centro={{ titulo: 'Gestiones', valor: entero(r?.gestiones ?? 0) }}
          />
        </Marco>
      </div>

      {(b.cargando || conCaida || conVendedores) && (
        <div className={rejilla(2)}>
          {(b.cargando || conCaida) && (
            <Marco
              titulo="Clientes por estado de caída"
              subtitulo="Lo que compraron en el período frente al tramo anterior"
              cargando={b.cargando}
              error={b.error}
              vacio={vacio(!r?.estadosCaida?.some((e) => e.valor > 0))}
              alto={220}
            >
              <DonutChart
                porciones={(r?.estadosCaida ?? [])
                  .filter((e) => e.valor > 0)
                  .map((e) => ({ nombre: e.nombre, valor: e.valor, color: COLOR_CAIDA[e.nombre] ?? SEMAFORO.neutro }))}
                formato={entero}
                centro={{ titulo: 'En caída', valor: entero(r?.clientesEnCaida ?? 0) }}
              />
            </Marco>
          )}

          {(b.cargando || conVendedores) && (
            <Marco
              titulo="Vendedores con más clientes en caída"
              subtitulo="A la derecha, cuántos clientes tiene su cartera"
              cargando={b.cargando}
              error={b.error}
              vacio={vacio(!r?.vendedoresCaida?.length)}
              mensajeVacio="Ningún vendedor con clientes en caída"
              alto={220}
            >
              <HBarChart
                items={(r?.vendedoresCaida ?? []).map((v) => ({
                  nombre: v.nombre,
                  valor: v.valor,
                  detalle: entero(v.cantidad),
                }))}
                formato={entero}
                unColor="#ea580c"
              />
            </Marco>
          )}
        </div>
      )}

      <div className={rejilla(2)}>
        {(b.cargando || conCategorias) && (
          <Marco
            titulo="Clientes por categoría"
            subtitulo="Según lo que compraron en el último ciclo"
            cargando={b.cargando}
            error={b.error}
            vacio={vacio(!r?.porCategoria?.some((c) => c.valor > 0))}
            alto={220}
          >
            <HBarChart
              items={(r?.porCategoria ?? []).map((c) => ({
                nombre: c.nombre,
                valor: c.valor,
                color: COLOR_CATEGORIA[c.color ?? ''] ?? PALETA[7],
              }))}
              formato={entero}
            />
          </Marco>
        )}

        <Marco
          titulo="Por tipo de contacto"
          subtitulo="Cómo se llegó al cliente"
          cargando={b.cargando}
          error={b.error}
          vacio={vacio(!r?.porTipo.length)}
          mensajeVacio="Sin gestiones en el período"
          alto={220}
        >
          <HBarChart items={(r?.porTipo ?? []).map((x) => ({ nombre: x.nombre, valor: x.valor }))} formato={entero} />
        </Marco>
      </div>
    </div>
  )
}
