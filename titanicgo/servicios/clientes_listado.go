package servicios

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/models"
	"app/support/net"
	"app/support/zona"
)

// ClienteConsulta es la consulta de una tabla paginada (ConsultaTablaRequest en .NET).
type ClienteConsulta struct {
	Pagina    int             `json:"pagina"`
	PorPagina int             `json:"porPagina"`
	Buscar    *string         `json:"buscar"`
	Orden     *string         `json:"orden"`
	Sentido   *string         `json:"sentido"`
	Filtros   []ClienteFiltro `json:"filtros"`
}

type ClienteFiltro struct {
	Columna    string  `json:"columna"`
	Operador   string  `json:"operador"`
	Valor      *string `json:"valor"`
	ValorHasta *string `json:"valorHasta"`
}

// NuevaClienteConsulta trae los valores por defecto de .NET (página 1, 30 por página), para que el cuerpo
// que no los mande quede igual.
func NuevaClienteConsulta() ClienteConsulta { return ClienteConsulta{Pagina: 1, PorPagina: 30} }

func (c ClienteConsulta) pagina() int { return max(c.Pagina, 1) }

func (c ClienteConsulta) porPagina() int {
	switch {
	case c.PorPagina < 1:
		return 30
	case c.PorPagina > 200:
		return 200
	}
	return c.PorPagina
}

func (c ClienteConsulta) desc() bool {
	return c.Sentido != nil && strings.EqualFold(*c.Sentido, "desc")
}

func (c ClienteConsulta) orden() string {
	if c.Orden == nil {
		return ""
	}
	return *c.Orden
}

func (c ClienteConsulta) valorDe(columna string) string {
	for _, f := range c.Filtros {
		if f.Columna == columna {
			if f.Valor == nil {
				return ""
			}
			return strings.TrimSpace(*f.Valor)
		}
	}
	return ""
}

// ClienteOpcion es lo que muestran los selectores de cliente de Pedidos y Notas de venta, con lo que debe.
type ClienteOpcion struct {
	ID                   int64       `json:"id" db:"Id"`
	Documento            string      `json:"documento" db:"Documento"`
	TipoDoc              string      `json:"tipoDoc" db:"TipoDoc"`
	Nombre               string      `json:"nombre" db:"Nombre"`
	Distrito             *string     `json:"distrito" db:"Distrito"`
	Ruta                 *string     `json:"ruta" db:"Ruta"`
	Mercado              *string     `json:"mercado" db:"Mercado"`
	ListaPrecioID        *int64      `json:"listaPrecioId" db:"ListaPrecioId"`
	Direccion            *string     `json:"direccion" db:"Direccion"`
	DiaVisita            *string     `json:"diaVisita" db:"DiaVisita"`
	Activo               bool        `json:"activo" db:"-"`
	DeudaPendiente       net.Decimal `json:"deudaPendiente" db:"-"`
	DocumentosPendientes int         `json:"documentosPendientes" db:"-"`
}

type ClientesResumen struct {
	Activos      int      `json:"activos"`
	Desactivados int      `json:"desactivados"`
	ConRuta      int      `json:"conRuta"`
	Rutas        int      `json:"rutas"`
	Direcciones  []string `json:"direcciones"`
	Distritos    []string `json:"distritos"`
	RutasNombres []string `json:"rutasNombres"`
	Mercados     []string `json:"mercados"`
}

