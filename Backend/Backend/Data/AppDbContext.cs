using System.Security.Claims;
using System.Text.Json;
using System.Text.RegularExpressions;
using MySqlConnector;
using Backend.Models;
using Microsoft.AspNetCore.Http;
using Microsoft.EntityFrameworkCore;
using Microsoft.EntityFrameworkCore.ChangeTracking;

namespace Backend.Data;

public class AppDbContext : DbContext
{
    private readonly IHttpContextAccessor? _httpContextAccessor;

    public AppDbContext(DbContextOptions<AppDbContext> options, IHttpContextAccessor? httpContextAccessor = null)
        : base(options)
    {
        _httpContextAccessor = httpContextAccessor;
    }

    public DbSet<Usuario> Usuarios => Set<Usuario>();
    public DbSet<Cliente> Clientes => Set<Cliente>();
    public DbSet<Mercado> Mercados => Set<Mercado>();
    public DbSet<Ruta> Rutas => Set<Ruta>();
    public DbSet<TipoVehiculo> TiposVehiculo => Set<TipoVehiculo>();
    public DbSet<Vehiculo> Vehiculos => Set<Vehiculo>();
    public DbSet<Conductor> Conductores => Set<Conductor>();
    public DbSet<Departamento> Departamentos => Set<Departamento>();
    public DbSet<Provincia> Provincias => Set<Provincia>();
    public DbSet<Distrito> Distritos => Set<Distrito>();
    public DbSet<Proveedor> Proveedores => Set<Proveedor>();
    public DbSet<Empleado> Empleados => Set<Empleado>();
    public DbSet<Asistencia> Asistencias => Set<Asistencia>();
    public DbSet<Feriado> Feriados => Set<Feriado>();
    public DbSet<Empresa> Empresas => Set<Empresa>();
    public DbSet<Rol> Roles => Set<Rol>();
    public DbSet<UsuarioRol> UsuarioRoles => Set<UsuarioRol>();
    public DbSet<UsuarioRuta> UsuarioRutas => Set<UsuarioRuta>();
    public DbSet<RolPermiso> RolPermisos => Set<RolPermiso>();
    public DbSet<UsuarioPermiso> UsuarioPermisos => Set<UsuarioPermiso>();
    public DbSet<Despacho> Despachos => Set<Despacho>();
    public DbSet<RecorridoVehiculo> RecorridosVehiculo => Set<RecorridoVehiculo>();
    public DbSet<Devolucion> Devoluciones => Set<Devolucion>();
    public DbSet<RolAlcance> RolAlcances => Set<RolAlcance>();
    public DbSet<UsuarioAlcance> UsuarioAlcances => Set<UsuarioAlcance>();
    public DbSet<SolicitudPermiso> SolicitudesPermiso => Set<SolicitudPermiso>();
    public DbSet<Categoria> Categorias => Set<Categoria>();
    public DbSet<Marca> Marcas => Set<Marca>();
    public DbSet<UnidadMedida> UnidadesMedida => Set<UnidadMedida>();
    public DbSet<Producto> Productos => Set<Producto>();
    public DbSet<ProductoPresentacion> Presentaciones => Set<ProductoPresentacion>();
    public DbSet<ListaPrecio> ListasPrecio => Set<ListaPrecio>();
    public DbSet<PrecioProducto> Precios => Set<PrecioProducto>();
    public DbSet<Almacen> Almacenes => Set<Almacen>();
    public DbSet<MotivoMovimiento> MotivosMovimiento => Set<MotivoMovimiento>();
    public DbSet<DocumentoInventario> DocumentosInventario => Set<DocumentoInventario>();
    public DbSet<MovimientoInventario> Movimientos => Set<MovimientoInventario>();
    public DbSet<CapaCosto> CapasCosto => Set<CapaCosto>();
    public DbSet<ConsumoCapa> Consumos => Set<ConsumoCapa>();
    public DbSet<Prestamo> Prestamos => Set<Prestamo>();
    public DbSet<PrestamoDetalle> PrestamoDetalles => Set<PrestamoDetalle>();
    public DbSet<OrdenCompra> OrdenesCompra => Set<OrdenCompra>();
    public DbSet<OrdenCompraDetalle> OrdenCompraDetalles => Set<OrdenCompraDetalle>();
    public DbSet<SolicitudCompra> SolicitudesCompra => Set<SolicitudCompra>();
    public DbSet<SolicitudCompraDetalle> SolicitudCompraDetalles => Set<SolicitudCompraDetalle>();
    public DbSet<Compra> Compras => Set<Compra>();
    public DbSet<CompraDetalle> CompraDetalles => Set<CompraDetalle>();
    public DbSet<CompraPago> CompraPagos => Set<CompraPago>();
    public DbSet<DevolucionProveedor> DevolucionesProveedor => Set<DevolucionProveedor>();
    public DbSet<DevolucionProveedorDetalle> DevolucionProveedorDetalles => Set<DevolucionProveedorDetalle>();
    public DbSet<MovimientoSaldoProveedor> MovimientosSaldoProveedor => Set<MovimientoSaldoProveedor>();
    public DbSet<MetodoPago> MetodosPago => Set<MetodoPago>();
    public DbSet<Pedido> Pedidos => Set<Pedido>();
    public DbSet<AccesoCliente> AccesosCliente => Set<AccesoCliente>();
    public DbSet<Cotizacion> Cotizaciones => Set<Cotizacion>();
    public DbSet<CotizacionDetalle> CotizacionDetalles => Set<CotizacionDetalle>();
    public DbSet<ClienteFavorito> ClienteFavoritos => Set<ClienteFavorito>();
    public DbSet<PedidoDetalle> PedidoDetalles => Set<PedidoDetalle>();
    public DbSet<NotaVenta> NotasVenta => Set<NotaVenta>();
    public DbSet<NotaVentaDetalle> NotaVentaDetalles => Set<NotaVentaDetalle>();
    public DbSet<PagoVenta> PagosVenta => Set<PagoVenta>();
    public DbSet<RecojoVenta> RecojosVenta => Set<RecojoVenta>();
    public DbSet<RegistroAuditoria> RegistrosAuditoria => Set<RegistroAuditoria>();
    public DbSet<CierreCaja> CierresCaja => Set<CierreCaja>();
    public DbSet<DescuentoFaltante> DescuentosFaltante => Set<DescuentoFaltante>();
    public DbSet<CierreCajaDenominacion> CierreCajaDenominaciones => Set<CierreCajaDenominacion>();
    public DbSet<Financiamiento> Financiamientos => Set<Financiamiento>();
    public DbSet<DeudaAnterior> DeudasAnteriores => Set<DeudaAnterior>();
    public DbSet<DeudaAnteriorPago> DeudaAnteriorPagos => Set<DeudaAnteriorPago>();
    public DbSet<PagoFinanciamiento> PagosFinanciamiento => Set<PagoFinanciamiento>();
    public DbSet<PlanillaSemanal> PlanillasSemanales => Set<PlanillaSemanal>();
    public DbSet<PlanillaDetalle> PlanillaDetalles => Set<PlanillaDetalle>();
    public DbSet<PlanillaDescuento> PlanillaDescuentos => Set<PlanillaDescuento>();
    public DbSet<UbicacionAlmacen> UbicacionesAlmacen => Set<UbicacionAlmacen>();
    public DbSet<ProductoUbicacion> ProductosUbicacion => Set<ProductoUbicacion>();
    public DbSet<ElementoPlano> ElementosPlano => Set<ElementoPlano>();
    public DbSet<GestionCliente> GestionesCliente => Set<GestionCliente>();
    public DbSet<SerieCpe> SeriesCpe => Set<SerieCpe>();
    public DbSet<ComprobanteElectronico> ComprobantesElectronicos => Set<ComprobanteElectronico>();
    public DbSet<CategoriaCliente> CategoriasCliente => Set<CategoriaCliente>();
    public DbSet<ConfiguracionCategorizacion> ConfiguracionesCategorizacion => Set<ConfiguracionCategorizacion>();
    public DbSet<CalculoCategorizacion> CalculosCategorizacion => Set<CalculoCategorizacion>();
    public DbSet<ClienteCategoria> ClientesCategoria => Set<ClienteCategoria>();
    public DbSet<AdelantoEmpleado> AdelantosEmpleado => Set<AdelantoEmpleado>();
    public DbSet<PlanillaAdelanto> PlanillaAdelantos => Set<PlanillaAdelanto>();
    public DbSet<MotivoGasto> MotivosGasto => Set<MotivoGasto>();
    public DbSet<MotivoNovedad> MotivosNovedad => Set<MotivoNovedad>();
    public DbSet<ResultadoRevision> ResultadosRevision => Set<ResultadoRevision>();
    public DbSet<NovedadEntrega> NovedadesEntrega => Set<NovedadEntrega>();
    public DbSet<Banco> Bancos => Set<Banco>();
    public DbSet<CuentaFinanciera> CuentasFinancieras => Set<CuentaFinanciera>();
    public DbSet<MovimientoCuenta> MovimientosCuenta => Set<MovimientoCuenta>();
    public DbSet<ConciliacionBancaria> ConciliacionesBancarias => Set<ConciliacionBancaria>();
    public DbSet<GastoRecurrente> GastosRecurrentes => Set<GastoRecurrente>();
    public DbSet<MovimientoOperativo> MovimientosOperativos => Set<MovimientoOperativo>();

