package servicios

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

type ClienteImportacion struct {
	Filas                []ClienteDatos `json:"filas"`
	ActualizarExistentes bool           `json:"actualizarExistentes"`
}

type ClienteImportado struct {
	Creados      int                    `json:"creados"`
	Actualizados int                    `json:"actualizados"`
	Omitidos     int                    `json:"omitidos"`
	Errores      []ClienteFilaRechazada `json:"errores"`
}

type ClienteFilaRechazada struct {
	Fila      int    `json:"fila"`
	Documento string `json:"documento"`
	Motivo    string `json:"motivo"`
}

// ImportarClientes es el alta masiva desde archivo. Cada fila va por su cuenta: una mala no tumba a las
// buenas, y el resultado dice el número de fila para que el usuario sepa cuál corregir en su Excel.
func ImportarClientes(ctx context.Context, pedido ClienteImportacion) (ClienteImportado, error) {
	resultado := ClienteImportado{Errores: []ClienteFilaRechazada{}}
	// Documentos repetidos dentro del propio archivo: la segunda fila se guardaría como si nada, porque la
	// primera aún no estaba en la base cuando se validó.
	vistos := map[string]bool{}
	rechazar := func(fila int, documento, motivo string) {
		resultado.Omitidos++
		resultado.Errores = append(resultado.Errores, ClienteFilaRechazada{fila, documento, motivo})
	}

	for i, fila := range pedido.Filas {
		numero := i + 1
		documento := strings.TrimSpace(fila.Documento)

		// Limpiar antes de validar: el archivo trae espacios de sobra y celdas con el texto "NULL".
		fila.Documento = documento
		fila.Nombre = strings.TrimSpace(fila.Nombre)
		fila.Direccion = clienteLimpiar(fila.Direccion)
		fila.DistritoNombre = clienteLimpiar(fila.DistritoNombre)
		fila.Telefono = clienteLimpiar(fila.Telefono)
		fila.Email = clienteLimpiar(fila.Email)
		fila.DiaVisita = clienteLimpiar(fila.DiaVisita)
		fila.RutaNombre = clienteLimpiar(fila.RutaNombre)
		fila.MercadoNombre = clienteLimpiar(fila.MercadoNombre)

		var invalida *errores.Validacion
		if err := fila.validar(); errors.As(err, &invalida) {
			rechazar(numero, documento, strings.Join(invalida.Errores, " "))
			continue
		}
		if vistos[documento] {
			rechazar(numero, documento, "El documento se repite dentro del archivo")
			continue
		}
		vistos[documento] = true

		existentes, err := db.Select[models.Cliente](ctx, "select * from Clientes where Documento = ? limit 1", documento)
		if err != nil {
			return resultado, err
		}
		if len(existentes) > 0 {
			if !pedido.ActualizarExistentes {
				rechazar(numero, documento, "Ya existe un cliente con ese documento")
				continue
			}
			c := existentes[0]
			if err := clienteAplicar(ctx, &c, fila); err != nil {
				return resultado, err
			}
			c.Activo = true
			if err := model.Save(ctx, &c); err != nil {
				return resultado, err
			}
			resultado.Actualizados++
			continue
		}

		c := models.Cliente{Activo: true, FechaCreacion: net.Ahora()}
		if err := clienteAplicar(ctx, &c, fila); err != nil {
			return resultado, err
		}
		if err := model.Create(ctx, &c); err != nil {
			return resultado, err
		}
		resultado.Creados++
	}

	// Un aviso, no uno por fila: el panel solo necesita saber "recarga la lista".
	if resultado.Creados > 0 || resultado.Actualizados > 0 {
		tiemporeal.Avisar("clientes", "importado", resultado)
	}
	return resultado, nil
}
