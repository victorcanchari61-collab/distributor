import { CalendarCheck, Clock, HandCoins, Users, Wallet } from 'lucide-react'
import {
  Cascada,
  DonutChart,
  HBarChart,
  Kpi,
  Marco,
  MatrizEstados,
  PALETA,
  SEMAFORO,
  moneda,
  pct,
} from '../../components/charts'
import { dashboardApi } from './dashboardApi'
import { Encabezado, FilaKpi, rejilla, useBloque, useEnVivo, useTablero } from './comun'

const entero = (n: number) => n.toLocaleString('es-PE', { maximumFractionDigits: 0 })

const COLOR_ESTADO: Record<string, string> = {
  Presente: SEMAFORO.bien,
  Tardanza: SEMAFORO.alerta,
  Falta: SEMAFORO.mal,
  Permiso: PALETA[0],
}

/** Los códigos de la matriz (P, T, F, E) con su nombre y color. */
const ESTADOS_MATRIZ = {
  P: { nombre: 'Presente', color: COLOR_ESTADO.Presente },
  T: { nombre: 'Tardanza', color: COLOR_ESTADO.Tardanza },
  F: { nombre: 'Falta', color: COLOR_ESTADO.Falta },
  E: { nombre: 'Permiso', color: COLOR_ESTADO.Permiso },
}

/** Los pasos de la planilla: los dos primeros suman, los del medio restan y el último es el neto. */
const TIPO_PASO = ['total', 'suma', 'resta', 'resta', 'resta', 'total'] as const

