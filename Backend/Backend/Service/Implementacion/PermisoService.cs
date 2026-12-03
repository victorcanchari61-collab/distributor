using Backend.Data;
using Backend.Exceptions;
using Backend.Models;
using Backend.Service.Interfaces;
using Microsoft.EntityFrameworkCore;
using Microsoft.Extensions.Caching.Memory;

namespace Backend.Service.Implementacion;

/// <summary>
/// Los permisos salen del rol del usuario más sus excepciones, resueltos
/// contra la base.
///
/// Podrian viajar en el token — seria una consulta menos — pero entonces
/// quitarle un permiso a alguien no surtiria efecto hasta que su sesion
/// venciera, y darselo lo obligaria a volver a entrar. En un sistema donde el
/// admin concede permisos en el momento, eso no sirve. Se cachea lo del rol,
/// que es lo que de verdad se repite: cincuenta vendedores comparten una sola
/// fila de permisos. Las excepciones NO se cachean — son pocas por persona, y
/// una de un solo uso cacheada seguiria pareciendo valida despues de gastarse.
/// </summary>
public class PermisoService : IPermisoService
{
    private readonly AppDbContext _context;
    private readonly IMemoryCache _cache;
    private readonly INotificador _notificador;

    /// <summary>
    /// Corto a proposito. La caché es para no repetir la misma consulta en
    /// rafagas de requests, no para vivir de ella: si algo se escapa a
    /// <see cref="OlvidarRol"/>, se corrige solo en menos de un minuto.
    /// </summary>
    private static readonly TimeSpan Vigencia = TimeSpan.FromSeconds(30);

    public PermisoService(AppDbContext context, IMemoryCache cache, INotificador notificador)
    {
        _context = context;
        _cache = cache;
        _notificador = notificador;
    }

    private static string Llave(int rolId) => $"permisos:rol:{rolId}";

    /// <summary>Todo el catálogo, para el rol que no se restringe.</summary>
    private static readonly IReadOnlySet<string> Todos = CatalogoPermisos.Submodulos
        .SelectMany(par => par.Value.Select(a => $"{par.Key}:{a}"))
        .ToHashSet();

    public async Task<IReadOnlySet<string>> DeUsuarioAsync(int usuarioId)
    {
        var usuario = await UsuarioAsync(usuarioId);
        if (usuario is null) return new HashSet<string>();
        if (usuario.EsAdministrador) return Todos;

        // La union de los permisos de TODOS sus roles: tener mas roles nunca le quita nada.
        var permisos = new HashSet<string>();
        foreach (var rolId in usuario.RolIds) permisos.UnionWith(await DeRolAhoraAsync(rolId));
        foreach (var e in await VigentesAsync(usuarioId))
        {
            permisos.Add($"{e.Submodulo}:{e.Accion}");
        }
        return permisos;
    }

    public async Task<Veredicto> ResolverAsync(int usuarioId, string submodulo, string accion)
    {
        var usuario = await UsuarioAsync(usuarioId);
        if (usuario is null) return Veredicto.No;
        if (usuario.EsAdministrador) return Veredicto.PorRol;

        // El rol primero: si ya lo cubre, no se toca ninguna excepcion — asi un
        // permiso de un solo uso no se gasta por algo que la persona podia
        // hacer igual.
        foreach (var rolId in usuario.RolIds)
        {
            if ((await DeRolAhoraAsync(rolId)).Contains($"{submodulo}:{accion}"))
                return Veredicto.PorRol;
        }

        var excepciones = (await VigentesAsync(usuarioId))
            .Where(e => e.Submodulo == submodulo && e.Accion == accion)
            .ToList();

        if (excepciones.Count == 0) return Veredicto.No;

        // Entre varias vale la que no se gasta: quemar el permiso de un solo
        // uso teniendo uno permanente seria tirar el que hace falta guardar.
        var duradera = excepciones.FirstOrDefault(e => e.Alcance != AlcancePermiso.UnaVez);
        if (duradera is not null) return Veredicto.PorRol;

        return new Veredicto(true, excepciones[0].Id);
    }

    public async Task<bool> PuedeAsync(int usuarioId, string submodulo, string accion) =>
        (await ResolverAsync(usuarioId, submodulo, accion)).Permitido;

