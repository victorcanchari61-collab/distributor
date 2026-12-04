using Backend.Data;
using Backend.Dtos.Requests;
using Backend.Dtos.Responses;
using Backend.Exceptions;
using Backend.Models;
using Backend.Service.Interfaces;
using Microsoft.EntityFrameworkCore;

namespace Backend.Service.Implementacion;

/// <summary>
/// Las deudas que quedaron vivas en el sistema anterior: se importan una vez (con su detalle y los pagos de allá como
/// historial fijo) y se cobran o pagan aquí, con los métodos de pago de este sistema, hasta que el saldo llega a cero.
/// </summary>
public class DeudaAnteriorService : IDeudaAnteriorService
{
    /// <summary>Lo más que se acepta en un lote: el navegador manda el respaldo partido en tandas.</summary>
    private const int MaximoPorLote = 300;

    private readonly AppDbContext _context;
    private readonly IFinanzasService _finanzas;
    private readonly ICuentaFinancieraService _cuentas;
    private readonly IUsuarioActual _usuarioActual;
    private readonly INotificador _notificador;
    private readonly IPermisoService _permisos;

    private const string Submodulo = "finanzas.deudasanteriores";

    public DeudaAnteriorService(
        AppDbContext context,
        IFinanzasService finanzas,
        ICuentaFinancieraService cuentas,
        IUsuarioActual usuarioActual,
        INotificador notificador,
        IPermisoService permisos)
    {
        _permisos = permisos;
        _context = context;
        _finanzas = finanzas;
        _cuentas = cuentas;
        _usuarioActual = usuarioActual;
        _notificador = notificador;
    }

    private static decimal R2(decimal v) => Math.Round(v, 2);

    /// <summary>
    /// Qué deudas puede ver quien pide: todas (la oficina) o solo las de cobrar de los clientes de sus rutas (un
    /// vendedor, con "Qué ve" acotado en Accesos). Una deuda sin ruta solo la ve quien ve todas.
    /// </summary>
    private async Task<IQueryable<DeudaAnterior>> VisiblesAsync()
    {
        if (_usuarioActual.Id is not int uid) return _context.DeudasAnteriores.Where(_ => false);
        var alcance = await _permisos.AlcanceFiltroAsync(uid, Submodulo);
        if (alcance.SinRestriccion) return _context.DeudasAnteriores;

        var rutas = alcance.RutaIds;
        return _context.DeudasAnteriores.Where(d =>
            d.Tipo == TipoDeudaAnterior.Cobrar && d.RutaId != null && rutas.Contains(d.RutaId.Value));
    }

    private async Task<bool> VeTodoAsync() =>
        _usuarioActual.Id is int uid && (await _permisos.AlcanceFiltroAsync(uid, Submodulo)).SinRestriccion;

    private static string Texto(string? valor, int largo, string porDefecto = "")
    {
        var t = (valor ?? string.Empty).Trim();
        if (t.Length == 0) t = porDefecto;
        return t.Length > largo ? t[..largo] : t;
    }

    private static int DiasVencida(DeudaAnterior d)
    {
        var desde = (d.Vencimiento ?? d.Fecha).Date;
        var dias = (Zona.Hoy - desde).Days;
        return dias > 0 ? dias : 0;
    }

    private static DeudaAnteriorResponse Mapear(DeudaAnterior d, DeudaAnteriorResponse? r = null)
    {
        r ??= new DeudaAnteriorResponse();
        r.Id = d.Id;
        r.Tipo = d.Tipo;
        r.OrigenId = d.OrigenId;
        r.Documento = d.Documento;
        r.Nombre = d.Nombre;
        r.Fecha = d.Fecha;
        r.Vencimiento = d.Vencimiento;
        r.Total = d.Total;
        r.Pagado = d.Pagado;
        r.Saldo = R2(d.Total - d.Pagado);
        r.Ruta = d.Ruta?.Nombre;
        r.DiasVencida = d.Total - d.Pagado > 0 ? DiasVencida(d) : 0;
        r.FechaImportacion = d.FechaImportacion;
        return r;
    }

    // ------------------------------------------------------------------ Lectura

    public async Task<List<DeudaAnteriorResponse>> ListarAsync(string tipo, bool incluirSaldadas)
    {
        if (!TipoDeudaAnterior.EsValido(tipo)) throw new BadRequestException("Elige COBRAR o PAGAR.");

        var consulta = (await VisiblesAsync()).AsNoTracking().Include(d => d.Ruta).Where(d => d.Tipo == tipo);
        if (!incluirSaldadas) consulta = consulta.Where(d => d.Total - d.Pagado > 0);

        return (await consulta.OrderBy(d => d.Fecha).ThenBy(d => d.Id).ToListAsync())
            .Select(d => Mapear(d))
            .ToList();
    }

