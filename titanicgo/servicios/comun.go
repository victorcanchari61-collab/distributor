// Package servicios es la lógica de negocio (los Service de .NET): valida, consulta, guarda y avisa en
// tiempo real. Los handlers solo leen la petición y llaman aquí.
package servicios

import (
	"strings"
)

// Pagina es una página de un listado. Total es cuántas filas hay en todo el listado una vez aplicados
// búsqueda y filtros, no cuántas trae esta página (PaginaResponse en .NET).
type Pagina[T any] struct {
	Items     []T `json:"items"`
	Total     int `json:"total"`
	Pagina    int `json:"pagina"`
	PorPagina int `json:"porPagina"`
}

// limpiar deja en nulo un texto vacío o de puros espacios.
func limpiar(texto *string) *string {
	if texto == nil {
		return nil
	}
	limpio := strings.TrimSpace(*texto)
	if limpio == "" {
		return nil
	}
	return &limpio
}

func largo(s string) int { return len([]rune(s)) }
