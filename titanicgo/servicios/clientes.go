package servicios

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/permisos"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

// Clientes (ClienteService en .NET). El alcance en Clientes limita lo que se TOCA, no lo que se ve: el padrón
// completo hace falta para no dar de alta por segunda vez a alguien que ya existe a nombre de otro vendedor.
// "Los que tienes asignados" son los de tu ruta: el cliente pertenece a una ruta y la ruta a quien la tiene a
// cargo. Se comprueba sobre el cliente guardado y otra vez tras aplicar los cambios, para que no se pueda
// mover un cliente a una ruta ajena.

const (
	clienteTipoDNI    = "DNI"
	clienteTipoRUC    = "RUC"
	clienteTipoCodigo = "CODIGO"

	clienteTokenInvitacion = "INVITACION"
)

var clienteDias = []string{"LUNES", "MARTES", "MIERCOLES", "JUEVES", "VIERNES", "SABADO", "DOMINGO"}

// ClienteDatos es lo que llega al crear, editar o importar un cliente.
type ClienteDatos struct {
	Documento        string  `json:"documento"`
	TipoDoc          *string `json:"tipoDoc"`
	DocumentoAlterno *string `json:"documentoAlterno"`
	NombreAlterno    *string `json:"nombreAlterno"`
	Nombre           string  `json:"nombre"`
	Direccion        *string `json:"direccion"`
	DistritoID       *int64  `json:"distritoId"`
	DistritoNombre   *string `json:"distritoNombre"`
	Telefono         *string `json:"telefono"`
	Email            *string `json:"email"`
	DiaVisita        *string `json:"diaVisita"`
	RutaID           *int64  `json:"rutaId"`
	RutaNombre       *string `json:"rutaNombre"`
	VendedorID       *int64  `json:"vendedorId"`
	ListaPrecioID    *int64  `json:"listaPrecioId"`
	MercadoID        *int64  `json:"mercadoId"`
	MercadoNombre    *string `json:"mercadoNombre"`
	Activo           bool    `json:"activo"`
}

type ClienteRespuesta struct {
	ID               int64     `json:"id"`
	Codigo           string    `json:"codigo"`
	Documento        string    `json:"documento"`
	TipoDoc          string    `json:"tipoDoc"`
	DocumentoAlterno *string   `json:"documentoAlterno"`
	TipoDocAlterno   *string   `json:"tipoDocAlterno"`
	NombreAlterno    *string   `json:"nombreAlterno"`
	Nombre           string    `json:"nombre"`
	Direccion        *string   `json:"direccion"`
	DistritoID       *int64    `json:"distritoId"`
	Distrito         *string   `json:"distrito"`
	ProvinciaID      *int64    `json:"provinciaId"`
	Provincia        *string   `json:"provincia"`
	DepartamentoID   *int64    `json:"departamentoId"`
	Departamento     *string   `json:"departamento"`
	Telefono         *string   `json:"telefono"`
	Email            *string   `json:"email"`
	DiaVisita        *string   `json:"diaVisita"`
	RutaID           *int64    `json:"rutaId"`
	Ruta             *string   `json:"ruta"`
	MercadoID        *int64    `json:"mercadoId"`
	Mercado          *string   `json:"mercado"`
	VendedorID       *int64    `json:"vendedorId"`
	ListaPrecioID    *int64    `json:"listaPrecioId"`
	ListaPrecio      *string   `json:"listaPrecio"`
	Vendedor         *string   `json:"vendedor"`
	Activo           bool      `json:"activo"`
	FechaCreacion    net.Fecha `json:"fechaCreacion"`
	CategoriaCodigo  *string   `json:"categoriaCodigo"`
	CategoriaNombre  *string   `json:"categoriaNombre"`
	CategoriaColor   *string   `json:"categoriaColor"`
}

