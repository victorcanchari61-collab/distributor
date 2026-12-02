namespace Backend.Dtos.Responses;

// Los tableros ("Resumen") de los módulos que no tenían uno: Maestros, DMS, CRM y RR. HH.
// Un bloque que sale de otro módulo viene en null cuando quien mira no tiene permiso para ver ese módulo: el tablero
// no debe ser la puerta de atrás para ver lo que Accesos le reserva a otros.

/// <summary>Un valor con nombre y su color propio (la categoría de un cliente trae el suyo).</summary>
public class DashItemColor
{
    public string Nombre { get; set; } = string.Empty;
    public decimal Valor { get; set; }
    public string? Color { get; set; }
}

// ----------------------------------------------------------------- Maestros

public class DashboardMaestrosResponse
{
    public DateTime Desde { get; set; }
    public DateTime Hasta { get; set; }

    /// <summary>Quien mira solo ve los clientes de sus rutas.</summary>
    public bool SoloPropio { get; set; }

    public int ClientesActivos { get; set; }
    public int ClientesInactivos { get; set; }
    public int ClientesNuevos { get; set; }
    public int ClientesSinRuta { get; set; }

    /// <summary>Clientes dados de alta, mes a mes (los últimos doce).</summary>
    public List<DashItem> NuevosPorMes { get; set; } = [];

    public List<DashItem> ClientesPorRuta { get; set; } = [];
    public List<DashItem> ClientesPorDia { get; set; } = [];

    /// <summary>Qué tan completa está la ficha: % de clientes activos con cada dato. Cantidad = cuántos lo tienen.</summary>
    public List<DashItem> Completitud { get; set; } = [];

    /// <summary>Lo de productos y proveedores. Null si quien mira no puede ver Productos.</summary>
    public int? ProductosActivos { get; set; }
    public int? Presentaciones { get; set; }

    /// <summary>Productos a la venta que no tienen precio en ninguna lista ni precio de referencia.</summary>
    public int? ProductosSinPrecio { get; set; }
    public int? ProductosSinFoto { get; set; }
    public List<DashItem>? ProductosPorCategoria { get; set; }
    public List<DashItem>? ProductosPorMarca { get; set; }

    public int? ProveedoresActivos { get; set; }
}

// ---------------------------------------------------------------------- DMS

public class DashDiaVisitas
{
    public DateTime Fecha { get; set; }
    public int Programadas { get; set; }
    public int Atendidas { get; set; }
}

public class DashboardVisitasResponse
{
    public DateTime Desde { get; set; }
    public DateTime Hasta { get; set; }

    /// <summary>Quien mira solo ve las rutas que tiene a cargo.</summary>
    public bool SoloPropio { get; set; }

    public int Programadas { get; set; }
    public int Atendidas { get; set; }

    /// <summary>Lo que sumaron los pedidos tomados en las visitas.</summary>
    public decimal Importe { get; set; }

    public List<DashDiaVisitas> Serie { get; set; } = [];

    /// <summary>% de visitas atendidas de cada ruta. Cantidad = visitas programadas.</summary>
    public List<DashItem> PorRuta { get; set; } = [];

    /// <summary>% de visitas atendidas por día de la semana. Cantidad = visitas programadas.</summary>
    public List<DashItem> PorDiaSemana { get; set; } = [];

    /// <summary>Lo de devoluciones. Null si quien mira no puede ver Devoluciones.</summary>
    public decimal? DevolucionesAprobadas { get; set; }
    public int? CantidadAprobadas { get; set; }
    public int? PorAprobar { get; set; }
    public List<DashItem>? DevolucionesPorMotivo { get; set; }

    /// <summary>De lo devuelto y aprobado, lo que volvió al stock y lo que fue merma.</summary>
    public List<DashItem>? DevolucionesDestino { get; set; }
}

// ---------------------------------------------------------------------- CRM

public class DashDiaGestiones
{
    public DateTime Fecha { get; set; }
    public int Gestiones { get; set; }
    public int Oportunidades { get; set; }
}

public class DashboardCrmResponse
{
    public DateTime Desde { get; set; }
    public DateTime Hasta { get; set; }
    public bool SoloPropio { get; set; }

    public int Gestiones { get; set; }
    public int ClientesGestionados { get; set; }
    public List<DashDiaGestiones> Serie { get; set; } = [];
    public List<DashItem> PorResultado { get; set; } = [];
    public List<DashItem> PorTipo { get; set; } = [];

