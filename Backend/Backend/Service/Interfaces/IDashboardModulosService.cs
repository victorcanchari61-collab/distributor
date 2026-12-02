using Backend.Dtos.Responses;

namespace Backend.Service.Interfaces;

/// <summary>
/// Los tableros ("Resumen") de Maestros, DMS, CRM y RR. HH. Cada uno con su permiso (dashboard.maestros,
/// dashboard.visitas, dashboard.crm, dashboard.rrhh); dentro, cada bloque que sale de otro módulo pide además el
/// permiso de ese módulo.
/// </summary>
public interface IDashboardModulosService
{
    /// <summary>Cuántos clientes, productos y proveedores hay, qué tan completas están sus fichas y cómo crece el padrón.</summary>
    Task<DashboardMaestrosResponse> MaestrosAsync(DateTime? desde, DateTime? hasta);

    /// <summary>Visitas programadas contra atendidas, por día y por ruta, y las devoluciones del período.</summary>
    Task<DashboardVisitasResponse> VisitasAsync(DateTime? desde, DateTime? hasta);

    /// <summary>Gestiones del período, seguimientos pendientes, clientes en caída y categorías.</summary>
    Task<DashboardCrmResponse> CrmAsync(DateTime? desde, DateTime? hasta);

    /// <summary>Personal, asistencia, planillas pagadas y adelantos por descontar.</summary>
    Task<DashboardRrhhResponse> RrhhAsync(DateTime? desde, DateTime? hasta);

    /// <summary>Usuarios y roles, permisos pedidos o sueltos, y quién cambia qué (auditoría).</summary>
    Task<DashboardConfigResponse> ConfigAsync(DateTime? desde, DateTime? hasta);
}
