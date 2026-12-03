namespace Backend.Models;

/// <summary>
/// Una cosa que un rol puede hacer: una accion sobre un submodulo.
///
/// Antes era una fila por MODULO con cuatro banderas (ver/crear/editar/
/// eliminar). Eso no alcanzaba: dentro de Facturacion no es lo mismo emitir
/// una nota de venta que anularla, y acciones como exportar o importar no
/// existian.
///
/// El modulo NO se guarda: sale del prefijo de <see cref="Submodulo"/>
/// ("fact.pedidos" es de "fact"). Guardarlo aparte permitiria estados
/// contradictorios, como negar Facturacion y a la vez permitir Pedidos.
///
/// La combinacion valida la define <see cref="CatalogoPermisos"/>.
/// </summary>
public class RolPermiso
{
    public int Id { get; set; }
    public int RolId { get; set; }
    public Rol? Rol { get; set; }

    /// <summary>Clave del menu: "fact.pedidos", "inv.ajustes".</summary>
    public string Submodulo { get; set; } = string.Empty;

    /// <summary>Ver, crear, editar, anular... Ver <see cref="Accion"/>.</summary>
    public string Accion { get; set; } = string.Empty;

    /// <summary>
    /// Horario del permiso, en hora de Perú, todos los días: "los vendedores editan pedidos solo hasta las 8 p. m.".
    /// Null en los dos = a cualquier hora. Solo <see cref="HoraHasta"/> = desde que abre el día hasta esa hora; solo
    /// <see cref="HoraDesde"/> = desde esa hora hasta medianoche. Si desde es mayor que hasta, el horario cruza la
    /// medianoche (de 10 p. m. a 6 a. m.). Fuera del horario el rol no lo da; un permiso suelto a la persona sí.
    /// </summary>
    public TimeSpan? HoraDesde { get; set; }

    public TimeSpan? HoraHasta { get; set; }

    /// <summary>Si a esa hora del día (hora de Perú) el permiso vale.</summary>
    public static bool EnHorario(TimeSpan? desde, TimeSpan? hasta, TimeSpan ahora) => (desde, hasta) switch
    {
        (null, null) => true,
        (null, TimeSpan h) => ahora < h,
        (TimeSpan d, null) => ahora >= d,
        (TimeSpan d, TimeSpan h) when d <= h => ahora >= d && ahora < h,
        (TimeSpan d, TimeSpan h) => ahora >= d || ahora < h,
    };
}