// clienteFila es un cliente con los nombres de lo que referencia, como lo trae la consulta con sus joins.
type clienteFila struct {
	models.Cliente
	DistritoNombre     *string `db:"DistritoNombre"`
	ProvinciaID        *int64  `db:"ProvinciaId"`
	ProvinciaNombre    *string `db:"ProvinciaNombre"`
	DepartamentoID     *int64  `db:"DepartamentoId"`
	DepartamentoNombre *string `db:"DepartamentoNombre"`
	RutaNombre         *string `db:"RutaNombre"`
	MercadoNombre      *string `db:"MercadoNombre"`
	ListaPrecioNombre  *string `db:"ListaPrecioNombre"`
}

const clienteSelect = `select c.*, d.Nombre as DistritoNombre, d.ProvinciaId, p.Nombre as ProvinciaNombre,
	p.DepartamentoId, dep.Nombre as DepartamentoNombre, r.Nombre as RutaNombre, m.Nombre as MercadoNombre,
	lp.Nombre as ListaPrecioNombre
	from Clientes c
	left join Distritos d on d.Id = c.DistritoId
	left join Provincias p on p.Id = d.ProvinciaId
	left join Departamentos dep on dep.Id = p.DepartamentoId
	left join Rutas r on r.Id = c.RutaId
	left join Mercados m on m.Id = c.MercadoId
	left join ListasPrecio lp on lp.Id = c.ListaPrecioId`

// Clientes son todos, sin paginar, inactivos incluidos (si no, uno desactivado ya no se podría reactivar).
// Con para=pedidos o para=notaventa se acota a las rutas de quien vende si su alcance es "mis clientes".
func Clientes(ctx context.Context, para string) ([]ClienteRespuesta, error) {
	acotar, rutas, err := clienteAlcanceSelector(ctx, clienteSubmoduloDe(para))
	if err != nil {
		return nil, err
	}
	where, args := clienteFiltroRutas("c", acotar, rutas)
	filas, err := db.Select[clienteFila](ctx, clienteSelect+" where "+where+" order by c.Activo desc, c.Nombre, c.Id", args...)
	if err != nil {
		return nil, err
	}
	return clienteRespuestas(ctx, filas)
}

func Cliente(ctx context.Context, id int64) (ClienteRespuesta, error) {
	f, err := clienteOError(ctx, id)
	if err != nil {
		return ClienteRespuesta{}, err
	}
	return clienteRespuesta(ctx, f)
}

func CrearCliente(ctx context.Context, d ClienteDatos) (ClienteRespuesta, error) {
	if err := d.validar(); err != nil {
		return ClienteRespuesta{}, err
	}
	if err := clienteDocumentoLibre(ctx, d.Documento, 0, "Ya existe un cliente con ese documento"); err != nil {
		return ClienteRespuesta{}, err
	}
	if err := clienteAlternoLibre(ctx, d, 0); err != nil {
		return ClienteRespuesta{}, err
	}

	c := models.Cliente{Activo: true, FechaCreacion: net.Ahora()}
	if err := clienteAplicar(ctx, &c, d); err != nil {
		return ClienteRespuesta{}, err
	}
	if err := clienteExigirAlcance(ctx, c, "Solo puedes modificar los clientes de tus rutas"); err != nil {
		return ClienteRespuesta{}, err
	}
	if err := model.Create(ctx, &c); err != nil {
		return ClienteRespuesta{}, err
	}
	clienteCompletarCategoria(ctx, c)

	r, err := Cliente(ctx, c.ID)
	if err != nil {
		return ClienteRespuesta{}, err
	}
	tiemporeal.Avisar("clientes", "creado", r)
	return r, nil
}