    public async Task ConsumirAsync(int permisoId)
    {
        // El WHERE lleva la condicion, no solo el Id: dos requests en paralelo
        // con el mismo permiso pendiente entrarian los dos, y sin esto ambos lo
        // darian por bueno. Asi el segundo actualiza cero filas.
        await _context.UsuarioPermisos
            .Where(p => p.Id == permisoId && p.Usos == 0 && !p.Revocado)
            .ExecuteUpdateAsync(s => s.SetProperty(p => p.Usos, 1));
    }

    public void OlvidarRol(int rolId) => _cache.Remove(Llave(rolId));

    public async Task<IReadOnlyList<UsuarioPermiso>> ExcepcionesAsync(int usuarioId) =>
        await _context.UsuarioPermisos
            .AsNoTracking()
            .Where(p => p.UsuarioId == usuarioId)
            .OrderByDescending(p => p.FechaOtorgado)
            .ThenByDescending(p => p.Id)
            .ToListAsync();

    public async Task<UsuarioPermiso> ConcederAsync(UsuarioPermiso permiso)
    {
        if (!CatalogoPermisos.EsValido(permiso.Submodulo, permiso.Accion))
        {
            throw new BadRequestException(
                $"'{permiso.Accion}' no es una acción de {permiso.Submodulo}");
        }

        if (permiso.Alcance == AlcancePermiso.Temporal && permiso.ExpiraEn is null)
        {
            throw new BadRequestException("Un permiso temporal necesita fecha de vencimiento");
        }

        // "Hasta las 8" cuando ya son las 9: nacería vencido y quien lo pidió seguiría bloqueado sin saber por qué.
        if (permiso.Alcance == AlcancePermiso.Temporal && permiso.ExpiraEn <= DateTime.UtcNow)
        {
            throw new BadRequestException("Esa hora ya pasó: elige una hora que todavía no llegue.");
        }

        // Fuera de Temporal la fecha no significa nada, y guardada confundiria a
        // quien luego revise por que caduco algo que no caduca.
        if (permiso.Alcance != AlcancePermiso.Temporal) permiso.ExpiraEn = null;

        permiso.FechaOtorgado = DateTime.UtcNow;
        permiso.Usos = 0;
        permiso.Revocado = false;

        _context.UsuarioPermisos.Add(permiso);
        await _context.SaveChangesAsync();
        // Accesos lo muestra al momento, y la persona ve habilitado el botón sin volver a entrar.
        await _notificador.AvisarAsync("permisos", "concedido", new { permiso.Id, permiso.UsuarioId });
        return permiso;
    }

    public async Task RevocarAsync(int permisoId)
    {
        var filas = await _context.UsuarioPermisos
            .Where(p => p.Id == permisoId)
            .ExecuteUpdateAsync(s => s.SetProperty(p => p.Revocado, true));

        if (filas == 0) throw new NotFoundException("Permiso no encontrado");

        await _notificador.AvisarAsync("permisos", "revocado", new { Id = permisoId });
    }

    public async Task<SolicitudPermiso> SolicitarAsync(SolicitudPermiso solicitud)
    {
        if (!CatalogoPermisos.EsValido(solicitud.Submodulo, solicitud.Accion))
        {
            throw new BadRequestException(
                $"'{solicitud.Accion}' no es una acción de {solicitud.Submodulo}");
        }

        // Pulsar dos veces el boton no debe llenarle la bandeja al admin de
        // copias de lo mismo; se le devuelve la que ya tiene abierta.
        var abierta = await _context.SolicitudesPermiso
            .FirstOrDefaultAsync(s => s.UsuarioId == solicitud.UsuarioId
                                      && s.Submodulo == solicitud.Submodulo
                                      && s.Accion == solicitud.Accion
                                      && s.Estado == EstadoSolicitud.Pendiente);
        if (abierta is not null) return abierta;

        solicitud.Estado = EstadoSolicitud.Pendiente;
        solicitud.FechaSolicitud = DateTime.UtcNow;

        _context.SolicitudesPermiso.Add(solicitud);
        await _context.SaveChangesAsync();

        await _notificador.AvisarAsync("permisos", "solicitada", new { solicitud.Id });
        return solicitud;
    }

