package servicios

import (
	"context"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/support/zona"
	"app/tiemporeal"
)

// Rutas de reparto. El nombre no se repite, y lo que ya está en uso no se elimina: se desactiva, para no
// dejar clientes apuntando a la nada (RutaService en .NET).

// rutaDias es el orden de la semana con el que se listan las salidas (DiaSemana.Todos en .NET).
var rutaDias = []string{"LUNES", "MARTES", "MIERCOLES", "JUEVES", "VIERNES", "SABADO", "DOMINGO"}

type RutaDatos struct {
	Nombre string `json:"nombre"`
	Activo *bool  `json:"activo"`
}

func (d RutaDatos) validar() error {
	return errores.Validar(
		errores.Si(strings.TrimSpace(d.Nombre) == "", "Falta el nombre"),
		catalogoMaximo("Nombre", d.Nombre, 80),
	)
}

type SalidaRuta struct {
	Dia   string `json:"dia"`
	Placa string `json:"placa"`
}

type RutaRespuesta struct {
	ID                   int64        `json:"id"`
	Nombre               string       `json:"nombre"`
	Activo               bool         `json:"activo"`
	Clientes             int64        `json:"clientes"`
	Vendedores           []string     `json:"vendedores"`
	Mercados             []string     `json:"mercados"`
	Salidas              []SalidaRuta `json:"salidas"`
	VentasMes            net.Decimal  `json:"ventasMes"`
	ClientesConCompraMes int          `json:"clientesConCompraMes"`
	PorCobrar            net.Decimal  `json:"porCobrar"`
	ClientesConDeuda     int          `json:"clientesConDeuda"`
}

func Rutas(ctx context.Context) ([]RutaRespuesta, error) {
	rutas, err := db.Select[models.Ruta](ctx, "select * from Rutas order by Activo desc, Nombre")
	if err != nil {
		return nil, err
	}
	clientes, err := rutaClientes(ctx, nil)
	if err != nil {
		return nil, err
	}
	vendedores, err := rutaVendedores(ctx, nil)
	if err != nil {
		return nil, err
	}
	resumen, err := rutaResumen(ctx, zona.InicioDelMes(), nil)
	if err != nil {
		return nil, err
	}
	lista := make([]RutaRespuesta, len(rutas))
	for i, r := range rutas {
		lista[i] = rutaRespuesta(r, clientes[r.ID], vendedores[r.ID], resumen[r.ID])
	}
	return lista, nil
}

func Ruta(ctx context.Context, id int64) (RutaRespuesta, error) {
	r, err := rutaOError(ctx, id)
	if err != nil {
		return RutaRespuesta{}, err
	}
	return rutaCompleta(ctx, r)
}

func CrearRuta(ctx context.Context, d RutaDatos) (RutaRespuesta, error) {
	if err := d.validar(); err != nil {
		return RutaRespuesta{}, err
	}
	nombre := strings.TrimSpace(d.Nombre)
	if err := rutaNombreLibre(ctx, nombre, 0); err != nil {
		return RutaRespuesta{}, err
	}

	r := models.Ruta{Nombre: nombre, Activo: true, FechaCreacion: net.Ahora()}
	if err := model.Create(ctx, &r); err != nil {
		return RutaRespuesta{}, err
	}

	resp := rutaRespuesta(r, 0, nil, nil)
	tiemporeal.Avisar("rutas", "creado", resp)
	return resp, nil
}

func EditarRuta(ctx context.Context, id int64, d RutaDatos) (RutaRespuesta, error) {
	if err := d.validar(); err != nil {
		return RutaRespuesta{}, err
	}
	r, err := rutaOError(ctx, id)
	if err != nil {
		return RutaRespuesta{}, err
	}
	nombre := strings.TrimSpace(d.Nombre)
	if err := rutaNombreLibre(ctx, nombre, id); err != nil {
		return RutaRespuesta{}, err
	}

	r.Nombre = nombre
	r.Activo = d.Activo == nil || *d.Activo
	if err := model.Save(ctx, &r); err != nil {
		return RutaRespuesta{}, err
	}

	resp, err := rutaCompleta(ctx, r)
	if err != nil {
		return RutaRespuesta{}, err
	}
	tiemporeal.Avisar("rutas", "actualizado", resp)
	return resp, nil
}

