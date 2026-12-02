using Backend.Data;
using Backend.Dtos.Responses;
using Backend.Exceptions;
using Backend.Models;
using Backend.Service.Interfaces;
using Microsoft.EntityFrameworkCore;

namespace Backend.Service.Implementacion;

/// <summary>
/// Los tableros de Maestros, DMS, CRM y RR. HH.
///
/// Como en <see cref="DashboardService"/>, todo va por día de calle (hora de Lima) y los números salen de las mismas
/// reglas que las pantallas de cada módulo: una visita atendida es la que tiene un pedido no anulado ese día (como en
/// Visitas), un cliente en caída es el que dice Clientes con caída, etc.
/// </summary>
public class DashboardModulosService : IDashboardModulosService
{
    private const int MaximoDias = 366;
    private const string SinRuta = "Sin ruta";
    private const string SinDia = "Sin día";
    private const string SinCategoria = "Sin categoría";
    private const string SinMarca = "Sin marca";
    private const string SinArea = "Sin área";
    private const string SinMotivo = "Sin motivo";

    /// <summary>Cuántas barras muestra una lista larga antes de juntar el resto en "Otros".</summary>
    private const int TopBarras = 8;

    private static readonly string[] NombresDia = ["Lunes", "Martes", "Miércoles", "Jueves", "Viernes", "Sábado", "Domingo"];
    private static readonly string[] Meses = ["ene", "feb", "mar", "abr", "may", "jun", "jul", "ago", "sep", "oct", "nov", "dic"];

    private readonly AppDbContext _context;
    private readonly IPermisoService _permisos;
    private readonly IUsuarioActual _usuarioActual;
    private readonly ICaidaService _caida;
    private readonly ISeguimientoClienteService _seguimiento;
    private readonly ICategorizacionService _categorizacion;
    private readonly IPlanillaService _planillas;

    public DashboardModulosService(
        AppDbContext context,
        IPermisoService permisos,
        IUsuarioActual usuarioActual,
        ICaidaService caida,
        ISeguimientoClienteService seguimiento,
        ICategorizacionService categorizacion,
        IPlanillaService planillas)
    {
        _context = context;
        _permisos = permisos;
        _usuarioActual = usuarioActual;
        _caida = caida;
        _seguimiento = seguimiento;
        _categorizacion = categorizacion;
        _planillas = planillas;
    }

    // ------------------------------------------------------------- Utilidades

    /// <summary>Sin fechas, los últimos 30 días (igual que los demás tableros).</summary>
    private static (DateTime Primero, DateTime Ultimo) Rango(DateTime? desde, DateTime? hasta)
    {
        var ultimo = hasta?.Date ?? Zona.Hoy;
        var primero = desde?.Date ?? ultimo.AddDays(-29);

        if (primero > ultimo)
            throw new BadRequestException("El \"desde\" no puede ser después del \"hasta\".");
        if ((ultimo - primero).TotalDays >= MaximoDias)
            throw new BadRequestException($"Elige un rango de hasta {MaximoDias} días.");

        return (primero, ultimo);
    }

    private int UsuarioId => _usuarioActual.Id ?? throw new UnauthorizedException("Inicia sesión para ver el tablero");

    private Task<bool> PuedeVerAsync(string submodulo) => _permisos.PuedeAsync(UsuarioId, submodulo, Accion.Ver);

    private static decimal R2(decimal valor) => Math.Round(valor, 2);

    private static decimal? Pct(int parte, int total) =>
        total > 0 ? Math.Round((decimal)parte / total * 100, 1) : null;

    /// <summary>Las primeras <see cref="TopBarras"/> barras y el resto sumado en "Otros", para que el gráfico se lea.</summary>
    private static List<DashItem> ConOtros(IEnumerable<DashItem> items)
    {
        var orden = items.OrderByDescending(i => i.Valor).ToList();
        if (orden.Count <= TopBarras + 1) return orden;

        var resto = orden.Skip(TopBarras).ToList();
        return
        [
            .. orden.Take(TopBarras),
            new DashItem { Nombre = $"Otros ({resto.Count})", Valor = resto.Sum(i => i.Valor), Cantidad = resto.Sum(i => i.Cantidad) },
        ];
    }