    public async Task<IReadOnlyList<SolicitudPermiso>> SolicitudesAsync(bool soloPendientes)
    {
        var consulta = _context.SolicitudesPermiso.AsNoTracking().Include(s => s.Usuario).AsQueryable();
        if (soloPendientes) consulta = consulta.Where(s => s.Estado == EstadoSolicitud.Pendiente);

        // Lo pendiente arriba aunque sea lo mas viejo: es lo unico sobre lo que
        // hay algo que hacer.
        return await consulta
            .OrderBy(s => s.Estado == EstadoSolicitud.Pendiente ? 0 : 1)
            .ThenByDescending(s => s.FechaSolicitud)
            .Take(200)
            .ToListAsync();
    }

    public async Task<IReadOnlyList<SolicitudPermiso>> MisSolicitudesAsync(int usuarioId) =>
        await _context.SolicitudesPermiso
            .AsNoTracking()
            .Where(s => s.UsuarioId == usuarioId)
            .OrderByDescending(s => s.FechaSolicitud)
            .Take(50)
            .ToListAsync();

    public async Task<SolicitudPermiso> AprobarAsync(
        int solicitudId, int adminId, AlcancePermiso alcance, DateTime? expiraEn, string? respuesta)
    {
        var solicitud = await PendienteAsync(solicitudId);

        var permiso = await ConcederAsync(new UsuarioPermiso
        {
            UsuarioId = solicitud.UsuarioId,
            Submodulo = solicitud.Submodulo,
            Accion = solicitud.Accion,
            Alcance = alcance,
            ExpiraEn = expiraEn,
            // El motivo lo escribio quien pidio; se arrastra para que el
            // permiso concedido diga para que era sin abrir la solicitud.
            Motivo = solicitud.Motivo,
            OtorgadoPorId = adminId,
        });

        solicitud.Estado = EstadoSolicitud.Aprobada;
        solicitud.ResueltaPorId = adminId;
        solicitud.FechaResolucion = DateTime.UtcNow;
        solicitud.Respuesta = respuesta;
        solicitud.PermisoId = permiso.Id;

        await _context.SaveChangesAsync();
        await _notificador.AvisarAsync("permisos", "aprobada", new { solicitud.Id, solicitud.UsuarioId });
        return solicitud;
    }

    public async Task<SolicitudPermiso> RechazarAsync(int solicitudId, int adminId, string? respuesta)
    {
        var solicitud = await PendienteAsync(solicitudId);

        solicitud.Estado = EstadoSolicitud.Rechazada;
        solicitud.ResueltaPorId = adminId;
        solicitud.FechaResolucion = DateTime.UtcNow;
        solicitud.Respuesta = respuesta;

        await _context.SaveChangesAsync();
        await _notificador.AvisarAsync("permisos", "rechazada", new { solicitud.Id, solicitud.UsuarioId });
        return solicitud;
    }

    private async Task<SolicitudPermiso> PendienteAsync(int id)
    {
        var solicitud = await _context.SolicitudesPermiso.FirstOrDefaultAsync(s => s.Id == id)
            ?? throw new NotFoundException("Solicitud no encontrada");

        // Dos admins pueden tener la bandeja abierta a la vez: sin esto el
        // segundo concederia un permiso duplicado sobre algo ya resuelto.
        if (solicitud.Estado != EstadoSolicitud.Pendiente)
            throw new ConflictException("Esa solicitud ya fue resuelta");

        return solicitud;
    }

    private record UsuarioMinimo(IReadOnlyList<int> RolIds, bool EsAdministrador);

    public async Task<bool> EsAdministradorAsync(int usuarioId) =>
        (await UsuarioAsync(usuarioId))?.EsAdministrador ?? false;

    public async Task<AlcanceFiltro> AlcanceFiltroAsync(int usuarioId, string submodulo)
    {
        var alcance = await AlcanceAsync(usuarioId, submodulo);
        var rutas = await _context.UsuarioRutas.AsNoTracking()
            .Where(r => r.UsuarioId == usuarioId)
            .Select(r => r.RutaId)
            .ToListAsync();
        return new AlcanceFiltro(alcance, usuarioId, rutas);
    }

