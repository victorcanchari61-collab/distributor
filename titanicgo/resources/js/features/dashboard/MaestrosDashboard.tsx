import {
  CalendarX,
  CircleDollarSign,
  ClipboardCheck,
  Contact,
  ImageOff,
  LayoutGrid,
  MapPinOff,
  Package,
  PhoneOff,
  Truck,
} from 'lucide-react'
import { BarChart, BarrasMeta, HBarChart, Kpi, Marco, Mosaico, PALETA, SEMAFORO, pct } from '../../components/charts'
import { dashboardApi } from './dashboardApi'
import { Encabezado, FilaKpi, rejilla, useBloque, useEnVivo, useTablero } from './comun'
import { ListaPendientes } from './ListaPendientes'
import type { Pendiente } from './ListaPendientes'

const entero = (n: number) => n.toLocaleString('es-PE', { maximumFractionDigits: 0 })
const plural = (n: number, uno: string, varios: string) => `${entero(n)} ${n === 1 ? uno : varios}`

/** Una ficha "completa" tiene el dato en 9 de cada 10 clientes. */
const META_FICHA = 90

/** El estado del padrón: cuántos clientes, productos y proveedores hay y qué tan completas están sus fichas. */
export function MaestrosDashboard() {
  const t = useTablero()
  useEnVivo(t, ['clientes', 'productos', 'proveedores', 'listasprecio', 'rutas'])
  const b = useBloque(() => dashboardApi.maestros(t.desde, t.hasta), [t.desde, t.hasta, t.version], t.pulso)
  const r = b.datos
  const vacio = (sinDatos: boolean) => !b.cargando && !b.error && sinDatos
  const conProductos = r?.productosActivos != null

  const dato = (nombre: string) => r?.completitud.find((c) => c.nombre === nombre)
  const promedioFicha = r?.completitud.length
    ? r.completitud.reduce((s, c) => s + c.valor, 0) / r.completitud.length
    : null

  const pendientes: Pendiente[] = r
    ? [
        ...(conProductos
          ? [
              {
                icono: <CircleDollarSign size={15} />,
                cantidad: r.productosSinPrecio ?? 0,
                texto: 'productos sin precio',
                detalle: 'Sin lista ni precio de referencia: no se pueden vender',
                tono: 'mal' as const,
                destino: 'fact.precios',
              },
              {
                icono: <ImageOff size={15} />,
                cantidad: r.productosSinFoto ?? 0,
                texto: 'productos sin foto',
                detalle: 'Salen sin imagen en el catálogo',
                tono: 'alerta' as const,
                destino: 'maestros.productos',
              },
            ]
          : []),
        {
          icono: <MapPinOff size={15} />,
          cantidad: r.clientesSinRuta,
          texto: 'clientes sin ruta',
          detalle: 'Nadie los visita',
          tono: 'mal',
          destino: 'maestros.clientes',
        },
        {
          icono: <CalendarX size={15} />,
          cantidad: r.clientesActivos - (dato('Con día de visita')?.cantidad ?? r.clientesActivos),
          texto: 'clientes sin día de visita',
          detalle: 'No aparecen en la lista de visitas',
          tono: 'alerta',
          destino: 'maestros.clientes',
        },
        {
          icono: <PhoneOff size={15} />,
          cantidad: r.clientesActivos - (dato('Con teléfono')?.cantidad ?? r.clientesActivos),
          texto: 'clientes sin teléfono',
          detalle: 'No se les puede mandar el comprobante por WhatsApp',
          tono: 'alerta',
          destino: 'maestros.clientes',
        },
      ]
    : []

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
            {conProductos && (
              <Kpi
                titulo="Productos activos"
                valor={entero(r.productosActivos ?? 0)}
                color={PALETA[4]}
                icono={<Package size={15} />}
                nota={plural(r.presentaciones ?? 0, 'presentación', 'presentaciones')}
              />
            )}
            {r.proveedoresActivos != null && (
              <Kpi
                titulo="Proveedores activos"
                valor={entero(r.proveedoresActivos)}
                color={PALETA[5]}
                icono={<Truck size={15} />}
              />
            )}
            <Kpi
              titulo="Fichas completas"
              valor={promedioFicha !== null ? pct(promedioFicha, 0) : '—'}
              color={promedioFicha !== null && promedioFicha >= META_FICHA ? SEMAFORO.bien : SEMAFORO.alerta}
              icono={<ClipboardCheck size={15} />}
              nota="Promedio de los datos de cada cliente"
            />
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
          titulo="Por atender"
          subtitulo="Lo que falta en los maestros"
          cargando={b.cargando}
          error={b.error}
          alto={240}
        >
          <ListaPendientes items={pendientes} />
        </Marco>
      </div>

      <div className={rejilla(2)}>
        <Marco
          titulo="Clientes por ruta"
          subtitulo="El tamaño de cada cuadro es la cantidad de clientes activos"
          cargando={b.cargando}
          error={b.error}
          vacio={vacio(!r?.clientesPorRuta.length)}
          alto={230}
        >
          <Mosaico
            alto={230}
            formato={entero}
            items={(r?.clientesPorRuta ?? []).map((c) => ({
              nombre: c.nombre === 'Sin ruta' || c.nombre.startsWith('Otros') ? c.nombre : `Ruta ${c.nombre}`,
              valor: c.valor,
              color: c.nombre === 'Sin ruta' ? SEMAFORO.neutro : undefined,
            }))}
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

      <div className={rejilla(3)}>
        <Marco
          titulo="Fichas de clientes"
          subtitulo={`Qué parte tiene cada dato, contra la meta de ${META_FICHA}%`}
          cargando={b.cargando}
          error={b.error}
          vacio={vacio(!r?.clientesActivos)}
          alto={230}
        >
          <BarrasMeta
            meta={META_FICHA}
            items={(r?.completitud ?? []).map((c) => ({ nombre: c.nombre, valor: c.valor }))}
          />
        </Marco>

        {(b.cargando || conProductos) && (
          <>
            <Marco
              titulo="Productos por categoría"
              subtitulo="Productos activos de cada categoría"
              cargando={b.cargando}
              error={b.error}
              vacio={vacio(!r?.productosPorCategoria?.length)}
              alto={230}
            >
              <Mosaico
                alto={230}
                formato={entero}
                items={(r?.productosPorCategoria ?? []).map((c) => ({ nombre: c.nombre, valor: c.valor }))}
              />
            </Marco>

            <Marco
              titulo="Productos por marca"
              subtitulo="Las marcas con más productos"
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
          </>
        )}
      </div>
    </div>
  )
}
