import { useCallback, useState } from 'react'
import type { ReactNode } from 'react'
import { Menu, PanelLeftOpen, PanelRightOpen } from 'lucide-react'
import { CabeceraGlobalContext, cn } from '../ui'
import type { CabeceraGlobal } from '../ui'
import { BarraNavegacion } from './BarraNavegacion'
import { BuscadorVistas } from './BuscadorVistas'
import { CampanaAlertas, MenuCuenta } from './CuentaUsuario'
import { useEsCelular } from './formatoNavegacion'
import type { FormatoNavegacion, PreferenciasNavegacion } from './formatoNavegacion'
import { Sidebar } from './Sidebar'
import { resolveNav } from './navigation'

export interface DashboardLayoutProps {
  active: string
  onSelect: (id: string) => void
  userName: string
  userEmail: string
  userFoto: string | null
  onPerfil: () => void
  onLogout: () => void
  /** La barra de pestañas de trabajo: va arriba, a la izquierda de la cuenta y la campana. */
  pestanas?: ReactNode
  /**
   * Las pestañas en una columna flotante a un costado (solo con la barra de abajo, fuera del celular). Si viene, la
   * franja de arriba lleva solo la cuenta y la campana.
   */
  columnaPestanas?: ReactNode
  /** Tema, navegación y pestañas: lo elige cada persona en Preferencias (menú de la cuenta). */
  preferencias: PreferenciasNavegacion
  children: ReactNode
}

// Con las pestañas arriba, las cabeceras de las vistas no llevan la cuenta ni la campana: van en la franja, junto a ellas.
const SIN_CABECERA_GLOBAL: CabeceraGlobal = {}

/**
 * Estructura de la aplicación: arriba, una franja con las pestañas de trabajo, la cuenta y la campana; a la
 * izquierda el menú lateral (o, si la persona lo eligió, una barra abajo o arriba); y el área de trabajo gris.
 *
 * El `data-sys` del contenedor lleva el color del sistema al que pertenece la vista abierta, así que cabeceras,
 * tablas y tarjetas se tiñen solas.
 */
