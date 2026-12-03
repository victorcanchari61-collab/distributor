using Backend.Models;

namespace Backend.Service.Interfaces;

/// <summary>
/// De dónde salió un permiso concedido.
/// </summary>
/// <param name="Permitido">Si la acción se puede hacer.</param>
/// <param name="PermisoUnicoId">
/// La excepción de un solo uso que lo autoriza, si fue eso lo que lo permitió.
/// Todavia sin gastar: se marca despues, solo si la operacion sale bien.
/// </param>
public readonly record struct Veredicto(bool Permitido, int? PermisoUnicoId)
{
    public static readonly Veredicto No = new(false, null);
    public static readonly Veredicto PorRol = new(true, null);
}

/// <summary>
/// Resuelve qué puede hacer un usuario.
///
/// Hasta ahora los permisos eran decorativos: la matriz de Accesos se guardaba
/// pero nadie la leía, y lo que de verdad bloqueaba era el nombre del rol
/// escrito a mano en cada endpoint. Este servicio es el que la vuelve real.
/// </summary>
public interface IPermisoService
{
    /// <summary>
    /// Todo lo que el usuario puede hacer, como claves "submodulo:accion":
    /// lo de su rol más las excepciones que tenga vigentes.
    ///
    /// Se resuelve contra la base y no contra el token: un permiso recién
    /// concedido tiene que servir sin que la persona cierre sesión.
    /// </summary>
    Task<IReadOnlySet<string>> DeUsuarioAsync(int usuarioId);

    /// <summary>
    /// Si ese usuario puede hacer esa acción, y con qué la puede.
    ///
    /// Devuelve el veredicto y no un bool porque un permiso de un solo uso hay
    /// que gastarlo despues, y para eso hace falta saber cual fue.
    /// </summary>
    Task<Veredicto> ResolverAsync(int usuarioId, string submodulo, string accion);

    /// <summary>Atajo para cuando no importa de dónde salga el permiso.</summary>
    Task<bool> PuedeAsync(int usuarioId, string submodulo, string accion);

    /// <summary>
    /// Hasta dónde llega lo que esa persona ve en ese submódulo.
    ///
    /// Devuelve siempre un valor: sin nada configurado, <see cref="AlcanceDatos.Todos"/>.
    /// La excepción del usuario manda sobre lo del rol.
    /// </summary>
    Task<string> AlcanceAsync(int usuarioId, string submodulo);

    /// <summary>Si es administrador: el único que ve todo por defecto, sin depender de la ruta que tenga asignada.</summary>
    Task<bool> EsAdministradorAsync(int usuarioId);

    /// <summary>El alcance junto con la ruta de la persona: lo que hace falta para filtrar "mis clientes".</summary>
    Task<AlcanceFiltro> AlcanceFiltroAsync(int usuarioId, string submodulo);

    /// <summary>Los alcances de una persona, ya resueltos: submódulo → alcance.</summary>
    Task<IReadOnlyDictionary<string, string>> MisAlcancesAsync(int usuarioId);

    /// <summary>Lo configurado en un rol. Lo que no aparece es "todos".</summary>
    Task<IReadOnlyDictionary<string, string>> AlcancesDeRolAsync(int rolId);

    /// <summary>Reemplaza los alcances del rol por los indicados.</summary>
    Task GuardarAlcancesRolAsync(int rolId, IReadOnlyDictionary<string, string> alcances);

    /// <summary>La excepción propia de una persona, que manda sobre su rol.</summary>
    Task<IReadOnlyDictionary<string, string>> AlcancesDeUsuarioAsync(int usuarioId);

    /// <summary>Reemplaza las excepciones de alcance de una persona.</summary>
    Task GuardarAlcancesUsuarioAsync(
        int usuarioId, IReadOnlyDictionary<string, string> alcances, int? concedidoPorId);

    /// <summary>
    /// Gasta una excepción de un solo uso.
    ///
    /// Se llama cuando la operación ya salió bien: si se gastara al autorizar,
    /// un error de validación quemaria el permiso y la persona tendria que
    /// volver a pedirlo por algo que nunca llego a hacer.
    /// </summary>
    Task ConsumirAsync(int permisoId);

    /// <summary>
    /// Olvida lo que tenía guardado de un rol. Se llama al cambiar la matriz:
    /// sin esto, el cambio no se notaría hasta que venza la caché.
    /// </summary>
    void OlvidarRol(int rolId);

    /// <summary>Los permisos del rol que tienen horario (los demás valen a cualquier hora).</summary>
    Task<List<Backend.Dtos.Requests.HorarioPermisoDto>> HorariosDeRolAsync(int rolId);

    /// <summary>
    /// Reemplaza los horarios del rol: los que vienen quedan con su horario y los demás permisos, sin horario. Solo se
    /// le pone horario a lo que el rol ya tiene marcado.
    /// </summary>
    Task GuardarHorariosRolAsync(int rolId, IReadOnlyCollection<Backend.Dtos.Requests.HorarioPermisoDto> horarios);

    /// <summary>
    /// Si a esta persona su rol le daría el permiso pero ahora está fuera de horario: el texto para decírselo
    /// ("Solo hasta las 8:00 p. m."). Null si no es por horario.
    /// </summary>
    Task<string?> FueraDeHorarioAsync(int usuarioId, string submodulo, string accion);

    /// <summary>Las excepciones de una persona, vigentes y pasadas.</summary>
    Task<IReadOnlyList<UsuarioPermiso>> ExcepcionesAsync(int usuarioId);

    /// <summary>Concede una excepción. Devuelve la fila creada.</summary>
    Task<UsuarioPermiso> ConcederAsync(UsuarioPermiso permiso);

    /// <summary>Retira una excepción antes de que venza o se gaste.</summary>
    Task RevocarAsync(int permisoId);

    /// <summary>
    /// Registra que alguien pidió una acción que no puede hacer.
    ///
    /// Si ya tiene una pendiente por lo mismo se devuelve esa: pulsar dos veces
    /// el boton no debe llenarle la bandeja al admin de copias.
    /// </summary>
    Task<SolicitudPermiso> SolicitarAsync(SolicitudPermiso solicitud);

    /// <summary>La bandeja: pendientes primero, luego lo ya resuelto.</summary>
    Task<IReadOnlyList<SolicitudPermiso>> SolicitudesAsync(bool soloPendientes);

    /// <summary>Las que pidió una persona, para que vea en qué quedaron.</summary>
    Task<IReadOnlyList<SolicitudPermiso>> MisSolicitudesAsync(int usuarioId);

    /// <summary>
    /// Aprueba una solicitud y concede el permiso con el alcance elegido.
    /// </summary>
    Task<SolicitudPermiso> AprobarAsync(
        int solicitudId, int adminId, AlcancePermiso alcance, DateTime? expiraEn, string? respuesta);

    /// <summary>Rechaza una solicitud. No concede nada.</summary>
    Task<SolicitudPermiso> RechazarAsync(int solicitudId, int adminId, string? respuesta);
}
