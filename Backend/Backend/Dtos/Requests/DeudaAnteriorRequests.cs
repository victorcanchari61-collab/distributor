namespace Backend.Dtos.Requests;

/// <summary>
/// Un lote de deudas leídas del respaldo del sistema anterior. El archivo se lee en el navegador (pesa decenas de MB)
/// y aquí solo llega lo pendiente, en lotes.
/// </summary>
public class ImportarDeudasRequest
{
    public List<DeudaImportadaRequest> Deudas { get; set; } = [];
}

public class DeudaImportadaRequest
{
    /// <summary>COBRAR o PAGAR.</summary>
    public string Tipo { get; set; } = string.Empty;

    /// <summary>El id de la venta o compra en el sistema anterior.</summary>
    public int OrigenId { get; set; }

    public string Documento { get; set; } = string.Empty;
    public string Nombre { get; set; } = string.Empty;
    public DateTime Fecha { get; set; }
    public DateTime? Vencimiento { get; set; }
    public decimal Total { get; set; }

    /// <summary>
    /// DNI/RUC del cliente en el sistema anterior: solo para encontrar su ruta de hoy (no se guarda ni se muestra).
    /// </summary>
    public string? DocumentoCliente { get; set; }

    /// <summary>La ruta que el cliente tenía en el sistema anterior ("3"): si no está aquí, se busca la ruta de ese nombre.</summary>
    public string? RutaAnterior { get; set; }

    public List<DeudaImportadaDetalleRequest> Detalle { get; set; } = [];
    public List<DeudaImportadaPagoRequest> Pagos { get; set; } = [];
}

public class DeudaImportadaDetalleRequest
{
    public string Producto { get; set; } = string.Empty;
    public string? Unidad { get; set; }
    public decimal Cantidad { get; set; }
    public decimal Precio { get; set; }
    public decimal Subtotal { get; set; }
}

public class DeudaImportadaPagoRequest
{
    public DateTime Fecha { get; set; }
    public decimal Monto { get; set; }

    /// <summary>El nombre del método en el sistema anterior, tal cual ("Yape", "Efectivo").</summary>
    public string? Metodo { get; set; }
}

/// <summary>Un cobro (o pago) registrado aquí, con un método de pago de este sistema.</summary>
public class PagoDeudaAnteriorRequest
{
    public int MetodoPagoId { get; set; }
    public decimal Monto { get; set; }

    /// <summary>Solo al pagar en efectivo: sale de la bóveda de la empresa y no de la caja de quien paga.</summary>
    public bool DesdeBoveda { get; set; }

    public string? Nota { get; set; }
}
