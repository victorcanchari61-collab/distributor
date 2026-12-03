namespace Backend.Models;

/// <summary>
/// Lo que se puede hacer sobre un submódulo.
///
/// No es la lista de siempre (crear/editar/borrar): el negocio tiene acciones
/// propias que antes se decidían por rol a mano — anular una venta, confirmar
/// un pedido, exportar el padrón de clientes.
/// </summary>
public static class Accion
{
    /// <summary>Entrar a la pantalla. Sin esto no aplica ninguna otra.</summary>
    public const string Ver = "ver";

    public const string Crear = "crear";
    public const string Editar = "editar";

    /// <summary>Dejar sin efecto un documento ya emitido, conservándolo.</summary>
    public const string Anular = "anular";

    /// <summary>Borrado definitivo. Solo donde de verdad se puede borrar.</summary>
    public const string Eliminar = "eliminar";

    public const string Exportar = "exportar";
    public const string Importar = "importar";

    /// <summary>Cerrar el documento y que surta efecto: despachar, recibir.</summary>
    public const string Confirmar = "confirmar";

    /// <summary>Registrar o anular un pago o un cobro.</summary>
    public const string Cobrar = "cobrar";

    /// <summary>Registrar un ingreso a mano (Mi Caja, Movimientos): plata que no viene de una venta.</summary>
    public const string Ingreso = "ingreso";

    /// <summary>Registrar un egreso a mano (Mi Caja, Movimientos): un gasto, un pasaje, combustible.</summary>
    public const string Egreso = "egreso";

    /// <summary>Mover plata entre cuentas propias: la Bóveda, las cajas y los bancos.</summary>
    public const string Transferir = "transferir";

    public static readonly string[] Todas =
    [
        Ver, Crear, Editar, Anular, Eliminar, Exportar, Importar, Confirmar, Cobrar, Ingreso, Egreso, Transferir,
    ];
}

/// <summary>
/// Qué submódulos existen y qué acciones admite cada uno.
///
/// Es la fuente de verdad del sistema de permisos: el backend valida contra
/// esto y la pantalla de Accesos dibuja su matriz con lo que devuelve el
/// catálogo. Si estuviera duplicado en el front, las dos listas se separarían
/// con el primer submódulo nuevo.
///
/// Cada submódulo declara SOLO las acciones que tienen sentido en él: la
/// auditoría no se crea, el kardex no se anula. Sin ese recorte la matriz
/// serían 41 × 9 = 369 casillas, la mayoría sin significado, y nadie la
/// configuraría bien.
///
/// La clave es la misma del menú (<c>modulo.submodulo</c>), así el front no
/// necesita traducir nada y el módulo se deduce del prefijo — por eso el
/// módulo NO se guarda como permiso aparte: tenerlo en dos niveles permitiría
/// estados contradictorios ("Facturación denegado" pero "Pedidos permitido").
/// </summary>
public static class CatalogoPermisos
{
    /// <summary>Un listado que además se exporta, pero no se edita desde aquí.</summary>
    private static readonly string[] Consulta = [Accion.Ver, Accion.Exportar];

    /// <summary>Un catálogo común: se ve, se crea, se edita y se borra.</summary>
    private static readonly string[] Catalogo =
        [Accion.Ver, Accion.Crear, Accion.Editar, Accion.Eliminar];

    /// <summary>
    /// Un catálogo que solo se desactiva.
    ///
    /// Para lo que tiene historial detrás: borrarlo dejaría documentos
    /// apuntando a un registro que ya no existe.
    /// </summary>
    private static readonly string[] CatalogoSinBorrado =
        [Accion.Ver, Accion.Crear, Accion.Editar];

    /// <summary>Un catálogo grande, con carga masiva desde archivo.</summary>
    private static readonly string[] CatalogoImportable =
        [Accion.Ver, Accion.Crear, Accion.Editar, Accion.Eliminar, Accion.Exportar, Accion.Importar];

    /// <summary>Un documento que se emite, se corrige y se anula.</summary>
    private static readonly string[] Documento =
        [Accion.Ver, Accion.Crear, Accion.Editar, Accion.Anular, Accion.Exportar];

    /// <summary>Un documento que además se confirma (se despacha o se recibe).</summary>
    private static readonly string[] DocumentoConfirmable =
        [Accion.Ver, Accion.Crear, Accion.Editar, Accion.Anular, Accion.Confirmar, Accion.Exportar];