    public async Task<string> AlcanceAsync(int usuarioId, string submodulo)
    {
        var usuario = await UsuarioAsync(usuarioId);
        // Sin usuario activo no hay nada que acotar: quien no entra, no ve.
        // El administrador no se restringe nunca, igual que con los permisos.
        if (usuario is null || usuario.EsAdministrador) return AlcanceDatos.Todos;

        // Lo de la persona manda sobre lo del rol: es el supervisor que es del
        // rol Vendedor pero si tiene que ver todo.
        var propio = await _context.UsuarioAlcances
            .AsNoTracking()
            .Where(a => a.UsuarioId == usuarioId && a.Submodulo == submodulo)
            .Select(a => a.Alcance)
            .FirstOrDefaultAsync();
        if (propio is not null) return propio;

        var delRol = await _context.RolAlcances
            .AsNoTracking()
            .Where(a => usuario.RolIds.Contains(a.RolId) && a.Submodulo == submodulo)
            .Select(a => new { a.RolId, a.Alcance })
            .ToListAsync();

        // Con varios roles gana el MAS AMPLIO, igual que con los permisos: quien es Vendedor (solo su ruta) y
        // ademas Almacenero (sin restriccion) no debe quedar limitado por uno de ellos. Un rol sin fila para esta
        // pantalla no restringe nada ("todos"): el sistema funcionaba asi antes de que esto existiera, y un
        // alcance restrictivo por defecto habria dejado a todo el mundo sin ver nada al desplegar.
        var niveles = usuario.RolIds.Select(id => delRol.FirstOrDefault(a => a.RolId == id)?.Alcance ?? AlcanceDatos.Todos).ToList();
        if (niveles.Contains(AlcanceDatos.Todos)) return AlcanceDatos.Todos;
        if (niveles.Contains(AlcanceDatos.MisClientes)) return AlcanceDatos.MisClientes;
        return niveles.FirstOrDefault() ?? AlcanceDatos.Todos;
    }

    public async Task<IReadOnlyDictionary<string, string>> MisAlcancesAsync(int usuarioId)
    {
        var resultado = new Dictionary<string, string>();
        foreach (var submodulo in AlcanceDatos.Submodulos)
        {
            resultado[submodulo] = await AlcanceAsync(usuarioId, submodulo);
        }
        return resultado;
    }

    public async Task<IReadOnlyDictionary<string, string>> AlcancesDeRolAsync(int rolId) =>
        await _context.RolAlcances
            .AsNoTracking()
            .Where(a => a.RolId == rolId)
            .ToDictionaryAsync(a => a.Submodulo, a => a.Alcance);

    public async Task GuardarAlcancesRolAsync(int rolId, IReadOnlyDictionary<string, string> alcances)
    {
        Validar(alcances);

        var actuales = await _context.RolAlcances.Where(a => a.RolId == rolId).ToListAsync();
        _context.RolAlcances.RemoveRange(actuales);

        foreach (var (submodulo, alcance) in alcances)
        {
            // "todos" es la ausencia de restriccion: no se guarda, asi la tabla
            // contiene solo lo que de verdad limita algo.
            if (alcance == AlcanceDatos.Todos) continue;

            _context.RolAlcances.Add(new RolAlcance
            {
                RolId = rolId,
                Submodulo = submodulo,
                Alcance = alcance,
            });
        }

        await _context.SaveChangesAsync();
        await _notificador.AvisarAsync("permisos", "alcances", new { rolId });
    }

    public async Task<IReadOnlyDictionary<string, string>> AlcancesDeUsuarioAsync(int usuarioId) =>
        await _context.UsuarioAlcances
            .AsNoTracking()
            .Where(a => a.UsuarioId == usuarioId)
            .ToDictionaryAsync(a => a.Submodulo, a => a.Alcance);

    public async Task GuardarAlcancesUsuarioAsync(
        int usuarioId, IReadOnlyDictionary<string, string> alcances, int? concedidoPorId)
    {
        Validar(alcances);

        var actuales = await _context.UsuarioAlcances.Where(a => a.UsuarioId == usuarioId).ToListAsync();
        _context.UsuarioAlcances.RemoveRange(actuales);

        foreach (var (submodulo, alcance) in alcances)
        {
            _context.UsuarioAlcances.Add(new UsuarioAlcance
            {
                UsuarioId = usuarioId,
                Submodulo = submodulo,
                Alcance = alcance,
                ConcedidoPorId = concedidoPorId,
            });
        }

        await _context.SaveChangesAsync();
        await _notificador.AvisarAsync("permisos", "alcances", new { usuarioId });
    }