    public int SeguimientosVencidos { get; set; }
    public int SeguimientosHoy { get; set; }

    /// <summary>Lo de caída de compras. Null si quien mira no puede ver Clientes con caída.</summary>
    public List<DashItem>? EstadosCaida { get; set; }
    public int? ClientesEnCaida { get; set; }
    public decimal? MontoEnRiesgo { get; set; }

    /// <summary>Null si quien mira no puede ver Vendedores.</summary>
    public List<DashItem>? VendedoresCaida { get; set; }

    /// <summary>Lo de categorías. Null si quien mira no puede ver Categorización.</summary>
    public List<DashItemColor>? PorCategoria { get; set; }
    public int? Subieron { get; set; }
    public int? Bajaron { get; set; }
}

// ------------------------------------------------------------------- RR. HH.

public class DashDiaAsistencia
{
    public DateTime Fecha { get; set; }
    public int Presentes { get; set; }
    public int Tardanzas { get; set; }
    public int Faltas { get; set; }
    public int Permisos { get; set; }
}

/// <summary>Una persona en la matriz de asistencia: su marca de cada día (P, T, F, E = permiso) o null si no marcó.</summary>
public class DashFilaAsistencia
{
    public string Empleado { get; set; } = string.Empty;
    public List<string?> Marcas { get; set; } = [];
}

public class DashboardRrhhResponse
{
    public DateTime Desde { get; set; }
    public DateTime Hasta { get; set; }

    public int EmpleadosActivos { get; set; }
    public int Ingresos { get; set; }
    public int Ceses { get; set; }

    /// <summary>Lo de asistencia. Null si quien mira no puede ver Asistencia.</summary>
    public List<DashDiaAsistencia>? Serie { get; set; }
    public List<DashItem>? PorEstado { get; set; }

    /// <summary>Los días de la matriz (los últimos 31 del período como mucho) y una fila por empleado activo.</summary>
    public List<DateTime>? MatrizFechas { get; set; }
    public List<DashFilaAsistencia>? Matriz { get; set; }

    /// <summary>De las marcas del período, % de presentes y tardanzas. Null si no hay marcas.</summary>
    public decimal? Asistencia { get; set; }

    /// <summary>% de las asistencias que llegaron a tiempo. Null si no hay asistencias.</summary>
    public decimal? Puntualidad { get; set; }

    /// <summary>Faltas y tardanzas por empleado (los que más tienen). Valor = faltas + tardanzas, Cantidad = faltas.</summary>
    public List<DashItem>? Incidencias { get; set; }

    public List<DashItem> PorArea { get; set; } = [];

    /// <summary>Lo de planillas. Null si quien mira no puede ver Planilla.</summary>
    public List<DashItem>? PlanillaPorSemana { get; set; }
    public decimal? PlanillaPagada { get; set; }

    /// <summary>Del sueldo al neto, sumando las planillas del período: sueldos, extras, descuentos y neto.</summary>
    public List<DashItem>? PlanillaCascada { get; set; }

    /// <summary>Null si quien mira no puede ver Adelantos.</summary>
    public decimal? AdelantosPendientes { get; set; }
    public int? EmpleadosConAdelanto { get; set; }
}

// ------------------------------------------------------------ Configuración

public class DashDiaCambios
{
    public DateTime Fecha { get; set; }
    public int Cambios { get; set; }
}

public class DashboardConfigResponse
{
    public DateTime Desde { get; set; }
    public DateTime Hasta { get; set; }

    public int UsuariosActivos { get; set; }
    public int UsuariosInactivos { get; set; }
    public int Roles { get; set; }
    public List<DashItem> UsuariosPorRol { get; set; } = [];

    /// <summary>Lo de permisos. Null si quien mira no puede ver Accesos.</summary>
    public int? SolicitudesPendientes { get; set; }
    public int? SolicitudesAprobadas { get; set; }
    public int? SolicitudesRechazadas { get; set; }

    /// <summary>Permisos dados a una persona suelta (no por su rol) que todavía sirven.</summary>
    public int? PermisosSueltos { get; set; }

    /// <summary>Lo de auditoría. Null si quien mira no puede ver Auditoría.</summary>
    public int? Cambios { get; set; }
    public int? Eliminaciones { get; set; }
    public List<DashDiaCambios>? CambiosPorDia { get; set; }
    public List<DashItem>? PorAccion { get; set; }
    public List<DashItem>? PorEntidad { get; set; }
    public List<DashItem>? PorUsuario { get; set; }
}
