package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/auth"
	"app/handlers/mercados"
	"app/handlers/permiso"
	"app/permisos"
	"app/sesion"
)

// API registra las rutas bajo /api. Cada módulo tiene su archivo rutasX en este paquete.
func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Post("/auth/login", auth.Store)

	conSesion := route.Middleware(sesion.Autenticado)
	conSesion.Get("/permiso/catalogo", permiso.Catalogo)
	conSesion.Get("/permiso/mios", permiso.Mios)
	conSesion.Get("/permiso/alcances/catalogo", permiso.CatalogoAlcances)
	conSesion.Get("/permiso/alcances/mios", permiso.MisAlcances)

	// Maestros
	rutasClientes(route, conSesion)
	rutasProductos(route, conSesion)
	rutasProveedores(route, conSesion)
	rutasCatalogos(route, conSesion)

	rutasGeografia(route, conSesion)
	rutasPermisosGestion(route, conSesion)
	rutasCategorizacionAlertas(route, conSesion)

	// Inventario
	rutasInventarioMotor(route, conSesion)
	rutasInventarioPlano(route, conSesion)
	rutasInventarioAjustes(route, conSesion)
	rutasInventarioTraslados(route, conSesion)

	// Compras
	rutasCompras(route, conSesion)
	rutasSolicitudesCompra(route, conSesion)
	rutasDevolucionesProveedor(route, conSesion)

	// Ventas
	rutasVentas(route, conSesion)
	rutasVentasExtras(route, conSesion)
	rutasComprobantes(route, conSesion)
	rutasPdf(route, conSesion)
	rutasWhatsApp(route, conSesion)

	// Finanzas
	rutasFinanzas(route, conSesion)
	rutasFinanzasCuentas(route, conSesion)
	rutasFinanzasCaja(route, conSesion)
	rutasFinanzasReportes(route, conSesion)
	rutasTableros(route, conSesion)
	rutasTablerosModulos(route, conSesion)
	rutasTablerosReportes(route, conSesion)
	rutasTmsFlota(route, conSesion)
	rutasTmsDespachos(route, conSesion)
	rutasTmsNovedades(route, conSesion)
	rutasDmsVisitas(route, conSesion)
	rutasCrm(route, conSesion)
	rutasRrhhPlanilla(route, conSesion)
	rutasRrhhPersonal(route, conSesion)
	rutasRrhhAdelantos(route, conSesion)
	rutasConfigUsuarios(route, conSesion)
	rutasConfigAuditoria(route, conSesion)
	rutasPortal(route, conSesion)
	rutasConsulta(route, conSesion)

	// TMS
	conSesion.Middleware(permisos.Exige("tms.mercados", permisos.Ver)).Get("/mercado", mercados.Index)
	conSesion.Middleware(permisos.Exige("tms.mercados", permisos.Ver)).Get("/mercado/{id}", mercados.Show).Where("id", routing.Number)
	conSesion.Middleware(permisos.Exige("tms.mercados", permisos.Crear)).Post("/mercado", mercados.Store)
	conSesion.Middleware(permisos.Exige("tms.mercados", permisos.Editar)).Put("/mercado/{id}", mercados.Update).Where("id", routing.Number)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