// ListarClientes es una página del listado de Clientes con búsqueda, filtros por columna y orden.
func ListarClientes(ctx context.Context, c ClienteConsulta) (Pagina[ClienteRespuesta], error) {
	vigente, err := clienteCalculoVigente(ctx)
	if err != nil {
		return Pagina[ClienteRespuesta]{}, err
	}
	var calculoID any
	if vigente != nil {
		calculoID = vigente.ID
	}

	where, args := []string{"1 = 1"}, []any{}
	if c.Buscar != nil && strings.TrimSpace(*c.Buscar) != "" {
		texto := strings.TrimSpace(*c.Buscar)
		like := "%" + texto + "%"
		where = append(where, `(c.Id = ? or c.Documento like ? or (c.DocumentoAlterno is not null and c.DocumentoAlterno like ?)
			or c.Nombre like ? or (c.NombreAlterno is not null and c.NombreAlterno like ?)
			or (c.Direccion is not null and c.Direccion like ?) or (c.Telefono is not null and c.Telefono like ?)
			or (c.Email is not null and c.Email like ?) or (d.Id is not null and d.Nombre like ?)
			or (r.Id is not null and r.Nombre like ?) or (m.Id is not null and m.Nombre like ?))`)
		args = append(args, clienteCodigoID(texto), like, like, like, like, like, like, like, like, like, like)
	}

	for _, f := range c.Filtros {
		valor := ""
		if f.Valor != nil {
			valor = strings.TrimSpace(*f.Valor)
		}
		if f.Columna == "fechaCreacion" {
			if desde, ok := clienteFecha(valor); ok {
				where, args = append(where, "c.FechaCreacion >= ?"), append(args, desde)
			}
			if f.ValorHasta != nil {
				if hasta, ok := clienteFecha(*f.ValorHasta); ok {
					fin := time.Date(hasta.Year(), hasta.Month(), hasta.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, 1).Add(-100 * time.Nanosecond)
					where, args = append(where, "c.FechaCreacion <= ?"), append(args, fin)
				}
			}
			continue
		}
		if valor == "" {
			continue
		}
		exacto := f.Operador == "equals"
		like := "%" + valor + "%"
		texto := func(columna string) {
			if exacto {
				where, args = append(where, columna+" is not null and "+columna+" = ?"), append(args, valor)
			} else {
				where, args = append(where, columna+" is not null and "+columna+" like ?"), append(args, like)
			}
		}
		switch f.Columna {
		case "documento":
			if exacto {
				where, args = append(where, "(c.Documento = ? or c.DocumentoAlterno = ?)"), append(args, valor, valor)
			} else {
				where, args = append(where, "(c.Documento like ? or (c.DocumentoAlterno is not null and c.DocumentoAlterno like ?))"), append(args, like, like)
			}
		case "tipoDoc":
			where, args = append(where, "c.TipoDoc = ?"), append(args, valor)
		case "nombre":
			if exacto {
				where, args = append(where, "(c.Nombre = ? or c.NombreAlterno = ?)"), append(args, valor, valor)
			} else {
				where, args = append(where, "(c.Nombre like ? or (c.NombreAlterno is not null and c.NombreAlterno like ?))"), append(args, like, like)
			}
		case "direccion":
			texto("c.Direccion")
		case "telefono":
			texto("c.Telefono")
		case "email":
			texto("c.Email")
		case "diaVisita":
			where, args = append(where, "c.DiaVisita = ?"), append(args, valor)
		case "distrito":
			texto("d.Nombre")
		case "ruta":
			texto("r.Nombre")
		case "mercado":
			texto("m.Nombre")
		case "vendedor":
			// El vendedor de un cliente es quien tiene a cargo su ruta.
			where = append(where, `c.RutaId is not null and exists (select 1 from UsuarioRutas ur join Usuarios u on u.Id = ur.UsuarioId
				where ur.RutaId = c.RutaId and u.Activo = 1 and u.Nombre = ?)`)
			args = append(args, valor)
		case "categoria":
			// La letra de la categoría (A a F), o SIN para los que no entraron en ningún cálculo.
			if strings.EqualFold(valor, "SIN") {
				where = append(where, "not exists (select 1 from ClientesCategoria x where x.CalculoId = ? and x.ClienteId = c.Id)")
				args = append(args, calculoID)
			} else {
				where = append(where, "exists (select 1 from ClientesCategoria x where x.CalculoId = ? and x.ClienteId = c.Id and x.Codigo = ?)")
				args = append(args, calculoID, valor)
			}
		case "activo":
			where, args = append(where, "c.Activo = ?"), append(args, strings.EqualFold(valor, "Activo"))
		}
	}

	desde := " from (" + clienteSelect + " where " + strings.Join(where, " and ") + ") as c"
	total, err := db.SelectOne[int](ctx, "select count(*)"+desde, args...)
	if err != nil {
		return Pagina[ClienteRespuesta]{}, err
	}

	sentido := ""
	if c.desc() {
		sentido = " desc"
	}
	categoria := "(select x.Codigo from ClientesCategoria x where x.CalculoId = ? and x.ClienteId = c.Id limit 1)"
	columnas := map[string]string{
		"codigo": "c.Id", "documento": "c.Documento", "tipoDoc": "c.TipoDoc", "nombre": "c.Nombre",
		"direccion": "c.Direccion", "telefono": "c.Telefono", "diaVisita": "c.DiaVisita", "distrito": "c.DistritoNombre",
		"ruta": "c.RutaNombre", "mercado": "c.MercadoNombre", "fechaCreacion": "c.FechaCreacion", "activo": "c.Activo",
	}
	orden := "c.Id desc"
	ordenArgs := []any{}
	if columna, ok := columnas[c.orden()]; ok {
		orden = columna + sentido
	} else if c.orden() == "categoria" {
		// De la A a la F; los que no tienen categoría, al final.
		if c.desc() {
			orden, ordenArgs = categoria+" desc", []any{calculoID}
		} else {
			orden, ordenArgs = "("+categoria+" is null), "+categoria, []any{calculoID, calculoID}
		}
	}

	filas, err := db.Select[clienteFila](ctx, "select c.*"+desde+" order by "+orden+", c.Id limit ? offset ?",
		append(append(args, ordenArgs...), c.porPagina(), (c.pagina()-1)*c.porPagina())...)
	if err != nil {
		return Pagina[ClienteRespuesta]{}, err
	}
	items, err := clienteRespuestas(ctx, filas)
	if err != nil {
		return Pagina[ClienteRespuesta]{}, err
	}
	return Pagina[ClienteRespuesta]{Items: items, Total: total, Pagina: c.pagina(), PorPagina: c.porPagina()}, nil
}