    /// <summary>
    /// Los clientes que puede mirar quien pide en Clientes: todos, o (si está acotado) los de sus rutas y los que tiene
    /// asignados. Es la misma regla con la que el CRM acota sus listas.
    /// </summary>
    private async Task<(IQueryable<Cliente> Clientes, bool Acotado)> ClientesVisiblesAsync(string submodulo)
    {
        var uid = UsuarioId;
        var alcance = await _permisos.AlcanceFiltroAsync(uid, submodulo);
        var clientes = _context.Clientes.AsNoTracking();
        if (alcance.SinRestriccion) return (clientes, false);

        var rutas = alcance.RutaIds;
        return (clientes.Where(c => c.VendedorId == uid || (c.RutaId != null && rutas.Contains(c.RutaId.Value))), true);
    }

    // ----------------------------------------------------------------- Maestros

    public async Task<DashboardMaestrosResponse> MaestrosAsync(DateTime? desde, DateTime? hasta)
    {
        var (primero, ultimo) = Rango(desde, hasta);
        var (clientes, acotado) = await ClientesVisiblesAsync("maestros.clientes");

        var filas = await clientes
            .Select(c => new
            {
                c.Activo,
                c.FechaCreacion,
                Ruta = c.Ruta != null ? c.Ruta.Nombre : null,
                c.DiaVisita,
                ConTelefono = c.Telefono != null && c.Telefono != "",
                ConDireccion = c.Direccion != null && c.Direccion != "",
                ConCorreo = c.Email != null && c.Email != "",
                ConUbicacion = c.DistritoId != null || c.MercadoId != null,
            })
            .ToListAsync();

        var activos = filas.Where(c => c.Activo).ToList();
        var inicioUtc = Zona.AUtc(primero);
        var finUtc = Zona.AUtc(ultimo.AddDays(1));

        // Doce meses que terminan en el mes del "hasta".
        var mesFin = new DateTime(ultimo.Year, ultimo.Month, 1);
        var nuevosPorMes = Enumerable.Range(0, 12)
            .Select(i => mesFin.AddMonths(i - 11))
            .Select(mes =>
            {
                var cuantos = filas.Count(c => { var d = Zona.DiaDe(c.FechaCreacion); return d.Year == mes.Year && d.Month == mes.Month; });
                return new DashItem { Nombre = $"{Meses[mes.Month - 1]} {mes:yy}", Valor = cuantos, Cantidad = cuantos };
            })
            .ToList();

        var total = activos.Count;
        DashItem Dato(string nombre, int cuantos) =>
            new() { Nombre = nombre, Valor = Pct(cuantos, total) ?? 0, Cantidad = cuantos };

        var respuesta = new DashboardMaestrosResponse
        {
            Desde = primero,
            Hasta = ultimo,
            SoloPropio = acotado,
            ClientesActivos = total,
            ClientesInactivos = filas.Count - total,
            ClientesNuevos = filas.Count(c => c.FechaCreacion >= inicioUtc && c.FechaCreacion < finUtc),
            ClientesSinRuta = activos.Count(c => c.Ruta == null),
            NuevosPorMes = nuevosPorMes,
            ClientesPorRuta = ConOtros(activos
                .GroupBy(c => c.Ruta ?? SinRuta)
                .Select(g => new DashItem { Nombre = g.Key, Valor = g.Count(), Cantidad = g.Count() })),
            // En orden de semana, que es como se lee.
            ClientesPorDia = [
                .. DiaSemana.Todos.Select((d, i) => new DashItem
                {
                    Nombre = NombresDia[i],
                    Valor = activos.Count(c => c.DiaVisita == d),
                    Cantidad = activos.Count(c => c.DiaVisita == d),
                })
                .Where((item, i) => i < 6 || item.Valor > 0),
                new DashItem { Nombre = SinDia, Valor = activos.Count(c => c.DiaVisita == null), Cantidad = activos.Count(c => c.DiaVisita == null) },
            ],
            Completitud =
            [
                Dato("Con ruta", activos.Count(c => c.Ruta != null)),
                Dato("Con día de visita", activos.Count(c => c.DiaVisita != null)),
                Dato("Con teléfono", activos.Count(c => c.ConTelefono)),
                Dato("Con dirección", activos.Count(c => c.ConDireccion)),
                Dato("Con distrito o mercado", activos.Count(c => c.ConUbicacion)),
                Dato("Con correo", activos.Count(c => c.ConCorreo)),
            ],
        };

        if (await PuedeVerAsync("maestros.productos"))
        {
            var productos = await _context.Productos.AsNoTracking()
                .Where(p => p.Activo)
                .Select(p => new
                {
                    Categoria = p.Categoria != null ? p.Categoria.Nombre : null,
                    Marca = p.Marca != null ? p.Marca.Nombre : null,
                    SinFoto = p.Foto == null || p.Foto == "",
                    Presentaciones = p.Presentaciones.Count(x => x.Activo),
                    // Como lo resuelve la venta: precio de una lista activa para alguna presentación a la venta, o el
                    // precio de referencia. Sin ninguno de los dos, el producto no se puede vender.
                    SinPrecio = (p.PrecioReferencia == null || p.PrecioReferencia <= 0)
                                && !_context.Precios.Any(pr => pr.Activo && pr.Precio > 0
                                                               && pr.ListaPrecio!.Activo
                                                               && pr.Presentacion!.ProductoId == p.Id
                                                               && pr.Presentacion.Activo && pr.Presentacion.EsVenta),
                })
                .ToListAsync();

            respuesta.ProductosActivos = productos.Count;
            respuesta.Presentaciones = productos.Sum(p => p.Presentaciones);
            respuesta.ProductosSinPrecio = productos.Count(p => p.SinPrecio);
            respuesta.ProductosSinFoto = productos.Count(p => p.SinFoto);
            respuesta.ProductosPorCategoria = ConOtros(productos
                .GroupBy(p => p.Categoria ?? SinCategoria)
                .Select(g => new DashItem { Nombre = g.Key, Valor = g.Count(), Cantidad = g.Count() }));
            respuesta.ProductosPorMarca = ConOtros(productos
                .GroupBy(p => p.Marca ?? SinMarca)
                .Select(g => new DashItem { Nombre = g.Key, Valor = g.Count(), Cantidad = g.Count() }));
        }

        if (await PuedeVerAsync("maestros.proveedores"))
            respuesta.ProveedoresActivos = await _context.Proveedores.CountAsync(p => p.Activo);

        return respuesta;
    }