    /// <summary>
    /// Que lo que llega exista de verdad.
    ///
    /// Sin esto se guardaria un submodulo mal escrito o un alcance inventado,
    /// y quedaria ahi sin efecto: la pantalla mostraria una restriccion que el
    /// backend nunca aplica.
    /// </summary>
    private static void Validar(IReadOnlyDictionary<string, string> alcances)
    {
        foreach (var (submodulo, alcance) in alcances)
        {
            if (!AlcanceDatos.Submodulos.Contains(submodulo))
                throw new BadRequestException($"El submódulo {submodulo} no admite alcance");

            if (!AlcanceDatos.EsValido(alcance))
                throw new BadRequestException($"El alcance {alcance} no existe");
        }
    }

    private async Task<UsuarioMinimo?> UsuarioAsync(int usuarioId)
    {
        var u = await _context.Usuarios
            .AsNoTracking()
            .Where(x => x.Id == usuarioId && x.Activo)
            .Select(x => new
            {
                x.RolId,
                Adicionales = x.RolesAdicionales.Select(r => r.RolId).ToList(),
                // El administrador no se configura: si su matriz quedara a medias se quedaria fuera de la propia
                // pantalla que arregla los permisos. Con varios roles, basta con que uno sea Administrador.
                Admin = x.Rol!.Nombre == "Administrador" || x.RolesAdicionales.Any(r => r.Rol!.Nombre == "Administrador"),
            })
            .FirstOrDefaultAsync();

        return u is null ? null : new UsuarioMinimo([u.RolId, .. u.Adicionales], u.Admin);
    }

    /// <summary>Lo que da un rol y, de eso, lo que tiene horario. Es lo que se cachea.</summary>
    private sealed record PermisosDeRol(
        IReadOnlySet<string> Claves,
        IReadOnlyDictionary<string, (TimeSpan? Desde, TimeSpan? Hasta)> Horarios);

    private async Task<PermisosDeRol> DeRolAsync(int rolId)
    {
        if (_cache.TryGetValue(Llave(rolId), out PermisosDeRol? guardado) && guardado is not null)
            return guardado;

        var filas = await _context.RolPermisos
            .AsNoTracking()
            .Where(p => p.RolId == rolId)
            .Select(p => new { Clave = p.Submodulo + ":" + p.Accion, p.HoraDesde, p.HoraHasta })
            .ToListAsync();

        var resultado = new PermisosDeRol(
            filas.Select(f => f.Clave).ToHashSet(),
            filas.Where(f => f.HoraDesde != null || f.HoraHasta != null)
                .ToDictionary(f => f.Clave, f => (f.HoraDesde, f.HoraHasta)));
        _cache.Set(Llave(rolId), resultado, Vigencia);
        return resultado;
    }

    /// <summary>La hora del día en Perú: el horario de un permiso se lee en hora de calle.</summary>
    private static TimeSpan HoraActual => Zona.ALocal(DateTime.UtcNow).TimeOfDay;

    /// <summary>
    /// Lo que el rol da AHORA: lo que tiene horario solo cuenta dentro de su horario. Se calcula en cada consulta
    /// (lo cacheado es la lista, no la hora), así a las 8:00 p. m. en punto deja de valer sin esperar al caché.
    /// </summary>
    private async Task<IReadOnlySet<string>> DeRolAhoraAsync(int rolId)
    {
        var rol = await DeRolAsync(rolId);
        if (rol.Horarios.Count == 0) return rol.Claves;

        var ahora = HoraActual;
        return rol.Claves
            .Where(c => !rol.Horarios.TryGetValue(c, out var h) || RolPermiso.EnHorario(h.Desde, h.Hasta, ahora))
            .ToHashSet();
    }

    private static string? HoraTexto(TimeSpan? hora) => hora is TimeSpan h ? $"{h.Hours:00}:{h.Minutes:00}" : null;

    private static TimeSpan? LeerHora(string? texto, string campo)
    {
        if (string.IsNullOrWhiteSpace(texto)) return null;
        if (!TimeSpan.TryParse(texto, out var hora) || hora < TimeSpan.Zero || hora >= TimeSpan.FromDays(1))
            throw new BadRequestException($"La hora \"{texto}\" de {campo} no es válida: usa HH:mm (por ejemplo 20:00).");
        return new TimeSpan(hora.Hours, hora.Minutes, 0);
    }