// clienteFecha lee la fecha de un filtro como DateTime.TryParse de .NET con los formatos que manda el panel.
func clienteFecha(texto string) (time.Time, bool) {
	texto = strings.TrimSpace(texto)
	for _, formato := range []string{"2006-01-02", time.RFC3339Nano, "2006-01-02T15:04:05.999999999", "2006-01-02T15:04", "2006-01-02 15:04:05", "02/01/2006"} {
		if t, err := time.Parse(formato, texto); err == nil {
			return t.UTC(), true
		}
	}
	return time.Time{}, false
}

// BuscarClientes es el selector de cliente de Pedidos y Notas de venta: una página de coincidencias activas.
func BuscarClientes(ctx context.Context, c ClienteConsulta, para string) (Pagina[ClienteOpcion], error) {
	acotar, rutas, err := clienteAlcanceSelector(ctx, clienteSubmoduloDe(para))
	if err != nil {
		return Pagina[ClienteOpcion]{}, err
	}
	filtroRutas, args := clienteFiltroRutas("c", acotar, rutas)
	where := []string{"c.Activo = 1", filtroRutas}

	if c.Buscar != nil && strings.TrimSpace(*c.Buscar) != "" {
		like := "%" + strings.TrimSpace(*c.Buscar) + "%"
		where = append(where, `(c.Id = ? or c.Nombre like ? or c.Documento like ?
			or (c.NombreAlterno is not null and c.NombreAlterno like ?)
			or (c.DocumentoAlterno is not null and c.DocumentoAlterno like ?)
			or (d.Id is not null and d.Nombre like ?) or (r.Id is not null and r.Nombre like ?))`)
		args = append(args, clienteCodigoID(*c.Buscar), like, like, like, like, like, like)
	}
	if v := c.valorDe("documento"); v != "" {
		where = append(where, "(c.Documento like ? or (c.DocumentoAlterno is not null and c.DocumentoAlterno like ?))")
		args = append(args, "%"+v+"%", "%"+v+"%")
	}
	if v := c.valorDe("nombre"); v != "" {
		where = append(where, "(c.Nombre like ? or (c.NombreAlterno is not null and c.NombreAlterno like ?))")
		args = append(args, "%"+v+"%", "%"+v+"%")
	}
	if v := c.valorDe("distrito"); v != "" {
		where, args = append(where, "d.Id is not null and d.Nombre like ?"), append(args, "%"+v+"%")
	}
	if v := c.valorDe("ruta"); v != "" {
		where, args = append(where, "r.Id is not null and r.Nombre like ?"), append(args, "%"+v+"%")
	}

	desde := ` from Clientes c left join Distritos d on d.Id = c.DistritoId left join Rutas r on r.Id = c.RutaId
		left join Mercados m on m.Id = c.MercadoId where ` + strings.Join(where, " and ")
	total, err := db.SelectOne[int](ctx, "select count(*)"+desde, args...)
	if err != nil {
		return Pagina[ClienteOpcion]{}, err
	}

	orden := map[string]string{"documento": "c.Documento", "distrito": "d.Nombre", "ruta": "r.Nombre"}[c.orden()]
	if orden == "" {
		orden = "c.Nombre"
	}
	if c.desc() {
		orden += " desc"
	}
	items, err := db.Select[ClienteOpcion](ctx, `select c.Id, c.Documento, c.TipoDoc, c.Nombre, d.Nombre as Distrito,
		r.Nombre as Ruta, m.Nombre as Mercado, c.ListaPrecioId, null as Direccion, null as DiaVisita`+desde+
		" order by "+orden+", c.Id limit ? offset ?", append(args, c.porPagina(), (c.pagina()-1)*c.porPagina())...)
	if err != nil {
		return Pagina[ClienteOpcion]{}, err
	}
	return Pagina[ClienteOpcion]{Items: clienteConDeuda(ctx, items), Total: total, Pagina: c.pagina(), PorPagina: c.porPagina()}, nil
}