func EditarCliente(ctx context.Context, id int64, d ClienteDatos) (ClienteRespuesta, error) {
	if err := d.validar(); err != nil {
		return ClienteRespuesta{}, err
	}
	f, err := clienteOError(ctx, id)
	if err != nil {
		return ClienteRespuesta{}, err
	}
	c := f.Cliente
	if err := clienteExigirAlcance(ctx, c, "Solo puedes modificar los clientes de tus rutas"); err != nil {
		return ClienteRespuesta{}, err
	}
	if err := clienteDocumentoLibre(ctx, d.Documento, id, "Ya existe un cliente con ese documento"); err != nil {
		return ClienteRespuesta{}, err
	}
	if err := clienteAlternoLibre(ctx, d, id); err != nil {
		return ClienteRespuesta{}, err
	}
	if err := clienteAplicar(ctx, &c, d); err != nil {
		return ClienteRespuesta{}, err
	}
	if err := clienteExigirAlcance(ctx, c, "Solo puedes modificar los clientes de tus rutas"); err != nil {
		return ClienteRespuesta{}, err
	}
	c.Activo = d.Activo
	if err := model.Save(ctx, &c); err != nil {
		return ClienteRespuesta{}, err
	}
	clienteCompletarCategoria(ctx, c)

	r, err := Cliente(ctx, id)
	if err != nil {
		return ClienteRespuesta{}, err
	}
	tiemporeal.Avisar("clientes", "actualizado", r)
	return r, nil
}

// CambiarEstadoCliente activa o desactiva sin borrar: deja de usarse pero conserva su historial.
func CambiarEstadoCliente(ctx context.Context, id int64, activo bool) (ClienteRespuesta, error) {
	f, err := clienteOError(ctx, id)
	if err != nil {
		return ClienteRespuesta{}, err
	}
	c := f.Cliente
	if err := clienteExigirAlcance(ctx, c, "Solo puedes modificar los clientes de tus rutas"); err != nil {
		return ClienteRespuesta{}, err
	}
	if c.Activo == activo {
		return clienteRespuesta(ctx, f)
	}

	c.Activo = activo
	if err := model.Save(ctx, &c); err != nil {
		return ClienteRespuesta{}, err
	}
	clienteCompletarCategoria(ctx, c)
	r, err := Cliente(ctx, id)
	if err != nil {
		return ClienteRespuesta{}, err
	}
	tiemporeal.Avisar("clientes", "estado", r)
	return r, nil
}

// EliminarCliente borra solo si no tiene historial: con pedidos o ventas se desactiva, para no perderlos.
func EliminarCliente(ctx context.Context, id int64) error {
	f, err := clienteOError(ctx, id)
	if err != nil {
		return err
	}
	c := f.Cliente
	if err := clienteExigirAlcance(ctx, c, "Solo puedes modificar los clientes de tus rutas"); err != nil {
		return err
	}

	historial := []string{}
	for _, h := range []struct{ tabla, nombre string }{
		{"Pedidos", "pedidos"}, {"NotasVenta", "notas de venta"}, {"GestionesCliente", "gestiones"}, {"Cotizaciones", "cotizaciones"},
	} {
		n, err := db.SelectOne[int](ctx, "select count(*) from "+h.tabla+" where ClienteId = ?", id)
		if err != nil {
			return err
		}
		if n > 0 {
			historial = append(historial, h.nombre)
		}
	}
	if len(historial) > 0 {
		return errores.Conflicto("No se puede eliminar: el cliente tiene %s registrados. Desactívalo para que no aparezca en nuevas operaciones.", clienteEnumerar(historial))
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		// La categoría es calculada: sin borrarla antes, la base rechaza el borrado. Su cálculo deja de contarlo.
		calculos, err := db.Select[int64](ctx, "select CalculoId from ClientesCategoria where ClienteId = ?", id)
		if err != nil {
			return err
		}
		for _, calculoID := range calculos {
			lista, err := db.Select[models.CalculoCategorizacion](ctx, "select * from CalculosCategorizacion where Id = ?", calculoID)
			if err != nil {
				return err
			}
			if len(lista) == 1 {
				calculo := lista[0]
				calculo.Clientes = max(0, calculo.Clientes-1)
				if err := model.Save(ctx, &calculo); err != nil {
					return err
				}
			}
		}
		if _, err := db.Exec(ctx, "delete from ClientesCategoria where ClienteId = ?", id); err != nil {
			return err
		}
		return model.Delete(ctx, &c)
	})
	if err != nil {
		return err
	}
	tiemporeal.Avisar("clientes", "eliminado", map[string]int64{"id": id})
	return nil
}

