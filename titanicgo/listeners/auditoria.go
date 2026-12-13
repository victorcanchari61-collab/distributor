package listeners

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/net"
)

// Auditable es lo que todo modelo trae generado: el nombre de su entidad en .NET y su clave como texto.
type Auditable interface {
	Entidad() string
	Clave() string
}

// auditar escribe en Auditoria cada alta, cambio y baja del modelo, como hacía AppDbContext.SaveChangesAsync.
// Corre dentro de la misma transacción que la escritura: si la auditoría falla, la escritura tampoco queda.
func auditar[M Auditable]() []laravel.Listener {
	return []laravel.Listener{
		laravel.ListenAtDispatch(func(ctx context.Context, e model.Created[M]) error {
			return registrar(ctx, e.Model, "CREADO", nil, valores(e.Model))
		}),
		laravel.ListenAtDispatch(func(ctx context.Context, e model.Updated[M]) error {
			anteriores, nuevos := map[string]any{}, map[string]any{}
			for _, cambio := range e.Changes {
				if sensible(cambio.Column) || reflect.DeepEqual(cambio.Old, cambio.New) {
					continue
				}
				anteriores[cambio.Column], nuevos[cambio.Column] = fechaUTC(cambio.Old), fechaUTC(cambio.New)
			}
			if len(nuevos) == 0 {
				return nil
			}
			return registrar(ctx, e.Model, "ACTUALIZADO", anteriores, nuevos)
		}),
		laravel.ListenAtDispatch(func(ctx context.Context, e model.Deleted[M]) error {
			return registrar(ctx, e.Model, "ELIMINADO", valores(e.Model), nil)
		}),
	}
}

func registrar(ctx context.Context, m Auditable, accion string, anteriores, nuevos map[string]any) error {
	var usuarioID *int64
	if u := models.UsuarioActual(ctx); u != nil {
		usuarioID = &u.ID
	}
	_, err := db.Exec(ctx,
		"insert into Auditoria (Fecha, UsuarioId, Entidad, EntidadId, Accion, ValoresAnteriores, ValoresNuevos) "+
			"values (utc_timestamp(6), ?, ?, ?, ?, ?, ?)",
		usuarioID, m.Entidad(), m.Clave(), accion, texto(anteriores), texto(nuevos))
	return err
}

// valores son las columnas del modelo con su nombre de .NET (el de la columna), sin las sensibles.
func valores(m any) map[string]any {
	v := reflect.Indirect(reflect.ValueOf(m))
	t := v.Type()
	resultado := map[string]any{}
	for i := range t.NumField() {
		columna := t.Field(i).Tag.Get("db")
		if columna == "" || columna == "-" || sensible(columna) {
			continue
		}
		resultado[columna] = fechaUTC(v.Field(i).Interface())
	}
	return resultado
}

// fechaUTC escribe las fechas en UTC con "Z", igual que los registros de auditoría ya guardados.
func fechaUTC(valor any) any {
	switch f := valor.(type) {
	case net.Fecha:
		return f.UTC().Format(time.RFC3339Nano)
	case *net.Fecha:
		if f == nil {
			return nil
		}
		return f.UTC().Format(time.RFC3339Nano)
	}
	return valor
}

func sensible(columna string) bool {
	switch columna {
	case "CertificadoPem", "TokenPublico", "XmlFirmado", "CdrZip", "DetalleJson":
		return true
	}
	minuscula := strings.ToLower(columna)
	return strings.Contains(minuscula, "password") || strings.Contains(minuscula, "hash") ||
		strings.Contains(minuscula, "clavesol")
}

func texto(m map[string]any) *string {
	if m == nil {
		return nil
	}
	b, err := json.Marshal(m)
	if err != nil {
		return nil
	}
	s := string(b)
	return &s
}

func concat(grupos ...[]laravel.Listener) []laravel.Listener {
	var todos []laravel.Listener
	for _, g := range grupos {
		todos = append(todos, g...)
	}
	return todos
}