// SelectorClientes es el selector del APK: todos los que se pueden elegir, solo con lo que el selector muestra.
func SelectorClientes(ctx context.Context, para string) ([]ClienteOpcion, error) {
	acotar, rutas, err := clienteAlcanceSelector(ctx, clienteSubmoduloDe(para))
	if err != nil {
		return nil, err
	}
	filtroRutas, args := clienteFiltroRutas("c", acotar, rutas)
	items, err := db.Select[ClienteOpcion](ctx, `select c.Id, c.Documento, c.TipoDoc, c.Nombre, d.Nombre as Distrito,
		r.Nombre as Ruta, m.Nombre as Mercado, c.ListaPrecioId, c.Direccion, c.DiaVisita
		from Clientes c left join Distritos d on d.Id = c.DistritoId left join Rutas r on r.Id = c.RutaId
		left join Mercados m on m.Id = c.MercadoId where c.Activo = 1 and `+filtroRutas+" order by c.Nombre", args...)
	if err != nil {
		return nil, err
	}
	return clienteConDeuda(ctx, items), nil
}

// clienteConDeuda le pone a cada cliente lo que debe hoy, para avisarlo al elegirlo: quien vende tiene que
// saberlo antes de cargarle más. Si no se puede calcular, el selector sigue sin el aviso.
func clienteConDeuda(ctx context.Context, clientes []ClienteOpcion) []ClienteOpcion {
	ids := make([]int64, len(clientes))
	for i := range clientes {
		clientes[i].Activo = true
		clientes[i].DeudaPendiente = net.DeEntero(0)
		ids[i] = clientes[i].ID
	}
	if len(ids) == 0 {
		return clientes
	}

	type nota struct {
		ClienteID int64       `db:"ClienteId"`
		Total     net.Decimal `db:"Total"`
		Pagado    net.Decimal `db:"Pagado"`
	}
	// La misma cuenta que Cuentas por cobrar: líneas menos recojos, a centavos, menos lo pagado.
	notas, err := db.Select[nota](ctx, `select ClienteId, Total, Pagado from (
		select n.ClienteId,
			coalesce((select sum(d.CantidadPresentacion * d.PrecioPresentacion) from NotaVentaDetalle d
				where d.NotaVentaId = n.Id and d.Anulado = 0), 0)
			- coalesce((select sum(r.Importe) from RecojosVenta r where r.NotaVentaId = n.Id and r.Estado <> ?), 0) as Total,
			coalesce((select sum(p.Monto) from PagoVenta p where p.NotaVentaId = n.Id and p.Anulado = 0), 0) as Pagado
		from NotasVenta n
		where n.Estado = ? and n.FormaPago = ? and n.ClienteId in (?)) as x
		where round(Total, 2) > Pagado`,
		models.RecojoAnulado, models.NotaVentaConfirmada, models.PagoCredito, db.In(ids))
	if err != nil {
		return clientes
	}

	saldos := map[int64]net.Decimal{}
	documentos := map[int64]int{}
	for _, n := range notas {
		s, ok := saldos[n.ClienteID]
		if !ok {
			s = net.DeEntero(0)
		}
		saldos[n.ClienteID] = s.Mas(n.Total.Redondear(2).Menos(n.Pagado))
		documentos[n.ClienteID]++
	}
	for i := range clientes {
		if s, ok := saldos[clientes[i].ID]; ok {
			if s = s.Redondear(2); s.Signo() > 0 {
				clientes[i].DeudaPendiente = s
				clientes[i].DocumentosPendientes = documentos[clientes[i].ID]
			}
		}
	}
	return clientes
}