    public async Task<DeudaAnteriorFichaResponse> FichaAsync(int id)
    {
        var d = await (await VisiblesAsync()).AsNoTracking()
            .Include(x => x.Ruta)
            .Include(x => x.Detalle)
            .Include(x => x.Pagos).ThenInclude(p => p.Usuario)
            .FirstOrDefaultAsync(x => x.Id == id)
            ?? throw new NotFoundException("Esa deuda no existe o no es de tus rutas.");

        var ficha = (DeudaAnteriorFichaResponse)Mapear(d, new DeudaAnteriorFichaResponse());
        ficha.Detalle = d.Detalle.OrderBy(x => x.Id).Select(x => new DeudaAnteriorDetalleResponse
        {
            Producto = x.Producto,
            Unidad = x.Unidad,
            Cantidad = x.Cantidad,
            Precio = x.Precio,
            Subtotal = x.Subtotal,
        }).ToList();
        ficha.Pagos = d.Pagos.OrderBy(p => p.Fecha).ThenBy(p => p.Id).Select(p => new DeudaAnteriorPagoResponse
        {
            Id = p.Id,
            Fecha = p.Fecha,
            Monto = p.Monto,
            Metodo = p.Metodo,
            DelSistemaAnterior = p.DelSistemaAnterior,
            Anulado = p.Anulado,
            Usuario = p.Usuario?.Nombre,
            Nota = p.Nota,
        }).ToList();
        return ficha;
    }

    public async Task<ResumenDeudasAnterioresResponse> ResumenAsync()
    {
        var visibles = await VisiblesAsync();
        var porTipo = await visibles.AsNoTracking()
            .Where(d => d.Total - d.Pagado > 0)
            .GroupBy(d => d.Tipo)
            .Select(g => new { Tipo = g.Key, Saldo = g.Sum(d => d.Total - d.Pagado), Cantidad = g.Count() })
            .ToListAsync();
        var ids = visibles.Select(d => d.Id);
        var aqui = await _context.DeudaAnteriorPagos.AsNoTracking()
            .Where(p => !p.DelSistemaAnterior && !p.Anulado && ids.Contains(p.DeudaAnteriorId))
            .GroupBy(p => p.DeudaAnterior!.Tipo)
            .Select(g => new { Tipo = g.Key, Monto = g.Sum(p => p.Monto) })
            .ToListAsync();

        var cobrar = porTipo.FirstOrDefault(x => x.Tipo == TipoDeudaAnterior.Cobrar);
        var pagar = porTipo.FirstOrDefault(x => x.Tipo == TipoDeudaAnterior.Pagar);
        return new ResumenDeudasAnterioresResponse
        {
            PorCobrar = R2(cobrar?.Saldo ?? 0),
            DeudasPorCobrar = cobrar?.Cantidad ?? 0,
            PorPagar = R2(pagar?.Saldo ?? 0),
            DeudasPorPagar = pagar?.Cantidad ?? 0,
            SoloMisRutas = !await VeTodoAsync(),
            Cobrado = R2(aqui.FirstOrDefault(x => x.Tipo == TipoDeudaAnterior.Cobrar)?.Monto ?? 0),
            Pagado = R2(aqui.FirstOrDefault(x => x.Tipo == TipoDeudaAnterior.Pagar)?.Monto ?? 0),
        };
    }

    // --------------------------------------------------------------- Importar