func rutaOError(ctx context.Context, id int64) (models.Ruta, error) {
	return catalogoBuscar[models.Ruta](ctx, "Rutas", id, "No existe la ruta %d")
}

func rutaNombreLibre(ctx context.Context, nombre string, excepto int64) error {
	n, err := db.SelectOne[int](ctx, "select count(*) from Rutas where Nombre = ? and Id <> ?", nombre, excepto)
	if err != nil {
		return err
	}
	if n > 0 {
		return errores.Conflicto("Ya existe una ruta con ese nombre")
	}
	return nil
}

func rutaCompleta(ctx context.Context, r models.Ruta) (RutaRespuesta, error) {
	clientes, err := rutaClientes(ctx, &r.ID)
	if err != nil {
		return RutaRespuesta{}, err
	}
	vendedores, err := rutaVendedores(ctx, &r.ID)
	if err != nil {
		return RutaRespuesta{}, err
	}
	resumen, err := rutaResumen(ctx, zona.InicioDelMes(), &r.ID)
	if err != nil {
		return RutaRespuesta{}, err
	}
	return rutaRespuesta(r, clientes[r.ID], vendedores[r.ID], resumen[r.ID]), nil
}

func rutaRespuesta(r models.Ruta, clientes int64, vendedores []string, res *rutaResumenDe) RutaRespuesta {
	resp := RutaRespuesta{ID: r.ID, Nombre: r.Nombre, Activo: r.Activo, Clientes: clientes,
		Vendedores: vendedores, Mercados: []string{}, Salidas: []SalidaRuta{},
		VentasMes: net.DeEntero(0), PorCobrar: net.DeEntero(0)}
	if resp.Vendedores == nil {
		resp.Vendedores = []string{}
	}
	if res != nil {
		resp.Mercados, resp.Salidas = res.mercados, res.salidas
		resp.VentasMes, resp.ClientesConCompraMes = res.ventasMes, res.clientesConCompra
		resp.PorCobrar, resp.ClientesConDeuda = res.porCobrar, res.clientesConDeuda
	}
	return resp
}

func rutaClientes(ctx context.Context, id *int64) (map[int64]int64, error) {
	type fila struct {
		RutaID   int64 `db:"RutaId"`
		Cantidad int64 `db:"Cantidad"`
	}
	filas, err := db.Select[fila](ctx, `select RutaId, count(*) as Cantidad from Clientes
		where RutaId is not null and (? is null or RutaId = ?) group by RutaId`, id, id)
	if err != nil {
		return nil, err
	}
	conteo := map[int64]int64{}
	for _, f := range filas {
		conteo[f.RutaID] = f.Cantidad
	}
	return conteo, nil
}

// rutaVendedores son los usuarios que tienen la ruta a cargo: primero los activos, por nombre.
func rutaVendedores(ctx context.Context, id *int64) (map[int64][]string, error) {
	type fila struct {
		RutaID int64  `db:"RutaId"`
		Nombre string `db:"Nombre"`
	}
	filas, err := db.Select[fila](ctx, `select ur.RutaId, u.Nombre from UsuarioRutas ur
		join Usuarios u on u.Id = ur.UsuarioId
		where ? is null or ur.RutaId = ?
		order by u.Activo desc, u.Nombre`, id, id)
	if err != nil {
		return nil, err
	}
	vendedores := map[int64][]string{}
	for _, f := range filas {
		vendedores[f.RutaID] = append(vendedores[f.RutaID], f.Nombre)
	}
	return vendedores, nil
}

type rutaResumenDe struct {
	mercados                            []string
	salidas                             []SalidaRuta
	ventasMes, porCobrar                net.Decimal
	clientesConCompra, clientesConDeuda int
}

