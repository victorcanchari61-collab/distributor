import {
  AlarmClock,
  ArrowDownRight,
  ArrowUpRight,
  HeartHandshake,
  MessagesSquare,
  PhoneCall,
  Sparkles,
  TrendingDown,
} from 'lucide-react'
import {
  BarChart,
  BarrasMeta,
  DonutChart,
  HBarChart,
  Kpi,
  Marco,
  Mosaico,
  PALETA,
  SEMAFORO,
  diaCorto,
  diaLargo,
  moneda,
  pct,
} from '../../components/charts'
import { dashboardApi } from './dashboardApi'
import { Encabezado, FilaKpi, rejilla, useBloque, useEnVivo, useTablero } from './comun'
import { ListaPendientes } from './ListaPendientes'
import type { Pendiente } from './ListaPendientes'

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

/** De cada 10 clientes de un vendedor, 8 deberían estar sin caída. */
const META_CARTERA = 80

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
  useEnVivo(t, ['seguimientos', 'notasventa', 'clientes', 'categorizacion'])
  const b = useBloque(() => dashboardApi.crm(t.desde, t.hasta), [t.desde, t.hasta, t.version], t.pulso)
  const r = b.datos
  const vacio = (sinDatos: boolean) => !b.cargando && !b.error && sinDatos

  const serie = r?.serie ?? []
  const conCaida = r?.estadosCaida != null
  const conVendedores = r?.vendedoresCaida != null
  const conCategorias = r?.porCategoria != null
  const oportunidades = r?.porResultado.find((x) => x.nombre === 'Oportunidad')?.valor ?? 0
  const estado = (nombre: string) => r?.estadosCaida?.find((e) => e.nombre === nombre)?.valor ?? 0

  const pendientes: Pendiente[] = r
    ? [
        {
          icono: <AlarmClock size={15} />,
          cantidad: r.seguimientosVencidos,
          texto: 'seguimientos vencidos',
          detalle: 'Se pasó la fecha de volver a contactarlos',
          tono: 'mal',
          destino: 'crm.seguimiento',
        },
        {
          icono: <PhoneCall size={15} />,
          cantidad: r.seguimientosHoy,
          texto: 'seguimientos para hoy',
          tono: 'alerta',
          destino: 'crm.seguimiento',
        },
        ...(conCaida
          ? [
              {
                icono: <TrendingDown size={15} />,
                cantidad: estado('Crítico'),
                texto: 'clientes en caída crítica',
                detalle: 'Compran mucho menos que antes',
                tono: 'mal' as const,
                destino: 'crm.caida',
              },
              {
                icono: <TrendingDown size={15} />,
                cantidad: estado('En riesgo'),
                texto: 'clientes en riesgo',
                tono: 'alerta' as const,
                destino: 'crm.caida',
              },
            ]
          : []),
        ...(conCategorias
          ? [
              {
                icono: <ArrowDownRight size={15} />,
                cantidad: r.bajaron ?? 0,
                texto: 'bajaron de categoría',
                detalle: 'En el último cálculo',
                tono: 'alerta' as const,
              },
            ]
          : []),
      ]
    : []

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
              titulo="Oportunidades"
              valor={entero(oportunidades)}
              color={SEMAFORO.bien}
              icono={<Sparkles size={15} />}
              nota={
                r.gestiones > 0
                  ? `${pct((oportunidades / r.gestiones) * 100, 0)} de las gestiones`
                  : 'Interesados en comprar'
              }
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
                titulo="Subieron de categoría"
                valor={entero(r.subieron ?? 0)}
                color={SEMAFORO.bien}
                icono={<ArrowUpRight size={15} />}
                nota="En el último cálculo"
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
          titulo="Por atender"
          subtitulo="Lo que no puede esperar"
          cargando={b.cargando}
          error={b.error}
          alto={240}
        >
          <ListaPendientes items={pendientes} />
        </Marco>
      </div>

      <div className={rejilla(3)}>
        <Marco
          titulo="Cómo terminaron"
          subtitulo="El resultado de cada gestión"
          cargando={b.cargando}
          error={b.error}
          vacio={vacio(!r?.gestiones)}
          mensajeVacio="Sin gestiones en el período"
          alto={230}
        >
          <DonutChart
            porciones={(r?.porResultado ?? [])
              .filter((x) => x.valor > 0)
              .map((x) => ({ nombre: x.nombre, valor: x.valor, color: COLOR_RESULTADO[x.nombre] }))}
            formato={entero}
            centro={{ titulo: 'Gestiones', valor: entero(r?.gestiones ?? 0) }}
          />
        </Marco>

        {(b.cargando || conCaida) && (
          <Marco
            titulo="Clientes por estado de caída"
            subtitulo="Lo que compraron en el período frente al tramo anterior"
            cargando={b.cargando}
            error={b.error}
            vacio={vacio(!r?.estadosCaida?.some((e) => e.valor > 0))}
            alto={230}
          >
            <Mosaico
              alto={230}
              formato={entero}
              items={(r?.estadosCaida ?? []).map((e) => ({
                nombre: e.nombre,
                valor: e.valor,
                color: COLOR_CAIDA[e.nombre] ?? SEMAFORO.neutro,
              }))}
            />
          </Marco>
        )}

        {(b.cargando || conVendedores) && (
          <Marco
            titulo="Cartera sana por vendedor"
            subtitulo={`Clientes que no están en caída, contra la meta de ${META_CARTERA}%`}
            cargando={b.cargando}
            error={b.error}
            vacio={vacio(!r?.vendedoresCaida?.length)}
            mensajeVacio="Sin vendedores con cartera"
            alto={230}
          >
            <BarrasMeta
              meta={META_CARTERA}
              items={(r?.vendedoresCaida ?? []).map((v) => ({
                nombre: v.nombre,
                valor: ((v.cantidad - v.valor) / v.cantidad) * 100,
                detalle: `${entero(v.valor)}/${entero(v.cantidad)}`,
              }))}
            />
          </Marco>
        )}
      </div>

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