    public async Task<ImportarDeudasResponse> ImportarAsync(ImportarDeudasRequest request)
    {
        if (request.Deudas.Count > MaximoPorLote)
            throw new BadRequestException($"Manda hasta {MaximoPorLote} deudas por vez.");

        var respuesta = new ImportarDeudasResponse();
        var llaves = request.Deudas.Select(d => d.OrigenId).Distinct().ToList();
        var existentes = (await _context.DeudasAnteriores
                .Where(d => llaves.Contains(d.OrigenId))
                .ToListAsync())
            .ToDictionary(d => (d.Tipo, d.OrigenId));

        // La ruta de cada cliente: la que tiene HOY aquí (por su documento) y, si no está, la de su ruta en el
        // sistema anterior (las rutas se migraron con el mismo nombre: la "3" de allá es la "3" de aquí).
        var documentos = request.Deudas
            .Select(d => d.DocumentoCliente?.Trim())
            .Where(d => !string.IsNullOrEmpty(d))
            .Distinct()
            .ToList();
        var rutaPorDocumento = (await _context.Clientes.AsNoTracking()
                .Where(c => documentos.Contains(c.Documento) && c.RutaId != null)
                .Select(c => new { c.Documento, c.RutaId })
                .ToListAsync())
            .GroupBy(c => c.Documento)
            .ToDictionary(g => g.Key, g => g.First().RutaId);
        var rutaPorNombre = (await _context.Rutas.AsNoTracking().Select(r => new { r.Id, r.Nombre }).ToListAsync())
            .GroupBy(r => r.Nombre.Trim())
            .ToDictionary(g => g.Key, g => (int?)g.First().Id);
        int? RutaDe(DeudaImportadaRequest d) =>
            d.Tipo?.Trim().ToUpperInvariant() != TipoDeudaAnterior.Cobrar ? null
            : rutaPorDocumento.GetValueOrDefault(d.DocumentoCliente?.Trim() ?? "")
              ?? rutaPorNombre.GetValueOrDefault(d.RutaAnterior?.Trim() ?? "");

        var ahora = DateTime.UtcNow;
        var vistas = new HashSet<(string, int)>();
        foreach (var d in request.Deudas)
        {
            var tipo = (d.Tipo ?? string.Empty).Trim().ToUpperInvariant();
            if (existentes.TryGetValue((tipo, d.OrigenId), out var yaEsta))
            {
                // No se duplica ni se tocan sus pagos; solo se completa la ruta si faltaba o cambió.
                respuesta.YaEstaban++;
                vistas.Add((tipo, d.OrigenId));
                if (RutaDe(d) is int ruta && yaEsta.RutaId != ruta)
                {
                    yaEsta.RutaId = ruta;
                    respuesta.RutasActualizadas++;
                }
                continue;
            }
            if (!vistas.Add((tipo, d.OrigenId)))
            {
                respuesta.YaEstaban++;
                continue;
            }

            var pagos = d.Pagos.Where(p => p.Monto > 0).ToList();
            var pagado = R2(pagos.Sum(p => p.Monto));
            var total = R2(d.Total);
            // Solo lo que de verdad se debe: una deuda saldada o con datos absurdos no se trae.
            if (!TipoDeudaAnterior.EsValido(tipo) || total <= 0 || pagado >= total || d.OrigenId <= 0)
            {
                respuesta.Omitidas++;
                continue;
            }

            var deuda = new DeudaAnterior
            {
                Tipo = tipo,
                OrigenId = d.OrigenId,
                Documento = Texto(d.Documento, 40, $"#{d.OrigenId}"),
                Nombre = Texto(d.Nombre, 200, "Sin nombre"),
                Fecha = d.Fecha.Date,
                Vencimiento = d.Vencimiento?.Date,
                RutaId = RutaDe(d),
                Total = total,
                Pagado = pagado,
                FechaImportacion = ahora,
                ImportadoPorId = _usuarioActual.Id,
                Detalle = d.Detalle.Select(x => new DeudaAnteriorDetalle
                {
                    Producto = Texto(x.Producto, 250, "Producto"),
                    Unidad = string.IsNullOrWhiteSpace(x.Unidad) ? null : Texto(x.Unidad, 60),
                    Cantidad = Math.Round(x.Cantidad, 4),
                    Precio = Math.Round(x.Precio, 4),
                    Subtotal = R2(x.Subtotal),
                }).ToList(),
                Pagos = pagos.Select(p => new DeudaAnteriorPago
                {
                    Fecha = p.Fecha,
                    Monto = R2(p.Monto),
                    Metodo = Texto(p.Metodo, 100, "Sin método"),
                    DelSistemaAnterior = true,
                }).ToList(),
            };
            _context.DeudasAnteriores.Add(deuda);
            respuesta.Creadas++;
        }

        await _context.SaveChangesAsync();
        if (respuesta.Creadas > 0 || respuesta.RutasActualizadas > 0)
            await _notificador.AvisarAsync("deudasanteriores", "importadas", new { respuesta.Creadas });
        return respuesta;
    }

    // ------------------------------------------------------------ Cobrar / pagar

