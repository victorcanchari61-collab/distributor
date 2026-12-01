import { CalendarCheck, CheckCircle2, ShoppingCart, Store, Undo2 } from 'lucide-react'
import {
  BarChart,
  DonutChart,
  Gauge,
  HBarChart,
  Kpi,
  Marco,
  PALETA,
  SEMAFORO,
  compacto,
  diaCorto,
  diaLargo,
  moneda,
  pct,
} from '../../components/charts'
import { dashboardApi } from './dashboardApi'
import { Encabezado, FilaKpi, rejilla, useBloque, useTablero } from './comun'

const entero = (n: number) => n.toLocaleString('es-PE', { maximumFractionDigits: 0 })
const semaforo = (p: number) => (p >= 80 ? SEMAFORO.bien : p >= 50 ? SEMAFORO.alerta : SEMAFORO.mal)

/** Las visitas de la calle: cuántas tocaban, cuántas terminaron en pedido y qué se devolvió. */
export function VisitasDashboard() {
  const t = useTablero()
  const b = useBloque(() => dashboardApi.visitas(t.desde, t.hasta), [t.desde, t.hasta, t.version])
  const r = b.datos
  const vacio = (sinDatos: boolean) => !b.cargando && !b.error && sinDatos

  const serie = r?.serie ?? []
  const cumplimiento = r && r.programadas > 0 ? (r.atendidas / r.programadas) * 100 : null
  const conDevoluciones = r?.devolucionesAprobadas != null

  return (
    <div className="space-y-5">
      <Encabezado
        icono={<Store size={20} />}
        titulo="Resumen de visitas"
        descripcion={
          r?.soloPropio
            ? 'Las visitas de tus rutas: cuántas terminaron en pedido.'
            : 'Visitas programadas, cuántas terminaron en pedido y lo devuelto.'
        }
        tablero={t}
      />

      <FilaKpi cargando={b.cargando}>
        {r && (
          <>
            <Kpi
              titulo="Visitas programadas"
              valor={entero(r.programadas)}
              color={PALETA[0]}
              icono={<CalendarCheck size={15} />}
              nota="Por el día de visita de cada cliente"
            />
            <Kpi
              titulo="Visitas con pedido"
              valor={entero(r.atendidas)}
              color={cumplimiento !== null ? semaforo(cumplimiento) : SEMAFORO.neutro}
              icono={<CheckCircle2 size={15} />}
              nota={cumplimiento !== null ? `${pct(cumplimiento, 0)} de las programadas` : undefined}
            />
            <Kpi
              titulo="Vendido en visitas"
              valor={moneda(r.importe)}
              color={PALETA[1]}
              icono={<ShoppingCart size={15} />}
              nota="Pedidos del día de visita"
            />
            {conDevoluciones && (
              <Kpi
                titulo="Devoluciones aprobadas"
                valor={moneda(r.devolucionesAprobadas ?? 0)}
                bajarEsBueno
                color={SEMAFORO.mal}
                icono={<Undo2 size={15} />}
                nota={r.porAprobar ? `${entero(r.porAprobar)} por aprobar` : 'Ninguna por aprobar'}
              />
            )}
          </>
        )}
      </FilaKpi>

      <div className={rejilla(3)}>
        <Marco
          className="lg:col-span-2"
          titulo="Visitas por día"
          subtitulo="Las que terminaron en pedido y las que no"
          cargando={b.cargando}
          error={b.error}
          vacio={vacio(serie.every((d) => d.programadas === 0))}
          alto={240}
        >
          <BarChart
            alto={240}
            apilado
            etiquetas={serie.map((d) => diaCorto(d.fecha))}
            etiquetasLargas={serie.map((d) => diaLargo(d.fecha))}
            series={[
              { id: 'con', nombre: 'Con pedido', color: SEMAFORO.bien, valores: serie.map((d) => d.atendidas) },
              {
                id: 'sin',
                nombre: 'Sin pedido',
                color: '#cbd5e1',
                valores: serie.map((d) => d.programadas - d.atendidas),
              },
            ]}
            formato={entero}
            formatoEje={entero}
          />
        </Marco>

        <Marco
          titulo="Cumplimiento"
          subtitulo="Visitas que terminaron en pedido"
          cargando={b.cargando}
          error={b.error}
          alto={240}
        >
          <div className="flex h-[240px] items-center justify-center">
            <Gauge valor={cumplimiento} titulo="de las visitas con pedido" meta={80} tamano={220} />
          </div>
        </Marco>
      </div>

      <div className={rejilla(2)}>
        <Marco
          titulo="Cumplimiento por ruta"
          subtitulo="A la derecha, cuántas visitas tocaban"
          cargando={b.cargando}
          error={b.error}
          vacio={vacio(!r?.porRuta.length)}
          alto={230}
        >
          <HBarChart
            maximo={100}
            formato={(n) => pct(n, 0)}
            items={(r?.porRuta ?? []).map((x) => ({
              nombre: x.nombre,
              valor: x.valor,
              color: semaforo(x.valor),
              detalle: entero(x.cantidad),
            }))}
          />
        </Marco>

        <Marco
          titulo="Cumplimiento por día de la semana"
          subtitulo="Qué días se vende menos en la visita"
          cargando={b.cargando}
          error={b.error}
          vacio={vacio(!r?.porDiaSemana.length)}
          alto={230}
        >
          <BarChart
            alto={230}
            etiquetas={(r?.porDiaSemana ?? []).map((d) => d.nombre.slice(0, 3))}
            etiquetasLargas={(r?.porDiaSemana ?? []).map((d) => `${d.nombre} · ${entero(d.cantidad)} visitas`)}
            series={[
              {
                id: 'pct',
                nombre: 'Con pedido',
                color: SEMAFORO.bien,
                valores: (r?.porDiaSemana ?? []).map((d) => d.valor),
              },
            ]}
            colorDe={(v) => semaforo(v)}
            formato={(n) => pct(n, 0)}
            formatoEje={(n) => pct(n, 0)}
          />
        </Marco>
      </div>

      {(b.cargando || conDevoluciones) && (
        <div className={rejilla(2)}>
          <Marco
            titulo="Devoluciones por motivo"
            subtitulo={r?.cantidadAprobadas ? `${entero(r.cantidadAprobadas)} aprobadas en el período` : undefined}
            cargando={b.cargando}
            error={b.error}
            vacio={vacio(!r?.devolucionesPorMotivo?.length)}
            mensajeVacio="Sin devoluciones aprobadas en el período"
            alto={210}
          >
            <HBarChart
              items={(r?.devolucionesPorMotivo ?? []).map((x) => ({
                nombre: x.nombre,
                valor: x.valor,
                detalle: `${x.cantidad}`,
              }))}
              formato={moneda}
              unColor={SEMAFORO.mal}
            />
          </Marco>

          <Marco
            titulo="Qué pasó con lo devuelto"
            subtitulo="Lo que volvió al stock y lo que fue merma"
            cargando={b.cargando}
            error={b.error}
            vacio={vacio(!r?.devolucionesDestino?.some((d) => d.valor > 0))}
            mensajeVacio="Sin devoluciones aprobadas en el período"
            alto={210}
          >
            <DonutChart
              porciones={(r?.devolucionesDestino ?? []).map((d, i) => ({
                nombre: d.nombre,
                valor: d.valor,
                color: i === 0 ? SEMAFORO.bien : SEMAFORO.mal,
              }))}
              formato={compacto}
              centro={{ titulo: 'Devuelto', valor: moneda(r?.devolucionesAprobadas ?? 0) }}
            />
          </Marco>
        </div>
      )}
    </div>
  )
}
