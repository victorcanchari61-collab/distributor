import { CircleDollarSign, Contact, LayoutGrid, MapPinOff, Package, Truck } from 'lucide-react'
import { BarChart, HBarChart, Kpi, Marco, PALETA, SEMAFORO, pct } from '../../components/charts'
import { dashboardApi } from './dashboardApi'
import { Encabezado, FilaKpi, rejilla, useBloque, useTablero } from './comun'

const entero = (n: number) => n.toLocaleString('es-PE', { maximumFractionDigits: 0 })
const plural = (n: number, uno: string, varios: string) => `${entero(n)} ${n === 1 ? uno : varios}`

/** El estado del padrón: cuántos clientes, productos y proveedores hay y qué tan completas están sus fichas. */
export function MaestrosDashboard() {
  const t = useTablero()
  const b = useBloque(() => dashboardApi.maestros(t.desde, t.hasta), [t.desde, t.hasta, t.version])
  const r = b.datos
  const vacio = (sinDatos: boolean) => !b.cargando && !b.error && sinDatos
  const conProductos = r?.productosActivos != null

  return (
    <div className="space-y-5">
      <Encabezado
        icono={<LayoutGrid size={20} />}
        titulo="Resumen de maestros"
        descripcion={
          r?.soloPropio
            ? 'Los clientes de tus rutas, los productos y los proveedores.'
            : 'Clientes, productos y proveedores: cuántos hay y qué les falta.'
        }
        tablero={t}
      />

      <FilaKpi cargando={b.cargando}>
        {r && (
          <>
            <Kpi
              titulo="Clientes activos"
              valor={entero(r.clientesActivos)}
              color={PALETA[0]}
              icono={<Contact size={15} />}
              nota={`${plural(r.clientesNuevos, 'nuevo', 'nuevos')} en el período`}
            />
            <Kpi
              titulo="Clientes sin ruta"
              valor={entero(r.clientesSinRuta)}
              color={r.clientesSinRuta > 0 ? SEMAFORO.alerta : SEMAFORO.bien}
              icono={<MapPinOff size={15} />}
              nota="No aparecen en las visitas"
            />
            {conProductos ? (
              <>
                <Kpi
                  titulo="Productos activos"
                  valor={entero(r.productosActivos ?? 0)}
                  color={PALETA[4]}
                  icono={<Package size={15} />}
                  nota={`${plural(r.presentaciones ?? 0, 'presentación', 'presentaciones')}`}
                />
                <Kpi
                  titulo="Productos sin precio"
                  valor={entero(r.productosSinPrecio ?? 0)}
                  color={(r.productosSinPrecio ?? 0) > 0 ? SEMAFORO.mal : SEMAFORO.bien}
                  icono={<CircleDollarSign size={15} />}
                  nota="Sin lista ni precio de referencia"
                />
              </>
            ) : (
              <Kpi
                titulo="Clientes desactivados"
                valor={entero(r.clientesInactivos)}
                color={SEMAFORO.neutro}
                icono={<Contact size={15} />}
              />
            )}
          </>
        )}
      </FilaKpi>

      <div className={rejilla(3)}>
        <Marco
          className="lg:col-span-2"
          titulo="Clientes nuevos por mes"
          subtitulo="Altas de los últimos doce meses"
          cargando={b.cargando}
          error={b.error}
          vacio={vacio(!r?.nuevosPorMes.some((m) => m.valor > 0))}
          alto={240}
        >
          <BarChart
            alto={240}
            etiquetas={(r?.nuevosPorMes ?? []).map((m) => m.nombre)}
            series={[
              {
                id: 'nuevos',
                nombre: 'Clientes nuevos',
                color: PALETA[0],
                valores: (r?.nuevosPorMes ?? []).map((m) => m.valor),
              },
            ]}
            formato={entero}
            formatoEje={entero}
          />
        </Marco>

        <Marco
          titulo="Fichas completas"
          subtitulo="Qué parte de los clientes activos tiene cada dato"
          cargando={b.cargando}
          error={b.error}
          vacio={vacio(!r?.clientesActivos)}
          alto={240}
        >
          <HBarChart
            maximo={100}
            formato={(n) => pct(n, 0)}
            items={(r?.completitud ?? []).map((c) => ({
              nombre: c.nombre,
              valor: c.valor,
              detalle: entero(c.cantidad),
              color: c.valor >= 90 ? SEMAFORO.bien : c.valor >= 60 ? SEMAFORO.alerta : SEMAFORO.mal,
            }))}
          />
        </Marco>
      </div>

      <div className={rejilla(2)}>
        <Marco
          titulo="Clientes por ruta"
          subtitulo={
            r && r.clientesSinRuta > 0
              ? `${plural(r.clientesSinRuta, 'cliente', 'clientes')} sin ruta`
              : 'Clientes activos de cada ruta'
          }
          cargando={b.cargando}
          error={b.error}
          vacio={vacio(!r?.clientesPorRuta.length)}
          alto={230}
        >
          <HBarChart
            items={(r?.clientesPorRuta ?? []).map((c) => ({ nombre: c.nombre, valor: c.valor }))}
            formato={entero}
            unColor={PALETA[0]}
          />
        </Marco>

        <Marco
          titulo="Clientes por día de visita"
          subtitulo="Cuántos toca visitar cada día de la semana"
          cargando={b.cargando}
          error={b.error}
          vacio={vacio(!r?.clientesPorDia.some((d) => d.valor > 0))}
          alto={230}
        >
          <BarChart
            alto={230}
            etiquetas={(r?.clientesPorDia ?? []).map((d) => d.nombre.slice(0, 3))}
            etiquetasLargas={(r?.clientesPorDia ?? []).map((d) => d.nombre)}
            series={[
              {
                id: 'dia',
                nombre: 'Clientes',
                color: PALETA[5],
                valores: (r?.clientesPorDia ?? []).map((d) => d.valor),
              },
            ]}
            colorDe={(_, i) => (r?.clientesPorDia[i]?.nombre === 'Sin día' ? SEMAFORO.neutro : PALETA[5])}
            formato={entero}
            formatoEje={entero}
          />
        </Marco>
      </div>

      {(b.cargando || conProductos) && (
        <div className={rejilla(2)}>
          <Marco
            titulo="Productos por categoría"
            subtitulo={
              r && r.productosSinFoto
                ? `${plural(r.productosSinFoto, 'producto', 'productos')} sin foto en el catálogo`
                : undefined
            }
            cargando={b.cargando}
            error={b.error}
            vacio={vacio(!r?.productosPorCategoria?.length)}
            alto={230}
          >
            <HBarChart
              items={(r?.productosPorCategoria ?? []).map((c) => ({ nombre: c.nombre, valor: c.valor }))}
              formato={entero}
            />
          </Marco>

          <Marco
            titulo="Productos por marca"
            subtitulo={
              r?.proveedoresActivos != null
                ? `${plural(r.proveedoresActivos, 'proveedor activo', 'proveedores activos')}`
                : undefined
            }
            derecha={<Truck size={15} className="text-ink-soft" />}
            cargando={b.cargando}
            error={b.error}
            vacio={vacio(!r?.productosPorMarca?.length)}
            alto={230}
          >
            <HBarChart
              items={(r?.productosPorMarca ?? []).map((c) => ({ nombre: c.nombre, valor: c.valor }))}
              formato={entero}
              unColor={PALETA[4]}
            />
          </Marco>
        </div>
      )}
    </div>
  )
}