    // ---------------------------------------------------------------------- DMS

    public async Task<DashboardVisitasResponse> VisitasAsync(DateTime? desde, DateTime? hasta)
    {
        var (primero, ultimo) = Rango(desde, hasta);

        // Lo programado no tiene futuro: un día que aún no llega no cuenta como visita sin atender.
        var hoy = Zona.Hoy;
        var hastaVisitas = ultimo > hoy ? hoy : ultimo;

        // Como en Visitas: cada quien ve las rutas que tiene a cargo; el administrador, todas.
        var uid = UsuarioId;
        List<int>? misRutas = await _permisos.EsAdministradorAsync(uid)
            ? null
            : await _context.UsuarioRutas.AsNoTracking().Where(r => r.UsuarioId == uid).Select(r => r.RutaId).ToListAsync();

        var consultaClientes = _context.Clientes.AsNoTracking().Where(c => c.Activo && c.DiaVisita != null);
        if (misRutas is not null)
            consultaClientes = consultaClientes.Where(c => c.RutaId != null && misRutas.Contains(c.RutaId.Value));

        var clientes = await consultaClientes
            .Select(c => new { c.Id, c.DiaVisita, Ruta = c.Ruta != null ? c.Ruta.Nombre : SinRuta })
            .ToListAsync();

        // Los pedidos no anulados de esos clientes en el período: con uno ese día, la visita está atendida.
        var ids = clientes.Select(c => c.Id).ToList();
        var inicioUtc = Zona.AUtc(primero);
        var finUtc = Zona.AUtc(hastaVisitas.AddDays(1));
        var pedidos = ids.Count == 0 || hastaVisitas < primero
            ? []
            : (await _context.Pedidos.AsNoTracking()
                    .Where(p => ids.Contains(p.ClienteId) && p.Estado != EstadoPedido.Anulado
                                && p.Fecha >= inicioUtc && p.Fecha < finUtc)
                    .Select(p => new
                    {
                        p.ClienteId,
                        p.Fecha,
                        Total = p.Detalle.Where(d => !d.Anulado).Sum(d => (decimal?)(d.Cantidad * d.PrecioUnitario)) ?? 0m,
                    })
                    .ToListAsync())
                .GroupBy(p => (p.ClienteId, Dia: Zona.DiaDe(p.Fecha)))
                .ToDictionary(g => g.Key, g => g.Sum(p => p.Total));

        var visitas = new List<(DateTime Fecha, string Ruta, bool Atendida, decimal Importe)>();
        for (var dia = primero; dia <= hastaVisitas; dia = dia.AddDays(1))
        {
            var nombre = DiaSemana.De(dia);
            foreach (var c in clientes.Where(c => c.DiaVisita == nombre))
            {
                var atendida = pedidos.TryGetValue((c.Id, dia), out var importe);
                visitas.Add((dia, c.Ruta, atendida, importe));
            }
        }

        var dias = (int)(ultimo - primero).TotalDays + 1;
        var respuesta = new DashboardVisitasResponse
        {
            Desde = primero,
            Hasta = ultimo,
            SoloPropio = misRutas is not null,
            Programadas = visitas.Count,
            Atendidas = visitas.Count(v => v.Atendida),
            Importe = R2(visitas.Sum(v => v.Importe)),
            Serie = Enumerable.Range(0, dias)
                .Select(i => primero.AddDays(i))
                .Select(d => new DashDiaVisitas
                {
                    Fecha = d,
                    Programadas = visitas.Count(v => v.Fecha == d),
                    Atendidas = visitas.Count(v => v.Fecha == d && v.Atendida),
                })
                .ToList(),
            PorRuta = visitas
                .GroupBy(v => v.Ruta)
                .Select(g => new DashItem { Nombre = g.Key, Valor = Pct(g.Count(v => v.Atendida), g.Count()) ?? 0, Cantidad = g.Count() })
                .OrderByDescending(i => i.Valor)
                .ToList(),
            PorDiaSemana = DiaSemana.Todos
                .Select((d, i) => (Nombre: NombresDia[i], Delas: visitas.Where(v => DiaSemana.De(v.Fecha) == d).ToList()))
                .Where(x => x.Delas.Count > 0)
                .Select(x => new DashItem { Nombre = x.Nombre, Valor = Pct(x.Delas.Count(v => v.Atendida), x.Delas.Count) ?? 0, Cantidad = x.Delas.Count })
                .ToList(),
        };

        if (await PuedeVerAsync("dms.devoluciones"))
        {
            var finDevUtc = Zona.AUtc(ultimo.AddDays(1));
            var devoluciones = await _context.Devoluciones.AsNoTracking()
                .Where(d => d.Fecha >= inicioUtc && d.Fecha < finDevUtc && d.Estado != EstadoDevolucion.Rechazada)
                .Select(d => new
                {
                    d.Estado,
                    d.Motivo,
                    Reingresa = d.Detalle.Where(x => x.ReingresaStock).Sum(x => (decimal?)(x.Cantidad * x.PrecioUnitario)) ?? 0m,
                    Merma = d.Detalle.Where(x => !x.ReingresaStock).Sum(x => (decimal?)(x.Cantidad * x.PrecioUnitario)) ?? 0m,
                })
                .ToListAsync();

            var aprobadas = devoluciones.Where(d => d.Estado == EstadoDevolucion.Aprobada).ToList();
            respuesta.DevolucionesAprobadas = R2(aprobadas.Sum(d => d.Reingresa + d.Merma));
            respuesta.CantidadAprobadas = aprobadas.Count;
            // Las por aprobar se cuentan todas, no solo las del período: es trabajo pendiente.
            respuesta.PorAprobar = await _context.Devoluciones.CountAsync(d => d.Estado == EstadoDevolucion.Solicitada);
            // El motivo es texto libre: se agrupa sin distinguir mayúsculas ni espacios de más.
            respuesta.DevolucionesPorMotivo = ConOtros(aprobadas
                .GroupBy(d => string.IsNullOrWhiteSpace(d.Motivo) ? SinMotivo : d.Motivo.Trim().ToUpperInvariant())
                .Select(g =>
                {
                    var nombre = g.Key == SinMotivo ? SinMotivo : g.First().Motivo!.Trim();
                    return new DashItem { Nombre = nombre, Valor = R2(g.Sum(d => d.Reingresa + d.Merma)), Cantidad = g.Count() };
                }));
            respuesta.DevolucionesDestino =
            [
                new() { Nombre = "Volvió al stock", Valor = R2(aprobadas.Sum(d => d.Reingresa)) },
                new() { Nombre = "Merma", Valor = R2(aprobadas.Sum(d => d.Merma)) },
            ];
        }

        return respuesta;
    }