export function DashboardLayout({
  active,
  onSelect,
  userName,
  userEmail,
  userFoto,
  onPerfil,
  onLogout,
  pestanas,
  columnaPestanas,
  preferencias,
  children,
}: DashboardLayoutProps) {
  const { formato, lado, onLado, ocultarBarra, posPestanas, ocultarPestanas } = preferencias
  const [collapsed, setCollapsed] = useState(false)
  const [mobileOpen, setMobileOpen] = useState(false)
  const [oculto, setOculto] = useState(false)
  // En celular manda la barra de módulos de abajo (como en la app), sea cual sea el formato elegido en escritorio:
  // un módulo por ícono, se desliza para ver los demás y al tocarlo abre la lista de sus vistas.
  const celular = useEsCelular()
  const formatoVisible: FormatoNavegacion = celular ? 'barra' : formato
  const barra = formatoVisible === 'barra'
  const superior = formatoVisible === 'superior'
  const lateral = formatoVisible === 'lateral'
  const derecha = lado === 'derecha'
  // Con la columna al costado, la franja de arriba se queda solo con la cuenta y la campana.
  const columna = barra && !celular && Boolean(columnaPestanas)

  const { sys } = resolveNav(active)
  // Qué pestañas tienen cabecera propia (PageHeader). Con la columna, la cuenta sube a esa cabecera, como en la fila del
  // título; la franja de arriba solo aparece si la vista a la vista no tiene cabecera (Inicio, una en construcción).
  const [conCabecera, setConCabecera] = useState<ReadonlyMap<string, number>>(new Map())
  const registrarEn = useCallback((clave: string) => {
    const sumar = (n: number) =>
      setConCabecera((m) => {
        const siguiente = new Map(m)
        const total = (m.get(clave) ?? 0) + n
        if (total > 0) siguiente.set(clave, total)
        else siguiente.delete(clave)
        return siguiente
      })
    sumar(1)
    return () => sumar(-1)
  }, [])
  const cuentaEnCabecera = columna && conCabecera.has(active)

  const cuenta = (
    <>
      {/* Buscar una pantalla por su nombre: Ctrl+K desde cualquier lado. */}
      <BuscadorVistas onIr={onSelect} />
      <MenuCuenta
        nombre={userName}
        email={userEmail}
        foto={userFoto}
        onPerfil={onPerfil}
        onLogout={onLogout}
        preferencias={preferencias}
      />
      <CampanaAlertas onNavigate={onSelect} />
    </>
  )
  const cabecera: CabeceraGlobal = columna ? { derecha: cuenta, registrarEn } : SIN_CABECERA_GLOBAL

  return (
    <div data-sys={sys} className="min-h-screen bg-surface-alt">
      {lateral && (
        <Sidebar
          active={active}
          onSelect={(id) => {
            onSelect(id)
            setMobileOpen(false)
          }}
          collapsed={collapsed}
          onToggleCollapsed={() => setCollapsed((c) => !c)}
          mobileOpen={mobileOpen}
          onCloseMobile={() => setMobileOpen(false)}
          oculto={oculto}
          onOcultar={() => setOculto(true)}
          lado={lado}
          onLado={onLado}
        />
      )}

      {barra && (
        <BarraNavegacion active={active} onSelect={onSelect} colocacion="inferior" autoOcultar={ocultarBarra} />
      )}
      {barra && !celular && columnaPestanas}

      <div
        className={cn(
          'flex min-h-screen flex-col transition-[padding] duration-200',
          lateral
            ? derecha
              ? cn('lg:pl-0', oculto ? 'lg:pr-0' : collapsed ? 'lg:pr-[72px]' : 'lg:pr-56')
              : cn('lg:pr-0', oculto ? 'lg:pl-0' : collapsed ? 'lg:pl-[72px]' : 'lg:pl-56')
            : '',
        )}
      >
        {/*
          Con la barra arriba, como en los sistemas de escritorio: una fila blanca a todo el ancho con los módulos y la
          cuenta; debajo las pestañas de trabajo, pegadas al contenido (la activa se funde con la página, así que entre
          ellas y la vista no puede ir nada).
        */}
        {superior ? (
          <header className="sticky top-0 z-30">
            <div className="flex h-14 items-center gap-3 border-b border-line bg-surface px-3 sm:px-5">
              <BarraNavegacion active={active} onSelect={onSelect} colocacion="superior" />

              <div className="flex shrink-0 items-center gap-2">
                <BuscadorVistas onIr={onSelect} />
                <MenuCuenta
                  nombre={userName}
                  email={userEmail}
                  foto={userFoto}
                  onPerfil={onPerfil}
                  onLogout={onLogout}
                  preferencias={preferencias}
                />
                <CampanaAlertas onNavigate={onSelect} />
              </div>
            </div>
            <div className="bg-slate-200/80 pt-1 pr-3 pl-1 backdrop-blur sm:pr-5">{pestanas}</div>
          </header>
        ) : cuentaEnCabecera ? null : (
          /* La franja de arriba: las pestañas abiertas a la izquierda; la cuenta y la campana a la derecha. */
          <header
            className={cn(
              'sticky top-0 z-30 pr-3 pl-1 backdrop-blur sm:pr-5',
              columna ? 'bg-surface-alt/80 py-1.5' : 'bg-slate-200/80 pt-1',
            )}
          >
            <div className="flex items-end gap-2">
              {lateral && (
                <div className="mb-0.5 flex shrink-0 items-center">
                  <button
                    type="button"
                    onClick={() => setMobileOpen(true)}
                    aria-label="Abrir menú"
                    className="cursor-pointer rounded-lg p-1 text-ink-muted transition-colors hover:bg-surface lg:hidden"
                  >
                    <Menu size={20} />
                  </button>
                  {/* Solo con el sider oculto: es la única forma de recuperarlo. Sale del lado donde estaba. */}
                  {oculto && !derecha && (
                    <button
                      type="button"
                      onClick={() => setOculto(false)}
                      aria-label="Mostrar menú"
                      title="Mostrar menú"
                      className="hidden cursor-pointer rounded-lg p-1 text-ink-muted transition-colors hover:bg-surface hover:text-ink lg:block"
                    >
                      <PanelLeftOpen size={20} />
                    </button>
                  )}
                </div>
              )}

              <div className="min-w-0 flex-1">{columna ? null : pestanas}</div>

              <div className="mb-0.5 flex shrink-0 items-center gap-2">
                {lateral && oculto && derecha && (
                  <button
                    type="button"
                    onClick={() => setOculto(false)}
                    aria-label="Mostrar menú"
                    title="Mostrar menú"
                    className="hidden cursor-pointer rounded-lg p-1 text-ink-muted transition-colors hover:bg-surface hover:text-ink lg:block"
                  >
                    <PanelRightOpen size={20} />
                  </button>
                )}
                {cuenta}
              </div>
            </div>
          </header>
        )}

        {/*
          Con la barra de abajo se le deja todo su alto debajo, en cualquier ancho, para que nada quede tapado. Las
          tablas que llenan la pantalla bajan su paginación al costado de la barra cuando entra (lo miden ellas, ver
          SysDataTable): ahí no se pierde ese alto.
        */}
        <main
          className={cn(
            'flex-1 px-4 pt-4 sm:px-6',
            // Si la barra se esconde sola no hace falta dejarle su alto (en pantallas táctiles no se esconde).
            barra && (!ocultarBarra || celular) ? 'pb-24' : 'pb-4 sm:pb-6',
            // La columna de pestañas va fija a un costado: si se queda a la vista, el contenido le deja su ancho.
            columna && !ocultarPestanas && (posPestanas === 'derecha' ? 'md:pr-[14rem]' : 'md:pl-[14rem]'),
          )}
        >
          <CabeceraGlobalContext.Provider value={cabecera}>{children}</CabeceraGlobalContext.Provider>
        </main>
      </div>

      {/*
        Ancla para los modales: Modal se pinta con createPortal (ver su
        comentario) para no heredar el space-y de ListPage, pero si el
        destino fuera document.body quedaria fuera de este data-sys y
        saldria siempre en azul, sin importar el modulo abierto. Aqui
        adentro hereda el color correcto sin que Modal necesite saber cual
        es.
      */}
      <div id="modal-root" />
    </div>
  )
}