func clienteEnumerar(partes []string) string {
	if len(partes) == 1 {
		return partes[0]
	}
	return strings.Join(partes[:len(partes)-1], ", ") + " y " + partes[len(partes)-1]
}

func clienteOError(ctx context.Context, id int64) (clienteFila, error) {
	filas, err := db.Select[clienteFila](ctx, clienteSelect+" where c.Id = ?", id)
	if err != nil {
		return clienteFila{}, err
	}
	if len(filas) == 0 {
		return clienteFila{}, errores.NoEncontrado("Cliente no encontrado")
	}
	return filas[0], nil
}

// clienteExigirAlcance deja tocar el cliente solo si es de las rutas de quien opera, cuando su alcance en
// Clientes no es "todos". Sin usuario (procesos internos) no se restringe.
func clienteExigirAlcance(ctx context.Context, c models.Cliente, mensaje string) error {
	u := models.UsuarioActual(ctx)
	if u == nil {
		return nil
	}
	alcance, err := permisos.Alcance(ctx, u.ID, "maestros.clientes")
	if err != nil || alcance == permisos.AlcanceTodos {
		return err
	}
	rutas, err := clienteRutasDe(ctx, u.ID)
	if err != nil {
		return err
	}
	if c.RutaId == nil || !contiene(rutas, *c.RutaId) {
		return errores.Prohibido("%s", mensaje)
	}
	return nil
}

func contiene(lista []int64, x int64) bool {
	for _, v := range lista {
		if v == x {
			return true
		}
	}
	return false
}

func clienteRutasDe(ctx context.Context, usuarioID int64) ([]int64, error) {
	return db.Select[int64](ctx, "select RutaId from UsuarioRutas where UsuarioId = ?", usuarioID)
}

func clienteSubmoduloDe(para string) string {
	switch para {
	case "pedidos":
		return "fact.pedidos"
	case "notaventa":
		return "fact.notaventa"
	}
	return ""
}

// clienteAlcanceSelector dice si el selector de ese submódulo se acota a las rutas de quien vende: con
// alcance "mis clientes", solo los de sus rutas (ninguno si no tiene).
func clienteAlcanceSelector(ctx context.Context, submodulo string) (bool, []int64, error) {
	u := models.UsuarioActual(ctx)
	if submodulo == "" || u == nil {
		return false, nil, nil
	}
	alcance, err := permisos.Alcance(ctx, u.ID, submodulo)
	if err != nil {
		return false, nil, err
	}
	if alcance == permisos.AlcanceTodos || alcance == permisos.AlcancePropios {
		return false, nil, nil
	}
	rutas, err := clienteRutasDe(ctx, u.ID)
	return true, rutas, err
}

func clienteFiltroRutas(alias string, acotar bool, rutas []int64) (string, []any) {
	if !acotar {
		return "1 = 1", nil
	}
	if len(rutas) == 0 {
		return "1 = 0", nil
	}
	return alias + ".RutaId in (?)", []any{db.In(rutas)}
}

func clienteDocumentoLibre(ctx context.Context, documento string, excepto int64, mensaje string) error {
	n, err := db.SelectOne[int](ctx,
		"select count(*) from Clientes where (Documento = ? or DocumentoAlterno = ?) and Id <> ?", documento, documento, excepto)
	if err != nil {
		return err
	}
	if n > 0 {
		return errores.Conflicto("%s", mensaje)
	}
	return nil
}

// clienteAlternoLibre: el segundo documento tampoco puede ser el de otro cliente (ni principal ni segundo).
func clienteAlternoLibre(ctx context.Context, d ClienteDatos, excepto int64) error {
	if d.DocumentoAlterno == nil {
		return nil
	}
	alterno := strings.TrimSpace(*d.DocumentoAlterno)
	if alterno == "" {
		return nil
	}
	if alterno == strings.TrimSpace(d.Documento) {
		return errores.Invalido("El segundo documento no puede ser igual al primero")
	}
	return clienteDocumentoLibre(ctx, alterno, excepto, "Ya existe un cliente con ese segundo documento")
}