// rutaResumen son los mercados de sus clientes activos, las salidas de Flota, lo vendido en el mes y lo que
// deben a crédito, con la misma cuenta del total de una venta que en todo el sistema.
func rutaResumen(ctx context.Context, inicioMes time.Time, id *int64) (map[int64]*rutaResumenDe, error) {
	resumen := map[int64]*rutaResumenDe{}
	de := func(ruta int64) *rutaResumenDe {
		if resumen[ruta] == nil {
			resumen[ruta] = &rutaResumenDe{mercados: []string{}, salidas: []SalidaRuta{},
				ventasMes: net.DeEntero(0), porCobrar: net.DeEntero(0)}
		}
		return resumen[ruta]
	}

	type mercado struct {
		RutaID int64  `db:"RutaId"`
		Nombre string `db:"Nombre"`
	}
	mercados, err := db.Select[mercado](ctx, `select distinct c.RutaId, m.Nombre from Clientes c
		join Mercados m on m.Id = c.MercadoId
		where c.Activo = 1 and c.RutaId is not null and c.MercadoId is not null and (? is null or c.RutaId = ?)
		order by m.Nombre`, id, id)
	if err != nil {
		return nil, err
	}
	for _, m := range mercados {
		r := de(m.RutaID)
		r.mercados = append(r.mercados, m.Nombre)
	}

	type salida struct {
		RutaID int64  `db:"RutaId"`
		Dia    string `db:"Dia"`
		Placa  string `db:"Placa"`
	}
	salidas, err := db.Select[salida](ctx, `select r.RutaId, r.Dia, v.Placa from RecorridosVehiculo r
		join Vehiculos v on v.Id = r.VehiculoId where ? is null or r.RutaId = ? order by v.Placa`, id, id)
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(salidas, func(a, b salida) int {
		return slices.Index(rutaDias, a.Dia) - slices.Index(rutaDias, b.Dia)
	})
	for _, s := range salidas {
		r := de(s.RutaID)
		r.salidas = append(r.salidas, SalidaRuta{Dia: s.Dia, Placa: s.Placa})
	}

	type venta struct {
		RutaID    int64       `db:"RutaId"`
		ClienteID int64       `db:"ClienteId"`
		DelMes    bool        `db:"DelMes"`
		Credito   bool        `db:"Credito"`
		Total     net.Decimal `db:"Total"`
		Pagado    net.Decimal `db:"Pagado"`
	}
	ventas, err := db.Select[venta](ctx, `select c.RutaId, n.ClienteId, n.Fecha >= ? as DelMes, n.FormaPago = ? as Credito,
		coalesce((select sum(d.CantidadPresentacion * d.PrecioPresentacion) from NotaVentaDetalle d
			where d.NotaVentaId = n.Id and d.Anulado = 0), 0)
		- coalesce((select sum(r.Importe) from RecojosVenta r where r.NotaVentaId = n.Id and r.Estado <> ?), 0) as Total,
		coalesce((select sum(p.Monto) from PagoVenta p where p.NotaVentaId = n.Id and p.Anulado = 0), 0) as Pagado
		from NotasVenta n join Clientes c on c.Id = n.ClienteId
		where n.Estado = ? and c.RutaId is not null and (? is null or c.RutaId = ?)
			and (n.Fecha >= ? or n.FormaPago = ?)`,
		inicioMes, models.PagoCredito, models.RecojoAnulado, models.NotaVentaConfirmada, id, id, inicioMes, models.PagoCredito)
	if err != nil {
		return nil, err
	}
	compradores := map[int64]map[int64]bool{}
	deudores := map[int64]map[int64]bool{}
	marcar := func(m map[int64]map[int64]bool, ruta, cliente int64) {
		if m[ruta] == nil {
			m[ruta] = map[int64]bool{}
		}
		m[ruta][cliente] = true
	}
	for _, v := range ventas {
		r := de(v.RutaID)
		total := v.Total.Redondear(2)
		if v.DelMes {
			r.ventasMes = r.ventasMes.Mas(total)
			marcar(compradores, v.RutaID, v.ClienteID)
		}
		if saldo := total.Menos(v.Pagado); v.Credito && saldo.Signo() > 0 {
			r.porCobrar = r.porCobrar.Mas(saldo)
			marcar(deudores, v.RutaID, v.ClienteID)
		}
	}
	for ruta, r := range resumen {
		r.porCobrar = r.porCobrar.Redondear(2)
		r.clientesConCompra = len(compradores[ruta])
		r.clientesConDeuda = len(deudores[ruta])
	}
	return resumen, nil
}