    protected override void OnModelCreating(ModelBuilder modelBuilder)
    {
        base.OnModelCreating(modelBuilder);

        modelBuilder.HasDbFunction(typeof(FuncionesSql).GetMethod(nameof(FuncionesSql.JsonLength))!)
            .HasName("JSON_LENGTH")
            .IsBuiltIn();

        ConfigurarCatalogo(modelBuilder);
        ConfigurarInventario(modelBuilder);
        ConfigurarCompras(modelBuilder);
        ConfigurarVentas(modelBuilder);
        ConfigurarNovedades(modelBuilder);
        ConfigurarFinanzas(modelBuilder);
        ConfigurarAuditoria(modelBuilder);
        ConfigurarDeudasAnteriores(modelBuilder);

        ConfigurarCategorizacion(modelBuilder);

        ConfigurarComprobantes(modelBuilder);

        modelBuilder.Entity<GestionCliente>(entity =>
        {
            entity.ToTable("GestionesCliente");
            entity.Property(g => g.TipoContacto).HasMaxLength(20).IsRequired();
            entity.Property(g => g.Resultado).HasMaxLength(20).IsRequired();
            entity.Property(g => g.Comentario).HasMaxLength(500);
            entity.Property(g => g.ProximoTipoContacto).HasMaxLength(20);
            entity.Property(g => g.ProximaAccion).HasMaxLength(150);
            entity.Property(g => g.SeguimientoEstado).HasMaxLength(20);

            // El historial de un cliente, lo más reciente primero.
            entity.HasIndex(g => new { g.ClienteId, g.Fecha });
            // Los contactos que siguen programados, por día: lo que mira el aviso de vencidos y de hoy.
            entity.HasIndex(g => new { g.SeguimientoEstado, g.ProximoSeguimiento });

            // Un cliente con historial de gestiones no se borra sin pensarlo.
            entity.HasOne(g => g.Cliente).WithMany()
                .HasForeignKey(g => g.ClienteId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(g => g.Usuario).WithMany()
                .HasForeignKey(g => g.UsuarioId).OnDelete(DeleteBehavior.SetNull);
        });

        modelBuilder.Entity<Rol>(entity =>
        {
            entity.ToTable("Roles");
            entity.HasIndex(r => r.Nombre).IsUnique();
            entity.Property(r => r.Nombre).HasMaxLength(60).IsRequired();
            entity.Property(r => r.Descripcion).HasMaxLength(250);

            // Los tres roles base conservan los ids del antiguo enum Role
            // (1 Administrador, 2 Vendedor, 3 Almacenero), asi los usuarios
            // que ya existen quedan apuntando al rol correcto sin remapear.
            entity.HasData(
                new Rol
                {
                    Id = 1,
                    Nombre = "Administrador",
                    Descripcion = "Acceso total: configura el sistema, crea usuarios y ve todos los módulos.",
                    Activo = true,
                    DelSistema = true,
                    FechaCreacion = new DateTime(2026, 1, 1, 0, 0, 0, DateTimeKind.Utc)
                },
                new Rol
                {
                    Id = 2,
                    Nombre = "Vendedor",
                    Descripcion = "Trabaja con clientes, pedidos y cobranzas de su cartera.",
                    Activo = true,
                    DelSistema = true,
                    FechaCreacion = new DateTime(2026, 1, 1, 0, 0, 0, DateTimeKind.Utc)
                },
                new Rol
                {
                    Id = 3,
                    Nombre = "Almacenero",
                    Descripcion = "Opera inventario: recepciones, movimientos y conteos de su almacén.",
                    Activo = true,
                    DelSistema = true,
                    FechaCreacion = new DateTime(2026, 1, 1, 0, 0, 0, DateTimeKind.Utc)
                });
        });

        modelBuilder.Entity<Devolucion>(entity =>
        {
            entity.ToTable("Devoluciones");
            entity.HasIndex(d => d.Numero).IsUnique();
            entity.Property(d => d.Numero).HasMaxLength(20).IsRequired();
            entity.Property(d => d.Estado).HasMaxLength(20).IsRequired();
            entity.Property(d => d.Motivo).HasMaxLength(120);
            entity.Property(d => d.Observacion).HasMaxLength(250);
            entity.Property(d => d.MotivoRechazo).HasMaxLength(250);

            // Restrict en la venta: una devolucion sin su venta no significa
            // nada — no se sabria que se devolvio ni a que precio.
            entity.HasOne(d => d.NotaVenta).WithMany(n => n!.Devoluciones)
                .HasForeignKey(d => d.NotaVentaId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(d => d.Almacen).WithMany()
                .HasForeignKey(d => d.AlmacenId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(d => d.DocumentoInventario).WithMany()
                .HasForeignKey(d => d.DocumentoInventarioId).OnDelete(DeleteBehavior.Restrict);

            entity.HasOne(d => d.Usuario).WithMany()
                .HasForeignKey(d => d.UsuarioId).OnDelete(DeleteBehavior.SetNull);
            entity.HasOne(d => d.AprobadoPor).WithMany()
                .HasForeignKey(d => d.AprobadoPorId).OnDelete(DeleteBehavior.SetNull);
        });

        modelBuilder.Entity<DevolucionDetalle>(entity =>
        {
            entity.ToTable("DevolucionDetalles");
            entity.Property(d => d.CantidadPresentacion).HasPrecision(18, 4);
            entity.Property(d => d.Cantidad).HasPrecision(18, 4);
            entity.Property(d => d.PrecioUnitario).HasPrecision(18, 4);

            entity.HasOne(d => d.Devolucion).WithMany(x => x!.Detalle)
                .HasForeignKey(d => d.DevolucionId).OnDelete(DeleteBehavior.Cascade);
            entity.HasOne(d => d.NotaVentaDetalle).WithMany()
                .HasForeignKey(d => d.NotaVentaDetalleId).OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<Despacho>(entity =>
        {
            entity.ToTable("Despachos");
            entity.HasIndex(d => d.Numero).IsUnique();
            entity.Property(d => d.Numero).HasMaxLength(20).IsRequired();
            entity.Property(d => d.Estado).HasMaxLength(20).IsRequired();
            entity.Property(d => d.Observacion).HasMaxLength(250);
            entity.Property(d => d.DiaVisita).HasMaxLength(12);

            // Restrict en los tres: un despacho es historial del reparto, y
            // borrar la ruta, el camion o el conductor lo dejaria sin decir
            // quien salio ni por donde.
            entity.HasOne(d => d.Ruta).WithMany()
                .HasForeignKey(d => d.RutaId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(d => d.Vehiculo).WithMany()
                .HasForeignKey(d => d.VehiculoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(d => d.Conductor).WithMany()
                .HasForeignKey(d => d.ConductorId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(d => d.Usuario).WithMany()
                .HasForeignKey(d => d.UsuarioId).OnDelete(DeleteBehavior.SetNull);
        });

        modelBuilder.Entity<DespachoRuta>(entity =>
        {
            entity.ToTable("DespachoRutas");
            // Una ruta una vez por despacho: repetirla no carga nada de más y confunde la lista.
            entity.HasIndex(d => new { d.DespachoId, d.RutaId }).IsUnique();

            entity.HasOne(d => d.Despacho).WithMany(x => x!.Rutas)
                .HasForeignKey(d => d.DespachoId).OnDelete(DeleteBehavior.Cascade);
            // Restrict: la ruta de un despacho es historial y no se borra por debajo.
            entity.HasOne(d => d.Ruta).WithMany()
                .HasForeignKey(d => d.RutaId).OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<RecorridoVehiculo>(entity =>
        {
            entity.ToTable("RecorridosVehiculo");
            entity.Property(r => r.Dia).HasMaxLength(12).IsRequired();
            entity.HasIndex(r => new { r.VehiculoId, r.Dia, r.RutaId }).IsUnique();

            entity.HasOne(r => r.Vehiculo).WithMany()
                .HasForeignKey(r => r.VehiculoId).OnDelete(DeleteBehavior.Cascade);
            entity.HasOne(r => r.Ruta).WithMany()
                .HasForeignKey(r => r.RutaId).OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<DespachoDetalle>(entity =>
        {
            entity.ToTable("DespachoDetalles");

            // El mismo pedido no puede ir dos veces en el mismo camion.
            entity.HasIndex(d => new { d.DespachoId, d.PedidoId }).IsUnique();

            entity.HasOne(d => d.Despacho).WithMany(x => x!.Detalle)
                .HasForeignKey(d => d.DespachoId).OnDelete(DeleteBehavior.Cascade);
            entity.HasOne(d => d.Pedido).WithMany()
                .HasForeignKey(d => d.PedidoId).OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<RolAlcance>(entity =>
        {
            entity.ToTable("RolAlcances");
            entity.Property(a => a.Submodulo).HasMaxLength(60).IsRequired();
            entity.Property(a => a.Alcance).HasMaxLength(20).IsRequired();

            // Un alcance por submodulo: dos filas para el mismo serian dos
            // respuestas distintas a la misma pregunta.
            entity.HasIndex(a => new { a.RolId, a.Submodulo }).IsUnique();

            entity.HasOne(a => a.Rol).WithMany()
                .HasForeignKey(a => a.RolId).OnDelete(DeleteBehavior.Cascade);
        });

        modelBuilder.Entity<UsuarioAlcance>(entity =>
        {
            entity.ToTable("UsuarioAlcances");
            entity.Property(a => a.Submodulo).HasMaxLength(60).IsRequired();
            entity.Property(a => a.Alcance).HasMaxLength(20).IsRequired();

            entity.HasIndex(a => new { a.UsuarioId, a.Submodulo }).IsUnique();

            entity.HasOne(a => a.Usuario).WithMany()
                .HasForeignKey(a => a.UsuarioId).OnDelete(DeleteBehavior.Cascade);

            // Restrict en quien lo concedio: es un dato de auditoria, y
            // borrarlo con el usuario dejaria sin respuesta a "quien le dio
            // esto".
            entity.HasOne(a => a.ConcedidoPor).WithMany()
                .HasForeignKey(a => a.ConcedidoPorId).OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<RolPermiso>(entity =>
        {
            entity.ToTable("RolPermisos");
            entity.Property(p => p.Submodulo).HasMaxLength(60).IsRequired();
            entity.Property(p => p.Accion).HasMaxLength(20).IsRequired();

            // Una fila por accion concedida: que exista ES el permiso.
            entity.HasIndex(p => new { p.RolId, p.Submodulo, p.Accion }).IsUnique();

            entity.HasOne(p => p.Rol)
                .WithMany(r => r.Permisos)
                .HasForeignKey(p => p.RolId)
                .OnDelete(DeleteBehavior.Cascade);
        });

        modelBuilder.Entity<UsuarioPermiso>(entity =>
        {
            entity.ToTable("UsuarioPermisos");
            entity.Property(p => p.Submodulo).HasMaxLength(60).IsRequired();
            entity.Property(p => p.Accion).HasMaxLength(20).IsRequired();
            entity.Property(p => p.Motivo).HasMaxLength(300);
            entity.Property(p => p.Alcance).HasConversion<int>();

            // A diferencia de los del rol, aqui NO hay indice unico: la misma
            // persona puede pedir dos veces el mismo permiso de un solo uso, y
            // cada concesion es una fila con su propio rastro.
            entity.HasIndex(p => new { p.UsuarioId, p.Submodulo, p.Accion });

            entity.HasOne(p => p.Usuario)
                .WithMany()
                .HasForeignKey(p => p.UsuarioId)
                .OnDelete(DeleteBehavior.Cascade);

            // SetNull: si el admin que lo aprobo se da de baja, la concesion
            // sigue en pie — quitarsela a alguien por eso seria una sorpresa.
            entity.HasOne<Usuario>()
                .WithMany()
                .HasForeignKey(p => p.OtorgadoPorId)
                .OnDelete(DeleteBehavior.SetNull);
        });

        modelBuilder.Entity<SolicitudPermiso>(entity =>
        {
            entity.ToTable("SolicitudesPermiso");
            entity.Property(s => s.Submodulo).HasMaxLength(60).IsRequired();
            entity.Property(s => s.Accion).HasMaxLength(20).IsRequired();
            entity.Property(s => s.Motivo).HasMaxLength(300);
            entity.Property(s => s.Referencia).HasMaxLength(60);
            entity.Property(s => s.Respuesta).HasMaxLength(300);
            entity.Property(s => s.Estado).HasConversion<int>();

            // La bandeja del admin siempre pregunta lo mismo: que hay pendiente.
            entity.HasIndex(s => new { s.Estado, s.FechaSolicitud });

            entity.HasOne(s => s.Usuario)
                .WithMany()
                .HasForeignKey(s => s.UsuarioId)
                .OnDelete(DeleteBehavior.Cascade);

            entity.HasOne<Usuario>()
                .WithMany()
                .HasForeignKey(s => s.ResueltaPorId)
                .OnDelete(DeleteBehavior.SetNull);
        });

        modelBuilder.Entity<Usuario>(entity =>
        {
            entity.ToTable("Usuarios");
            entity.HasIndex(u => u.Email).IsUnique();
            entity.Property(u => u.Nombre).HasMaxLength(100).IsRequired();
            // Sin IsRequired: el correo es opcional. El indice unico deja pasar varios NULL, asi que
            // varias cuentas sin correo conviven y solo se impide repetir uno que si existe.
            entity.Property(u => u.Email).HasMaxLength(100);

            // Unico y opcional, igual que el correo: varias cuentas sin nombre de usuario conviven.
            entity.Property(u => u.NombreUsuario).HasMaxLength(30);
            entity.HasIndex(u => u.NombreUsuario).IsUnique();
            entity.Property(u => u.PasswordHash).HasMaxLength(256).IsRequired();
            entity.Property(u => u.Dni).HasMaxLength(8);
            entity.Property(u => u.Telefono).HasMaxLength(20);
            entity.Property(u => u.Foto).HasMaxLength(250);

            // Restrict: no se borra un rol que tenga usuarios detras.
            entity.HasOne(u => u.Rol)
                .WithMany(r => r.Usuarios)
                .HasForeignKey(u => u.RolId)
                .OnDelete(DeleteBehavior.Restrict);

            /*
             * Una ficha de empleado, una cuenta como mucho.
             *
             * El indice unico deja pasar varios NULL —la mayoria de cuentas no enlaza ninguna— pero
             * impide que dos usuarios digan ser la misma persona. Restrict: la ficha no se borra
             * mientras una cuenta la use; el servicio lo explica antes de llegar aqui.
             */
            entity.HasIndex(u => u.EmpleadoId).IsUnique();
            entity.HasOne(u => u.Empleado)
                .WithMany()
                .HasForeignKey(u => u.EmpleadoId)
                .OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<UsuarioRuta>(entity =>
        {
            entity.ToTable("UsuarioRutas");
            entity.HasKey(x => new { x.UsuarioId, x.RutaId });

            entity.HasOne(x => x.Usuario).WithMany(u => u.Rutas)
                .HasForeignKey(x => x.UsuarioId).OnDelete(DeleteBehavior.Cascade);
            // Varias cuentas pueden compartir ruta (el titular y su reemplazo). Restrict: una ruta
            // con gente a cargo no se borra; el servicio lo explica antes de llegar aqui.
            entity.HasOne(x => x.Ruta).WithMany()
                .HasForeignKey(x => x.RutaId).OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<UsuarioRol>(entity =>
        {
            entity.ToTable("UsuarioRoles");
            entity.HasKey(x => new { x.UsuarioId, x.RolId });

            entity.HasOne(x => x.Usuario).WithMany(u => u.RolesAdicionales)
                .HasForeignKey(x => x.UsuarioId).OnDelete(DeleteBehavior.Cascade);
            // Restrict: un rol con gente asignada no se borra; el servicio lo explica antes de llegar aqui.
            entity.HasOne(x => x.Rol).WithMany()
                .HasForeignKey(x => x.RolId).OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<Empresa>(entity =>
        {
            entity.ToTable("Empresas");
            entity.HasIndex(e => e.Ruc).IsUnique();
            entity.Property(e => e.RazonSocial).HasMaxLength(200).IsRequired();
            entity.Property(e => e.NombreComercial).HasMaxLength(150).IsRequired();
            entity.Property(e => e.Ruc).HasMaxLength(11).IsRequired();
            entity.Property(e => e.Direccion).HasMaxLength(250);
            entity.Property(e => e.Departamento).HasMaxLength(60);
            entity.Property(e => e.Provincia).HasMaxLength(60);
            entity.Property(e => e.Distrito).HasMaxLength(60);
            entity.Property(e => e.Telefono).HasMaxLength(20);
            entity.Property(e => e.Email).HasMaxLength(100);
            entity.Property(e => e.SitioWeb).HasMaxLength(150);
            entity.Property(e => e.RepresentanteLegal).HasMaxLength(150);
            entity.Property(e => e.Habilitada).HasDefaultValue(true);
            entity.Property(e => e.Ubigeo).HasMaxLength(6);
            entity.Property(e => e.UsuarioSol).HasMaxLength(30);
            entity.Property(e => e.ClaveSol).HasMaxLength(80);
            entity.Property(e => e.ModoPrueba).HasDefaultValue(true);
            entity.Property(e => e.CertificadoTitular).HasMaxLength(250);
            entity.Property(e => e.CertificadoPem).HasColumnType("longtext");
            entity.Property(e => e.WhatsAppPlantilla).HasMaxLength(1000);

            // Solo una empresa puede estar activa, garantizado en base de datos.
            // MySQL no tiene indices parciales, asi que se usa una columna
            // calculada que vale 1 cuando la empresa esta activa y NULL cuando
            // no: un indice unico admite tantos NULL como haga falta, pero un
            // solo 1.
            entity.Property<bool?>("ActivaUnica")
                .HasComputedColumnSql("CASE WHEN `Activa` = 1 THEN 1 END", stored: true);
            entity.HasIndex("ActivaUnica").IsUnique();
        });

        modelBuilder.Entity<Cliente>(entity =>
        {
            entity.ToTable("Clientes");
            entity.HasIndex(c => c.Documento).IsUnique();
            entity.Property(c => c.Documento).HasMaxLength(15).IsRequired();
            entity.Property(c => c.TipoDoc).HasMaxLength(10).IsRequired();
            entity.Property(c => c.Nombre).HasMaxLength(150).IsRequired();
            entity.Property(c => c.NombreAlterno).HasMaxLength(150);
            entity.Property(c => c.Direccion).HasMaxLength(250);
            entity.Property(c => c.Telefono).HasMaxLength(40);
            entity.Property(c => c.Email).HasMaxLength(100);
            entity.Property(c => c.DiaVisita).HasMaxLength(20);

            entity.HasOne(c => c.Mercado).WithMany()
                .HasForeignKey(c => c.MercadoId).OnDelete(DeleteBehavior.Restrict);

            entity.HasOne(c => c.Ruta).WithMany()
                .HasForeignKey(c => c.RutaId).OnDelete(DeleteBehavior.Restrict);

            entity.HasOne(c => c.Distrito).WithMany()
                .HasForeignKey(c => c.DistritoId).OnDelete(DeleteBehavior.Restrict);

            // Restrict como los demas: borrar al usuario dejaria clientes
            // apuntando a alguien que ya no existe. Si se va de la empresa se
            // desactiva, y sus clientes se reasignan a mano.
            entity.HasOne(c => c.Vendedor).WithMany()
                .HasForeignKey(c => c.VendedorId).OnDelete(DeleteBehavior.Restrict);

            // Restrict igual: una lista con clientes colgados no se borra de
            // golpe, se desactiva y se reasigna.
            entity.HasOne(c => c.ListaPrecio).WithMany()
                .HasForeignKey(c => c.ListaPrecioId).OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<Mercado>(entity =>
        {
            entity.ToTable("Mercados");
            entity.HasIndex(m => m.Nombre).IsUnique();
            entity.Property(m => m.Nombre).HasMaxLength(80).IsRequired();
            entity.Property(m => m.Direccion).HasMaxLength(250);
            entity.Property(m => m.Distrito).HasMaxLength(80);
        });

        modelBuilder.Entity<TipoVehiculo>(entity =>
        {
            entity.ToTable("TiposVehiculo");
            entity.HasIndex(t => t.Nombre).IsUnique();
            entity.Property(t => t.Nombre).HasMaxLength(60).IsRequired();
            entity.Property(t => t.Descripcion).HasMaxLength(250);
            entity.Property(t => t.CapacidadKgReferencia).HasPrecision(12, 2);
        });

        modelBuilder.Entity<Vehiculo>(entity =>
        {
            entity.ToTable("Vehiculos");

            // La placa identifica al vehiculo: dos filas con la misma placa son
            // el mismo camion cargado dos veces, y el reparto no sabria cual es.
            entity.HasIndex(v => v.Placa).IsUnique();
            entity.Property(v => v.Placa).HasMaxLength(20).IsRequired();

            entity.Property(v => v.Marca).HasMaxLength(60);
            entity.Property(v => v.Modelo).HasMaxLength(60);
            entity.Property(v => v.Color).HasMaxLength(40);
            entity.Property(v => v.SoatNumero).HasMaxLength(60);
            entity.Property(v => v.Foto).HasMaxLength(250);
            entity.Property(v => v.Observacion).HasMaxLength(300);
            entity.Property(v => v.CapacidadKg).HasPrecision(12, 2);

            // Restrict: no se borra un tipo que tenga vehiculos detras, igual
            // que no se borra un rol con usuarios.
            entity.HasOne(v => v.TipoVehiculo)
                .WithMany(t => t.Vehiculos)
                .HasForeignKey(v => v.TipoVehiculoId)
                .OnDelete(DeleteBehavior.Restrict);

            // SetNull: si el conductor se da de baja, el vehiculo sigue ahi sin
            // conductor habitual — no desaparece con la persona.
            entity.HasOne(v => v.Conductor)
                .WithMany(c => c.Vehiculos)
                .HasForeignKey(v => v.ConductorId)
                .OnDelete(DeleteBehavior.SetNull);
        });

        modelBuilder.Entity<Conductor>(entity =>
        {
            entity.ToTable("Conductores");
            entity.HasIndex(c => c.Documento).IsUnique();
            entity.Property(c => c.Nombre).HasMaxLength(120).IsRequired();
            entity.Property(c => c.Documento).HasMaxLength(20).IsRequired();
            entity.Property(c => c.Telefono).HasMaxLength(30);
            entity.Property(c => c.Direccion).HasMaxLength(250);
            entity.Property(c => c.LicenciaNumero).HasMaxLength(40);
            entity.Property(c => c.LicenciaCategoria).HasMaxLength(20);
            entity.Property(c => c.Foto).HasMaxLength(250);
            entity.Property(c => c.Observacion).HasMaxLength(300);
        });

        modelBuilder.Entity<Ruta>(entity =>
        {
            entity.ToTable("Rutas");
            entity.HasIndex(r => r.Nombre).IsUnique();
            entity.Property(r => r.Nombre).HasMaxLength(80).IsRequired();
        });

        modelBuilder.Entity<Departamento>(entity =>
        {
            entity.ToTable("Departamentos");
            entity.Property(d => d.Codigo).HasMaxLength(2).IsRequired();
            entity.Property(d => d.Nombre).HasMaxLength(80).IsRequired();
        });

        modelBuilder.Entity<Provincia>(entity =>
        {
            entity.ToTable("Provincias");
            entity.Property(p => p.Codigo).HasMaxLength(4).IsRequired();
            entity.Property(p => p.Nombre).HasMaxLength(80).IsRequired();

            entity.HasOne(p => p.Departamento).WithMany()
                .HasForeignKey(p => p.DepartamentoId).OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<Distrito>(entity =>
        {
            entity.ToTable("Distritos");
            entity.Property(d => d.Codigo).HasMaxLength(6).IsRequired();
            entity.Property(d => d.Nombre).HasMaxLength(80).IsRequired();

            entity.HasOne(d => d.Provincia).WithMany()
                .HasForeignKey(d => d.ProvinciaId).OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<Empleado>(entity =>
        {
            entity.ToTable("Empleados");
            entity.HasIndex(e => e.Documento).IsUnique();
            entity.Property(e => e.Documento).HasMaxLength(15).IsRequired();
            entity.Property(e => e.TipoDoc).HasMaxLength(10).IsRequired();
            entity.Property(e => e.Nombres).HasMaxLength(100).IsRequired();
            entity.Property(e => e.Apellidos).HasMaxLength(100).IsRequired();
            entity.Property(e => e.Telefono).HasMaxLength(40);
            entity.Property(e => e.Email).HasMaxLength(100);
            entity.Property(e => e.Direccion).HasMaxLength(250);
            entity.Property(e => e.Cargo).HasMaxLength(80);
            entity.Property(e => e.Area).HasMaxLength(80);
            entity.Property(e => e.Observacion).HasMaxLength(500);
            entity.Property(e => e.SueldoSemanal).HasPrecision(18, 2);

            // Calculada a partir de nombres y apellidos: no es una columna.
            entity.Ignore(e => e.NombreCompleto);
        });

        modelBuilder.Entity<PlanillaSemanal>(entity =>
        {
            entity.ToTable("PlanillasSemanales");
            entity.HasIndex(p => p.Desde);
            entity.Property(p => p.Estado).HasMaxLength(20).IsRequired();

            // Una sola vigente por semana: las anuladas quedan en nulo y el índice único no las cuenta.
            entity.Property(p => p.SemanaVigente)
                .HasComputedColumnSql("CASE WHEN `Estado` <> 'ANULADA' THEN `Desde` END", stored: true);
            entity.HasIndex(p => p.SemanaVigente).IsUnique();

            entity.HasOne(p => p.CuentaFinanciera).WithMany()
                .HasForeignKey(p => p.CuentaFinancieraId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(p => p.Usuario).WithMany()
                .HasForeignKey(p => p.UsuarioId).OnDelete(DeleteBehavior.SetNull);
        });

        modelBuilder.Entity<PlanillaDetalle>(entity =>
        {
            entity.ToTable("PlanillaDetalles");
            entity.Property(d => d.SueldoSemanal).HasPrecision(18, 2);
            entity.Property(d => d.DescuentoInasistencias).HasPrecision(18, 2);
            entity.Property(d => d.ExtraFeriados).HasPrecision(18, 2);
            entity.Property(d => d.Bonos).HasPrecision(18, 2);
            entity.Property(d => d.OtrosDescuentos).HasPrecision(18, 2);
            entity.Property(d => d.DescuentoFaltantes).HasPrecision(18, 2);
            entity.Property(d => d.DescuentoAdelantos).HasPrecision(18, 2);
            entity.Property(d => d.AdelantosSugerido).HasPrecision(18, 2);
            entity.Property(d => d.AdelantosManual).HasPrecision(18, 2);
            entity.Property(d => d.AdelantosSaldo).HasPrecision(18, 2);
            entity.Property(d => d.NotaAjuste).HasMaxLength(250);
            entity.Ignore(d => d.CostoLaboral);
            entity.Ignore(d => d.Neto);

            entity.HasOne(d => d.PlanillaSemanal).WithMany(p => p.Detalle)
                .HasForeignKey(d => d.PlanillaSemanalId).OnDelete(DeleteBehavior.Cascade);
            entity.HasOne(d => d.Empleado).WithMany()
                .HasForeignKey(d => d.EmpleadoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne<MovimientoOperativo>().WithMany()
                .HasForeignKey(d => d.MovimientoOperativoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne<MovimientoCuenta>().WithMany()
                .HasForeignKey(d => d.MovimientoRecuperoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne<MovimientoCuenta>().WithMany()
                .HasForeignKey(d => d.MovimientoAdelantoId).OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<AdelantoEmpleado>(entity =>
        {
            entity.ToTable("AdelantosEmpleado");
            entity.Property(a => a.Monto).HasPrecision(18, 2);
            entity.Property(a => a.CuotaSemanal).HasPrecision(18, 2);
            entity.Property(a => a.MontoDescontado).HasPrecision(18, 2);
            entity.Property(a => a.Estado).HasMaxLength(20).IsRequired();
            entity.Property(a => a.Observacion).HasMaxLength(250);
            entity.Ignore(a => a.Saldo);

            // Lo que se consulta siempre: los pendientes de cada empleado al armar la planilla.
            entity.HasIndex(a => new { a.EmpleadoId, a.Estado });

            entity.HasOne(a => a.Empleado).WithMany()
                .HasForeignKey(a => a.EmpleadoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(a => a.CuentaFinanciera).WithMany()
                .HasForeignKey(a => a.CuentaFinancieraId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne<MovimientoCuenta>().WithMany()
                .HasForeignKey(a => a.MovimientoCuentaId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(a => a.Usuario).WithMany()
                .HasForeignKey(a => a.UsuarioId).OnDelete(DeleteBehavior.SetNull);
        });

        modelBuilder.Entity<PlanillaAdelanto>(entity =>
        {
            entity.ToTable("PlanillaAdelantos");
            entity.Property(p => p.Monto).HasPrecision(18, 2);

            entity.HasOne(p => p.PlanillaDetalle).WithMany(d => d.Adelantos)
                .HasForeignKey(p => p.PlanillaDetalleId).OnDelete(DeleteBehavior.Cascade);
            entity.HasOne(p => p.AdelantoEmpleado).WithMany()
                .HasForeignKey(p => p.AdelantoEmpleadoId).OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<PlanillaDescuento>(entity =>
        {
            entity.ToTable("PlanillaDescuentos");
            entity.Property(d => d.Monto).HasPrecision(18, 2);

            entity.HasOne(d => d.PlanillaDetalle).WithMany(p => p.Descuentos)
                .HasForeignKey(d => d.PlanillaDetalleId).OnDelete(DeleteBehavior.Cascade);
            entity.HasOne(d => d.DescuentoFaltante).WithMany()
                .HasForeignKey(d => d.DescuentoFaltanteId).OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<Asistencia>(entity =>
        {
            entity.ToTable("Asistencias");
            entity.Property(a => a.Estado).HasMaxLength(20).IsRequired();
            entity.Property(a => a.Observacion).HasMaxLength(300);

            // Por empleado y por rango de fechas es como se consulta siempre:
            // la lista y el calendario, los dos.
            entity.HasIndex(a => new { a.EmpleadoId, a.Fecha });

            // Una sola marca vigente por empleado y día: las anuladas quedan en nulo y no cuentan.
            entity.Property(a => a.FechaVigente)
                .HasComputedColumnSql("CASE WHEN `Anulado` = 0 THEN `Fecha` END", stored: true);
            entity.HasIndex(a => new { a.EmpleadoId, a.FechaVigente }).IsUnique();

            entity.HasOne(a => a.Empleado).WithMany()
                .HasForeignKey(a => a.EmpleadoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(a => a.Usuario).WithMany()
                .HasForeignKey(a => a.UsuarioId).OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<Feriado>(entity =>
        {
            entity.ToTable("Feriados");
            entity.HasIndex(f => f.Fecha).IsUnique();
            entity.Property(f => f.Nombre).HasMaxLength(100).IsRequired();
        });

        modelBuilder.Entity<Proveedor>(entity =>
        {
            entity.ToTable("Proveedores");
            entity.HasIndex(p => p.Documento).IsUnique();
            entity.Property(p => p.Documento).HasMaxLength(15).IsRequired();
            entity.Property(p => p.TipoDoc).HasMaxLength(10).IsRequired();
            entity.Property(p => p.Nombre).HasMaxLength(200).IsRequired();
            entity.Property(p => p.NombreComercial).HasMaxLength(150);
            entity.Property(p => p.Direccion).HasMaxLength(250);
            entity.Property(p => p.Departamento).HasMaxLength(80);
            entity.Property(p => p.Provincia).HasMaxLength(80);
            entity.Property(p => p.Distrito).HasMaxLength(80);
            entity.Property(p => p.Telefono).HasMaxLength(40);
            entity.Property(p => p.Telefono2).HasMaxLength(40);
            entity.Property(p => p.Email).HasMaxLength(100);
            entity.Property(p => p.Rubro).HasMaxLength(120);
        });
    }

    /// <summary>
    /// Productos y lo que cuelga de ellos.
    ///
    /// Los decimales van con 18,4: cuatro decimales alcanzan para vender 2.5
    /// kilos y para que el precio por unidad base del saco (195 / 50 = 3.9)
    /// no se redondee de mas.
    /// </summary>
    private static void ConfigurarCatalogo(ModelBuilder modelBuilder)
    {
        modelBuilder.Entity<Categoria>(entity =>
        {
            entity.ToTable("Categorias");
            entity.HasIndex(c => c.Nombre).IsUnique();
            entity.Property(c => c.Nombre).HasMaxLength(80).IsRequired();
            entity.Property(c => c.Descripcion).HasMaxLength(250);
        });

        modelBuilder.Entity<Marca>(entity =>
        {
            entity.ToTable("Marcas");
            entity.HasIndex(m => m.Nombre).IsUnique();
            entity.Property(m => m.Nombre).HasMaxLength(80).IsRequired();
        });

        modelBuilder.Entity<UnidadMedida>(entity =>
        {
            entity.ToTable("UnidadesMedida");
            entity.HasIndex(u => u.Codigo).IsUnique();
            entity.Property(u => u.Codigo).HasMaxLength(10).IsRequired();
            entity.Property(u => u.Nombre).HasMaxLength(60).IsRequired();
            entity.Property(u => u.Tipo).HasMaxLength(10).IsRequired();

            // Unidades base del negocio. Vienen sembradas porque sin ellas no
            // se puede dar de alta ningun producto.
            var creacion = new DateTime(2026, 1, 1, 0, 0, 0, DateTimeKind.Utc);
            entity.HasData(
                Sembrar(1, "UND", "Unidad", TipoUnidad.Conteo, false, creacion),
                Sembrar(2, "KG", "Kilogramo", TipoUnidad.Peso, true, creacion),
                Sembrar(3, "G", "Gramo", TipoUnidad.Peso, true, creacion),
                Sembrar(4, "LT", "Litro", TipoUnidad.Volumen, true, creacion),
                Sembrar(5, "ML", "Mililitro", TipoUnidad.Volumen, false, creacion),
                Sembrar(6, "SAC", "Saco", TipoUnidad.Conteo, false, creacion),
                Sembrar(7, "CJA", "Caja", TipoUnidad.Conteo, false, creacion),
                Sembrar(8, "BOL", "Bolsa", TipoUnidad.Conteo, false, creacion),
                Sembrar(9, "PAQ", "Paquete", TipoUnidad.Conteo, false, creacion),
                Sembrar(10, "DOC", "Docena", TipoUnidad.Conteo, false, creacion));
        });

        modelBuilder.Entity<Producto>(entity =>
        {
            entity.ToTable("Productos");
            entity.HasIndex(p => p.Codigo).IsUnique();
            entity.Property(p => p.Codigo).HasMaxLength(30).IsRequired();
            entity.Property(p => p.Nombre).HasMaxLength(150).IsRequired();
            entity.Property(p => p.Descripcion).HasMaxLength(500);
            entity.Property(p => p.Contenido).HasPrecision(18, 4);
            entity.Property(p => p.StockMinimo).HasPrecision(18, 4);
            entity.Property(p => p.PesoUnidadBase).HasPrecision(18, 4);
            entity.Property(p => p.Foto).HasMaxLength(250);

            // Ocho decimales por lo mismo que el costo: se teclea por presentación y se guarda por
            // unidad base, así que necesita los decimales para que la vuelta cierre.
            entity.Property(p => p.PrecioReferencia).HasPrecision(18, 8);
            entity.Property(p => p.AfectoIgv).HasDefaultValue(false);

            /*
             * Ocho decimales, no cuatro.
             *
             * El costo se teclea por presentación —S/ 289 el saco de 45.6 kg— y se guarda por unidad
             * base: 289 / 45.6 = 6.33771930. Con cuatro decimales quedaba 6.3377, y al reabrir el
             * formulario se multiplicaba de vuelta dando 288.9991 en vez de los 289 que se habían
             * escrito. No es plata que se cobre: es un divisor, y necesita los decimales para que la
             * vuelta cierre.
             */
            entity.Property(p => p.CostoReferencia).HasPrecision(18, 8);

            // Restrict: borrar una categoria o una unidad no puede llevarse
            // productos por delante. El servicio ya avisa antes.
            entity.HasOne(p => p.Categoria)
                .WithMany()
                .HasForeignKey(p => p.CategoriaId)
                .OnDelete(DeleteBehavior.Restrict);

            entity.HasOne(p => p.Marca)
                .WithMany()
                .HasForeignKey(p => p.MarcaId)
                .OnDelete(DeleteBehavior.Restrict);

            entity.HasOne(p => p.UnidadBase)
                .WithMany()
                .HasForeignKey(p => p.UnidadBaseId)
                .OnDelete(DeleteBehavior.Restrict);

            entity.HasOne(p => p.ContenidoUnidad)
                .WithMany()
                .HasForeignKey(p => p.ContenidoUnidadId)
                .OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<ProductoPresentacion>(entity =>
        {
            entity.ToTable("ProductoPresentaciones");
            entity.Property(p => p.Nombre).HasMaxLength(80).IsRequired();
            entity.Property(p => p.Factor).HasPrecision(18, 4);
            entity.Property(p => p.CodigoBarras).HasMaxLength(40);

            // Un producto no repite factor: dos presentaciones de 50 kg serian
            // la misma cosa escrita dos veces.
            entity.HasIndex(p => new { p.ProductoId, p.Factor }).IsUnique();

            // Cascade: las presentaciones no tienen vida propia fuera de su
            // producto.
            entity.HasOne(p => p.Producto)
                .WithMany(pr => pr.Presentaciones)
                .HasForeignKey(p => p.ProductoId)
                .OnDelete(DeleteBehavior.Cascade);

            entity.HasOne(p => p.Unidad)
                .WithMany()
                .HasForeignKey(p => p.UnidadId)
                .OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<ListaPrecio>(entity =>
        {
            entity.ToTable("ListasPrecio");
            entity.HasIndex(l => l.Nombre).IsUnique();
            entity.Property(l => l.Nombre).HasMaxLength(80).IsRequired();
            entity.Property(l => l.Descripcion).HasMaxLength(250);
        });

        modelBuilder.Entity<PrecioProducto>(entity =>
        {
            entity.ToTable("Precios");
            entity.Property(p => p.Precio).HasPrecision(18, 4);
            entity.Property(p => p.CantidadMinima).HasPrecision(18, 4);

            // Una presentacion tiene un solo precio por escalon dentro de una
            // lista.
            entity.HasIndex(p => new { p.ListaPrecioId, p.PresentacionId, p.CantidadMinima })
                .IsUnique();

            entity.HasOne(p => p.ListaPrecio)
                .WithMany(l => l.Precios)
                .HasForeignKey(p => p.ListaPrecioId)
                .OnDelete(DeleteBehavior.Cascade);

            entity.HasOne(p => p.Presentacion)
                .WithMany()
                .HasForeignKey(p => p.PresentacionId)
                .OnDelete(DeleteBehavior.Cascade);
        });
    }

    private static UnidadMedida Sembrar(
        int id, string codigo, string nombre, string tipo, bool fraccionable, DateTime creacion) =>
        new()
        {
            Id = id,
            Codigo = codigo,
            Nombre = nombre,
            Tipo = tipo,
            Fraccionable = fraccionable,
            Activo = true,
            DelSistema = true,
            FechaCreacion = creacion
        };

    /// <summary>
    /// Inventario: almacenes, motivos, documentos, movimientos y capas.
    ///
    /// Los motivos del sistema van sembrados con ids fijos: los usa cada
    /// documento que mueve stock, asi que no se crean ni se borran desde la
    /// pantalla.
    /// </summary>
    private static void ConfigurarInventario(ModelBuilder modelBuilder)
    {
        modelBuilder.Entity<Almacen>(entity =>
        {
            entity.ToTable("Almacenes");
            entity.HasIndex(a => a.Codigo).IsUnique();
            entity.Property(a => a.Codigo).HasMaxLength(15).IsRequired();
            entity.Property(a => a.Nombre).HasMaxLength(80).IsRequired();
            entity.Property(a => a.Direccion).HasMaxLength(250);
            // Los almacenes que ya existían quedan como "Almacén" al agregar la columna.
            entity.Property(a => a.Tipo).HasMaxLength(20).IsRequired().HasDefaultValue(TipoAlmacen.Almacen);
            entity.Property(a => a.Referencia).HasMaxLength(250);
            entity.Property(a => a.Responsable).HasMaxLength(80);
            entity.Property(a => a.Telefono).HasMaxLength(20);
            entity.HasOne(a => a.Distrito).WithMany()
                .HasForeignKey(a => a.DistritoId).OnDelete(DeleteBehavior.SetNull);

            entity.HasData(new Almacen
            {
                Id = 1,
                Codigo = "PRIN",
                Nombre = "Almacén principal",
                EsPrincipal = true,
                Activo = true,
                FechaCreacion = Semilla
            });
        });

        modelBuilder.Entity<UbicacionAlmacen>(entity =>
        {
            entity.ToTable("UbicacionesAlmacen");
            entity.Property(u => u.Tipo).HasMaxLength(20).IsRequired();
            entity.Property(u => u.Codigo).HasMaxLength(20).IsRequired();
            entity.Property(u => u.Nombre).HasMaxLength(80);
            // Un código no se repite entre hermanos (dentro del mismo almacén y del mismo padre).
            entity.HasIndex(u => new { u.AlmacenId, u.PadreId, u.Codigo }).IsUnique();

            entity.HasOne(u => u.Almacen).WithMany()
                .HasForeignKey(u => u.AlmacenId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(u => u.Padre).WithMany()
                .HasForeignKey(u => u.PadreId).OnDelete(DeleteBehavior.Restrict);
            // Si se borra el piso hasta donde llegaba la doble altura, el lugar vuelve a ocupar solo el suyo.
            entity.HasOne(u => u.PlanoHastaPiso).WithMany()
                .HasForeignKey(u => u.PlanoHastaPisoId).OnDelete(DeleteBehavior.SetNull);
        });

        modelBuilder.Entity<ElementoPlano>(entity =>
        {
            entity.ToTable("ElementosPlano");
            entity.Property(e => e.Tipo).HasMaxLength(20).IsRequired();
            entity.Property(e => e.Nombre).HasMaxLength(80).IsRequired();
            entity.HasIndex(e => new { e.AlmacenId, e.PisoId });

            entity.HasOne(e => e.Almacen).WithMany()
                .HasForeignKey(e => e.AlmacenId).OnDelete(DeleteBehavior.Restrict);
            // Al borrar un piso se van con él los pasillos y escaleras de su plano.
            entity.HasOne(e => e.Piso).WithMany()
                .HasForeignKey(e => e.PisoId).OnDelete(DeleteBehavior.Cascade);
            // Si se borra el piso de llegada, la escalera queda en el suyo (no se borra con él).
            entity.HasOne(e => e.HastaPiso).WithMany()
                .HasForeignKey(e => e.HastaPisoId).OnDelete(DeleteBehavior.SetNull);
        });

        modelBuilder.Entity<ProductoUbicacion>(entity =>
        {
            entity.ToTable("ProductosUbicacion");
            entity.HasIndex(p => new { p.UbicacionId, p.ProductoId }).IsUnique();
            entity.HasIndex(p => p.ProductoId);

            entity.HasOne(p => p.Producto).WithMany()
                .HasForeignKey(p => p.ProductoId).OnDelete(DeleteBehavior.Cascade);
            entity.HasOne(p => p.Ubicacion).WithMany()
                .HasForeignKey(p => p.UbicacionId).OnDelete(DeleteBehavior.Cascade);
        });

        modelBuilder.Entity<MotivoMovimiento>(entity =>
        {
            entity.ToTable("MotivosMovimiento");
            entity.HasIndex(m => m.Codigo).IsUnique();
            entity.Property(m => m.Codigo).HasMaxLength(25).IsRequired();
            entity.Property(m => m.Nombre).HasMaxLength(80).IsRequired();
            entity.Property(m => m.Tipo).HasMaxLength(10).IsRequired();

            entity.HasData(
                // Manuales: los unicos elegibles en un ajuste.
                Motivo(Motivos.CargaInicial, "CARGA_INICIAL", "Carga inicial", TipoMovimiento.Entrada, sistema: false),
                Motivo(Motivos.SobranteConteo, "SOBRANTE", "Sobrante de conteo", TipoMovimiento.Entrada, sistema: false),
                Motivo(Motivos.FaltanteConteo, "FALTANTE", "Faltante de conteo", TipoMovimiento.Salida, sistema: false),
                Motivo(Motivos.Merma, "MERMA", "Merma", TipoMovimiento.Salida, sistema: false),
                Motivo(Motivos.Rotura, "ROTURA", "Rotura", TipoMovimiento.Salida, sistema: false),
                Motivo(Motivos.Vencimiento, "VENCIMIENTO", "Vencimiento", TipoMovimiento.Salida, sistema: false),

                // Prestamos: los genera la pantalla de Prestamos, no un ajuste
                // a mano, porque llevan contraparte y estado de devolucion.
                Motivo(Motivos.PrestamoDado, "PRESTAMO_DADO", "Préstamo dado", TipoMovimiento.Salida, sistema: true),
                Motivo(Motivos.DevolucionPrestamoDado, "DEV_PRESTAMO_DADO", "Devolución de préstamo dado", TipoMovimiento.Entrada, sistema: true),
                Motivo(Motivos.PrestamoRecibido, "PRESTAMO_RECIBIDO", "Préstamo recibido", TipoMovimiento.Entrada, sistema: true),
                Motivo(Motivos.DevolucionPrestamoRecibido, "DEV_PRESTAMO_RECIBIDO", "Devolución de préstamo recibido", TipoMovimiento.Salida, sistema: true),

                // Del sistema: los crea un documento, no se eligen a mano.
                Motivo(Motivos.Compra, "COMPRA", "Recepción de compra", TipoMovimiento.Entrada, sistema: true),
                Motivo(Motivos.CompraAnulada, "COMPRA_ANULADA", "Compra anulada", TipoMovimiento.Salida, sistema: true),
                Motivo(Motivos.Venta, "VENTA", "Venta", TipoMovimiento.Salida, sistema: true),
                Motivo(Motivos.VentaAnulada, "VENTA_ANULADA", "Venta anulada", TipoMovimiento.Entrada, sistema: true),
                Motivo(Motivos.DevolucionProveedor, "DEV_PROVEEDOR", "Devolución a proveedor", TipoMovimiento.Salida, sistema: true),
                Motivo(Motivos.TransferenciaSalida, "TRANSF_SALIDA", "Transferencia — salida", TipoMovimiento.Salida, sistema: true),
                Motivo(Motivos.TransferenciaIngreso, "TRANSF_INGRESO", "Transferencia — ingreso", TipoMovimiento.Entrada, sistema: true),
                Motivo(Motivos.DevolucionCliente, "DEV_CLIENTE", "Devolución de cliente", TipoMovimiento.Entrada, sistema: true));
        });

        modelBuilder.Entity<DocumentoInventario>(entity =>
        {
            entity.ToTable("DocumentosInventario");
            entity.HasIndex(d => d.Numero).IsUnique();
            // Los listados filtran por tipo/estado y ordenan por fecha.
            entity.HasIndex(d => new { d.Tipo, d.Fecha });
            entity.HasIndex(d => d.Estado);
            entity.Property(d => d.Numero).HasMaxLength(20).IsRequired();
            entity.Property(d => d.Tipo).HasMaxLength(25).IsRequired();
            entity.Property(d => d.Estado).HasMaxLength(15).IsRequired();
            entity.Property(d => d.Observacion).HasMaxLength(250);

            entity.HasOne(d => d.Almacen).WithMany()
                .HasForeignKey(d => d.AlmacenId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(d => d.AlmacenDestino).WithMany()
                .HasForeignKey(d => d.AlmacenDestinoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(d => d.Motivo).WithMany()
                .HasForeignKey(d => d.MotivoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(d => d.Usuario).WithMany()
                .HasForeignKey(d => d.UsuarioId).OnDelete(DeleteBehavior.SetNull);
            entity.HasOne(d => d.DocumentoAnulado).WithMany()
                .HasForeignKey(d => d.DocumentoAnuladoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(d => d.Compra).WithMany()
                .HasForeignKey(d => d.CompraId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(d => d.NotaVenta).WithMany()
                .HasForeignKey(d => d.NotaVentaId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(d => d.RecojoVenta).WithMany()
                .HasForeignKey(d => d.RecojoVentaId).OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<MovimientoInventario>(entity =>
        {
            entity.ToTable("MovimientosInventario");
            entity.Property(m => m.Tipo).HasMaxLength(10).IsRequired();
            entity.Property(m => m.CantidadPresentacion).HasPrecision(18, 4);
            entity.Property(m => m.Cantidad).HasPrecision(18, 4);
            entity.Property(m => m.CostoUnitario).HasPrecision(18, 4);
            entity.Property(m => m.CostoTotal).HasPrecision(18, 4);

            // El kardex siempre pregunta lo mismo: que paso con este producto
            // en este almacen, ordenado por fecha.
            entity.HasIndex(m => new { m.ProductoId, m.AlmacenId, m.Fecha });
            // El kardex se lee por fecha (lo más reciente primero): sin este
            // índice cada página ordenaba la tabla entera.
            entity.HasIndex(m => m.Fecha);
            // Última entrada/salida de cada producto sin leer todo su historial.
            entity.HasIndex(m => new { m.ProductoId, m.Tipo, m.AlmacenId, m.Fecha });

            entity.HasOne(m => m.Documento).WithMany(d => d.Movimientos)
                .HasForeignKey(m => m.DocumentoId).OnDelete(DeleteBehavior.Cascade);
            entity.HasOne(m => m.Producto).WithMany()
                .HasForeignKey(m => m.ProductoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(m => m.Almacen).WithMany()
                .HasForeignKey(m => m.AlmacenId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(m => m.Motivo).WithMany()
                .HasForeignKey(m => m.MotivoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(m => m.Presentacion).WithMany()
                .HasForeignKey(m => m.PresentacionId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(m => m.CompraDetalle).WithMany()
                .HasForeignKey(m => m.CompraDetalleId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(m => m.NotaVentaDetalle).WithMany()
                .HasForeignKey(m => m.NotaVentaDetalleId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(m => m.RecojoVenta).WithMany()
                .HasForeignKey(m => m.RecojoVentaId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(m => m.PrestamoDetalle).WithMany(d => d.MovimientosDevolucion)
                .HasForeignKey(m => m.PrestamoDetalleId).OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<CapaCosto>(entity =>
        {
            entity.ToTable("CapasCosto");
            entity.Property(c => c.CantidadInicial).HasPrecision(18, 4);
            entity.Property(c => c.CantidadDisponible).HasPrecision(18, 4);
            entity.Property(c => c.CostoUnitario).HasPrecision(18, 4);
            entity.Property(c => c.Lote).HasMaxLength(40);
            entity.Property(c => c.Origen).HasMaxLength(20).IsRequired();

            // Las salidas buscan capas con mercaderia de un producto en un
            // almacen, por fecha.
            entity.HasIndex(c => new { c.ProductoId, c.AlmacenId, c.Fecha });

            // Lotes y vencimientos: encontrar lo que vence pronto, en cualquier
            // producto o almacen, sin recorrer toda la tabla.
            entity.HasIndex(c => c.FechaVencimiento);

            entity.HasOne(c => c.Producto).WithMany()
                .HasForeignKey(c => c.ProductoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(c => c.Almacen).WithMany()
                .HasForeignKey(c => c.AlmacenId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(c => c.Movimiento).WithMany()
                .HasForeignKey(c => c.MovimientoId).OnDelete(DeleteBehavior.Cascade);
        });

        modelBuilder.Entity<ConsumoCapa>(entity =>
        {
            entity.ToTable("ConsumosCapa");
            entity.Property(c => c.Cantidad).HasPrecision(18, 4);
            entity.Property(c => c.CostoUnitario).HasPrecision(18, 4);

            entity.HasOne(c => c.Movimiento).WithMany(m => m.Consumos)
                .HasForeignKey(c => c.MovimientoId).OnDelete(DeleteBehavior.Cascade);
            entity.HasOne(c => c.Capa).WithMany()
                .HasForeignKey(c => c.CapaId).OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<Prestamo>(entity =>
        {
            entity.ToTable("Prestamos");
            entity.HasIndex(p => p.Numero).IsUnique();
            entity.HasIndex(p => p.Fecha);
            entity.HasIndex(p => p.Estado);
            entity.Property(p => p.Numero).HasMaxLength(20).IsRequired();
            entity.Property(p => p.Tipo).HasMaxLength(10).IsRequired();
            entity.Property(p => p.Contraparte).HasMaxLength(150).IsRequired();
            entity.Property(p => p.Estado).HasMaxLength(15).IsRequired();
            entity.Property(p => p.Observacion).HasMaxLength(250);

            entity.HasOne(p => p.Almacen).WithMany()
                .HasForeignKey(p => p.AlmacenId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(p => p.Usuario).WithMany()
                .HasForeignKey(p => p.UsuarioId).OnDelete(DeleteBehavior.SetNull);
        });

        modelBuilder.Entity<PrestamoDetalle>(entity =>
        {
            entity.ToTable("PrestamoDetalle");
            entity.Property(d => d.CantidadPresentacion).HasPrecision(18, 4);
            entity.Property(d => d.Cantidad).HasPrecision(18, 4);
            entity.Property(d => d.CantidadDevuelta).HasPrecision(18, 4);

            entity.HasOne(d => d.Prestamo).WithMany(p => p.Detalle)
                .HasForeignKey(d => d.PrestamoId).OnDelete(DeleteBehavior.Cascade);
            entity.HasOne(d => d.Producto).WithMany()
                .HasForeignKey(d => d.ProductoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(d => d.Presentacion).WithMany()
                .HasForeignKey(d => d.PresentacionId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(d => d.Movimiento).WithMany()
                .HasForeignKey(d => d.MovimientoId).OnDelete(DeleteBehavior.Restrict);
        });
    }

    private static void ConfigurarCompras(ModelBuilder modelBuilder)
    {
        modelBuilder.Entity<OrdenCompra>(entity =>
        {
            entity.ToTable("OrdenesCompra");
            entity.HasIndex(o => o.Numero).IsUnique();
            entity.HasIndex(o => o.Fecha);
            entity.HasIndex(o => o.Estado);
            entity.Property(o => o.Numero).HasMaxLength(20).IsRequired();
            entity.Property(o => o.Estado).HasMaxLength(15).IsRequired();
            entity.Property(o => o.Observacion).HasMaxLength(250);

            entity.HasOne(o => o.Proveedor).WithMany()
                .HasForeignKey(o => o.ProveedorId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(o => o.Usuario).WithMany()
                .HasForeignKey(o => o.UsuarioId).OnDelete(DeleteBehavior.SetNull);
            // Si algún día se borra la solicitud, la orden se queda: solo pierde el enlace.
            entity.HasOne(o => o.SolicitudCompra).WithMany()
                .HasForeignKey(o => o.SolicitudCompraId).OnDelete(DeleteBehavior.SetNull);
        });

        modelBuilder.Entity<SolicitudCompra>(entity =>
        {
            entity.ToTable("SolicitudesCompra");
            entity.HasIndex(s => s.Numero).IsUnique();
            entity.HasIndex(s => s.Fecha);
            entity.HasIndex(s => s.Estado);
            entity.Property(s => s.Numero).HasMaxLength(20).IsRequired();
            entity.Property(s => s.Urgencia).HasMaxLength(10).IsRequired();
            entity.Property(s => s.Estado).HasMaxLength(15).IsRequired();
            entity.Property(s => s.Observacion).HasMaxLength(250);
            entity.Property(s => s.MotivoRechazo).HasMaxLength(250);

            entity.HasOne(s => s.Almacen).WithMany()
                .HasForeignKey(s => s.AlmacenId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(s => s.Usuario).WithMany()
                .HasForeignKey(s => s.UsuarioId).OnDelete(DeleteBehavior.SetNull);
        });

        modelBuilder.Entity<SolicitudCompraDetalle>(entity =>
        {
            entity.ToTable("SolicitudCompraDetalle");
            entity.Property(d => d.CantidadPresentacion).HasPrecision(18, 4);
            entity.Property(d => d.Cantidad).HasPrecision(18, 4);
            entity.Property(d => d.Nota).HasMaxLength(150);

            entity.HasOne(d => d.SolicitudCompra).WithMany(s => s.Detalle)
                .HasForeignKey(d => d.SolicitudCompraId).OnDelete(DeleteBehavior.Cascade);
            entity.HasOne(d => d.Producto).WithMany()
                .HasForeignKey(d => d.ProductoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(d => d.Presentacion).WithMany()
                .HasForeignKey(d => d.PresentacionId).OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<OrdenCompraDetalle>(entity =>
        {
            entity.ToTable("OrdenCompraDetalle");
            entity.Property(d => d.CantidadPresentacion).HasPrecision(18, 4);
            entity.Property(d => d.Cantidad).HasPrecision(18, 4);
            entity.Property(d => d.CostoUnitario).HasPrecision(18, 4);

            entity.HasOne(d => d.OrdenCompra).WithMany(o => o.Detalle)
                .HasForeignKey(d => d.OrdenCompraId).OnDelete(DeleteBehavior.Cascade);
            entity.HasOne(d => d.Producto).WithMany()
                .HasForeignKey(d => d.ProductoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(d => d.Presentacion).WithMany()
                .HasForeignKey(d => d.PresentacionId).OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<Compra>(entity =>
        {
            entity.ToTable("Compras");
            entity.HasIndex(c => c.Numero).IsUnique();
            entity.HasIndex(c => c.Fecha);
            entity.HasIndex(c => c.Estado);
            entity.Property(c => c.Numero).HasMaxLength(20).IsRequired();
            entity.Property(c => c.Estado).HasMaxLength(20).IsRequired();
            entity.Property(c => c.TipoComprobante).HasMaxLength(10).IsRequired();
            entity.Property(c => c.SerieComprobante).HasMaxLength(10);
            entity.Property(c => c.NumeroComprobante).HasMaxLength(20);
            entity.Property(c => c.FormaPago).HasMaxLength(10).IsRequired();
            entity.Property(c => c.Observacion).HasMaxLength(250);

            entity.HasOne(c => c.Proveedor).WithMany()
                .HasForeignKey(c => c.ProveedorId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(c => c.OrdenCompra).WithMany()
                .HasForeignKey(c => c.OrdenCompraId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(c => c.Usuario).WithMany()
                .HasForeignKey(c => c.UsuarioId).OnDelete(DeleteBehavior.SetNull);
        });

        modelBuilder.Entity<CompraDetalle>(entity =>
        {
            entity.ToTable("CompraDetalle");
            entity.Property(d => d.CantidadPresentacion).HasPrecision(18, 4);
            entity.Property(d => d.Cantidad).HasPrecision(18, 4);
            entity.Property(d => d.CostoUnitario).HasPrecision(18, 4);
            entity.Property(d => d.CantidadRecibida).HasPrecision(18, 4);

            entity.HasOne(d => d.Compra).WithMany(c => c.Detalle)
                .HasForeignKey(d => d.CompraId).OnDelete(DeleteBehavior.Cascade);
            entity.HasOne(d => d.Producto).WithMany()
                .HasForeignKey(d => d.ProductoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(d => d.Presentacion).WithMany()
                .HasForeignKey(d => d.PresentacionId).OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<CompraPago>(entity =>
        {
            entity.ToTable("CompraPago");
            entity.Property(p => p.Monto).HasPrecision(18, 4);
            entity.HasIndex(p => new { p.UsuarioId, p.Fecha });

            entity.HasOne(p => p.Compra).WithMany(c => c.Pagos)
                .HasForeignKey(p => p.CompraId).OnDelete(DeleteBehavior.Cascade);
            entity.HasOne(p => p.MetodoPago).WithMany()
                .HasForeignKey(p => p.MetodoPagoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(p => p.Usuario).WithMany()
                .HasForeignKey(p => p.UsuarioId).OnDelete(DeleteBehavior.SetNull);

            entity.HasOne<MovimientoCuenta>().WithMany()
                .HasForeignKey(p => p.MovimientoCuentaId).OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<DevolucionProveedor>(entity =>
        {
            entity.ToTable("DevolucionesProveedor");
            entity.HasIndex(d => d.Numero).IsUnique();
            entity.HasIndex(d => d.Fecha);
            entity.HasIndex(d => d.Estado);
            entity.Property(d => d.Numero).HasMaxLength(20).IsRequired();
            entity.Property(d => d.Estado).HasMaxLength(20).IsRequired();
            entity.Property(d => d.Motivo).HasMaxLength(150).IsRequired();
            entity.Property(d => d.Observacion).HasMaxLength(250);
            entity.Property(d => d.SerieNotaCredito).HasMaxLength(10);
            entity.Property(d => d.NumeroNotaCredito).HasMaxLength(20);
            entity.Property(d => d.MontoDescuento).HasPrecision(18, 2);
            entity.Property(d => d.SaldoFavorGenerado).HasPrecision(18, 2);

            entity.HasOne(d => d.Compra).WithMany()
                .HasForeignKey(d => d.CompraId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(d => d.Proveedor).WithMany()
                .HasForeignKey(d => d.ProveedorId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(d => d.Almacen).WithMany()
                .HasForeignKey(d => d.AlmacenId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(d => d.DocumentoInventario).WithMany()
                .HasForeignKey(d => d.DocumentoInventarioId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(d => d.Usuario).WithMany()
                .HasForeignKey(d => d.UsuarioId).OnDelete(DeleteBehavior.SetNull);
        });

        modelBuilder.Entity<DevolucionProveedorDetalle>(entity =>
        {
            entity.ToTable("DevolucionProveedorDetalles");
            entity.Property(d => d.Cantidad).HasPrecision(18, 4);
            entity.Property(d => d.CostoUnitario).HasPrecision(18, 4);
            entity.Property(d => d.CantidadPresentacionDescontada).HasPrecision(18, 4);
            entity.Property(d => d.Origen).HasMaxLength(20).IsRequired();
            entity.Property(d => d.Resolucion).HasMaxLength(20).IsRequired();

            entity.HasOne(d => d.DevolucionProveedor).WithMany(d => d.Detalle)
                .HasForeignKey(d => d.DevolucionProveedorId).OnDelete(DeleteBehavior.Cascade);
            entity.HasOne(d => d.CompraDetalle).WithMany()
                .HasForeignKey(d => d.CompraDetalleId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(d => d.Producto).WithMany()
                .HasForeignKey(d => d.ProductoId).OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<MovimientoSaldoProveedor>(entity =>
        {
            entity.ToTable("MovimientosSaldoProveedor");
            entity.HasIndex(m => new { m.ProveedorId, m.Fecha });
            entity.Property(m => m.Tipo).HasMaxLength(20).IsRequired();
            entity.Property(m => m.Monto).HasPrecision(18, 2);
            entity.Property(m => m.Observacion).HasMaxLength(250);

            entity.HasOne(m => m.Proveedor).WithMany()
                .HasForeignKey(m => m.ProveedorId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(m => m.DevolucionProveedor).WithMany()
                .HasForeignKey(m => m.DevolucionProveedorId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(m => m.CompraPago).WithMany()
                .HasForeignKey(m => m.CompraPagoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(m => m.MetodoPago).WithMany()
                .HasForeignKey(m => m.MetodoPagoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne<MovimientoCuenta>().WithMany()
                .HasForeignKey(m => m.MovimientoCuentaId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(m => m.Usuario).WithMany()
                .HasForeignKey(m => m.UsuarioId).OnDelete(DeleteBehavior.SetNull);
        });
    }

    private static void ConfigurarVentas(ModelBuilder modelBuilder)
    {
        modelBuilder.Entity<Pedido>(entity =>
        {
            entity.ToTable("Pedidos");
            entity.HasIndex(p => p.Numero).IsUnique();
            entity.HasIndex(p => p.Fecha);
            // La reserva de stock suma pedidos por estado + flag: que no recorra la tabla.
            entity.HasIndex(p => new { p.Estado, p.ReservaStock });
            entity.Property(p => p.Numero).HasMaxLength(20).IsRequired();
            entity.Property(p => p.Estado).HasMaxLength(15).IsRequired();
            entity.Property(p => p.Observacion).HasMaxLength(250);

            entity.HasOne(p => p.Cliente).WithMany()
                .HasForeignKey(p => p.ClienteId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(p => p.ListaPrecio).WithMany()
                .HasForeignKey(p => p.ListaPrecioId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(p => p.Almacen).WithMany()
                .HasForeignKey(p => p.AlmacenId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(p => p.Usuario).WithMany()
                .HasForeignKey(p => p.UsuarioId).OnDelete(DeleteBehavior.SetNull);

            // Único: de una cotización sale un solo pedido. Si dos personas la jalan a la vez, la segunda choca aquí.
            // MySQL admite varios NULL en un índice único, así que los pedidos sin cotización no se estorban.
            entity.HasIndex(p => p.CotizacionId).IsUnique();
            entity.HasOne(p => p.Cotizacion).WithMany()
                .HasForeignKey(p => p.CotizacionId).OnDelete(DeleteBehavior.Restrict);
        });

        // --- Portal de clientes ---
        modelBuilder.Entity<AccesoCliente>(entity =>
        {
            entity.ToTable("AccesosCliente");
            entity.HasIndex(a => a.ClienteId).IsUnique();
            entity.HasIndex(a => a.Usuario).IsUnique();
            entity.HasIndex(a => a.TokenHash);
            entity.Property(a => a.Usuario).HasMaxLength(40);
            entity.Property(a => a.PasswordHash).HasMaxLength(200);
            entity.Property(a => a.TokenHash).HasMaxLength(64);
            entity.Property(a => a.TokenTipo).HasMaxLength(15);

            // Borrar al cliente se lleva su acceso: sin cliente no hay a nombre de quién entrar.
            entity.HasOne(a => a.Cliente).WithMany()
                .HasForeignKey(a => a.ClienteId).OnDelete(DeleteBehavior.Cascade);
            entity.HasOne(a => a.InvitadoPor).WithMany()
                .HasForeignKey(a => a.InvitadoPorId).OnDelete(DeleteBehavior.SetNull);
        });

        modelBuilder.Entity<ClienteFavorito>(entity =>
        {
            entity.ToTable("ClienteFavoritos");
            // Por presentación: marcar el saco no marca la bolsa.
            entity.HasIndex(f => new { f.ClienteId, f.PresentacionId }).IsUnique();
            // Son marcas del cliente, no historial: se van con él, con el producto o con la presentación.
            entity.HasOne(f => f.Cliente).WithMany()
                .HasForeignKey(f => f.ClienteId).OnDelete(DeleteBehavior.Cascade);
            entity.HasOne(f => f.Producto).WithMany()
                .HasForeignKey(f => f.ProductoId).OnDelete(DeleteBehavior.Cascade);
            entity.HasOne(f => f.Presentacion).WithMany()
                .HasForeignKey(f => f.PresentacionId).OnDelete(DeleteBehavior.Cascade);
        });

        modelBuilder.Entity<Cotizacion>(entity =>
        {
            entity.ToTable("Cotizaciones");
            entity.HasIndex(c => c.Numero).IsUnique();
            entity.HasIndex(c => new { c.Estado, c.Fecha });
            entity.Property(c => c.Numero).HasMaxLength(20).IsRequired();
            entity.Property(c => c.Estado).HasMaxLength(15).IsRequired();
            entity.Property(c => c.Nota).HasMaxLength(300);
            entity.Property(c => c.MotivoDescarte).HasMaxLength(250);
            entity.Property(c => c.Total).HasPrecision(18, 2);

            entity.HasOne(c => c.Cliente).WithMany()
                .HasForeignKey(c => c.ClienteId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(c => c.Vendedor).WithMany()
                .HasForeignKey(c => c.VendedorId).OnDelete(DeleteBehavior.SetNull);
            entity.HasOne(c => c.ListaPrecio).WithMany()
                .HasForeignKey(c => c.ListaPrecioId).OnDelete(DeleteBehavior.SetNull);
            entity.HasOne(c => c.CerradaPor).WithMany()
                .HasForeignKey(c => c.CerradaPorId).OnDelete(DeleteBehavior.SetNull);
            entity.HasMany(c => c.Detalle).WithOne(d => d.Cotizacion)
                .HasForeignKey(d => d.CotizacionId).OnDelete(DeleteBehavior.Cascade);
        });

        modelBuilder.Entity<CotizacionDetalle>(entity =>
        {
            entity.ToTable("CotizacionDetalle");
            entity.Property(d => d.Cantidad).HasPrecision(18, 4);
            entity.Property(d => d.PrecioPresentacion).HasPrecision(18, 4);
            entity.Property(d => d.Subtotal).HasPrecision(18, 2);
            entity.HasOne(d => d.Producto).WithMany()
                .HasForeignKey(d => d.ProductoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(d => d.Presentacion).WithMany()
                .HasForeignKey(d => d.PresentacionId).OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<PedidoDetalle>(entity =>
        {
            entity.ToTable("PedidoDetalle");
            entity.Property(d => d.CantidadPresentacion).HasPrecision(18, 4);
            entity.Property(d => d.Cantidad).HasPrecision(18, 4);
            entity.Property(d => d.PrecioUnitario).HasPrecision(18, 4);
            entity.Property(d => d.PrecioPresentacion).HasPrecision(18, 4);

            entity.HasOne(d => d.Pedido).WithMany(p => p.Detalle)
                .HasForeignKey(d => d.PedidoId).OnDelete(DeleteBehavior.Cascade);
            entity.HasOne(d => d.Producto).WithMany()
                .HasForeignKey(d => d.ProductoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(d => d.Presentacion).WithMany()
                .HasForeignKey(d => d.PresentacionId).OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<NotaVenta>(entity =>
        {
            entity.ToTable("NotasVenta");
            entity.HasIndex(n => n.Numero).IsUnique();
            entity.HasIndex(n => n.Fecha);
            entity.HasIndex(n => n.Estado);
            entity.Property(n => n.Numero).HasMaxLength(20).IsRequired();
            entity.Property(n => n.Estado).HasMaxLength(15).IsRequired();
            entity.Property(n => n.FormaPago).HasMaxLength(10).IsRequired();
            entity.Property(n => n.Observacion).HasMaxLength(250);

            entity.HasOne(n => n.Cliente).WithMany()
                .HasForeignKey(n => n.ClienteId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(n => n.Pedido).WithMany(p => p!.Ventas)
                .HasForeignKey(n => n.PedidoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(n => n.Almacen).WithMany()
                .HasForeignKey(n => n.AlmacenId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(n => n.Usuario).WithMany()
                .HasForeignKey(n => n.UsuarioId).OnDelete(DeleteBehavior.SetNull);
        });

        modelBuilder.Entity<NotaVentaDetalle>(entity =>
        {
            entity.ToTable("NotaVentaDetalle");
            entity.Property(d => d.CantidadPresentacion).HasPrecision(18, 4);
            entity.Property(d => d.Cantidad).HasPrecision(18, 4);
            entity.Property(d => d.PrecioUnitario).HasPrecision(18, 4);
            entity.Property(d => d.PrecioPresentacion).HasPrecision(18, 4);

            entity.HasOne(d => d.NotaVenta).WithMany(n => n.Detalle)
                .HasForeignKey(d => d.NotaVentaId).OnDelete(DeleteBehavior.Cascade);
            entity.HasOne(d => d.Producto).WithMany()
                .HasForeignKey(d => d.ProductoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(d => d.Presentacion).WithMany()
                .HasForeignKey(d => d.PresentacionId).OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<PagoVenta>(entity =>
        {
            entity.ToTable("PagoVenta");
            entity.Property(p => p.Monto).HasPrecision(18, 4);
            entity.HasIndex(p => new { p.UsuarioId, p.Fecha });

            entity.HasOne(p => p.NotaVenta).WithMany(n => n.Pagos)
                .HasForeignKey(p => p.NotaVentaId).OnDelete(DeleteBehavior.Cascade);
            entity.HasOne(p => p.MetodoPago).WithMany()
                .HasForeignKey(p => p.MetodoPagoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(p => p.Usuario).WithMany()
                .HasForeignKey(p => p.UsuarioId).OnDelete(DeleteBehavior.SetNull);

            entity.HasOne<MovimientoCuenta>().WithMany()
                .HasForeignKey(p => p.MovimientoCuentaId).OnDelete(DeleteBehavior.Restrict);

            entity.Property(p => p.NumeroOperacion).HasMaxLength(30);
            entity.Property(p => p.EstadoVerificacion).HasMaxLength(20);
            entity.Property(p => p.ObservacionVerificacion).HasMaxLength(250);
            // Para no cobrar dos veces la misma operación, y para la bandeja de verificación.
            entity.HasIndex(p => p.NumeroOperacion);
            entity.HasIndex(p => new { p.EstadoVerificacion, p.Fecha });

            entity.HasOne(p => p.VerificadoPor).WithMany()
                .HasForeignKey(p => p.VerificadoPorId).OnDelete(DeleteBehavior.SetNull);
        });

        modelBuilder.Entity<RecojoVenta>(entity =>
        {
            entity.ToTable("RecojosVenta");
            entity.HasIndex(r => r.Fecha);
            entity.HasIndex(r => r.Estado);
            entity.Property(r => r.Estado).HasMaxLength(15).IsRequired();
            entity.Property(r => r.CantidadPresentacion).HasPrecision(18, 4);
            entity.Property(r => r.Cantidad).HasPrecision(18, 4);
            entity.Property(r => r.PrecioUnitario).HasPrecision(18, 4);
            entity.Property(r => r.Importe).HasPrecision(18, 4);
            entity.Property(r => r.Observacion).HasMaxLength(250);

            entity.HasOne(r => r.NotaVenta).WithMany(n => n.Recojos)
                .HasForeignKey(r => r.NotaVentaId).OnDelete(DeleteBehavior.Cascade);
            entity.HasOne(r => r.Producto).WithMany()
                .HasForeignKey(r => r.ProductoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(r => r.Presentacion).WithMany()
                .HasForeignKey(r => r.PresentacionId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(r => r.Almacen).WithMany()
                .HasForeignKey(r => r.AlmacenId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(r => r.Motivo).WithMany()
                .HasForeignKey(r => r.MotivoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(r => r.Usuario).WithMany()
                .HasForeignKey(r => r.UsuarioId).OnDelete(DeleteBehavior.SetNull);
            entity.HasOne(r => r.VerificadoPor).WithMany()
                .HasForeignKey(r => r.VerificadoPorId).OnDelete(DeleteBehavior.SetNull);
        });
    }

    private static void ConfigurarNovedades(ModelBuilder modelBuilder)
    {
        modelBuilder.Entity<MotivoNovedad>(entity =>
        {
            entity.ToTable("MotivosNovedad");
            entity.HasIndex(m => m.Nombre).IsUnique();
            entity.Property(m => m.Nombre).HasMaxLength(60).IsRequired();
            entity.Property(m => m.Descripcion).HasMaxLength(250);

            // Sin datos sembrados: los motivos los pone el dueño, cada
            // negocio pierde entregas por razones distintas.
        });

        modelBuilder.Entity<ResultadoRevision>(entity =>
        {
            entity.ToTable("ResultadosRevision");
            entity.HasIndex(r => r.Nombre).IsUnique();
            entity.Property(r => r.Nombre).HasMaxLength(60).IsRequired();
            entity.Property(r => r.Descripcion).HasMaxLength(250);

            // Los dos que había antes del catálogo: las revisiones ya hechas
            // se enlazan a ellos. Los demás los crea el dueño.
            entity.HasData(
                new ResultadoRevision
                {
                    Id = ResultadoRevision.VolvioCompleta,
                    Nombre = "Volvió completa",
                    Descripcion = "Está de vuelta en el almacén",
                    VolvioTodo = true,
                    Activo = true,
                    FechaCreacion = new DateTime(2026, 1, 1, 0, 0, 0, DateTimeKind.Utc),
                },
                new ResultadoRevision
                {
                    Id = ResultadoRevision.FaltoAlgo,
                    Nombre = "Faltó algo",
                    Descripcion = "No volvió todo lo que no se entregó",
                    VolvioTodo = false,
                    Activo = true,
                    FechaCreacion = new DateTime(2026, 1, 1, 0, 0, 0, DateTimeKind.Utc),
                });
        });

        modelBuilder.Entity<NovedadEntrega>(entity =>
        {
            entity.ToTable("NovedadesEntrega");
            entity.Property(n => n.Tipo).HasMaxLength(10).IsRequired();
            entity.Property(n => n.Estado).HasMaxLength(15).IsRequired();
            entity.Property(n => n.Observacion).HasMaxLength(250);
            entity.Property(n => n.ObservacionVerificacion).HasMaxLength(250);
            entity.Property(n => n.CantidadPedida).HasPrecision(18, 4);
            entity.Property(n => n.CantidadEntregada).HasPrecision(18, 4);
            entity.Property(n => n.CantidadRegresada).HasPrecision(18, 4);
            entity.Property(n => n.Importe).HasPrecision(18, 2);
            entity.Ignore(n => n.CantidadNoEntregada);

            // Lo que la pantalla de revision pide: lo pendiente de un camion.
            entity.HasIndex(n => new { n.DespachoId, n.Estado });
            entity.HasIndex(n => new { n.PedidoId, n.Tipo });

            entity.HasOne(n => n.Pedido).WithMany()
                .HasForeignKey(n => n.PedidoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(n => n.NotaVenta).WithMany()
                .HasForeignKey(n => n.NotaVentaId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(n => n.Despacho).WithMany()
                .HasForeignKey(n => n.DespachoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(n => n.Producto).WithMany()
                .HasForeignKey(n => n.ProductoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(n => n.Presentacion).WithMany()
                .HasForeignKey(n => n.PresentacionId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(n => n.Motivo).WithMany()
                .HasForeignKey(n => n.MotivoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(n => n.ResultadoRevision).WithMany()
                .HasForeignKey(n => n.ResultadoRevisionId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(n => n.Usuario).WithMany()
                .HasForeignKey(n => n.UsuarioId).OnDelete(DeleteBehavior.SetNull);
            entity.HasOne(n => n.VerificadoPor).WithMany()
                .HasForeignKey(n => n.VerificadoPorId).OnDelete(DeleteBehavior.SetNull);
        });
    }

    private static void ConfigurarFinanzas(ModelBuilder modelBuilder)
    {
        modelBuilder.Entity<Banco>(entity =>
        {
            entity.ToTable("Bancos");
            entity.HasIndex(b => b.Nombre).IsUnique();
            entity.Property(b => b.Nombre).HasMaxLength(60).IsRequired();
        });

        modelBuilder.Entity<MetodoPago>(entity =>
        {
            entity.ToTable("MetodosPago");
            entity.HasIndex(m => m.Nombre).IsUnique();
            entity.Property(m => m.Nombre).HasMaxLength(60).IsRequired();
            entity.Property(m => m.Tipo).HasMaxLength(20).IsRequired();
            entity.Property(m => m.Numero).HasMaxLength(20);

            entity.HasOne(m => m.CuentaFinanciera).WithMany()
                .HasForeignKey(m => m.CuentaFinancieraId).OnDelete(DeleteBehavior.Restrict);

            // Único dato universal: el efectivo no se enlaza a ninguna cuenta
            // (se resuelve segun quien cobra). Billetera digital y
            // transferencia se enlazan a una cuenta real desde Finanzas.
            entity.HasData(
                new MetodoPago { Id = 1, Nombre = "Efectivo", Tipo = TipoMetodoPago.Efectivo, Activo = true }
            );
        });

        modelBuilder.Entity<CuentaFinanciera>(entity =>
        {
            entity.ToTable("CuentasFinancieras");
            entity.HasIndex(c => c.Nombre).IsUnique();
            entity.Property(c => c.Nombre).HasMaxLength(100).IsRequired();
            entity.Property(c => c.Naturaleza).HasMaxLength(20).IsRequired();
            entity.Property(c => c.NumeroCuenta).HasMaxLength(30);
            entity.Property(c => c.Cci).HasMaxLength(30);
            entity.Property(c => c.Titular).HasMaxLength(120);
            entity.Property(c => c.SaldoActual).HasPrecision(18, 4);

            entity.HasOne(c => c.UsuarioResponsable).WithMany()
                .HasForeignKey(c => c.UsuarioResponsableId).OnDelete(DeleteBehavior.Restrict);

            entity.HasOne(c => c.Banco).WithMany()
                .HasForeignKey(c => c.BancoId).OnDelete(DeleteBehavior.Restrict);

            // La Bóveda: la caja de la empresa, sin responsable. Adonde va el
            // efectivo de los cierres. Antes se llamaba "Caja General".
            entity.HasData(
                new CuentaFinanciera
                {
                    Id = 1,
                    Nombre = CuentaFinanciera.NombreBoveda,
                    Naturaleza = NaturalezaCuenta.Caja,
                    SaldoActual = 0,
                    Activo = true,
                    FechaCreacion = new DateTime(2026, 1, 1, 0, 0, 0, DateTimeKind.Utc),
                });
        });

        modelBuilder.Entity<MovimientoCuenta>(entity =>
        {
            entity.ToTable("MovimientosCuenta");
            entity.Property(m => m.Tipo).HasMaxLength(20).IsRequired();
            entity.Property(m => m.Monto).HasPrecision(18, 4);
            entity.Property(m => m.SaldoResultante).HasPrecision(18, 4);
            entity.Property(m => m.DocumentoOrigen).HasMaxLength(30).IsRequired();
            entity.Property(m => m.Observacion).HasMaxLength(250);

            entity.HasIndex(m => new { m.CuentaFinancieraId, m.Fecha });

            entity.HasOne(m => m.CuentaFinanciera).WithMany()
                .HasForeignKey(m => m.CuentaFinancieraId).OnDelete(DeleteBehavior.Restrict);

            entity.HasOne(m => m.Usuario).WithMany()
                .HasForeignKey(m => m.UsuarioId).OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<ConciliacionBancaria>(entity =>
        {
            entity.ToTable("ConciliacionesBancarias");
            entity.Property(c => c.SaldoExtracto).HasPrecision(18, 4);
            entity.Property(c => c.SaldoContable).HasPrecision(18, 4);
            entity.Property(c => c.Observacion).HasMaxLength(250);
            entity.Property(c => c.Estado).HasMaxLength(20).IsRequired();
            entity.Ignore(c => c.Diferencia);

            entity.HasOne(c => c.CuentaFinanciera).WithMany()
                .HasForeignKey(c => c.CuentaFinancieraId).OnDelete(DeleteBehavior.Restrict);

            entity.HasOne(c => c.Usuario).WithMany()
                .HasForeignKey(c => c.UsuarioId).OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<GastoRecurrente>(entity =>
        {
            entity.ToTable("GastosRecurrentes");
            entity.Property(g => g.Nombre).HasMaxLength(100).IsRequired();
            entity.Property(g => g.MontoEstimado).HasPrecision(18, 4);

            entity.HasOne(g => g.MotivoGasto).WithMany()
                .HasForeignKey(g => g.MotivoGastoId).OnDelete(DeleteBehavior.Restrict);

            entity.HasOne(g => g.CuentaFinancieraSugerida).WithMany()
                .HasForeignKey(g => g.CuentaFinancieraSugeridaId).OnDelete(DeleteBehavior.SetNull);
        });

        modelBuilder.Entity<MovimientoOperativo>(entity =>
        {
            entity.ToTable("MovimientosOperativos");
            entity.Property(m => m.Tipo).HasMaxLength(20).IsRequired();
            entity.Property(m => m.Monto).HasPrecision(18, 4);
            entity.Property(m => m.Descripcion).HasMaxLength(250);

            entity.HasOne(m => m.CuentaFinanciera).WithMany()
                .HasForeignKey(m => m.CuentaFinancieraId).OnDelete(DeleteBehavior.Restrict);

            entity.HasOne(m => m.MotivoGasto).WithMany()
                .HasForeignKey(m => m.MotivoGastoId).OnDelete(DeleteBehavior.Restrict);

            entity.HasOne(m => m.GastoRecurrente).WithMany()
                .HasForeignKey(m => m.GastoRecurrenteId).OnDelete(DeleteBehavior.Restrict);

            entity.HasOne(m => m.Usuario).WithMany()
                .HasForeignKey(m => m.UsuarioId).OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<MotivoGasto>(entity =>
        {
            entity.ToTable("MotivosGasto");
            entity.HasIndex(m => m.Nombre).IsUnique();
            entity.Property(m => m.Nombre).HasMaxLength(60).IsRequired();
            entity.Property(m => m.Descripcion).HasMaxLength(250);
            entity.Property(m => m.Tipo).HasMaxLength(20).IsRequired();
            entity.Property(m => m.Origen).HasMaxLength(20).IsRequired();

            // Los de siempre vienen sembrados: los gastos de ruta de cualquier
            // distribuidora, los gastos fijos del negocio, y lo no operativo
            // (aportes, retiros, activos) para no mezclarlo con la ganancia.
            var sembrado = new DateTime(2026, 1, 1, 0, 0, 0, DateTimeKind.Utc);
            const string egreso = TipoMovimientoOperativo.Egreso;
            const string ingreso = TipoMovimientoOperativo.Ingreso;
            const string operativo = OrigenMovimiento.Operativo;
            const string noOperativo = OrigenMovimiento.NoOperativo;

            entity.HasData(
                new MotivoGasto { Id = 1, Nombre = "Pasaje", Tipo = egreso, Origen = operativo, Activo = true, FechaCreacion = sembrado },
                new MotivoGasto { Id = 2, Nombre = "Combustible", Tipo = egreso, Origen = operativo, Activo = true, FechaCreacion = sembrado },
                new MotivoGasto { Id = 3, Nombre = "Menú", Tipo = egreso, Origen = operativo, Activo = true, FechaCreacion = sembrado },
                new MotivoGasto { Id = 4, Nombre = "Peaje", Tipo = egreso, Origen = operativo, Activo = true, FechaCreacion = sembrado },
                new MotivoGasto { Id = 5, Nombre = "Otro", Descripcion = "Cualquier gasto que no encaje en los demás. Conviene detallarlo.", Tipo = egreso, Origen = operativo, Activo = true, FechaCreacion = sembrado },
                new MotivoGasto { Id = 6, Nombre = "Planilla", Descripcion = "Se registra sola al pagar la planilla semanal.", Tipo = egreso, Origen = operativo, EsSistema = true, Activo = true, FechaCreacion = sembrado },
                new MotivoGasto { Id = 7, Nombre = "Alquiler y servicios", Descripcion = "Alquiler del local o almacén, luz, agua, internet.", Tipo = egreso, Origen = operativo, Activo = true, FechaCreacion = sembrado },
                new MotivoGasto { Id = 8, Nombre = "Mantenimiento de vehículos", Tipo = egreso, Origen = operativo, Activo = true, FechaCreacion = sembrado },
                new MotivoGasto { Id = 9, Nombre = "Impuestos (SUNAT)", Tipo = egreso, Origen = operativo, Activo = true, FechaCreacion = sembrado },
                new MotivoGasto { Id = 10, Nombre = "Marketing y publicidad", Tipo = egreso, Origen = operativo, Activo = true, FechaCreacion = sembrado },
                new MotivoGasto { Id = 11, Nombre = "Otros ingresos del negocio", Descripcion = "Lo que entra por el negocio sin ser una venta registrada.", Tipo = ingreso, Origen = operativo, Activo = true, FechaCreacion = sembrado },
                new MotivoGasto { Id = 12, Nombre = "Aporte de capital", Descripcion = "Plata que pone el dueño o un socio.", Tipo = ingreso, Origen = noOperativo, Activo = true, FechaCreacion = sembrado },
                new MotivoGasto { Id = 13, Nombre = "Venta de activo", Descripcion = "Venta de un vehículo, equipo o mueble del negocio.", Tipo = ingreso, Origen = noOperativo, Activo = true, FechaCreacion = sembrado },
                new MotivoGasto { Id = 14, Nombre = "Retiro del dueño", Tipo = egreso, Origen = noOperativo, Activo = true, FechaCreacion = sembrado },
                new MotivoGasto { Id = 15, Nombre = "Compra de activo", Descripcion = "Vehículo, equipo o mueble: no es gasto del mes, es inversión.", Tipo = egreso, Origen = noOperativo, Activo = true, FechaCreacion = sembrado },

                // Las del sistema: lo que se registra solo en otros módulos.
                new MotivoGasto { Id = CategoriaSistema.Ventas, Nombre = "Ventas", Descripcion = "Lo cobrado de las notas de venta.", Tipo = ingreso, Origen = operativo, EsSistema = true, Activo = true, FechaCreacion = sembrado },
                new MotivoGasto { Id = CategoriaSistema.SobranteCaja, Nombre = "Sobrante de caja", Descripcion = "Lo que sobra al cerrar una caja.", Tipo = ingreso, Origen = operativo, EsSistema = true, Activo = true, FechaCreacion = sembrado },
                new MotivoGasto { Id = CategoriaSistema.RecuperoFaltante, Nombre = "Recupero de faltante", Descripcion = "Faltante de caja descontado al trabajador en su planilla.", Tipo = ingreso, Origen = operativo, EsSistema = true, Activo = true, FechaCreacion = sembrado },
                new MotivoGasto { Id = CategoriaSistema.PrestamoRecibido, Nombre = "Préstamo recibido", Descripcion = "Se registra en Préstamos recibidos.", Tipo = ingreso, Origen = noOperativo, EsSistema = true, Activo = true, FechaCreacion = sembrado },
                new MotivoGasto { Id = CategoriaSistema.CompraMercaderia, Nombre = "Compra de mercadería", Descripcion = "Lo pagado a proveedores por las compras.", Tipo = egreso, Origen = operativo, EsSistema = true, Activo = true, FechaCreacion = sembrado },
                new MotivoGasto { Id = CategoriaSistema.FaltanteCaja, Nombre = "Faltante de caja", Descripcion = "Lo que falta al cerrar una caja.", Tipo = egreso, Origen = operativo, EsSistema = true, Activo = true, FechaCreacion = sembrado },
                new MotivoGasto { Id = CategoriaSistema.PagoPrestamo, Nombre = "Pago de préstamo", Descripcion = "Se registra en Préstamos recibidos.", Tipo = egreso, Origen = noOperativo, EsSistema = true, Activo = true, FechaCreacion = sembrado });
        });

        modelBuilder.Entity<CierreCaja>(entity =>
        {
            entity.ToTable("CierresCaja");
            entity.HasIndex(c => new { c.CuentaFinancieraId, c.Fecha });
            entity.Property(c => c.SaldoSistema).HasPrecision(18, 4);
            entity.Property(c => c.Billetes).HasPrecision(18, 4);
            entity.Property(c => c.Monedas).HasPrecision(18, 4);
            entity.Property(c => c.Observacion).HasMaxLength(250);
            entity.Ignore(c => c.Contado);
            entity.Ignore(c => c.Diferencia);

            entity.HasOne(c => c.CuentaFinanciera).WithMany()
                .HasForeignKey(c => c.CuentaFinancieraId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(c => c.CuentaDestino).WithMany()
                .HasForeignKey(c => c.CuentaDestinoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(c => c.Usuario).WithMany()
                .HasForeignKey(c => c.UsuarioId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne<MovimientoCuenta>().WithMany()
                .HasForeignKey(c => c.MovimientoSalidaId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne<MovimientoCuenta>().WithMany()
                .HasForeignKey(c => c.MovimientoEntradaId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne<MovimientoCuenta>().WithMany()
                .HasForeignKey(c => c.MovimientoAjusteId).OnDelete(DeleteBehavior.Restrict);
        });

        modelBuilder.Entity<Financiamiento>(entity =>
        {
            entity.ToTable("Financiamientos");
            entity.Property(f => f.Acreedor).HasMaxLength(120).IsRequired();
            entity.Property(f => f.Descripcion).HasMaxLength(250);
            entity.Property(f => f.MontoRecibido).HasPrecision(18, 2);
            entity.Property(f => f.TotalADevolver).HasPrecision(18, 2);
            entity.Property(f => f.Estado).HasMaxLength(20).IsRequired();
            entity.Ignore(f => f.Pagado);
            entity.Ignore(f => f.Saldo);

            entity.HasOne(f => f.CuentaFinanciera).WithMany()
                .HasForeignKey(f => f.CuentaFinancieraId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne<MovimientoCuenta>().WithMany()
                .HasForeignKey(f => f.MovimientoCuentaId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(f => f.Usuario).WithMany()
                .HasForeignKey(f => f.UsuarioId).OnDelete(DeleteBehavior.SetNull);
        });

        modelBuilder.Entity<PagoFinanciamiento>(entity =>
        {
            entity.ToTable("PagosFinanciamiento");
            entity.Property(p => p.Monto).HasPrecision(18, 2);
            entity.Property(p => p.Observacion).HasMaxLength(250);

            entity.HasOne(p => p.Financiamiento).WithMany(f => f.Pagos)
                .HasForeignKey(p => p.FinanciamientoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(p => p.CuentaFinanciera).WithMany()
                .HasForeignKey(p => p.CuentaFinancieraId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne<MovimientoCuenta>().WithMany()
                .HasForeignKey(p => p.MovimientoCuentaId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(p => p.Usuario).WithMany()
                .HasForeignKey(p => p.UsuarioId).OnDelete(DeleteBehavior.SetNull);
        });

        modelBuilder.Entity<CierreCajaDenominacion>(entity =>
        {
            entity.ToTable("CierreCajaDenominaciones");
            entity.Property(d => d.Valor).HasPrecision(10, 2);
            entity.Ignore(d => d.EsBillete);
            entity.HasOne(d => d.CierreCaja).WithMany(c => c.Denominaciones)
                .HasForeignKey(d => d.CierreCajaId).OnDelete(DeleteBehavior.Cascade);
        });

        modelBuilder.Entity<DescuentoFaltante>(entity =>
        {
            entity.ToTable("DescuentosFaltante");
            entity.HasIndex(d => d.CierreCajaId).IsUnique();
            entity.HasIndex(d => new { d.UsuarioId, d.Estado });
            entity.Property(d => d.Monto).HasPrecision(18, 2);
            entity.Property(d => d.MontoAplicado).HasPrecision(18, 2);
            entity.Property(d => d.Estado).HasMaxLength(20).IsRequired();
            entity.Ignore(d => d.Saldo);

            entity.HasOne(d => d.CierreCaja).WithOne(c => c.Descuento)
                .HasForeignKey<DescuentoFaltante>(d => d.CierreCajaId).OnDelete(DeleteBehavior.Restrict);
            entity.HasIndex(d => d.PagoVentaId).IsUnique();
            entity.HasOne(d => d.PagoVenta).WithMany()
                .HasForeignKey(d => d.PagoVentaId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(d => d.Usuario).WithMany()
                .HasForeignKey(d => d.UsuarioId).OnDelete(DeleteBehavior.Restrict);
        });
    }

    private static void ConfigurarDeudasAnteriores(ModelBuilder modelBuilder)
    {
        modelBuilder.Entity<DeudaAnterior>(entity =>
        {
            entity.ToTable("DeudasAnteriores");
            entity.Property(d => d.Tipo).HasMaxLength(10).IsRequired();
            entity.Property(d => d.Documento).HasMaxLength(40).IsRequired();
            entity.Property(d => d.Nombre).HasMaxLength(200).IsRequired();
            entity.Property(d => d.Total).HasPrecision(18, 2);
            entity.Property(d => d.Pagado).HasPrecision(18, 2);
            entity.Ignore(d => d.Saldo);
            // Importar dos veces el mismo respaldo no duplica nada.
            entity.HasIndex(d => new { d.Tipo, d.OrigenId }).IsUnique();
            entity.HasIndex(d => new { d.Tipo, d.Fecha });
            entity.HasOne(d => d.Ruta).WithMany()
                .HasForeignKey(d => d.RutaId).OnDelete(DeleteBehavior.SetNull);
        });

        modelBuilder.Entity<DeudaAnteriorDetalle>(entity =>
        {
            entity.ToTable("DeudaAnteriorDetalle");
            entity.Property(d => d.Producto).HasMaxLength(250).IsRequired();
            entity.Property(d => d.Unidad).HasMaxLength(60);
            entity.Property(d => d.Cantidad).HasPrecision(18, 4);
            entity.Property(d => d.Precio).HasPrecision(18, 4);
            entity.Property(d => d.Subtotal).HasPrecision(18, 2);
            entity.HasOne(d => d.DeudaAnterior).WithMany(d => d.Detalle)
                .HasForeignKey(d => d.DeudaAnteriorId).OnDelete(DeleteBehavior.Cascade);
        });

        modelBuilder.Entity<DeudaAnteriorPago>(entity =>
        {
            entity.ToTable("DeudaAnteriorPagos");
            entity.Property(p => p.Monto).HasPrecision(18, 2);
            entity.Property(p => p.Metodo).HasMaxLength(100).IsRequired();
            entity.Property(p => p.Nota).HasMaxLength(250);
            entity.HasOne(p => p.DeudaAnterior).WithMany(d => d.Pagos)
                .HasForeignKey(p => p.DeudaAnteriorId).OnDelete(DeleteBehavior.Cascade);
            entity.HasOne(p => p.MetodoPago).WithMany()
                .HasForeignKey(p => p.MetodoPagoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(p => p.Usuario).WithMany()
                .HasForeignKey(p => p.UsuarioId).OnDelete(DeleteBehavior.SetNull);
        });
    }

    private static void ConfigurarAuditoria(ModelBuilder modelBuilder)
    {
        modelBuilder.Entity<RegistroAuditoria>(entity =>
        {
            entity.ToTable("Auditoria");
            entity.HasIndex(r => r.Fecha);
            entity.HasIndex(r => new { r.Entidad, r.EntidadId });
            entity.Property(r => r.Entidad).HasMaxLength(80).IsRequired();
            entity.Property(r => r.EntidadId).HasMaxLength(80).IsRequired();
            entity.Property(r => r.Accion).HasMaxLength(15).IsRequired();
            entity.Property(r => r.ValoresAnteriores).HasColumnType("longtext");
            entity.Property(r => r.ValoresNuevos).HasColumnType("longtext");

            // Si se borra el usuario, la bitácora queda: solo pierde el vínculo.
            entity.HasOne(r => r.Usuario).WithMany()
                .HasForeignKey(r => r.UsuarioId).OnDelete(DeleteBehavior.SetNull);
        });
    }

    /// <summary>
    /// Categorías de cliente. Nacen con los seis tramos de siempre (Socio a Inactivo) y el ciclo
    /// trimestral; desde la pantalla de Categorización se renombran, se les cambia el monto y se
    /// elige el ciclo.
    /// </summary>
    /// <summary>Series y comprobantes electrónicos: lo que se emite a SUNAT y lo que respondió.</summary>
    private static void ConfigurarComprobantes(ModelBuilder modelBuilder)
    {
        modelBuilder.Entity<SerieCpe>(entity =>
        {
            entity.ToTable("SeriesCpe");
            entity.Property(s => s.Tipo).HasMaxLength(2).IsRequired();
            entity.Property(s => s.Serie).HasMaxLength(4).IsRequired();
            entity.Property(s => s.AplicaA).HasMaxLength(2);
            // El comprobante guarda serie y número sin la empresa, así que una serie no se repite en todo el sistema.
            entity.HasIndex(s => s.Serie).IsUnique();

            // Las series se crean desde la empresa (o con "series estándar"); ya no nacen sembradas.
            entity.HasOne(s => s.Empresa).WithMany()
                .HasForeignKey(s => s.EmpresaId).OnDelete(DeleteBehavior.Cascade);
        });

        modelBuilder.Entity<ComprobanteElectronico>(entity =>
        {
            entity.ToTable("ComprobantesElectronicos");
            entity.Ignore(c => c.NumeroCompleto);

            entity.Property(c => c.Tipo).HasMaxLength(2).IsRequired();
            entity.Property(c => c.Serie).HasMaxLength(4).IsRequired();
            entity.Property(c => c.ClienteTipoDoc).HasMaxLength(1).IsRequired();
            entity.Property(c => c.ClienteDocumento).HasMaxLength(20).IsRequired();
            entity.Property(c => c.ClienteNombre).HasMaxLength(250).IsRequired();
            entity.Property(c => c.ClienteDireccion).HasMaxLength(250);
            entity.Property(c => c.Moneda).HasMaxLength(3).IsRequired();
            entity.Property(c => c.OpGravada).HasPrecision(18, 2);
            entity.Property(c => c.OpExonerada).HasPrecision(18, 2);
            entity.Property(c => c.Igv).HasPrecision(18, 2);
            entity.Property(c => c.Total).HasPrecision(18, 2);
            entity.Property(c => c.CodMotivo).HasMaxLength(2);
            entity.Property(c => c.DesMotivo).HasMaxLength(250);
            entity.Property(c => c.Estado).HasMaxLength(12).IsRequired();
            entity.Property(c => c.CodigoSunat).HasMaxLength(10);
            entity.Property(c => c.MensajeSunat).HasMaxLength(500);
            entity.Property(c => c.NotasSunat).HasMaxLength(1000);
            entity.Property(c => c.NombreArchivo).HasMaxLength(60).IsRequired();
            entity.Property(c => c.Hash).HasMaxLength(100);
            entity.Property(c => c.QrInfo).HasMaxLength(250);
            entity.Property(c => c.Entorno).HasMaxLength(12).IsRequired();
            entity.Property(c => c.TokenPublico).HasMaxLength(32).IsRequired();
            entity.HasIndex(c => c.TokenPublico).IsUnique();
            entity.Property(c => c.WhatsAppEstado).HasMaxLength(12);
            entity.Property(c => c.WhatsAppTelefono).HasMaxLength(20);
            entity.Property(c => c.WhatsAppError).HasMaxLength(300);

            // El XML y el CDR son archivos de unos pocos KB: se guardan en la fila y se bajan de ahí.
            entity.Property(c => c.XmlFirmado).HasColumnType("longtext");
            entity.Property(c => c.DetalleJson).HasColumnType("longtext");
            entity.Property(c => c.CdrZip).HasColumnType("longblob");

            // Un número no se repite dentro de su serie.
            entity.HasIndex(c => new { c.Serie, c.Numero }).IsUnique();
            entity.HasIndex(c => c.NotaVentaId);
            entity.HasIndex(c => new { c.Estado, c.FechaEmision });

            entity.HasOne(c => c.NotaVenta).WithMany(n => n.Comprobantes)
                .HasForeignKey(c => c.NotaVentaId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(c => c.Afectado).WithMany()
                .HasForeignKey(c => c.AfectadoId).OnDelete(DeleteBehavior.Restrict);
            entity.HasOne(c => c.Usuario).WithMany()
                .HasForeignKey(c => c.UsuarioId).OnDelete(DeleteBehavior.SetNull);
        });
    }

    private static void ConfigurarCategorizacion(ModelBuilder modelBuilder)
    {
        modelBuilder.Entity<CategoriaCliente>(entity =>
        {
            entity.ToTable("CategoriasCliente");
            entity.Property(c => c.Codigo).HasMaxLength(1).IsRequired();
            entity.Property(c => c.Nombre).HasMaxLength(30).IsRequired();
            entity.Property(c => c.Color).HasMaxLength(12).IsRequired();
            entity.Property(c => c.Desde).HasPrecision(18, 2);
            entity.HasIndex(c => c.Codigo).IsUnique();

            entity.HasData(
                new CategoriaCliente { Id = 1, Codigo = "A", Nombre = "Socio", Color = "sky", Desde = 250000m },
                new CategoriaCliente { Id = 2, Codigo = "B", Nombre = "Distribuidor", Color = "emerald", Desde = 35000m },
                new CategoriaCliente { Id = 3, Codigo = "C", Nombre = "Mayorista", Color = "amber", Desde = 20000m },
                new CategoriaCliente { Id = 4, Codigo = "D", Nombre = "Minorista", Color = "orange", Desde = 5000m },
                new CategoriaCliente { Id = 5, Codigo = "E", Nombre = "Emprendedor", Color = "violet", Desde = 1000m },
                new CategoriaCliente { Id = 6, Codigo = "F", Nombre = "Inactivo", Color = "slate", Desde = 0m });
        });

        modelBuilder.Entity<ConfiguracionCategorizacion>(entity =>
        {
            entity.ToTable("ConfiguracionCategorizacion");
            entity.Property(c => c.Ciclo).HasMaxLength(20).IsRequired();
            entity.HasOne<Usuario>().WithMany()
                .HasForeignKey(c => c.UsuarioId).OnDelete(DeleteBehavior.SetNull);

            entity.HasData(new ConfiguracionCategorizacion
            {
                Id = 1,
                Ciclo = CicloCategorizacion.Trimestral,
                ActualizadoEn = Semilla,
            });
        });

        modelBuilder.Entity<CalculoCategorizacion>(entity =>
        {
            entity.ToTable("CalculosCategorizacion");
            entity.Property(c => c.Ciclo).HasMaxLength(20).IsRequired();
            entity.HasIndex(c => new { c.VigenteDesde, c.CalculadoEn });
            entity.HasOne(c => c.Usuario).WithMany()
                .HasForeignKey(c => c.UsuarioId).OnDelete(DeleteBehavior.SetNull);
        });

        modelBuilder.Entity<ClienteCategoria>(entity =>
        {
            entity.ToTable("ClientesCategoria");
            entity.Property(c => c.Codigo).HasMaxLength(1).IsRequired();
            entity.Property(c => c.Monto).HasPrecision(18, 2);
            // Una fila por cliente en cada cálculo; y buscar el de un cliente es lo más frecuente.
            entity.HasIndex(c => new { c.CalculoId, c.ClienteId }).IsUnique();
            entity.HasIndex(c => c.ClienteId);

            entity.HasOne(c => c.Calculo).WithMany()
                .HasForeignKey(c => c.CalculoId).OnDelete(DeleteBehavior.Cascade);
            entity.HasOne(c => c.Cliente).WithMany()
                .HasForeignKey(c => c.ClienteId).OnDelete(DeleteBehavior.Restrict);
        });
    }

    // ------------------------------------------------------------- Auditoría

    /// <summary>
    /// Cada guardado deja rastro de todo lo que cambió, sin que ningún servicio
    /// tenga que acordarse. Se hace en dos pasos porque un alta no tiene Id
    /// hasta después de guardarse: primero se guardan los cambios reales, y
    /// con los Ids ya asignados se escriben los registros de auditoría.
    /// </summary>
    /// <summary>Cuántas veces se intenta guardar si el correlativo choca con otro guardado al mismo tiempo.</summary>
    private const int IntentosCorrelativo = 3;

    /// <summary>Un correlativo de documento: "PD-0042", "NV-0007", "AJ-0013".</summary>
    private static readonly Regex Correlativo = new(@"^([A-Z]+)-(\d+)$", RegexOptions.Compiled);

    /// <summary>
    /// Guarda; y si el número de un documento nuevo choca con otro, toma el siguiente libre y vuelve a intentar.
    ///
    /// Cada servicio calcula el correlativo como "el último + 1" ANTES de guardar. Si dos personas crean un pedido al
    /// mismo tiempo, las dos calculan el mismo PD-0050: el índice único impide el repetido, pero a la segunda le salía
    /// "Ocurrió un error interno" y perdía lo que había llenado. Aquí, en el único lugar por donde pasa todo guardado,
    /// esa segunda pasa a ser PD-0051 sin que nadie lo note. Así sirve para todas las series a la vez.
    /// </summary>
    public override async Task<int> SaveChangesAsync(CancellationToken cancellationToken = default)
    {
        for (var intento = 1; ; intento++)
        {
            try
            {
                return await GuardarConAuditoriaAsync(cancellationToken);
            }
            catch (DbUpdateException error) when (intento < IntentosCorrelativo && EsCorrelativoRepetido(error))
            {
                // Sin nada que renumerar (el repetido era otra cosa), el error sigue su curso.
                if (!await RenumerarNuevosAsync(cancellationToken)) throw;
                // Si no, reintenta con los números corregidos.
            }
        }
    }

    /// <summary>Si el error es un número de documento repetido (índice único "IX_&lt;tabla&gt;_Numero").</summary>
    private static bool EsCorrelativoRepetido(DbUpdateException error) =>
        error.InnerException is MySqlException { ErrorCode: MySqlErrorCode.DuplicateKeyEntry } mysql
        && mysql.Message.Contains("_Numero'", StringComparison.Ordinal);

    /// <summary>
    /// A cada documento nuevo con correlativo le da el siguiente libre de su serie, mirando lo que ya está guardado.
    /// Devuelve false si no había nada que renumerar (el repetido era otra cosa): entonces el error sigue su curso.
    /// </summary>
    private async Task<bool> RenumerarNuevosAsync(CancellationToken cancellationToken)
    {
        // Por tabla y serie, el próximo número a dar: dos documentos nuevos de la misma serie en un mismo guardado
        // reciben números distintos.
        var siguientes = new Dictionary<(string Tabla, string Serie), int>();
        var cambiados = 0;

        foreach (var entrada in ChangeTracker.Entries().Where(e => e.State == EntityState.Added).ToList())
        {
            var propiedad = entrada.Metadata.FindProperty("Numero");
            var tabla = entrada.Metadata.GetTableName();
            if (propiedad is null || propiedad.ClrType != typeof(string) || tabla is null) continue;
            if (entrada.Property("Numero").CurrentValue is not string actual) continue;

            var partes = Correlativo.Match(actual);
            if (!partes.Success) continue;

            var serie = partes.Groups[1].Value;
            var digitos = partes.Groups[2].Value.Length;
            var clave = (tabla, serie);

            if (!siguientes.TryGetValue(clave, out var siguiente))
            {
                // El mayor guardado de esa serie. Por largo y luego por texto: "PD-10000" va después de "PD-9999".
                var ultimo = await Database
                    .SqlQueryRaw<string>(
                        $"SELECT Numero AS Value FROM `{tabla}` WHERE Numero LIKE {{0}} " +
                        "ORDER BY CHAR_LENGTH(Numero) DESC, Numero DESC LIMIT 1",
                        serie + "-%")
                    .FirstOrDefaultAsync(cancellationToken);

                var mayor = ultimo is not null && Correlativo.Match(ultimo) is { Success: true } m
                    ? int.Parse(m.Groups[2].Value)
                    : 0;
                siguiente = mayor + 1;
            }

            var nuevo = $"{serie}-{siguiente.ToString().PadLeft(digitos, '0')}";
            if (nuevo != actual)
            {
                entrada.Property("Numero").CurrentValue = nuevo;
                cambiados++;
            }
            siguientes[clave] = siguiente + 1;
        }

        return cambiados > 0;
    }

    private async Task<int> GuardarConAuditoriaAsync(CancellationToken cancellationToken)
    {
        var entradas = ChangeTracker.Entries()
            // ClienteCategoria queda fuera: cada cálculo escribe una fila por cliente (miles), y es un dato
            // derivado que se puede volver a calcular. Lo que sí queda auditado es el CalculoCategorizacion.
            .Where(e => e.Entity is not RegistroAuditoria
                        && e.Entity is not ClienteCategoria
                        && e.State is EntityState.Added or EntityState.Modified or EntityState.Deleted)
            .ToList();

        if (entradas.Count == 0)
        {
            return await base.SaveChangesAsync(cancellationToken);
        }

        var usuarioId = ObtenerUsuarioId();
        var pendientes = entradas.Select(e => (entrada: e, registro: CrearRegistro(e, usuarioId))).ToList();

        var resultado = await base.SaveChangesAsync(cancellationToken);

        foreach (var (entrada, registro) in pendientes)
        {
            // Un alta recién ahora tiene su Id; los demás ya lo tenían.
            registro.EntidadId = ObtenerClave(entrada);
        }

        await RegistrosAuditoria.AddRangeAsync(pendientes.Select(p => p.registro), cancellationToken);
        await base.SaveChangesAsync(cancellationToken);

        return resultado;
    }

    private static RegistroAuditoria CrearRegistro(EntityEntry entrada, int? usuarioId)
    {
        var (anteriores, nuevos) = CapturarValores(entrada);

        return new RegistroAuditoria
        {
            UsuarioId = usuarioId,
            Entidad = entrada.Metadata.ClrType.Name,
            EntidadId = ObtenerClave(entrada),
            Accion = entrada.State switch
            {
                EntityState.Added => AccionAuditoria.Creado,
                EntityState.Deleted => AccionAuditoria.Eliminado,
                _ => AccionAuditoria.Actualizado
            },
            ValoresAnteriores = anteriores,
            ValoresNuevos = nuevos
        };
    }

    /// <summary>La clave primaria como texto; si es compuesta, sus partes unidas con "/".</summary>
    private static string ObtenerClave(EntityEntry entrada)
    {
        var clave = entrada.Metadata.FindPrimaryKey();
        if (clave is null) return "?";

        var partes = clave.Properties.Select(p =>
        {
            var propiedad = entrada.Property(p.Name);
            var valor = entrada.State == EntityState.Deleted ? propiedad.OriginalValue : propiedad.CurrentValue;
            return valor?.ToString() ?? "";
        });

        return string.Join("/", partes);
    }

    /// <summary>
    /// Lo que nunca va a la bitácora: contraseñas y claves (hash de usuario, clave SOL) y los archivos pesados de un
    /// comprobante (XML y CDR), que ya viven en su propia tabla y harían crecer la bitácora sin aportar nada.
    /// </summary>
    private static bool EsSensible(string nombre) =>
        nombre.Contains("Password", StringComparison.OrdinalIgnoreCase)
        || nombre.Contains("Hash", StringComparison.OrdinalIgnoreCase)
        || nombre.Contains("ClaveSol", StringComparison.OrdinalIgnoreCase)
        || nombre is "CertificadoPem" or "TokenPublico"
        || nombre is "XmlFirmado" or "CdrZip" or "DetalleJson";

    private static (string? anteriores, string? nuevos) CapturarValores(EntityEntry entrada)
    {
        var propiedades = entrada.Properties.Where(p => !EsSensible(p.Metadata.Name)).ToList();

        // En una edición solo interesa lo que cambió; en alta o baja, todo.
        // Se compara el valor, no solo IsModified: un Update() marca todas las
        // propiedades como modificadas aunque tengan el mismo valor.
        if (entrada.State == EntityState.Modified)
        {
            propiedades = propiedades
                .Where(p => p.IsModified && !Equals(p.OriginalValue, p.CurrentValue))
                .ToList();
        }

        string? anteriores = entrada.State == EntityState.Added
            ? null
            : JsonSerializer.Serialize(propiedades.ToDictionary(p => p.Metadata.Name, p => p.OriginalValue));

        string? nuevos = entrada.State == EntityState.Deleted
            ? null
            : JsonSerializer.Serialize(propiedades.ToDictionary(p => p.Metadata.Name, p => p.CurrentValue));

        return (anteriores, nuevos);
    }

    private int? ObtenerUsuarioId()
    {
        var usuario = _httpContextAccessor?.HttpContext?.User;
        if (usuario is null) return null;

        var valor = usuario.FindFirst(ClaimTypes.NameIdentifier)?.Value ?? usuario.FindFirst("sub")?.Value;
        return int.TryParse(valor, out var id) ? id : null;
    }

    private static readonly DateTime Semilla = new(2026, 1, 1, 0, 0, 0, DateTimeKind.Utc);

    private static MotivoMovimiento Motivo(
        int id, string codigo, string nombre, string tipo, bool sistema) =>
        new()
        {
            Id = id,
            Codigo = codigo,
            Nombre = nombre,
            Tipo = tipo,
            DelSistema = sistema,
            // Lo que entra declara costo; lo que sale lo hereda del stock.
            PideCosto = tipo == TipoMovimiento.Entrada,
            Activo = true,
            FechaCreacion = Semilla
        };
}