    // ---------------------------------------------------------------------- CRM

    public async Task<DashboardCrmResponse> CrmAsync(DateTime? desde, DateTime? hasta)
    {
        var (primero, ultimo) = Rango(desde, hasta);
        var uid = UsuarioId;

        // Las gestiones con el alcance del CRM: quien está acotado ve las de sus clientes y sus rutas.
        var alcance = await _permisos.AlcanceFiltroAsync(uid, CrmConsultas.Submodulo);
        var rutas = alcance.RutaIds;
        var inicioUtc = Zona.AUtc(primero);
        var finUtc = Zona.AUtc(ultimo.AddDays(1));

        var consulta = _context.GestionesCliente.AsNoTracking().Where(g => g.Fecha >= inicioUtc && g.Fecha < finUtc);
        if (!alcance.SinRestriccion)
            consulta = consulta.Where(g => g.UsuarioId == uid
                                           || g.Cliente!.VendedorId == uid
                                           || (g.Cliente.RutaId != null && rutas.Contains(g.Cliente.RutaId.Value)));

        var gestiones = (await consulta.Select(g => new { g.ClienteId, g.Fecha, g.TipoContacto, g.Resultado }).ToListAsync())
            .Select(g => new { g.ClienteId, Dia = Zona.DiaDe(g.Fecha), g.TipoContacto, g.Resultado })
            .ToList();

        var dias = (int)(ultimo - primero).TotalDays + 1;
        var agenda = await _seguimiento.AgendaAsync(soloMios: false, dias: 0);

        var respuesta = new DashboardCrmResponse
        {
            Desde = primero,
            Hasta = ultimo,
            SoloPropio = !alcance.SinRestriccion,
            Gestiones = gestiones.Count,
            ClientesGestionados = gestiones.Select(g => g.ClienteId).Distinct().Count(),
            Serie = Enumerable.Range(0, dias)
                .Select(i => primero.AddDays(i))
                .Select(d => new DashDiaGestiones
                {
                    Fecha = d,
                    Gestiones = gestiones.Count(g => g.Dia == d),
                    Oportunidades = gestiones.Count(g => g.Dia == d && g.Resultado == ResultadoGestion.Oportunidad),
                })
                .ToList(),
            // En el orden del catálogo (de lo mejor a lo perdido), que es como se leen los colores.
            PorResultado = ResultadoGestion.Catalogo
                .Select(r => new DashItem { Nombre = r.Etiqueta, Valor = gestiones.Count(g => g.Resultado == r.Clave), Cantidad = gestiones.Count(g => g.Resultado == r.Clave) })
                .ToList(),
            PorTipo = TipoContacto.Todos
                .Select(t => new DashItem { Nombre = TipoContacto.Etiqueta(t), Valor = gestiones.Count(g => g.TipoContacto == t), Cantidad = gestiones.Count(g => g.TipoContacto == t) })
                .Where(i => i.Valor > 0)
                .OrderByDescending(i => i.Valor)
                .ToList(),
            SeguimientosVencidos = agenda.Vencidos,
            SeguimientosHoy = agenda.Hoy,
        };

        // La caída se mide en el mismo período del tablero, contra el tramo anterior (como Clientes con caída).
        if (await PuedeVerAsync("crm.caida"))
        {
            var caida = await _caida.ClientesAsync(new ConsultaCaida(primero, ultimo));
            var enCaida = caida.Estados.Where(e => e.Estado is EstadoCaida.Critico or EstadoCaida.Riesgo).ToList();
            respuesta.EstadosCaida = caida.Estados
                .Select(e => new DashItem { Nombre = e.Etiqueta, Valor = e.Clientes, Cantidad = e.Clientes })
                .ToList();
            respuesta.ClientesEnCaida = enCaida.Sum(e => e.Clientes);
            respuesta.MontoEnRiesgo = R2(enCaida.Sum(e => e.Monto));
        }

        if (await PuedeVerAsync("crm.vendedores"))
        {
            var vendedores = await _caida.VendedoresAsync(primero, ultimo);
            respuesta.VendedoresCaida = vendedores.Items
                // Todos los que tienen cartera: el tablero muestra qué parte de ella está sana.
                .Where(v => v.Clientes > 0)
                .OrderByDescending(v => (decimal)v.ClientesEnCaida / v.Clientes)
                .ThenByDescending(v => v.MontoRiesgo)
                .Take(TopBarras)
                .Select(v => new DashItem { Nombre = v.Vendedor, Valor = v.ClientesEnCaida, Cantidad = v.Clientes })
                .ToList();
        }

        if (await PuedeVerAsync("crm.categorizacion"))
        {
            var categorias = await _categorizacion.ObtenerAsync();
            var porCliente = await _categorizacion.ClientesAsync();
            respuesta.PorCategoria = categorias.Categorias
                .Select(c => new DashItemColor { Nombre = $"{c.Codigo} · {c.Nombre}", Valor = c.Clientes, Color = c.Color })
                .ToList();
            respuesta.Subieron = porCliente.Count(c => c.Movimiento == "SUBE");
            respuesta.Bajaron = porCliente.Count(c => c.Movimiento == "BAJA");
        }

        return respuesta;
    }