// ResumenClientes son los contadores y los valores de filtro del listado completo.
func ResumenClientes(ctx context.Context) (ClientesResumen, error) {
	var r ClientesResumen
	type conteo struct {
		Activos      int `db:"Activos"`
		Desactivados int `db:"Desactivados"`
		ConRuta      int `db:"ConRuta"`
		Rutas        int `db:"Rutas"`
	}
	n, err := db.SelectOne[conteo](ctx, `select cast(coalesce(sum(Activo = 1), 0) as signed) as Activos,
		cast(coalesce(sum(Activo = 0), 0) as signed) as Desactivados,
		cast(coalesce(sum(Activo = 1 and RutaId is not null), 0) as signed) as ConRuta,
		count(distinct case when Activo = 1 then RutaId end) as Rutas from Clientes`)
	if err != nil {
		return r, err
	}
	r.Activos, r.Desactivados, r.ConRuta, r.Rutas = n.Activos, n.Desactivados, n.ConRuta, n.Rutas

	distintos := func(columna, join string) ([]string, error) {
		lista, err := db.Select[string](ctx, "select distinct "+columna+" as v from Clientes c "+join+
			" where "+columna+" is not null and "+columna+" <> '' order by v")
		if lista == nil {
			lista = []string{}
		}
		return lista, err
	}
	if r.Direcciones, err = distintos("c.Direccion", ""); err != nil {
		return r, err
	}
	if r.Distritos, err = distintos("d.Nombre", "left join Distritos d on d.Id = c.DistritoId"); err != nil {
		return r, err
	}
	if r.RutasNombres, err = distintos("r.Nombre", "left join Rutas r on r.Id = c.RutaId"); err != nil {
		return r, err
	}
	r.Mercados, err = distintos("m.Nombre", "left join Mercados m on m.Id = c.MercadoId")
	return r, err
}

func clienteRespuesta(ctx context.Context, f clienteFila) (ClienteRespuesta, error) {
	lista, err := clienteRespuestas(ctx, []clienteFila{f})
	if err != nil {
		return ClienteRespuesta{}, err
	}
	return lista[0], nil
}