func clienteAplicar(ctx context.Context, c *models.Cliente, d ClienteDatos) error {
	mercado, err := clienteResolverMercado(ctx, d)
	if err != nil {
		return err
	}
	ruta, err := clienteResolverRuta(ctx, d)
	if err != nil {
		return err
	}
	distrito, err := clienteResolverDistrito(ctx, d)
	if err != nil {
		return err
	}
	lista, err := clienteResolverLista(ctx, d)
	if err != nil {
		return err
	}

	c.Documento = strings.TrimSpace(d.Documento)
	// Si el usuario eligió el tipo se respeta; si no (importación), se deduce del largo.
	if d.TipoDoc == nil || strings.TrimSpace(*d.TipoDoc) == "" {
		c.TipoDoc = clienteDeducirTipo(c.Documento)
	} else {
		c.TipoDoc = strings.ToUpper(strings.TrimSpace(*d.TipoDoc))
	}
	alterno := clienteLimpiar(d.DocumentoAlterno)
	c.DocumentoAlterno = alterno
	c.TipoDocAlterno = nil
	if alterno != nil {
		tipo := clienteDeducirTipo(*alterno)
		c.TipoDocAlterno = &tipo
	}
	c.Nombre = strings.TrimSpace(d.Nombre)
	// Sin segundo documento no hay a qué nombre asociarlo; igual al principal, no aporta nada.
	c.NombreAlterno = nil
	if alterno != nil {
		if n := clienteLimpiar(d.NombreAlterno); n != nil && *n != c.Nombre {
			c.NombreAlterno = n
		}
	}
	c.Direccion = clienteLimpiar(d.Direccion)
	c.DistritoId = distrito
	c.Telefono = clienteLimpiar(d.Telefono)
	c.Email = clienteLimpiar(d.Email)
	c.DiaVisita = clienteNormalizarDia(d.DiaVisita)
	c.RutaId = ruta
	c.MercadoId = mercado
	// Ya no se asigna vendedor al cliente: lo tiene la ruta. VendedorId queda como estaba.
	c.ListaPrecioId = lista
	return nil
}

// clienteResolverLista: vacío o 0 es "la predeterminada", que resuelve la venta: se guarda nulo para que el
// cliente siga a la predeterminada si mañana cambia.
func clienteResolverLista(ctx context.Context, d ClienteDatos) (*int64, error) {
	if d.ListaPrecioID == nil || *d.ListaPrecioID <= 0 {
		return nil, nil
	}
	listas, err := db.Select[models.ListaPrecio](ctx, "select * from ListasPrecio where Id = ?", *d.ListaPrecioID)
	if err != nil {
		return nil, err
	}
	if len(listas) == 0 {
		return nil, errores.Invalido("La lista de precios indicada no existe")
	}
	if !listas[0].Activo {
		return nil, errores.Invalido("La lista '%s' está desactivada", listas[0].Nombre)
	}
	return &listas[0].ID, nil
}

// clienteResolverMercado: con id valida que exista y esté activo; con nombre (importación) busca uno igual
// sin importar mayúsculas o lo crea. Sin ninguno, no hay mercado.
func clienteResolverMercado(ctx context.Context, d ClienteDatos) (*int64, error) {
	if d.MercadoID != nil {
		lista, err := db.Select[models.Mercado](ctx, "select * from Mercados where Id = ?", *d.MercadoID)
		if err != nil {
			return nil, err
		}
		if len(lista) == 0 {
			return nil, errores.Invalido("El mercado indicado no existe")
		}
		if !lista[0].Activo {
			return nil, errores.Invalido("El mercado indicado está desactivado")
		}
		return &lista[0].ID, nil
	}
	nombre := clienteLimpiar(d.MercadoNombre)
	if nombre == nil {
		return nil, nil
	}
	existentes, err := db.Select[models.Mercado](ctx, "select * from Mercados order by Activo desc, Nombre")
	if err != nil {
		return nil, err
	}
	for _, m := range existentes {
		if strings.EqualFold(m.Nombre, *nombre) {
			return &m.ID, nil
		}
	}
	m := models.Mercado{Nombre: *nombre, Activo: true, FechaCreacion: net.Ahora()}
	if err := model.Create(ctx, &m); err != nil {
		return nil, err
	}
	return &m.ID, nil
}