    // ------------------------------------------------------------------- RR. HH.

    public async Task<DashboardRrhhResponse> RrhhAsync(DateTime? desde, DateTime? hasta)
    {
        var (primero, ultimo) = Rango(desde, hasta);
        var finExclusivo = ultimo.AddDays(1);

        var empleados = await _context.Empleados.AsNoTracking()
            .Select(e => new { e.Activo, e.Area, e.FechaIngreso, e.FechaCese })
            .ToListAsync();

        var respuesta = new DashboardRrhhResponse
        {
            Desde = primero,
            Hasta = ultimo,
            EmpleadosActivos = empleados.Count(e => e.Activo),
            Ingresos = empleados.Count(e => e.FechaIngreso >= primero && e.FechaIngreso < finExclusivo),
            Ceses = empleados.Count(e => e.FechaCese >= primero && e.FechaCese < finExclusivo),
            PorArea = ConOtros(empleados
                .Where(e => e.Activo)
                .GroupBy(e => string.IsNullOrWhiteSpace(e.Area) ? SinArea : e.Area.Trim())
                .Select(g => new DashItem { Nombre = g.Key, Valor = g.Count(), Cantidad = g.Count() })),
        };

        if (await PuedeVerAsync("rrhh.asistencia"))
        {
            // La fecha de una marca es un día (sin hora): se compara tal cual.
            var marcas = await _context.Asistencias.AsNoTracking()
                .Where(a => !a.Anulado && a.Fecha >= primero && a.Fecha < finExclusivo)
                .Select(a => new
                {
                    Dia = a.Fecha.Date,
                    a.Estado,
                    a.EmpleadoId,
                    Empleado = a.Empleado!.Nombres + " " + a.Empleado.Apellidos,
                })
                .ToListAsync();

            var dias = (int)(ultimo - primero).TotalDays + 1;
            respuesta.Serie = Enumerable.Range(0, dias)
                .Select(i => primero.AddDays(i))
                .Select(d =>
                {
                    var delDia = marcas.Where(m => m.Dia == d).ToList();
                    return new DashDiaAsistencia
                    {
                        Fecha = d,
                        Presentes = delDia.Count(m => m.Estado == EstadoAsistencia.Presente),
                        Tardanzas = delDia.Count(m => m.Estado == EstadoAsistencia.Tardanza),
                        Faltas = delDia.Count(m => m.Estado == EstadoAsistencia.Falta),
                        Permisos = delDia.Count(m => m.Estado == EstadoAsistencia.Permiso),
                    };
                })
                .ToList();

            var presentes = marcas.Count(m => m.Estado == EstadoAsistencia.Presente);
            var tardanzas = marcas.Count(m => m.Estado == EstadoAsistencia.Tardanza);
            respuesta.PorEstado =
            [
                new() { Nombre = "Presente", Valor = presentes },
                new() { Nombre = "Tardanza", Valor = tardanzas },
                new() { Nombre = "Falta", Valor = marcas.Count(m => m.Estado == EstadoAsistencia.Falta) },
                new() { Nombre = "Permiso", Valor = marcas.Count(m => m.Estado == EstadoAsistencia.Permiso) },
            ];
            respuesta.Asistencia = Pct(presentes + tardanzas, marcas.Count);
            respuesta.Puntualidad = Pct(presentes, presentes + tardanzas);
            respuesta.Incidencias = marcas
                .Where(m => m.Estado is EstadoAsistencia.Falta or EstadoAsistencia.Tardanza)
                .GroupBy(m => (m.EmpleadoId, m.Empleado))
                .Select(g => new DashItem
                {
                    Nombre = g.Key.Empleado.Trim(),
                    Valor = g.Count(),
                    Cantidad = g.Count(m => m.Estado == EstadoAsistencia.Falta),
                })
                .OrderByDescending(i => i.Valor)
                .ThenByDescending(i => i.Cantidad)
                .Take(TopBarras)
                .ToList();

            // La matriz: los últimos 31 días del período (más no se lee) y una fila por empleado activo, con su marca.
            var inicioMatriz = (ultimo - primero).TotalDays >= 31 ? ultimo.AddDays(-30) : primero;
            var fechas = Enumerable.Range(0, (int)(ultimo - inicioMatriz).TotalDays + 1).Select(i => inicioMatriz.AddDays(i)).ToList();
            var activos = await _context.Empleados.AsNoTracking()
                .Where(e => e.Activo)
                .OrderBy(e => e.Nombres).ThenBy(e => e.Apellidos)
                .Select(e => new { e.Id, Nombre = e.Nombres + " " + e.Apellidos })
                .ToListAsync();
            var marcaDe = marcas
                .Where(m => m.Dia >= inicioMatriz)
                .GroupBy(m => (m.EmpleadoId, m.Dia))
                .ToDictionary(g => g.Key, g => g.Last().Estado);
            static string Codigo(string estado) => estado switch
            {
                EstadoAsistencia.Presente => "P",
                EstadoAsistencia.Tardanza => "T",
                EstadoAsistencia.Falta => "F",
                _ => "E",
            };
            respuesta.MatrizFechas = fechas;
            respuesta.Matriz = activos
                .Select(e => new DashFilaAsistencia
                {
                    Empleado = e.Nombre.Trim(),
                    Marcas = fechas.Select(f => marcaDe.TryGetValue((e.Id, f), out var est) ? Codigo(est) : null).ToList(),
                })
                .ToList();
        }

        if (await PuedeVerAsync("rrhh.planilla"))
        {
            // Las semanas que tocan el período, en orden; se ven también las aún no pagadas (en borrador).
            var semanas = (await _planillas.HistorialAsync())
                .Where(p => p.Estado != EstadoPlanilla.Anulada && p.Hasta >= primero && p.Desde < finExclusivo)
                .OrderBy(p => p.Desde)
                .ToList();
            respuesta.PlanillaPorSemana = semanas
                .Select(p => new DashItem
                {
                    Nombre = $"{p.Desde:dd/MM}",
                    Valor = R2(p.TotalNeto),
                    // 1 si ya se pagó: el gráfico pinta distinto lo que falta pagar.
                    Cantidad = p.Estado == EstadoPlanilla.Pagada ? 1 : 0,
                })
                .ToList();
            respuesta.PlanillaPagada = R2(semanas.Where(p => p.Estado == EstadoPlanilla.Pagada).Sum(p => p.TotalNeto));

            // La cascada sale de las líneas de esas mismas planillas. "Inasistencias y otros" se saca por diferencia con
            // el costo laboral, que no baja de cero por persona: así los pasos siempre llegan al neto.
            var ids = semanas.Select(p => p.Id).ToList();
            var lineas = await _context.PlanillaDetalles.AsNoTracking()
                .Where(d => ids.Contains(d.PlanillaSemanalId))
                .ToListAsync();
            var sueldos = lineas.Sum(d => d.SueldoSemanal);
            var extras = lineas.Sum(d => d.ExtraFeriados + d.Bonos);
            var costo = lineas.Sum(d => d.CostoLaboral);
            respuesta.PlanillaCascada =
            [
                new() { Nombre = "Sueldos", Valor = R2(sueldos) },
                new() { Nombre = "Feriados y bonos", Valor = R2(extras) },
                new() { Nombre = "Inasistencias y otros", Valor = R2(sueldos + extras - costo) },
                new() { Nombre = "Faltantes", Valor = R2(lineas.Sum(d => d.DescuentoFaltantes)) },
                new() { Nombre = "Adelantos", Valor = R2(lineas.Sum(d => d.DescuentoAdelantos)) },
                new() { Nombre = "Neto", Valor = R2(lineas.Sum(d => d.Neto)) },
            ];
        }

        if (await PuedeVerAsync("rrhh.adelantos"))
        {
            var pendientes = await _context.AdelantosEmpleado.AsNoTracking()
                .Where(a => a.Estado == EstadoAdelanto.Pendiente)
                .Select(a => new { a.EmpleadoId, Saldo = a.Monto - a.MontoDescontado })
                .ToListAsync();
            respuesta.AdelantosPendientes = R2(pendientes.Sum(a => a.Saldo));
            respuesta.EmpleadosConAdelanto = pendientes.Select(a => a.EmpleadoId).Distinct().Count();
        }

        return respuesta;
    }