// clienteRespuestas arma la ficha de cada cliente con quién atiende su ruta y la categoría que rige hoy.
func clienteRespuestas(ctx context.Context, filas []clienteFila) ([]ClienteRespuesta, error) {
	lista := make([]ClienteRespuesta, len(filas))
	if len(filas) == 0 {
		return lista, nil
	}

	type vendedor struct {
		RutaID  int64  `db:"RutaId"`
		Nombres string `db:"Nombres"`
	}
	vendedores, err := db.Select[vendedor](ctx, `select ur.RutaId, group_concat(u.Nombre order by u.Nombre separator ', ') as Nombres
		from UsuarioRutas ur join Usuarios u on u.Id = ur.UsuarioId where u.Activo = 1 group by ur.RutaId`)
	if err != nil {
		return nil, err
	}
	porRuta := map[int64]string{}
	for _, v := range vendedores {
		porRuta[v.RutaID] = v.Nombres
	}
	categorias, err := clienteCategoriasVigentes(ctx)
	if err != nil {
		return nil, err
	}

	for i, f := range filas {
		c := f.Cliente
		r := ClienteRespuesta{
			ID: c.ID, Codigo: clienteCodigoDe(c.ID), Documento: c.Documento, TipoDoc: c.TipoDoc,
			DocumentoAlterno: c.DocumentoAlterno, TipoDocAlterno: c.TipoDocAlterno, NombreAlterno: c.NombreAlterno,
			Nombre: c.Nombre, Direccion: c.Direccion, DistritoID: c.DistritoId, Distrito: f.DistritoNombre,
			ProvinciaID: f.ProvinciaID, Provincia: f.ProvinciaNombre, DepartamentoID: f.DepartamentoID,
			Departamento: f.DepartamentoNombre, Telefono: c.Telefono, Email: c.Email, DiaVisita: c.DiaVisita,
			RutaID: c.RutaId, Ruta: f.RutaNombre, MercadoID: c.MercadoId, Mercado: f.MercadoNombre,
			ListaPrecioID: c.ListaPrecioId, ListaPrecio: f.ListaPrecioNombre, Activo: c.Activo, FechaCreacion: c.FechaCreacion,
		}
		if c.RutaId != nil {
			if v, ok := porRuta[*c.RutaId]; ok {
				r.Vendedor = &v
			}
		}
		if cat, ok := categorias[c.ID]; ok {
			r.CategoriaCodigo, r.CategoriaNombre, r.CategoriaColor = &cat.codigo, &cat.nombre, &cat.color
		}
		lista[i] = r
	}
	return lista, nil
}

// clienteCodigoDe es el código con que se identifica al cliente: sale del Id, no se guarda.
func clienteCodigoDe(id int64) string { return fmt.Sprintf("CLI%05d", id) }

var errSinCategoria = errors.New("ninguna categoría alcanza ese monto")

type clienteCategoria struct{ codigo, nombre, color string }

// clienteCalculoVigente es el cálculo de categorización que rige hoy: el más reciente que ya empezó.
func clienteCalculoVigente(ctx context.Context) (*models.CalculoCategorizacion, error) {
	lista, err := db.Select[models.CalculoCategorizacion](ctx,
		"select * from CalculosCategorizacion where VigenteDesde <= ? order by VigenteDesde desc, CalculadoEn desc limit 1", zona.Hoy())
	if err != nil || len(lista) == 0 {
		return nil, err
	}
	return &lista[0], nil
}

// clienteCategoriasVigentes es la categoría que rige hoy para cada cliente que entró en el cálculo vigente.
func clienteCategoriasVigentes(ctx context.Context) (map[int64]clienteCategoria, error) {
	vigente, err := clienteCalculoVigente(ctx)
	if err != nil || vigente == nil {
		return map[int64]clienteCategoria{}, err
	}
	catalogo, err := db.Select[models.CategoriaCliente](ctx, "select * from CategoriasCliente")
	if err != nil {
		return nil, err
	}
	porCodigo := map[string]clienteCategoria{}
	for _, c := range catalogo {
		porCodigo[c.Codigo] = clienteCategoria{c.Codigo, c.Nombre, c.Color}
	}
	filas, err := db.Select[models.ClienteCategoria](ctx, "select * from ClientesCategoria where CalculoId = ?", vigente.ID)
	if err != nil {
		return nil, err
	}
	resultado := map[int64]clienteCategoria{}
	for _, f := range filas {
		cat, ok := porCodigo[f.Codigo]
		if !ok {
			cat = clienteCategoria{f.Codigo, f.Codigo, "slate"}
		}
		resultado[f.ClienteId] = cat
	}
	return resultado, nil
}

// clienteCompletarCategoria le da categoría en el acto a un cliente activo que no la tenía, con lo que compró
// en el ciclo evaluado. Si falla no impide guardar el cliente: el proceso diario lo completa.
func clienteCompletarCategoria(ctx context.Context, c models.Cliente) {
	if !c.Activo {
		return
	}
	_ = clienteCompletarSinCategoria(ctx, []int64{c.ID})
}

func clienteCompletarSinCategoria(ctx context.Context, ids []int64) error {
	_, err := CompletarSinCategoria(ctx, ids)
	return err
}
