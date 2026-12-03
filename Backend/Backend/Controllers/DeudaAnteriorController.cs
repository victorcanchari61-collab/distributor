using Backend.Dtos.Requests;
using Backend.Filters;
using Backend.Models;
using Backend.Service.Interfaces;
using Microsoft.AspNetCore.Authorization;
using Microsoft.AspNetCore.Mvc;

namespace Backend.Controllers;

/// <summary>
/// Deudas del sistema anterior (Finanzas): lo que quedó por cobrar y por pagar cuando se dejó de usar. Se suben una
/// vez desde el respaldo y se cobran o pagan aquí hasta saldarse.
/// </summary>
[ApiController]
[Route("api/deuda-anterior")]
[Authorize]
public class DeudaAnteriorController : ControllerBase
{
    private readonly IDeudaAnteriorService _deudas;

    public DeudaAnteriorController(IDeudaAnteriorService deudas) => _deudas = deudas;

    [HttpGet]
    [Permiso("finanzas.deudasanteriores", Accion.Ver)]
    public async Task<IActionResult> Listar([FromQuery] string tipo, [FromQuery] bool saldadas = false) =>
        Ok(await _deudas.ListarAsync((tipo ?? string.Empty).ToUpperInvariant(), saldadas));

    [HttpGet("resumen")]
    [Permiso("finanzas.deudasanteriores", Accion.Ver)]
    public async Task<IActionResult> Resumen() => Ok(await _deudas.ResumenAsync());

    [HttpGet("{id:int}")]
    [Permiso("finanzas.deudasanteriores", Accion.Ver)]
    public async Task<IActionResult> Ficha(int id) => Ok(await _deudas.FichaAsync(id));

    [HttpPost("importar")]
    [Permiso("finanzas.deudasanteriores", Accion.Importar)]
    [RequestSizeLimit(20_000_000)]
    public async Task<IActionResult> Importar([FromBody] ImportarDeudasRequest request) =>
        Ok(await _deudas.ImportarAsync(request));

    [HttpPost("{id:int}/pagos")]
    [Permiso("finanzas.deudasanteriores", Accion.Cobrar)]
    public async Task<IActionResult> RegistrarPago(int id, [FromBody] PagoDeudaAnteriorRequest request) =>
        Ok(await _deudas.RegistrarPagoAsync(id, request));

    [HttpPost("pagos/{pagoId:int}/anular")]
    [Permiso("finanzas.deudasanteriores", Accion.Anular)]
    public async Task<IActionResult> AnularPago(int pagoId) => Ok(await _deudas.AnularPagoAsync(pagoId));
}
