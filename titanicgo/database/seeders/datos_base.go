package seeders

import (
	"context"
	"embed"
	"strings"

	"go.laravel.com/db"
)

//go:embed datos_base/*.sql
var archivosDatosBase embed.FS

// tablasDatosBase va en orden de llaves foráneas: los permisos y alcances cuelgan de los roles, y el ubigeo de
// departamento a distrito.
var tablasDatosBase = []string{
	"Roles", "RolPermisos", "RolAlcances",
	"Departamentos", "Provincias", "Distritos",
	"UnidadesMedida", "Almacenes", "CuentasFinancieras", "MetodosPago",
	"MotivosGasto", "MotivosMovimiento", "ResultadosRevision",
	"CategoriasCliente", "ConfiguracionCategorizacion",
}

// datosBase deja los catálogos con los que arranca el sistema: roles, ubigeo, unidades, el almacén principal, la
// bóveda, el efectivo, motivos y la categorización de clientes. Solo llena una tabla vacía, así que correrlo sobre
// una base en uso no cambia nada, aunque alguien haya borrado o editado alguna de esas filas.
func datosBase(ctx context.Context) error {
	for _, tabla := range tablasDatosBase {
		hay, err := db.Table(tabla).Exists(ctx)
		if err != nil {
			return err
		}
		if hay {
			continue
		}
		sql, err := archivosDatosBase.ReadFile("datos_base/" + tabla + ".sql")
		if err != nil {
			return err
		}
		for _, sentencia := range strings.Split(string(sql), ";\n") {
			if strings.TrimSpace(sentencia) == "" {
				continue
			}
			if _, err := db.Exec(ctx, sentencia); err != nil {
				return err
			}
		}
	}
	return nil
}