    public static readonly IReadOnlyDictionary<string, string[]> Submodulos =
        new Dictionary<string, string[]>
        {
            // --- Dashboard ---
            // Un tablero por área, cada uno con su propio permiso: quien maneja el almacén ve
            // Inventario sin que eso le abra las ganancias. Son solo de lectura.
            // Exportar (todos los dashboards): el reporte de su pestaña Reportes en PDF.
            ["dashboard.ventas"] = [Accion.Ver, Accion.Exportar],
            ["dashboard.rentabilidad"] = [Accion.Ver, Accion.Exportar],
            ["dashboard.cobranza"] = [Accion.Ver, Accion.Exportar],
            ["dashboard.compras"] = [Accion.Ver, Accion.Exportar],
            ["dashboard.inventario"] = [Accion.Ver, Accion.Exportar],
            ["dashboard.reparto"] = [Accion.Ver, Accion.Exportar],
            // Qué productos no se mueven (y dónde sí se venden) y cómo le va a cada mercado o ruta frente al año
            // anterior. Solo lectura; zonas respeta el alcance de clientes del CRM.
            ["dashboard.sinventas"] = [Accion.Ver],
            ["dashboard.zonas"] = [Accion.Ver],
            // El "Resumen" de los módulos que no tenían tablero. Solo lectura, como los demás.
            ["dashboard.maestros"] = [Accion.Ver],
            ["dashboard.visitas"] = [Accion.Ver],
            ["dashboard.crm"] = [Accion.Ver],
            ["dashboard.rrhh"] = [Accion.Ver],
            ["dashboard.config"] = [Accion.Ver],

            // --- CRM ---
            // Gestión y seguimiento: la ficha de un cliente y los contactos que se le hacen (llamadas, visitas,
            // WhatsApp, correos). Ver entra a la ficha; Crear registra una gestión; Editar corrige o reprograma una.
            // Es también el submódulo con el que se configura el alcance de TODO el CRM ("solo mis clientes").
            ["crm.seguimiento"] = [Accion.Ver, Accion.Crear, Accion.Editar],
            // Reportes de quién compra menos, del 1 de enero a hoy contra el mismo tramo del año anterior. De lectura;
            // Exportar es bajar la lista a Excel (saca los datos de los clientes fuera del sistema).
            ["crm.caida"] = [Accion.Ver, Accion.Exportar],
            ["crm.vendedores"] = [Accion.Ver, Accion.Exportar],
            // Los tramos y el ciclo de la categoría de los clientes (Socio a Inactivo). Editar es guardarlos
            // y también "Calcular ahora".
            ["crm.categorizacion"] = [Accion.Ver, Accion.Editar],

            // --- Maestros ---
            ["maestros.clientes"] = CatalogoImportable,
            ["maestros.proveedores"] = CatalogoImportable,
            ["maestros.productos"] = CatalogoImportable,
            // El catálogo de productos para enseñarle al cliente (fotos, presentaciones y precios). Solo se mira.
            ["maestros.catalogo"] = [Accion.Ver],

            // --- Compras ---
            // Lo que el almacén pide que se compre. Confirmar = atenderla: rechazarla o hacer con ella la orden de compra.
            ["compras.solicitudes"] = DocumentoConfirmable,
            ["compras.ordenes"] = DocumentoConfirmable,
            ["compras.compras"] = [.. Documento, Accion.Cobrar],
            ["compras.recepciones"] = Documento,
            // Lo que se le devuelve al proveedor (llegó mal o no llegó). Cobrar es registrar que devolvió la plata de
            // un saldo a favor (o anular ese cobro).
            ["compras.devoluciones"] = [Accion.Ver, Accion.Crear, Accion.Anular, Accion.Cobrar, Accion.Exportar],

            // --- Inventario ---
            ["inv.almacenes"] = Catalogo,
            // Dónde está puesto cada producto dentro del almacén: verlo y ponerlo o moverlo (también en lote).
            ["inv.ubicaciones"] = [Accion.Ver, Accion.Editar],
            // El plano de cada piso: verlo (y buscar dónde está un producto) o dibujarlo y mover mercadería en él.
            ["inv.plano"] = [Accion.Ver, Accion.Editar],
            ["inv.stock"] = Consulta,
            ["inv.kardex"] = Consulta,
            ["inv.ajustes"] = Documento,
            ["inv.transferencias"] = Documento,
            ["inv.prestamos"] = DocumentoConfirmable,
            ["inv.lotes"] = Consulta,
            ["inv.conteos"] = Documento,

            // --- Facturación ---
            ["fact.pedidos"] = DocumentoConfirmable,
            // Las manda el cliente desde el portal: aquí solo se ven y se descartan. Atenderlas es crear el pedido
            // (fact.pedidos:crear) jalándolas desde el formulario.
            ["fact.cotizaciones"] = [Accion.Ver, Accion.Anular],
            ["fact.notaventa"] = [.. Documento, Accion.Cobrar],
            ["fact.precios"] = Catalogo,
            // Un submódulo por tipo de comprobante: quien factura no tiene por qué emitir notas de crédito.
            ["fact.facturas"] = Documento,
            ["fact.boletas"] = Documento,
            ["fact.notascredito"] = Documento,
            ["fact.notasdebito"] = Documento,

            // --- Finanzas ---
            ["finanzas.metodospago"] = Catalogo,
            ["finanzas.cobrar"] = [Accion.Ver, Accion.Cobrar, Accion.Exportar],
            ["finanzas.pagar"] = [Accion.Ver, Accion.Cobrar, Accion.Exportar],
            // Las deudas que quedaron vivas en el sistema anterior: se suben una vez (Importar) y se cobran o pagan
            // aquí hasta saldarse (Cobrar sirve para los dos lados); Anular deshace un pago registrado aquí.
            ["finanzas.deudasanteriores"] = [Accion.Ver, Accion.Importar, Accion.Cobrar, Accion.Anular],
            // Cuánto se ganó con cada producto: ventas menos lo que costó la
            // mercadería. Es un dato del negocio, no de cualquiera: se da a
            // quien lo necesite, y el alcance lo recorta a lo propio.
            ["finanzas.ganancias"] = [Accion.Ver],
            // Ver el saldo y los movimientos de las cajas. "Mi Caja" (la
            // propia) es autoservicio y no pasa por este permiso.
            // Ingreso y egreso: los botones de Mi Caja, por separado. Cerrar la caja no pide permiso:
            // quien tiene caja siempre puede entregarla a la Bóveda.
            ["finanzas.caja"] = [Accion.Ver, Accion.Ingreso, Accion.Egreso],
            // Alta de una Caja para un vendedor/repartidor y a quién se le
            // asigna: no se crea sola, solo quien tiene este permiso decide
            // quién puede cobrar en efectivo.
            ["finanzas.cajas"] = [Accion.Ver, Accion.Crear, Accion.Editar],
            // Ver los cierres de caja de todos y anular uno mal contado. El
            // cierre propio se hace en Mi Caja, sin este permiso. Confirmar es
            // verificar en el banco los cobros por Yape, Plin o transferencia
            // (o rechazarlos, y se le descuentan a quien cobró).
            ["finanzas.cierres"] = [Accion.Ver, Accion.Confirmar, Accion.Anular],
            // Cuentas bancarias: catálogo (sin eliminar: una cuenta con
            // movimientos no se puede borrar sin dejar huérfano su historial)
            // más la conciliación contra el extracto.
            ["finanzas.bancos"] = [Accion.Ver, Accion.Crear, Accion.Editar],
            // Ingresos y egresos: el catálogo de categorías y las plantillas
            // recurrentes (con el pago de las pendientes).
            ["finanzas.operativos"] = [Accion.Ver, Accion.Crear, Accion.Editar, Accion.Anular, Accion.Eliminar],
            // El kardex del dinero: todo lo que entra y sale de cajas y bancos.
            // Ingreso y egreso son el "Nuevo movimiento" a mano, cada uno por su lado. Transferir es
            // "Mover plata" entre cuentas propias, aquí y en la Bóveda. Anular, cualquiera de ellos.
            ["finanzas.movimientos"] = [Accion.Ver, Accion.Ingreso, Accion.Egreso, Accion.Transferir, Accion.Anular, Accion.Exportar],
            // Préstamos recibidos: registrarlos, pagarlos (crear) y anular un
            // préstamo o un pago mal registrado.
            ["finanzas.financiamiento"] = [Accion.Ver, Accion.Crear, Accion.Anular],
            // Estado de resultados: si el negocio gana, en un rango de fechas.
            ["finanzas.resultados"] = [Accion.Ver, Accion.Exportar],

            // --- TMS ---
            /*
             * TMS no declara "eliminar" a proposito: detras de un mercado, una
             * ruta, un vehiculo o un conductor hay clientes, repartos e
             * historial. Se desactivan, que ademas es lo que suele hacer falta
             * — el camion esta en el taller, el conductor de vacaciones — y a
             * diferencia de un borrado se puede deshacer.
             */
            ["tms.mercados"] = CatalogoSinBorrado,
            ["tms.rutas"] = CatalogoSinBorrado,
            ["tms.flota"] = CatalogoSinBorrado,
            ["tms.conductores"] = CatalogoSinBorrado,
            // Un despacho no se borra: se anula, y sus pedidos vuelven a
            // quedar libres para otro camion.
            ["tms.despachos"] = Documento,
            // Por que no se entrego algo. Los crea el dueño; se desactivan,
            // no se borran, porque cada novedad registrada apunta a uno.
            ["tms.motivos"] = CatalogoSinBorrado,
            // Lo que no se entregó, y la revisión de lo que vuelve en el
            // camión. "Confirmar" es contar y dar por recibida o faltante.
            ["tms.novedades"] = [Accion.Ver, Accion.Confirmar, Accion.Exportar],

            // --- DMS ---
            // Una lista de trabajo, no un documento: no se crea ni se anula
            // una visita, se mira a quien toca y se le toma el pedido.
            ["dms.visitas"] = Consulta,
            /*
             * Sin "crear": una devolucion no se registra a mano, nace de
             * editarle la cantidad a una nota de venta. Aqui solo se miran
             * todas juntas y se resuelven, y confirmar es aprobar o rechazar
             * — separado de ver para que no las apruebe cualquiera.
             */
            ["dms.devoluciones"] = [Accion.Ver, Accion.Confirmar, Accion.Exportar],
            ["dms.evidencias"] = Consulta,

            // --- RR. HH. ---
            // La gente que trabaja en el negocio. No se importa: son pocos y se dan de alta a mano.
            // Exportar: el padrón de empleados en PDF.
            ["rrhh.empleados"] = [.. Catalogo, Accion.Exportar],
            /*
             * Un registro por empleado y día. Se corrige o se anula (marcado
             * por error), no se borra: es lo que sostiene el historial. Lleva
             * además "eliminar" porque desde la misma pantalla se administran
             * los feriados (Feriado.cs), que SÍ se borran sin más — son solo
             * una referencia para el calendario, no un documento con historial.
             */
            ["rrhh.asistencia"] = [.. Documento, Accion.Eliminar],
            // El pago semanal: armarla y pagarla (crear), ajustar bonos y
            // descuentos (editar), y anular una pagada por error.
            // Exportar: las boletas de pago y la planilla de la semana en PDF.
            ["rrhh.planilla"] = [Accion.Ver, Accion.Crear, Accion.Editar, Accion.Anular, Accion.Exportar],
            // Plata a cuenta del sueldo: se da (crear), se cambia cómo se descuenta (editar) o se anula.
            // Exportar: el reporte de adelantos en PDF.
            ["rrhh.adelantos"] = [Accion.Ver, Accion.Crear, Accion.Editar, Accion.Anular, Accion.Exportar],

            // --- Configuración ---
            ["config.usuarios"] = Catalogo,
            ["config.roles"] = Catalogo,
            ["config.accesos"] = [Accion.Ver, Accion.Editar],
            // Con varias sucursales la empresa se da de alta y se retira, no
            // solo se corrige: sin crear/eliminar esas dos operaciones tendrian
            // que colgarse de "editar" y quien pudiera cambiar un RUC podria
            // tambien borrar la sucursal.
            ["config.empresa"] = Catalogo,
            // La bitácora crece con cada cambio del sistema: eliminar es la
            // depuración masiva por filtros, no el borrado de un registro.
            ["config.auditoria"] = [Accion.Ver, Accion.Exportar, Accion.Eliminar],
            ["config.series"] = Catalogo,
            ["config.parametros"] = [Accion.Ver, Accion.Editar],
        };

    /// <summary>El módulo al que pertenece un submódulo: el prefijo de su clave.</summary>
    public static string ModuloDe(string submodulo)
    {
        var punto = submodulo.IndexOf('.');
        return punto < 0 ? submodulo : submodulo[..punto];
    }

    /// <summary>
    /// Si ese permiso puede existir. Sirve para no guardar basura: un submódulo
    /// mal escrito o una acción que ese submódulo no admite.
    /// </summary>
    public static bool EsValido(string submodulo, string accion) =>
        Submodulos.TryGetValue(submodulo, out var acciones) && acciones.Contains(accion);

    /// <summary>Los submódulos de un módulo, para expandir "marcar todo".</summary>
    public static IEnumerable<string> DelModulo(string modulo) =>
        Submodulos.Keys.Where(s => ModuloDe(s) == modulo);
}
