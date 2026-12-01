import { CalendarCheck, Clock, HandCoins, Users, Wallet } from 'lucide-react'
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
  pct,
} from '../../components/charts'
import { dashboardApi } from './dashboardApi'
import { Encabezado, FilaKpi, rejilla, useBloque, useTablero } from './comun'

const entero = (n: number) => n.toLocaleString('es-PE', { maximumFractionDigits: 0 })

const COLOR_ESTADO: Record<string, string> = {
  Presente: SEMAFORO.bien,
  Tardanza: SEMAFORO.alerta,
  Falta: SEMAFORO.mal,
  Permiso: PALETA[0],
}

/** El personal: cuántos son, cómo asisten y cuánto se les paga. */
export function RrhhDashboard() {
  const t = useTablero()
  const b = useBloque(() => dashboardApi.rrhh(t.desde, t.hasta), [t.desde, t.hasta, t.version])
  const r = b.datos
  const vacio = (sinDatos: boolean) => !b.cargando && !b.error && sinDatos

  const serie = r?.serie ?? []
  const marcas = (r?.porEstado ?? []).reduce((s, e) => s + e.valor, 0)
  const conAsistencia = r?.serie != null
  const conPlanilla = r?.planillaPorSemana != null
  const semanas = r?.planillaPorSemana ?? []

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
        <div className={rejilla(3)}>
          <Marco
            className="lg:col-span-2"
            titulo="Asistencia por día"
            subtitulo="Cómo marcó el personal cada día"
            cargando={b.cargando}
            error={b.error}
            vacio={vacio(marcas === 0)}
            mensajeVacio="Sin asistencias marcadas en el período"
            alto={240}
          >
            <BarChart
              alto={240}
              apilado
              etiquetas={serie.map((d) => diaCorto(d.fecha))}
              etiquetasLargas={serie.map((d) => diaLargo(d.fecha))}
              series={[
                {
                  id: 'pre',
                  nombre: 'Presentes',
                  color: COLOR_ESTADO.Presente,
                  valores: serie.map((d) => d.presentes),
                },
                {
                  id: 'tar',
                  nombre: 'Tardanzas',
                  color: COLOR_ESTADO.Tardanza,
                  valores: serie.map((d) => d.tardanzas),
                },
                { id: 'fal', nombre: 'Faltas', color: COLOR_ESTADO.Falta, valores: serie.map((d) => d.faltas) },
                { id: 'per', nombre: 'Permisos', color: COLOR_ESTADO.Permiso, valores: serie.map((d) => d.permisos) },
              ]}
              formato={entero}
              formatoEje={entero}
            />
          </Marco>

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
        </div>
      )}

      <div className={rejilla(3)}>
        {(b.cargando || conPlanilla) && (
          <Marco
            titulo="Planilla por semana"
            subtitulo={
              semanas.some((s) => s.cantidad === 0)
                ? 'En ámbar, las semanas que faltan pagar'
                : 'Neto pagado cada semana'
            }
            cargando={b.cargando}
            error={b.error}
            vacio={vacio(!semanas.length)}
            mensajeVacio="Sin planillas en el período"
            alto={220}
          >
            <BarChart
              alto={220}
              etiquetas={semanas.map((s) => s.nombre)}
              etiquetasLargas={semanas.map((s) => `Semana del ${s.nombre}${s.cantidad ? '' : ' (sin pagar)'}`)}
              series={[{ id: 'neto', nombre: 'Neto', color: PALETA[4], valores: semanas.map((s) => s.valor) }]}
              colorDe={(_, i) => (semanas[i]?.cantidad ? PALETA[4] : SEMAFORO.alerta)}
              formato={moneda}
            />
          </Marco>
        )}

        {(b.cargando || conAsistencia) && (
          <Marco
            titulo="Faltas y tardanzas"
            subtitulo="A la derecha, cuántas fueron faltas"
            cargando={b.cargando}
            error={b.error}
            vacio={vacio(!r?.incidencias?.length)}
            mensajeVacio="Nadie faltó ni llegó tarde"
            alto={220}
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
          alto={220}
        >
          <HBarChart items={(r?.porArea ?? []).map((x) => ({ nombre: x.nombre, valor: x.valor }))} formato={entero} />
        </Marco>
      </div>
    </div>
  )
}