    // ------------------------------------------------------------ Configuración

    /// <summary>"NotaVenta" → "Nota venta": el nombre de la tabla tal como se lee.</summary>
    private static string Legible(string entidad)
    {
        var conEspacios = System.Text.RegularExpressions.Regex.Replace(entidad, "(?<=[a-záéíóú])(?=[A-Z])", " ");
        return conEspacios.Length > 1 ? conEspacios[..1] + conEspacios[1..].ToLowerInvariant() : conEspacios;
    }

    public async Task<DashboardConfigResponse> ConfigAsync(DateTime? desde, DateTime? hasta)
    {
        var (primero, ultimo) = Rango(desde, hasta);
        var inicioUtc = Zona.AUtc(primero);
        var finUtc = Zona.AUtc(ultimo.AddDays(1));

        var usuarios = await _context.Usuarios.AsNoTracking()
            .Select(u => new { u.Activo, Rol = u.Rol != null ? u.Rol.Nombre : "Sin rol" })
            .ToListAsync();

        var respuesta = new DashboardConfigResponse
        {
            Desde = primero,
            Hasta = ultimo,
            UsuariosActivos = usuarios.Count(u => u.Activo),
            UsuariosInactivos = usuarios.Count(u => !u.Activo),
            Roles = await _context.Roles.CountAsync(r => r.Activo),
            UsuariosPorRol = usuarios
                .Where(u => u.Activo)
                .GroupBy(u => u.Rol)
                .Select(g => new DashItem { Nombre = g.Key, Valor = g.Count(), Cantidad = g.Count() })
                .OrderByDescending(i => i.Valor)
                .ToList(),
        };

        if (await PuedeVerAsync("config.accesos"))
        {
            var solicitudes = await _context.SolicitudesPermiso.AsNoTracking()
                .Where(s => s.Estado == EstadoSolicitud.Pendiente || (s.FechaSolicitud >= inicioUtc && s.FechaSolicitud < finUtc))
                .Select(s => new { s.Estado, s.FechaSolicitud })
                .ToListAsync();
            // Las pendientes, todas (es trabajo por hacer); las resueltas, las pedidas en el período.
            respuesta.SolicitudesPendientes = solicitudes.Count(s => s.Estado == EstadoSolicitud.Pendiente);
            respuesta.SolicitudesAprobadas = solicitudes.Count(s => s.Estado == EstadoSolicitud.Aprobada);
            respuesta.SolicitudesRechazadas = solicitudes.Count(s => s.Estado == EstadoSolicitud.Rechazada);

            var ahora = DateTime.UtcNow;
            respuesta.PermisosSueltos = (await _context.UsuarioPermisos.AsNoTracking()
                    .Where(p => !p.Revocado && p.Usuario!.Activo)
                    .ToListAsync())
                .Count(p => p.Vigente(ahora));
        }

        if (await PuedeVerAsync("config.auditoria"))
        {
            var cambios = _context.RegistrosAuditoria.AsNoTracking().Where(a => a.Fecha >= inicioUtc && a.Fecha < finUtc);

            var porAccion = await cambios.GroupBy(a => a.Accion).Select(g => new { g.Key, Total = g.Count() }).ToListAsync();
            var porEntidad = await cambios.GroupBy(a => a.Entidad).Select(g => new { g.Key, Total = g.Count() }).ToListAsync();
            var porUsuario = await cambios
                .GroupBy(a => a.Usuario != null ? a.Usuario.Nombre : "Sistema")
                .Select(g => new { g.Key, Total = g.Count() })
                .ToListAsync();
            var fechas = await cambios.Select(a => a.Fecha).ToListAsync();

            var dias = (int)(ultimo - primero).TotalDays + 1;
            var porDia = fechas.GroupBy(Zona.DiaDe).ToDictionary(g => g.Key, g => g.Count());

            respuesta.Cambios = fechas.Count;
            respuesta.Eliminaciones = porAccion.FirstOrDefault(a => a.Key == AccionAuditoria.Eliminado)?.Total ?? 0;
            respuesta.CambiosPorDia = Enumerable.Range(0, dias)
                .Select(i => primero.AddDays(i))
                .Select(d => new DashDiaCambios { Fecha = d, Cambios = porDia.GetValueOrDefault(d) })
                .ToList();
            respuesta.PorAccion =
            [
                .. new[] { (AccionAuditoria.Creado, "Creados"), (AccionAuditoria.Actualizado, "Modificados"), (AccionAuditoria.Eliminado, "Eliminados") }
                    .Select(x => new DashItem
                    {
                        Nombre = x.Item2,
                        Valor = porAccion.FirstOrDefault(a => a.Key == x.Item1)?.Total ?? 0,
                    }),
            ];
            respuesta.PorEntidad = ConOtros(porEntidad.Select(e => new DashItem { Nombre = Legible(e.Key), Valor = e.Total, Cantidad = e.Total }));
            respuesta.PorUsuario = porUsuario
                .OrderByDescending(u => u.Total)
                .Take(TopBarras)
                .Select(u => new DashItem { Nombre = u.Key, Valor = u.Total, Cantidad = u.Total })
                .ToList();
        }

        return respuesta;
    }
}