func clienteResolverRuta(ctx context.Context, d ClienteDatos) (*int64, error) {
	if d.RutaID != nil {
		lista, err := db.Select[models.Ruta](ctx, "select * from Rutas where Id = ?", *d.RutaID)
		if err != nil {
			return nil, err
		}
		if len(lista) == 0 {
			return nil, errores.Invalido("La ruta indicada no existe")
		}
		if !lista[0].Activo {
			return nil, errores.Invalido("La ruta indicada está desactivada")
		}
		return &lista[0].ID, nil
	}
	nombre := clienteLimpiar(d.RutaNombre)
	if nombre == nil {
		return nil, nil
	}
	existentes, err := db.Select[models.Ruta](ctx, "select * from Rutas order by Activo desc, Nombre")
	if err != nil {
		return nil, err
	}
	for _, r := range existentes {
		if strings.EqualFold(r.Nombre, *nombre) {
			return &r.ID, nil
		}
	}
	r := models.Ruta{Nombre: *nombre, Activo: true, FechaCreacion: net.Ahora()}
	if err := model.Create(ctx, &r); err != nil {
		return nil, err
	}
	return &r.ID, nil
}

// clienteResolverDistrito busca contra el ubigeo oficial. A diferencia de mercado y ruta no crea uno nuevo:
// el catálogo es fijo. Un nombre que no coincide deja el cliente sin distrito.
func clienteResolverDistrito(ctx context.Context, d ClienteDatos) (*int64, error) {
	if d.DistritoID != nil {
		lista, err := db.Select[int64](ctx, "select Id from Distritos where Id = ?", *d.DistritoID)
		if err != nil {
			return nil, err
		}
		if len(lista) == 0 {
			return nil, errores.Invalido("El distrito indicado no existe")
		}
		return &lista[0], nil
	}
	nombre := clienteLimpiar(d.DistritoNombre)
	if nombre == nil {
		return nil, nil
	}
	existentes, err := db.Select[models.Distrito](ctx, "select * from Distritos order by Nombre")
	if err != nil {
		return nil, err
	}
	for _, x := range existentes {
		if strings.EqualFold(x.Nombre, *nombre) {
			return &x.ID, nil
		}
	}
	return nil, nil
}

// clienteLimpiar es texto útil o nulo: recorta y descarta vacíos y el literal "NULL" que traen los Excel.
func clienteLimpiar(texto *string) *string {
	limpio := limpiar(texto)
	if limpio != nil && strings.EqualFold(*limpio, "NULL") {
		return nil
	}
	return limpio
}

// clienteDeducirTipo: 8 dígitos es DNI, 11 es RUC y cualquier otro largo es un código interno del negocio.
func clienteDeducirTipo(documento string) string {
	switch largo(strings.TrimSpace(documento)) {
	case 8:
		return clienteTipoDNI
	case 11:
		return clienteTipoRUC
	}
	return clienteTipoCodigo
}

// clienteNormalizarDia deja el día como se guarda: mayúsculas y sin tilde. No decide si vale.
func clienteNormalizarDia(dia *string) *string {
	if dia == nil || strings.TrimSpace(*dia) == "" {
		return nil
	}
	n := strings.NewReplacer("Á", "A", "É", "E", "Í", "I", "Ó", "O", "Ú", "U").
		Replace(strings.ToUpper(strings.TrimSpace(*dia)))
	return &n
}

