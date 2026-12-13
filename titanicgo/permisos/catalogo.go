// Package permisos es el control de acceso por submódulo y acción: la misma regla y el mismo catálogo que
// Models/Permisos.cs y PermisoService de .NET. El rol da permisos (con horario opcional), el usuario puede
// tener excepciones (permanentes, temporales o de un solo uso) y el Administrador lo puede todo.
package permisos

const (
	Ver        = "ver"
	Crear      = "crear"
	Editar     = "editar"
	Anular     = "anular"
	Eliminar   = "eliminar"
	Exportar   = "exportar"
	Importar   = "importar"
	Confirmar  = "confirmar"
	Cobrar     = "cobrar"
	Ingreso    = "ingreso"
	Egreso     = "egreso"
	Transferir = "transferir"
)

// Catalogo es la lista de submódulos con sus acciones, en el orden de .NET (la pantalla de Accesos lo dibuja así).
var Catalogo = []Submodulo{
	{"dashboard.ventas", []string{Ver, Exportar}},
	{"dashboard.rentabilidad", []string{Ver, Exportar}},
	{"dashboard.cobranza", []string{Ver, Exportar}},
	{"dashboard.compras", []string{Ver, Exportar}},
	{"dashboard.inventario", []string{Ver, Exportar}},
	{"dashboard.reparto", []string{Ver, Exportar}},
	{"dashboard.sinventas", []string{Ver}},
	{"dashboard.zonas", []string{Ver}},
	{"dashboard.maestros", []string{Ver}},
	{"dashboard.visitas", []string{Ver}},
	{"dashboard.crm", []string{Ver}},
	{"dashboard.rrhh", []string{Ver}},
	{"dashboard.config", []string{Ver}},
	{"crm.seguimiento", []string{Ver, Crear, Editar}},
	{"crm.caida", []string{Ver, Exportar}},
	{"crm.vendedores", []string{Ver, Exportar}},
	{"crm.categorizacion", []string{Ver, Editar}},
	{"maestros.clientes", []string{Ver, Crear, Editar, Eliminar, Exportar, Importar}},
	{"maestros.proveedores", []string{Ver, Crear, Editar, Eliminar, Exportar, Importar}},
	{"maestros.productos", []string{Ver, Crear, Editar, Eliminar, Exportar, Importar}},
	{"maestros.catalogo", []string{Ver}},
	{"compras.solicitudes", []string{Ver, Crear, Editar, Anular, Confirmar, Exportar}},
	{"compras.ordenes", []string{Ver, Crear, Editar, Anular, Confirmar, Exportar}},
	{"compras.compras", []string{Ver, Crear, Editar, Anular, Exportar, Cobrar}},
	{"compras.recepciones", []string{Ver, Crear, Editar, Anular, Exportar}},
	{"compras.devoluciones", []string{Ver, Crear, Anular, Cobrar, Exportar}},
	{"inv.almacenes", []string{Ver, Crear, Editar, Eliminar}},
	{"inv.ubicaciones", []string{Ver, Editar}},
	{"inv.plano", []string{Ver, Editar}},
	{"inv.stock", []string{Ver, Exportar}},
	{"inv.kardex", []string{Ver, Exportar}},
	{"inv.ajustes", []string{Ver, Crear, Editar, Anular, Exportar}},
	{"inv.transferencias", []string{Ver, Crear, Editar, Anular, Exportar}},
	{"inv.prestamos", []string{Ver, Crear, Editar, Anular, Confirmar, Exportar}},
	{"inv.lotes", []string{Ver, Exportar}},
	{"inv.conteos", []string{Ver, Crear, Editar, Anular, Exportar}},
	{"fact.pedidos", []string{Ver, Crear, Editar, Anular, Confirmar, Exportar}},
	{"fact.cotizaciones", []string{Ver, Anular}},
	{"fact.notaventa", []string{Ver, Crear, Editar, Anular, Exportar, Cobrar}},
	{"fact.precios", []string{Ver, Crear, Editar, Eliminar}},
	{"fact.facturas", []string{Ver, Crear, Editar, Anular, Exportar}},
	{"fact.boletas", []string{Ver, Crear, Editar, Anular, Exportar}},
	{"fact.notascredito", []string{Ver, Crear, Editar, Anular, Exportar}},
	{"fact.notasdebito", []string{Ver, Crear, Editar, Anular, Exportar}},
	{"finanzas.metodospago", []string{Ver, Crear, Editar, Eliminar}},
	{"finanzas.cobrar", []string{Ver, Cobrar, Exportar}},
	{"finanzas.pagar", []string{Ver, Cobrar, Exportar}},
	{"finanzas.deudasanteriores", []string{Ver, Importar, Cobrar, Anular}},
	{"finanzas.ganancias", []string{Ver}},
	{"finanzas.caja", []string{Ver, Ingreso, Egreso}},
	{"finanzas.cajas", []string{Ver, Crear, Editar}},
	{"finanzas.cierres", []string{Ver, Confirmar, Anular}},
	{"finanzas.bancos", []string{Ver, Crear, Editar}},
	{"finanzas.operativos", []string{Ver, Crear, Editar, Anular, Eliminar}},
	{"finanzas.movimientos", []string{Ver, Ingreso, Egreso, Transferir, Anular, Exportar}},
	{"finanzas.financiamiento", []string{Ver, Crear, Anular}},
	{"finanzas.resultados", []string{Ver, Exportar}},
	{"tms.mercados", []string{Ver, Crear, Editar}},
	{"tms.rutas", []string{Ver, Crear, Editar}},
	{"tms.flota", []string{Ver, Crear, Editar}},
	{"tms.conductores", []string{Ver, Crear, Editar}},
	{"tms.despachos", []string{Ver, Crear, Editar, Anular, Exportar}},
	{"tms.motivos", []string{Ver, Crear, Editar}},
	{"tms.novedades", []string{Ver, Confirmar, Exportar}},
	{"dms.visitas", []string{Ver, Exportar}},
	{"dms.devoluciones", []string{Ver, Confirmar, Exportar}},
	{"dms.evidencias", []string{Ver, Exportar}},
	{"rrhh.empleados", []string{Ver, Crear, Editar, Eliminar, Exportar}},
	{"rrhh.asistencia", []string{Ver, Crear, Editar, Anular, Exportar, Eliminar}},
	{"rrhh.planilla", []string{Ver, Crear, Editar, Anular, Exportar}},
	{"rrhh.adelantos", []string{Ver, Crear, Editar, Anular, Exportar}},
	{"config.usuarios", []string{Ver, Crear, Editar, Eliminar}},
	{"config.roles", []string{Ver, Crear, Editar, Eliminar}},
	{"config.accesos", []string{Ver, Editar}},
	{"config.empresa", []string{Ver, Crear, Editar, Eliminar}},
	{"config.auditoria", []string{Ver, Exportar, Eliminar}},
	{"config.series", []string{Ver, Crear, Editar, Eliminar}},
	{"config.parametros", []string{Ver, Editar}},
}

type Submodulo struct {
	Clave    string
	Acciones []string
}

func EsValido(submodulo, accion string) bool {
	for _, s := range Catalogo {
		if s.Clave == submodulo {
			for _, a := range s.Acciones {
				if a == accion {
					return true
				}
			}
		}
	}
	return false
}
