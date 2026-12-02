import { CalendarCheck, CheckCircle2, ShoppingCart, Store, Undo2 } from 'lucide-react'
import {
  BarChart,
  BarrasMeta,
  CalendarioCalor,
  colorMeta,
  DonutChart,
  Gauge,
  HBarChart,
  Kpi,
  Marco,
  PALETA,
  SEMAFORO,
  compacto,
  moneda,
  pct,
} from '../../components/charts'
import { dashboardApi } from './dashboardApi'
import { Encabezado, FilaKpi, rejilla, useBloque, useEnVivo, useTablero } from './comun'

const entero = (n: number) => n.toLocaleString('es-PE', { maximumFractionDigits: 0 })
/** La meta de cumplimiento: de cada 10 visitas, 8 deberían terminar en pedido. */
const META = 80
const semaforo = (p: number) => colorMeta(p, META)

/** Las visitas de la calle: cuántas tocaban, cuántas terminaron en pedido y qué se devolvió. */
export function VisitasDashboard() {
  const t = useTablero()
  useEnVivo(t, ['pedidos', 'clientes', 'devoluciones'])
  const b = useBloque(() => dashboardApi.visitas(t.desde, t.hasta), [t.desde, t.hasta, t.version], t.pulso)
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
          titulo="Cumplimiento día por día"
          subtitulo="Cada cuadro es un día: el color dice qué parte de las visitas terminó en pedido"
          cargando={b.cargando}
          error={b.error}
          vacio={vacio(serie.every((d) => d.programadas === 0))}
          alto={240}
        >
          <CalendarioCalor
            dias={serie.map((d) => ({
              fecha: d.fecha,
              valor: d.programadas > 0 ? (d.atendidas / d.programadas) * 100 : null,
              detalle:
                d.programadas > 0
                  ? `${entero(d.atendidas)} de ${entero(d.programadas)} con pedido (${pct((d.atendidas / d.programadas) * 100, 0)})`
                  : 'Sin visitas programadas',
            }))}
            colorDe={(v) => colorMeta(v, META)}
            leyenda={[
              { nombre: `${META}% o más`, color: SEMAFORO.bien },
              { nombre: `${META * 0.6}% a ${META}%`, color: SEMAFORO.alerta },
              { nombre: `Menos de ${META * 0.6}%`, color: SEMAFORO.mal },
              { nombre: 'Sin visitas', color: '#e2e8f0' },
            ]}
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
            <Gauge valor={cumplimiento} titulo="de las visitas con pedido" meta={META} tamano={220} />
          </div>
        </Marco>
      </div>

      <div className={rejilla(2)}>
        <Marco
          titulo="Cumplimiento por ruta"
          subtitulo={`Contra la meta de ${META}%; a la derecha, cuántas visitas tocaban`}
          cargando={b.cargando}
          error={b.error}
          vacio={vacio(!r?.porRuta.length)}
          alto={230}
        >
          <BarrasMeta
            meta={META}
            items={(r?.porRuta ?? []).map((x) => ({ nombre: x.nombre, valor: x.valor, detalle: entero(x.cantidad) }))}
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
