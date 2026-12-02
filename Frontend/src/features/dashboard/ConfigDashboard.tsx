import { FileClock, KeyRound, Settings, ShieldAlert, ShieldCheck, Trash2, UserCog } from 'lucide-react'
import { CalendarioCalor, DonutChart, HBarChart, Kpi, Marco, Mosaico, PALETA, SEMAFORO } from '../../components/charts'
import { dashboardApi } from './dashboardApi'
import { Encabezado, FilaKpi, rejilla, useBloque, useEnVivo, useTablero } from './comun'
import { ListaPendientes } from './ListaPendientes'
import type { Pendiente } from './ListaPendientes'

const entero = (n: number) => n.toLocaleString('es-PE', { maximumFractionDigits: 0 })

const COLOR_ACCION: Record<string, string> = {
  Creados: SEMAFORO.bien,
  Modificados: PALETA[0],
  Eliminados: SEMAFORO.mal,
}

/** Quién usa el sistema, qué permisos se piden o se dieron sueltos, y quién cambia qué. */
export function ConfigDashboard() {
  const t = useTablero()
  useEnVivo(t, ['*'])
  const b = useBloque(() => dashboardApi.config(t.desde, t.hasta), [t.desde, t.hasta, t.version], t.pulso)
  const r = b.datos
  const vacio = (sinDatos: boolean) => !b.cargando && !b.error && sinDatos

  const conAccesos = r?.solicitudesPendientes != null
  const conAuditoria = r?.cambios != null

  const pendientes: Pendiente[] = r
    ? [
        ...(conAccesos
          ? [
              {
                icono: <ShieldAlert size={15} />,
                cantidad: r.solicitudesPendientes ?? 0,
                texto: 'solicitudes de permiso por responder',
                detalle: 'Alguien está esperando para seguir trabajando',
                tono: 'mal' as const,
                destino: 'config.accesos',
              },
              {
                icono: <KeyRound size={15} />,
                cantidad: r.permisosSueltos ?? 0,
                texto: 'permisos sueltos vigentes',
                detalle: 'Dados a una persona, no por su rol: revisa si deben seguir',
                tono: 'alerta' as const,
                destino: 'config.accesos',
              },
            ]
          : []),
        ...(conAuditoria
          ? [
              {
                icono: <Trash2 size={15} />,
                cantidad: r.eliminaciones ?? 0,
                texto: 'registros eliminados en el período',
                detalle: 'Revisa qué se borró y quién lo hizo',
                tono: 'alerta' as const,
                destino: 'config.auditoria',
              },
            ]
          : []),
      ]
    : []

  return (
    <div className="space-y-5">
      <Encabezado
        icono={<Settings size={20} />}
        titulo="Resumen de configuración"
        descripcion="Usuarios y roles, permisos pedidos y quién cambia qué."
        tablero={t}
      />

      <FilaKpi cargando={b.cargando}>
        {r && (
          <>
            <Kpi
              titulo="Usuarios activos"
              valor={entero(r.usuariosActivos)}
              color={PALETA[0]}
              icono={<UserCog size={15} />}
              nota={`${entero(r.usuariosInactivos)} ${r.usuariosInactivos === 1 ? 'desactivado' : 'desactivados'}`}
            />
            <Kpi
              titulo="Roles activos"
              valor={entero(r.roles)}
              color={PALETA[4]}
              icono={<ShieldCheck size={15} />}
              nota="Cada uno con su juego de permisos"
            />
            {conAccesos && (
              <Kpi
                titulo="Permisos aprobados"
                valor={entero(r.solicitudesAprobadas ?? 0)}
                color={SEMAFORO.bien}
                icono={<KeyRound size={15} />}
                nota={`${entero(r.solicitudesRechazadas ?? 0)} rechazados en el período`}
              />
            )}
            {conAuditoria && (
              <Kpi
                titulo="Cambios registrados"
                valor={entero(r.cambios ?? 0)}
                color={PALETA[5]}
                icono={<FileClock size={15} />}
                nota="Altas, cambios y bajas en el período"
              />
            )}
          </>
        )}
      </FilaKpi>

      <div className={rejilla(3)}>
        {(b.cargando || conAuditoria) && (
          <Marco
            className="lg:col-span-2"
            titulo="Actividad día por día"
            subtitulo="Cuántos cambios se registraron cada día: más oscuro, más movimiento"
            cargando={b.cargando}
            error={b.error}
            vacio={vacio(!r?.cambiosPorDia?.length)}
            alto={240}
          >
            <CalendarioCalor
              color={PALETA[5]}
              dias={(r?.cambiosPorDia ?? []).map((d) => ({
                fecha: d.fecha,
                valor: d.cambios,
                detalle: `${entero(d.cambios)} ${d.cambios === 1 ? 'cambio' : 'cambios'}`,
              }))}
            />
          </Marco>
        )}

        <Marco
          titulo="Por atender"
          subtitulo="Lo que espera una decisión"
          cargando={b.cargando}
          error={b.error}
          alto={240}
        >
          <ListaPendientes items={pendientes} />
        </Marco>
      </div>

      <div className={rejilla(2)}>
        <Marco
          titulo="Usuarios por rol"
          subtitulo="Usuarios activos de cada rol"
          cargando={b.cargando}
          error={b.error}
          vacio={vacio(!r?.usuariosPorRol.length)}
          alto={220}
        >
          <Mosaico
            alto={220}
            formato={entero}
            items={(r?.usuariosPorRol ?? []).map((x) => ({ nombre: x.nombre, valor: x.valor }))}
          />
        </Marco>

        {(b.cargando || conAuditoria) && (
          <Marco
            titulo="Tipo de cambio"
            subtitulo="Lo que se creó, se modificó y se eliminó"
            cargando={b.cargando}
            error={b.error}
            vacio={vacio(!r?.cambios)}
            mensajeVacio="Sin cambios en el período"
            alto={220}
          >
            <DonutChart
              porciones={(r?.porAccion ?? [])
                .filter((x) => x.valor > 0)
                .map((x) => ({ nombre: x.nombre, valor: x.valor, color: COLOR_ACCION[x.nombre] }))}
              formato={entero}
              centro={{ titulo: 'Cambios', valor: entero(r?.cambios ?? 0) }}
            />
          </Marco>
        )}
      </div>

      {(b.cargando || conAuditoria) && (
        <div className={rejilla(2)}>
          <Marco
            titulo="Qué se cambia"
            subtitulo="Las tablas con más movimiento"
            cargando={b.cargando}
            error={b.error}
            vacio={vacio(!r?.porEntidad?.length)}
            mensajeVacio="Sin cambios en el período"
            alto={220}
          >
            <HBarChart
              items={(r?.porEntidad ?? []).map((x) => ({ nombre: x.nombre, valor: x.valor }))}
              formato={entero}
              unColor={PALETA[5]}
            />
          </Marco>

          <Marco
            titulo="Quién hace más cambios"
            subtitulo="Los usuarios con más registros en la auditoría"
            cargando={b.cargando}
            error={b.error}
            vacio={vacio(!r?.porUsuario?.length)}
            mensajeVacio="Sin cambios en el período"
            alto={220}
          >
            <HBarChart
              items={(r?.porUsuario ?? []).map((x) => ({ nombre: x.nombre, valor: x.valor }))}
              formato={entero}
            />
          </Marco>
        </div>
      )}
    </div>
  )
}
