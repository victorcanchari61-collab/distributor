using Microsoft.AspNetCore.ResponseCompression;
using System.Text;
using Backend.Data;
using Backend.Hubs;
using Backend.Middlewares;
using Backend.Repository.Implementacion;
using Backend.Repository.Interfaces;
using Backend.Service.Implementacion;
using Backend.Service.Interfaces;
using FluentValidation;
using Microsoft.AspNetCore.Authentication.JwtBearer;
using Microsoft.AspNetCore.Identity;
using Microsoft.EntityFrameworkCore;
using Microsoft.IdentityModel.Tokens;
using Microsoft.OpenApi;

var builder = WebApplication.CreateBuilder(args);

// Add services to the container.

builder.Services.AddControllers();

/*
 * Respuestas comprimidas.
 *
 * Los listados que bajan el padrón de clientes (1 MB), el catálogo de productos (300 KB) o el selector de la app
 * (500 KB) viajaban en crudo: sobre una conexión con 170 ms de ida y vuelta, cada respuesta grande cuesta varios
 * viajes extra mientras el protocolo "arranca". JSON comprime a una quinta parte. Brotli donde el cliente lo
 * acepta y gzip donde no; nivel rápido para no gastar el procesador del servidor.
 *
 * Los archivos estáticos del panel (JS y CSS) los sirve Nginx: su compresión se configura allí, no aquí.
 */
builder.Services.AddResponseCompression(opciones =>
{
    opciones.EnableForHttps = true;
    opciones.Providers.Add<BrotliCompressionProvider>();
    opciones.Providers.Add<GzipCompressionProvider>();
});
builder.Services.Configure<BrotliCompressionProviderOptions>(o => o.Level = System.IO.Compression.CompressionLevel.Fastest);
builder.Services.Configure<GzipCompressionProviderOptions>(o => o.Level = System.IO.Compression.CompressionLevel.Fastest);
builder.Services.AddEndpointsApiExplorer();
builder.Services.AddSwaggerGen(options =>
{
    options.AddSecurityDefinition("Bearer", new OpenApiSecurityScheme
    {
        Name = "Authorization",
        Type = SecuritySchemeType.Http,
        Scheme = "bearer",
        BearerFormat = "JWT",
        In = ParameterLocation.Header,
        Description = "Ingrese el token JWT"
    });

    options.AddSecurityRequirement(_ => new OpenApiSecurityRequirement
    {
        { new OpenApiSecuritySchemeReference("Bearer"), new List<string>() }
    });
});
builder.Services.AddValidatorsFromAssembly(typeof(Program).Assembly);

builder.Services.AddCors(options =>
{
    options.AddPolicy("Frontend", policy =>
        policy.WithOrigins(
            "http://localhost:5173",
            "http://localhost:5174",
            "http://distributor.test",
            // La app movil servida en web para revisar su diseno sin emulador.
            "http://127.0.0.1:5180",
            "http://localhost:5180")
            .AllowAnyHeader()
            .AllowAnyMethod());
});

var connectionString = builder.Configuration.GetConnectionString("DefaultConnection");
builder.Services.AddDbContext<AppDbContext>(options =>
    options.UseMySql(connectionString, ServerVersion.AutoDetect(connectionString)));

// La auditoría necesita saber quién está guardando: el DbContext lee la
// sesión de la petición actual a través de esto.
builder.Services.AddHttpContextAccessor();
builder.Services.AddScoped<IAuditoriaRepository, AuditoriaRepository>();
builder.Services.AddScoped<IAuditoriaService, AuditoriaService>();
builder.Services.AddScoped<IAlertasService, AlertasService>();

builder.Services.AddScoped(typeof(IRepository<>), typeof(Repository<>));
builder.Services.AddScoped<IClienteRepository, ClienteRepository>();
builder.Services.AddScoped<IMercadoRepository, MercadoRepository>();
builder.Services.AddScoped<IRutaRepository, RutaRepository>();
builder.Services.AddScoped<IUbigeoRepository, UbigeoRepository>();
builder.Services.AddScoped<IProveedorRepository, ProveedorRepository>();
builder.Services.AddScoped<IEmpleadoRepository, EmpleadoRepository>();
builder.Services.AddScoped<IAsistenciaRepository, AsistenciaRepository>();
builder.Services.AddScoped<IFeriadoRepository, FeriadoRepository>();
builder.Services.AddScoped<IUsuarioRepository, UsuarioRepository>();
builder.Services.AddScoped<IEmpresaRepository, EmpresaRepository>();
builder.Services.AddScoped<IRolRepository, RolRepository>();
builder.Services.AddScoped<ICatalogoRepository, CatalogoRepository>();
builder.Services.AddScoped<IProductoRepository, ProductoRepository>();
builder.Services.AddScoped<IListaPrecioRepository, ListaPrecioRepository>();
builder.Services.AddScoped<ICatalogoClienteRepository, CatalogoClienteRepository>();
builder.Services.AddScoped<IInventarioRepository, InventarioRepository>();
builder.Services.AddScoped<IComprasRepository, ComprasRepository>();
builder.Services.AddScoped<IVentasRepository, VentasRepository>();
builder.Services.AddScoped<IFinanzasRepository, FinanzasRepository>();