    public async Task<DeudaAnteriorFichaResponse> RegistrarPagoAsync(int id, PagoDeudaAnteriorRequest request)
    {
        if (_usuarioActual.Id is not int usuarioId)
            throw new UnauthorizedException("Inicia sesión para registrar el pago.");

        var deuda = await (await VisiblesAsync()).FirstOrDefaultAsync(d => d.Id == id)
                    ?? throw new NotFoundException("Esa deuda no existe o no es de tus rutas.");

        var monto = R2(request.Monto);
        var saldo = R2(deuda.Total - deuda.Pagado);
        if (monto <= 0) throw new BadRequestException("El monto tiene que ser mayor que cero.");
        if (saldo <= 0) throw new ConflictException("Esta deuda ya está saldada.");
        if (monto > saldo) throw new BadRequestException($"Solo falta S/ {saldo:N2}: no se puede registrar más que eso.");

        var cobrar = deuda.Tipo == TipoDeudaAnterior.Cobrar;
        var metodo = await _finanzas.GetMetodoPagoAsync(request.MetodoPagoId);
        if (!metodo.Activo) throw new BadRequestException($"El método {metodo.Nombre} está desactivado.");

        // La misma regla que el resto del sistema: el efectivo entra (o sale) de la caja de quien cobra o paga —o de
        // la bóveda, si se paga desde ahí— y los demás métodos, de la cuenta a la que apuntan.
        int cuentaId;
        var desdeBoveda = !cobrar && request.DesdeBoveda && metodo.Tipo == TipoMetodoPago.Efectivo;
        if (desdeBoveda)
        {
            cuentaId = (await _cuentas.ExigirBovedaAsync()).Id;
        }
        else if (metodo.Tipo == TipoMetodoPago.Efectivo)
        {
            var caja = await _cuentas.ObtenerCajaUsuarioAsync(usuarioId)
                       ?? throw new BadRequestException(
                           "No tienes una caja asignada: no puedes registrarlo en efectivo. Pídele a un administrador que te cree una en Finanzas > Cajas.");
            cuentaId = caja.Id;
        }
        else
        {
            cuentaId = metodo.CuentaFinancieraId
                       ?? throw new BadRequestException(
                           $"El método {metodo.Nombre} no tiene una cuenta asignada: elígela en Finanzas > Métodos de pago.");
        }

        if (!cobrar) await _cuentas.ExigirSaldoAsync(cuentaId, monto);

        await using var transaccion = await _context.Database.BeginTransactionAsync();

        var pago = new DeudaAnteriorPago
        {
            DeudaAnteriorId = deuda.Id,
            Fecha = DateTime.UtcNow,
            Monto = monto,
            Metodo = Texto(metodo.Etiqueta, 100, metodo.Nombre),
            MetodoPagoId = metodo.Id,
            DesdeBoveda = desdeBoveda,
            Nota = string.IsNullOrWhiteSpace(request.Nota) ? null : Texto(request.Nota, 250),
            UsuarioId = usuarioId,
        };
        _context.DeudaAnteriorPagos.Add(pago);
        deuda.Pagado = R2(deuda.Pagado + monto);
        await _context.SaveChangesAsync();

        var movimiento = await _cuentas.PostearAsync(
            cuentaId,
            cobrar ? TipoMovimientoCuenta.Ingreso : TipoMovimientoCuenta.Egreso,
            monto,
            cobrar ? DocumentoOrigenMovimiento.CobroDeudaAnterior : DocumentoOrigenMovimiento.PagoDeudaAnterior,
            pago.Id,
            usuarioId,
            pago.Fecha,
            $"{(cobrar ? "Cobro" : "Pago")} de deuda anterior {deuda.Documento} · {deuda.Nombre}");
        pago.MovimientoCuentaId = movimiento.Id;
        await _context.SaveChangesAsync();
        await transaccion.CommitAsync();

        await _notificador.AvisarAsync("deudasanteriores", "pago", new { deuda.Id });
        return await FichaAsync(deuda.Id);
    }

    public async Task<DeudaAnteriorFichaResponse> AnularPagoAsync(int pagoId)
    {
        var pago = await _context.DeudaAnteriorPagos.Include(p => p.DeudaAnterior)
                       .FirstOrDefaultAsync(p => p.Id == pagoId)
                   ?? throw new NotFoundException("Ese pago no existe.");
        var deudaVisible = await (await VisiblesAsync()).AnyAsync(d => d.Id == pago.DeudaAnteriorId);
        if (!deudaVisible) throw new NotFoundException("Ese pago no existe o no es de tus rutas.");
        if (pago.DelSistemaAnterior)
            throw new BadRequestException("Los pagos del sistema anterior son historial: no se anulan aquí.");
        if (pago.Anulado) throw new ConflictException("Ese pago ya está anulado.");

        await using var transaccion = await _context.Database.BeginTransactionAsync();
        // La plata vuelve a donde salió (o sale de donde entró): el espejo del movimiento.
        if (pago.MovimientoCuentaId is int movimientoId)
            await _cuentas.ReversarAsync(movimientoId, _usuarioActual.Id);

        pago.Anulado = true;
        pago.DeudaAnterior!.Pagado = R2(pago.DeudaAnterior.Pagado - pago.Monto);
        await _context.SaveChangesAsync();
        await transaccion.CommitAsync();

        await _notificador.AvisarAsync("deudasanteriores", "pagoAnulado", new { pago.DeudaAnteriorId });
        return await FichaAsync(pago.DeudaAnteriorId);
    }
}
