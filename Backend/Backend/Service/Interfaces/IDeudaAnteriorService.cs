using Backend.Dtos.Requests;
using Backend.Dtos.Responses;

namespace Backend.Service.Interfaces;

/// <summary>Las deudas que quedaron vivas en el sistema anterior: importarlas y cobrarlas o pagarlas aquí.</summary>
public interface IDeudaAnteriorService
{
    /// <summary>Las de un lado (COBRAR o PAGAR), por fecha; sin las saldadas salvo que se pidan.</summary>
    Task<List<DeudaAnteriorResponse>> ListarAsync(string tipo, bool incluirSaldadas);

    /// <summary>Una deuda con sus productos y todos sus pagos.</summary>
    Task<DeudaAnteriorFichaResponse> FichaAsync(int id);

    Task<ResumenDeudasAnterioresResponse> ResumenAsync();

    /// <summary>Guarda un lote; lo ya importado (mismo id del sistema anterior) no se duplica.</summary>
    Task<ImportarDeudasResponse> ImportarAsync(ImportarDeudasRequest request);

    /// <summary>Un cobro o pago registrado aquí: mueve la caja o cuenta según el método.</summary>
    Task<DeudaAnteriorFichaResponse> RegistrarPagoAsync(int id, PagoDeudaAnteriorRequest request);

    /// <summary>Deshace un pago registrado aquí y devuelve la plata a su cuenta.</summary>
    Task<DeudaAnteriorFichaResponse> AnularPagoAsync(int pagoId);
}