builder.Services.AddScoped<IClienteService, ClienteService>();
builder.Services.AddScoped<IMercadoService, MercadoService>();
builder.Services.AddScoped<IFlotaService, FlotaService>();
builder.Services.AddScoped<IRutaService, RutaService>();
builder.Services.AddScoped<IUbigeoService, UbigeoService>();
builder.Services.AddScoped<IProveedorService, ProveedorService>();
builder.Services.AddScoped<IEmpleadoService, EmpleadoService>();
builder.Services.AddScoped<IAsistenciaService, AsistenciaService>();
builder.Services.AddScoped<IFeriadoService, FeriadoService>();
builder.Services.AddScoped<IUsuarioService, UsuarioService>();
builder.Services.AddScoped<IEmpresaService, EmpresaService>();
builder.Services.AddScoped<IRolService, RolService>();
// La caché de permisos es del proceso y se comparte entre requests; el
// servicio en cambio es por request, porque lee con el DbContext de turno.
builder.Services.AddMemoryCache();
builder.Services.AddScoped<IPermisoService, PermisoService>();
builder.Services.AddScoped<ICatalogoService, CatalogoService>();
builder.Services.AddScoped<IProductoService, ProductoService>();
builder.Services.AddScoped<IListaPrecioService, ListaPrecioService>();
builder.Services.AddScoped<ICatalogoClienteService, CatalogoClienteService>();
builder.Services.AddScoped<IInventarioService, InventarioService>();
builder.Services.AddScoped<IUbicacionService, UbicacionService>();
builder.Services.AddScoped<IPlanoService, PlanoService>();
builder.Services.AddScoped<ISolicitudCompraService, SolicitudCompraService>();
builder.Services.AddScoped<IComprasService, ComprasService>();
builder.Services.AddScoped<IVentasService, VentasService>();
// Portal de clientes: sus cuentas y las cotizaciones que mandan.
builder.Services.AddScoped<ICotizacionRepository, CotizacionRepository>();
builder.Services.AddScoped<IPortalAccesoService, PortalAccesoService>();
builder.Services.AddScoped<ICotizacionService, CotizacionService>();
builder.Services.AddScoped<IPasswordHasher<Backend.Models.AccesoCliente>, PasswordHasher<Backend.Models.AccesoCliente>>();
builder.Services.AddScoped<IPdfService, PdfService>();
builder.Services.AddScoped<IUsuarioActual, UsuarioActual>();
builder.Services.AddScoped<IDespachoService, DespachoService>();
builder.Services.AddScoped<IRecorridoService, RecorridoService>();
builder.Services.AddScoped<INovedadService, NovedadService>();
builder.Services.AddScoped<IVisitaService, VisitaService>();
builder.Services.AddScoped<IDevolucionService, DevolucionService>();
builder.Services.AddScoped<IDevolucionProveedorService, DevolucionProveedorService>();

// QuestPDF es gratuito por debajo del millon de dolares de facturacion anual;
// la libreria exige declarar bajo que licencia se usa o se niega a generar
// nada. Si el negocio supera ese umbral, hay que comprar licencia y cambiar
// esta linea — queda aqui a la vista y no escondida en el servicio.
QuestPDF.Settings.License = QuestPDF.Infrastructure.LicenseType.Community;
builder.Services.AddScoped<IFinanzasService, FinanzasService>();
builder.Services.AddScoped<ICuentaFinancieraService, CuentaFinancieraService>();
builder.Services.AddScoped<ICierreCajaService, CierreCajaService>();
builder.Services.AddScoped<ICobroDigitalService, CobroDigitalService>();
builder.Services.AddScoped<IPlanillaService, PlanillaService>();
builder.Services.AddScoped<IAdelantoService, AdelantoService>();
builder.Services.AddScoped<IFinanciamientoService, FinanciamientoService>();
builder.Services.AddScoped<IDeudaAnteriorService, DeudaAnteriorService>();
builder.Services.AddScoped<IMovimientoDineroService, MovimientoDineroService>();
builder.Services.AddScoped<IEstadoResultadosService, EstadoResultadosService>();
builder.Services.AddScoped<IBancoService, BancoService>();
builder.Services.AddScoped<IConciliacionBancariaService, ConciliacionBancariaService>();
builder.Services.AddScoped<IGastoOperativoService, GastoOperativoService>();
builder.Services.AddScoped<IGananciaService, GananciaService>();
builder.Services.AddScoped<IDashboardService, DashboardService>();
builder.Services.AddScoped<IDashboardModulosService, DashboardModulosService>();
builder.Services.AddScoped<IReportesService, ReportesService>();
builder.Services.AddScoped<ICrmProductosService, CrmProductosService>();
builder.Services.AddScoped<IProductosCaidaService, ProductosCaidaService>();
builder.Services.AddScoped<ICaidaService, CaidaService>();
builder.Services.AddScoped<ISeguimientoClienteService, SeguimientoClienteService>();
builder.Services.AddScoped<ICategorizacionService, CategorizacionService>();
// Recalcula la categoría de los clientes cuando empieza un ciclo nuevo.
builder.Services.AddHostedService<CategorizacionHostedService>();