/** El personal: cuántos son, cómo asisten y cuánto se les paga. */
export function RrhhDashboard() {
  const t = useTablero()
  useEnVivo(t, ['empleados', 'asistencia', 'planillas', 'adelantos'])
  const b = useBloque(() => dashboardApi.rrhh(t.desde, t.hasta), [t.desde, t.hasta, t.version], t.pulso)
  const r = b.datos
  const vacio = (sinDatos: boolean) => !b.cargando && !b.error && sinDatos

  const marcas = (r?.porEstado ?? []).reduce((s, e) => s + e.valor, 0)
  const conAsistencia = r?.serie != null
  const conPlanilla = r?.planillaCascada != null
  const cascada = r?.planillaCascada ?? []
  const fechas = r?.matrizFechas ?? []

  return (
    <div className="space-y-5">
      <Encabezado
        icono={<Users size={20} />}
        titulo="Resumen de RR. HH."
        descripcion="Personal, asistencia, planillas y adelantos."
        tablero={t}
      />

      <FilaKpi cargando={b.cargando}>
        {r && (
          <>
            <Kpi
              titulo="Empleados activos"
              valor={entero(r.empleadosActivos)}
              color={PALETA[0]}
              icono={<Users size={15} />}
              nota={`${entero(r.ingresos)} ${r.ingresos === 1 ? 'ingreso' : 'ingresos'} y ${entero(r.ceses)} ${r.ceses === 1 ? 'cese' : 'ceses'} en el período`}
            />
            {conAsistencia && (
              <>
                <Kpi
                  titulo="Asistencia"
                  valor={r.asistencia !== null ? pct(r.asistencia, 0) : '—'}
                  color={r.asistencia === null ? SEMAFORO.neutro : r.asistencia >= 95 ? SEMAFORO.bien : SEMAFORO.alerta}
                  icono={<CalendarCheck size={15} />}
                  nota="De los días marcados, los que vinieron"
                />
                <Kpi
                  titulo="Puntualidad"
                  valor={r.puntualidad !== null ? pct(r.puntualidad, 0) : '—'}
                  color={
                    r.puntualidad === null ? SEMAFORO.neutro : r.puntualidad >= 90 ? SEMAFORO.bien : SEMAFORO.alerta
                  }
                  icono={<Clock size={15} />}
                  nota="De los que vinieron, los que llegaron a tiempo"
                />
              </>
            )}
            {conPlanilla ? (
              <Kpi
                titulo="Planilla pagada"
                valor={moneda(r.planillaPagada ?? 0)}
                color={PALETA[4]}
                icono={<Wallet size={15} />}
                nota={
                  r.adelantosPendientes != null
                    ? `${moneda(r.adelantosPendientes)} en adelantos por descontar`
                    : 'Neto de las semanas del período'
                }
              />
            ) : (
              r.adelantosPendientes != null && (
                <Kpi
                  titulo="Adelantos por descontar"
                  valor={moneda(r.adelantosPendientes)}
                  color={PALETA[6]}
                  icono={<HandCoins size={15} />}
                  nota={`${entero(r.empleadosConAdelanto ?? 0)} empleados`}
                />
              )
            )}
          </>
        )}
      </FilaKpi>

      {(b.cargando || conAsistencia) && (
        <div className="anim-escalonado">
          <Marco
            titulo="Asistencia de cada persona"
            subtitulo={
              fechas.length
                ? `Un cuadro por día, del ${Number(fechas[0].slice(8, 10))} al ${Number(fechas[fechas.length - 1].slice(8, 10))}: se ve quién falta y qué días`
                : 'Un cuadro por día'
            }
            cargando={b.cargando}
            error={b.error}
            vacio={vacio(!r?.matriz?.length)}
            mensajeVacio="Sin empleados activos"
            alto={240}
          >
            <MatrizEstados
              columnas={fechas}
              filas={(r?.matriz ?? []).map((f) => ({ nombre: f.empleado, celdas: f.marcas }))}
              estados={ESTADOS_MATRIZ}
            />
          </Marco>
        </div>
      )}

      <div className={rejilla(3)}>
        {(b.cargando || conPlanilla) && (
          <Marco
            className="lg:col-span-2"
            titulo="Del sueldo al neto"
            subtitulo="Las planillas del período: lo que se suma y lo que se descuenta"
            cargando={b.cargando}
            error={b.error}
            vacio={vacio(!cascada.some((p) => p.valor !== 0))}
            mensajeVacio="Sin planillas en el período"
            alto={240}
          >
            <Cascada
              alto={240}
              formato={(n) => moneda(n)}
              pasos={cascada.map((p, i) => ({ nombre: p.nombre, valor: p.valor, tipo: TIPO_PASO[i] ?? 'resta' }))}
            />
          </Marco>
        )}

        {(b.cargando || conAsistencia) && (
          <Marco
            titulo="Marcas del período"
            subtitulo="Presentes, tardanzas, faltas y permisos"
            cargando={b.cargando}
            error={b.error}
            vacio={vacio(marcas === 0)}
            mensajeVacio="Sin asistencias marcadas en el período"
            alto={240}
          >
            <DonutChart
              porciones={(r?.porEstado ?? [])
                .filter((e) => e.valor > 0)
                .map((e) => ({ nombre: e.nombre, valor: e.valor, color: COLOR_ESTADO[e.nombre] }))}
              formato={entero}
              centro={{ titulo: 'Marcas', valor: entero(marcas) }}
            />
          </Marco>
        )}
      </div>

      <div className={rejilla(2)}>
        {(b.cargando || conAsistencia) && (
          <Marco
            titulo="Faltas y tardanzas"
            subtitulo="A la derecha, cuántas fueron faltas"
            cargando={b.cargando}
            error={b.error}
            vacio={vacio(!r?.incidencias?.length)}
            mensajeVacio="Nadie faltó ni llegó tarde"
            alto={200}
          >
            <HBarChart
              items={(r?.incidencias ?? []).map((x) => ({
                nombre: x.nombre,
                valor: x.valor,
                detalle: `${x.cantidad} F`,
              }))}
              formato={entero}
              unColor={SEMAFORO.alerta}
            />
          </Marco>
        )}

        <Marco
          titulo="Personal por área"
          subtitulo="Empleados activos"
          cargando={b.cargando}
          error={b.error}
          vacio={vacio(!r?.porArea.length)}
          alto={200}
        >
          <HBarChart items={(r?.porArea ?? []).map((x) => ({ nombre: x.nombre, valor: x.valor }))} formato={entero} />
        </Marco>
      </div>
    </div>
  )
}