var (
	clienteDocumentoValido = regexp.MustCompile(`^[0-9]{3,15}$`)
	clienteAlternoValido   = regexp.MustCompile(`^([0-9]{8}|[0-9]{11})$`)
	clienteCodigo          = regexp.MustCompile(`^([A-Za-z]{3})0*(\d{1,9})$`)
)

// validar replica ClienteValidator de .NET, mensajes y orden incluidos.
func (d ClienteDatos) validar() error {
	vacio := func(s *string) bool { return s == nil || strings.TrimSpace(*s) == "" }
	maximo := func(campo string, s *string, n int) string {
		if s == nil || largo(*s) <= n {
			return ""
		}
		return fmt.Sprintf("'%s' debe ser menor o igual que %d caracteres. Ingresó %d caracteres.", campo, n, largo(*s))
	}

	problemas := []string{
		errores.Si(strings.TrimSpace(d.Documento) == "", "Falta el documento"),
		errores.Si(!clienteDocumentoValido.MatchString(d.Documento), "El documento debe tener entre 3 y 15 dígitos"),
		errores.Si(d.TipoDoc != nil && *d.TipoDoc != clienteTipoDNI && *d.TipoDoc != clienteTipoRUC && *d.TipoDoc != clienteTipoCodigo,
			"Tipo de documento no válido"),
		errores.Si(d.TipoDoc != nil && *d.TipoDoc == clienteTipoDNI && largo(d.Documento) != 8, "El DNI debe tener 8 dígitos"),
		errores.Si(d.TipoDoc != nil && *d.TipoDoc == clienteTipoRUC && largo(d.Documento) != 11, "El RUC debe tener 11 dígitos"),
	}
	if !vacio(d.DocumentoAlterno) {
		principal := clienteDeducirTipo(d.Documento)
		if !vacio(d.TipoDoc) {
			principal = strings.ToUpper(strings.TrimSpace(*d.TipoDoc))
		}
		problemas = append(problemas,
			errores.Si(!clienteAlternoValido.MatchString(*d.DocumentoAlterno),
				"El segundo documento debe ser un DNI (8 dígitos) o un RUC (11 dígitos)"),
			errores.Si(principal == clienteTipoCodigo || clienteDeducirTipo(*d.DocumentoAlterno) == principal,
				"El segundo documento debe ser del otro tipo: un DNI con un RUC, o un RUC con un DNI"))
	}
	problemas = append(problemas,
		errores.Si(strings.TrimSpace(d.Nombre) == "", "Falta el nombre"),
		maximo("Nombre", &d.Nombre, 150),
		maximo("Nombre Alterno", d.NombreAlterno, 150),
		maximo("Direccion", d.Direccion, 250),
		maximo("Distrito Nombre", d.DistritoNombre, 80),
		maximo("Telefono", d.Telefono, 40),
	)
	if !vacio(d.DiaVisita) {
		dia := clienteNormalizarDia(d.DiaVisita)
		valido := false
		for _, x := range clienteDias {
			valido = valido || x == *dia
		}
		problemas = append(problemas, errores.Si(!valido, "El día de visita no es un día de la semana válido"))
	}
	problemas = append(problemas, maximo("Ruta Nombre", d.RutaNombre, 80))
	if !vacio(d.Email) {
		e := *d.Email
		i := strings.Index(e, "@")
		problemas = append(problemas, errores.Si(!(i > 0 && i != len(e)-1 && i == strings.LastIndex(e, "@")),
			"'Email' no es una dirección de correo electrónico válida."))
	}
	problemas = append(problemas, maximo("Email", d.Email, 100))
	return errores.Validar(problemas...)
}

// clienteCodigoID es el Id detrás de un código escrito en el buscador ("cli1468", "CLI01468"), o 0.
func clienteCodigoID(texto string) int64 {
	m := clienteCodigo.FindStringSubmatch(strings.TrimSpace(texto))
	if m == nil || !strings.EqualFold(m[1], "CLI") {
		return 0
	}
	id, err := strconv.ParseInt(m[2], 10, 32)
	if err != nil {
		return 0
	}
	return id
}