    /// <summary>"8:00 p. m.": como se le dice la hora a una persona.</summary>
    private static string HoraBonita(TimeSpan hora) =>
        DateTime.Today.Add(hora).ToString("h:mm tt", new System.Globalization.CultureInfo("es-PE"));

    public async Task<List<Backend.Dtos.Requests.HorarioPermisoDto>> HorariosDeRolAsync(int rolId) =>
        (await _context.RolPermisos
            .AsNoTracking()
            .Where(p => p.RolId == rolId && (p.HoraDesde != null || p.HoraHasta != null))
            .OrderBy(p => p.Submodulo).ThenBy(p => p.Accion)
            .ToListAsync())
        .Select(p => new Backend.Dtos.Requests.HorarioPermisoDto
        {
            Submodulo = p.Submodulo,
            Accion = p.Accion,
            Desde = HoraTexto(p.HoraDesde),
            Hasta = HoraTexto(p.HoraHasta),
        })
        .ToList();

    public async Task GuardarHorariosRolAsync(int rolId, IReadOnlyCollection<Backend.Dtos.Requests.HorarioPermisoDto> horarios)
    {
        var filas = await _context.RolPermisos.Where(p => p.RolId == rolId).ToListAsync();
        var porClave = filas.ToDictionary(f => $"{f.Submodulo}:{f.Accion}");

        var nuevos = new Dictionary<string, (TimeSpan? Desde, TimeSpan? Hasta)>();
        foreach (var h in horarios)
        {
            var clave = $"{h.Submodulo}:{h.Accion}";
            if (!porClave.ContainsKey(clave))
                throw new BadRequestException("Solo se le pone horario a lo que el rol ya puede hacer: márcalo primero.");
            var desde = LeerHora(h.Desde, "inicio");
            var hasta = LeerHora(h.Hasta, "fin");
            if (desde is not null && desde == hasta)
                throw new BadRequestException("La hora de inicio y la de fin no pueden ser la misma.");
            nuevos[clave] = (desde, hasta);
        }

        foreach (var (clave, fila) in porClave)
        {
            var (desde, hasta) = nuevos.GetValueOrDefault(clave);
            fila.HoraDesde = desde;
            fila.HoraHasta = hasta;
        }

        await _context.SaveChangesAsync();
        OlvidarRol(rolId);
        // Quien tiene ese rol abierto ve habilitarse o apagarse el botón según la hora sin volver a entrar.
        await _notificador.AvisarAsync("permisos", "horarios", new { rolId });
    }

    public async Task<string?> FueraDeHorarioAsync(int usuarioId, string submodulo, string accion)
    {
        var usuario = await UsuarioAsync(usuarioId);
        if (usuario is null || usuario.EsAdministrador) return null;

        var clave = $"{submodulo}:{accion}";
        foreach (var rolId in usuario.RolIds)
        {
            var rol = await DeRolAsync(rolId);
            if (rol.Horarios.TryGetValue(clave, out var h) && !RolPermiso.EnHorario(h.Desde, h.Hasta, HoraActual))
            {
                return (h.Desde, h.Hasta) switch
                {
                    (null, TimeSpan hasta) =>
                        $"Fuera de horario: desde las {HoraBonita(hasta)} ya no se puede. Mañana se habilita de nuevo.",
                    (TimeSpan desde, null) => $"Fuera de horario: tu rol lo permite desde las {HoraBonita(desde)}.",
                    (TimeSpan desde, TimeSpan hasta) =>
                        $"Fuera de horario: tu rol lo permite de {HoraBonita(desde)} a {HoraBonita(hasta)}.",
                    _ => null,
                };
            }
        }
        return null;
    }

    private async Task<List<UsuarioPermiso>> VigentesAsync(int usuarioId)
    {
        var ahora = DateTime.UtcNow;

        // El grueso se descarta en SQL; lo que queda son pocas filas y el
        // detalle de que cuenta como vigente vive en el modelo, en un solo sitio.
        var candidatas = await _context.UsuarioPermisos
            .AsNoTracking()
            .Where(p => p.UsuarioId == usuarioId
                        && !p.Revocado
                        && (p.ExpiraEn == null || p.ExpiraEn > ahora)
                        && (p.Alcance != AlcancePermiso.UnaVez || p.Usos == 0))
            .OrderBy(p => p.Id)
            .ToListAsync();

        return candidatas.Where(p => p.Vigente(ahora)).ToList();
    }
}
