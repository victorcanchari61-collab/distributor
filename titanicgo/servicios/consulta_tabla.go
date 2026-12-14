package servicios

import "strings"

// ConsultaTabla es lo que una tabla del panel le pide al servidor: página, búsqueda, orden y filtros
// (ConsultaTablaRequest en .NET). Sirve para cualquier listado paginado.
type ConsultaTabla struct {
	Pagina    int           `json:"pagina"`
	PorPagina int           `json:"porPagina"`
	Buscar    *string       `json:"buscar"`
	Orden     *string       `json:"orden"`
	Sentido   *string       `json:"sentido"`
	Filtros   []FiltroTabla `json:"filtros"`
}

type FiltroTabla struct {
	Columna    string  `json:"columna"`
	Operador   string  `json:"operador"`
	Valor      *string `json:"valor"`
	ValorHasta *string `json:"valorHasta"`
}

// NuevaConsultaTabla trae los valores por defecto de .NET, para decodificar el cuerpo encima.
func NuevaConsultaTabla() ConsultaTabla { return ConsultaTabla{Pagina: 1, PorPagina: 30} }

func (c ConsultaTabla) PaginaSegura() int { return max(c.Pagina, 1) }

// PorPaginaSegura se corta en 200 para que nadie pida la tabla entera.
func (c ConsultaTabla) PorPaginaSegura() int {
	switch {
	case c.PorPagina < 1:
		return 30
	case c.PorPagina > 200:
		return 200
	}
	return c.PorPagina
}

// Desplazamiento es el offset de la página pedida.
func (c ConsultaTabla) Desplazamiento() int { return (c.PaginaSegura() - 1) * c.PorPaginaSegura() }

func (c ConsultaTabla) Filtro(columna string) *FiltroTabla {
	for i := range c.Filtros {
		if c.Filtros[i].Columna == columna {
			return &c.Filtros[i]
		}
	}
	return nil
}

// ValorDe es el texto de un filtro de columna, ya limpio; "" si no hay filtro o vino vacío.
func (c ConsultaTabla) ValorDe(columna string) string {
	f := c.Filtro(columna)
	if f == nil || f.Valor == nil {
		return ""
	}
	return strings.TrimSpace(*f.Valor)
}

// TextoBuscado es Buscar ya recortado; "" si no se buscó nada.
func (c ConsultaTabla) TextoBuscado() string {
	if c.Buscar == nil {
		return ""
	}
	return strings.TrimSpace(*c.Buscar)
}

// Descendente: todo lo que no sea "asc" ordena de mayor a menor, como en .NET.
func (c ConsultaTabla) Descendente() bool {
	return c.Sentido == nil || !strings.EqualFold(*c.Sentido, "asc")
}

func (c ConsultaTabla) Columna() string {
	if c.Orden == nil {
		return ""
	}
	return *c.Orden
}

// Like envuelve un texto para un "like" que contenga. Como EF.Functions.Like, no escapa % ni _.
func Like(texto string) string { return "%" + texto + "%" }
