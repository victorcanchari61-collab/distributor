namespace Backend.Dtos.Responses;

public class DeudaAnteriorResponse
{
    public int Id { get; set; }
    public string Tipo { get; set; } = string.Empty;
    public int OrigenId { get; set; }
    public string Documento { get; set; } = string.Empty;
    public string Nombre { get; set; } = string.Empty;
    public DateTime Fecha { get; set; }
    public DateTime? Vencimiento { get; set; }
    public decimal Total { get; set; }
    public decimal Pagado { get; set; }
    public decimal Saldo { get; set; }
    public string? Ruta { get; set; }

    /// <summary>Días desde que venció (o desde la emisión, si no tenía vencimiento); 0 si aún no vence.</summary>
    public int DiasVencida { get; set; }

    public DateTime FechaImportacion { get; set; }
}

public class DeudaAnteriorDetalleResponse
{
    public string Producto { get; set; } = string.Empty;
    public string? Unidad { get; set; }
    public decimal Cantidad { get; set; }
    public decimal Precio { get; set; }
    public decimal Subtotal { get; set; }
}

public class DeudaAnteriorPagoResponse
{
    public int Id { get; set; }
    public DateTime Fecha { get; set; }
    public decimal Monto { get; set; }
    public string Metodo { get; set; } = string.Empty;
    public bool DelSistemaAnterior { get; set; }
    public bool Anulado { get; set; }
    public string? Usuario { get; set; }
    public string? Nota { get; set; }
}

/// <summary>Una deuda con su detalle de productos y todos sus pagos (los de allá y los de aquí).</summary>
public class DeudaAnteriorFichaResponse : DeudaAnteriorResponse
{
    public List<DeudaAnteriorDetalleResponse> Detalle { get; set; } = [];
    public List<DeudaAnteriorPagoResponse> Pagos { get; set; } = [];
}

public class ResumenDeudasAnterioresResponse
{
    public decimal PorCobrar { get; set; }
    public int DeudasPorCobrar { get; set; }
    public decimal PorPagar { get; set; }
    public int DeudasPorPagar { get; set; }

    /// <summary>Quien mira solo ve las de cobrar de sus rutas (un vendedor): no ve las de proveedores.</summary>
    public bool SoloMisRutas { get; set; }

    /// <summary>Lo cobrado y pagado aquí (sin lo anulado), desde que se importaron.</summary>
    public decimal Cobrado { get; set; }
    public decimal Pagado { get; set; }
}

public class ImportarDeudasResponse
{
    public int Creadas { get; set; }

    /// <summary>Ya estaban importadas (mismo documento del sistema anterior): no se tocan.</summary>
    public int YaEstaban { get; set; }

    /// <summary>Llegaron sin saldo o con datos que no cuadran: no se guardan.</summary>
    public int Omitidas { get; set; }

    /// <summary>De las que ya estaban, a cuántas se les completó o corrigió la ruta.</summary>
    public int RutasActualizadas { get; set; }
}