// Consulta de RUC y DNI: se llama al proveedor desde el backend para no
// exponer el token en el navegador.
builder.Services.AddHttpClient<IConsultaService, ConsultaService>();

// Facturación electrónica: la API que firma los XML y los manda a SUNAT (sección "Facturacion" de appsettings).
builder.Services.Configure<FacturacionOpciones>(builder.Configuration.GetSection("Facturacion"));
builder.Services.AddHttpClient<IFactuClient, FactuClient>();
builder.Services.AddSingleton<IProtectorSecretos, ProtectorSecretos>();
builder.Services.AddScoped<IComprobanteElectronicoService, ComprobanteElectronicoService>();
builder.Services.AddScoped<ISerieCpeService, SerieCpeService>();
builder.Services.Configure<WhatsAppOpciones>(builder.Configuration.GetSection("WhatsApp"));
builder.Services.AddHttpClient<IWhatsAppClient, WhatsAppClient>();
builder.Services.AddScoped<IWhatsAppComprobanteService, WhatsAppComprobanteService>();

builder.Services.AddScoped<IPasswordHasher<Backend.Models.Usuario>, PasswordHasher<Backend.Models.Usuario>>();

// Tiempo real: un cambio en una PC se ve solo en las demas, sin recargar.
builder.Services.AddSignalR();
builder.Services.AddScoped<INotificador, NotificadorHub>();

builder.Services.AddAuthentication(JwtBearerDefaults.AuthenticationScheme)
    .AddJwtBearer(options =>
    {
        options.TokenValidationParameters = new TokenValidationParameters
        {
            ValidateIssuer = true,
            ValidateAudience = true,
            ValidateLifetime = true,
            ValidateIssuerSigningKey = true,
            ValidIssuer = builder.Configuration["Jwt:Issuer"],
            ValidAudience = builder.Configuration["Jwt:Audience"],
            IssuerSigningKey = new SymmetricSecurityKey(
                Encoding.UTF8.GetBytes(builder.Configuration["Jwt:Key"]!))
        };

        // El navegador no puede mandar el header Authorization al abrir un
        // WebSocket: el cliente de SignalR manda el token por query string en
        // su lugar. Sin esto, el Hub rechazaria toda conexion con 401.
        options.Events = new JwtBearerEvents
        {
            OnMessageReceived = context =>
            {
                var token = context.Request.Query["access_token"];
                var esHub = context.HttpContext.Request.Path.StartsWithSegments("/hubs");

                if (!string.IsNullOrEmpty(token) && esHub)
                {
                    context.Token = token;
                }

                return Task.CompletedTask;
            }
        };
    })
    // La sesión del portal de clientes: misma firma, OTRA audiencia. Solo la aceptan los endpoints del portal
    // ([Authorize(AuthenticationSchemes = "Portal")]); el esquema de arriba la rechaza en todo lo demás.
    .AddJwtBearer(PortalJwt.Esquema, options =>
    {
        options.TokenValidationParameters = PortalJwt.Validacion(builder.Configuration);
        // Los nombres de claim tal cual ("portal_acceso"), sin traducirlos a los de .NET.
        options.MapInboundClaims = false;
    });

var app = builder.Build();

// Lo primero de la tubería: comprime lo que salga después, incluidas las respuestas de error.
app.UseResponseCompression();

// Configure the HTTP request pipeline.
if (app.Environment.IsDevelopment())
{
    app.UseSwagger();
    app.UseSwaggerUI();
}

app.UseHttpsRedirection();

app.UseCors("Frontend");

/*
 * Las fotos de vehiculos y conductores se sirven como archivos estaticos desde
 * wwwroot. Van ANTES de la autenticacion a proposito: son imagenes que el
 * navegador pide en una etiqueta <img>, y ahi no puede mandar la cabecera del
 * token. Lo que hay dentro son fotos de camiones y carnets de la propia
 * empresa, con nombre aleatorio: no adivinable, y sin nada que proteger mas
 * alla de eso.
 */
app.UseStaticFiles();

app.UseMiddleware<ExceptionMiddleware>();

app.UseAuthentication();
app.UseAuthorization();

app.MapControllers();
app.MapHub<CambiosHub>("/hubs/cambios");

app.Run();
