namespace Backend.Models;

/// <summary>De qué lado está una deuda traída del sistema anterior.</summary>
public static class TipoDeudaAnterior
{
    /// <summary>Una venta al crédito que el cliente todavía no termina de pagar.</summary>
    public const string Cobrar = "COBRAR";

    /// <summary>Una compra que todavía se le debe al proveedor.</summary>
    public const string Pagar = "PAGAR";

    public static bool EsValido(string tipo) => tipo is Cobrar or Pagar;
}

/// <summary>
/// Una deuda viva del sistema anterior: lo que quedó por cobrar o por pagar el día que se dejó de usar.
///
/// Es una foto, no un documento de este sistema: el nombre del cliente o proveedor va como texto (no se cruza con
/// los maestros de aquí), el detalle de productos y los pagos ya hechos se guardan tal cual vinieron, y nada de eso
/// mueve stock ni caja — eso ya pasó allá. Lo único que vive aquí son los pagos nuevos, que sí mueven caja, hasta que
/// el saldo llega a cero.
/// </summary>
public class DeudaAnterior
{
    public int Id { get; set; }

    /// <summary><see cref="TipoDeudaAnterior"/>.</summary>
    public string Tipo { get; set; } = TipoDeudaAnterior.Cobrar;

    /// <summary>El id de la venta o compra en el sistema anterior: importar dos veces no la duplica.</summary>
    public int OrigenId { get; set; }

    /// <summary>Serie y número como se imprimían allá: "NV01-13962".</summary>
    public string Documento { get; set; } = string.Empty;

    /// <summary>Nombre del cliente o proveedor, tal cual venía.</summary>
    public string Nombre { get; set; } = string.Empty;

    /// <summary>Día de emisión (día de calle, sin hora).</summary>
    public DateTime Fecha { get; set; }

    public DateTime? Vencimiento { get; set; }

    /// <summary>
    /// La ruta del cliente (solo en las de cobrar): la que tiene hoy en este sistema, o la que tenía en el anterior.
    /// Es lo que permite que cada vendedor vea y cobre solo las deudas de sus rutas.
    /// </summary>
    public int? RutaId { get; set; }
    public Ruta? Ruta { get; set; }

    public decimal Total { get; set; }

    /// <summary>Lo pagado hasta hoy: lo del sistema anterior más lo cobrado aquí (sin lo anulado).</summary>
    public decimal Pagado { get; set; }

    public decimal Saldo => Total - Pagado;

    public DateTime FechaImportacion { get; set; } = DateTime.UtcNow;
    public int? ImportadoPorId { get; set; }

    public ICollection<DeudaAnteriorDetalle> Detalle { get; set; } = [];
    public ICollection<DeudaAnteriorPago> Pagos { get; set; } = [];
}

/// <summary>Un producto de la venta o compra original, como texto.</summary>
public class DeudaAnteriorDetalle
{
    public int Id { get; set; }
    public int DeudaAnteriorId { get; set; }
    public DeudaAnterior? DeudaAnterior { get; set; }

    public string Producto { get; set; } = string.Empty;

    /// <summary>"Kilos", "Saco x 50": como se vendió.</summary>
    public string? Unidad { get; set; }

    public decimal Cantidad { get; set; }
    public decimal Precio { get; set; }
    public decimal Subtotal { get; set; }
}

/// <summary>
/// Un pago de la deuda. Los que vinieron del sistema anterior son historial fijo: su método es el nombre de allá y no
/// movieron caja aquí. Los registrados aquí usan un método de pago de este sistema y postean su movimiento.
/// </summary>
public class DeudaAnteriorPago
{
    public int Id { get; set; }
    public int DeudaAnteriorId { get; set; }
    public DeudaAnterior? DeudaAnterior { get; set; }

    public DateTime Fecha { get; set; }
    public decimal Monto { get; set; }

    /// <summary>Del sistema anterior: el nombre del método tal cual ("YAPE", "EFECTIVO"). Aquí: el del método elegido.</summary>
    public string Metodo { get; set; } = string.Empty;

    public bool DelSistemaAnterior { get; set; }

    public int? MetodoPagoId { get; set; }
    public MetodoPago? MetodoPago { get; set; }

    /// <summary>El movimiento de caja que generó (solo los registrados aquí).</summary>
    public int? MovimientoCuentaId { get; set; }

    public bool DesdeBoveda { get; set; }

    public string? Nota { get; set; }

    public int? UsuarioId { get; set; }
    public Usuario? Usuario { get; set; }

    public bool Anulado { get; set; }
}
