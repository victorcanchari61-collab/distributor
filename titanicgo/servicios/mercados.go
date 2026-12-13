package servicios

import (
	"context"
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

// Mercados: dónde se entrega. El nombre no se repite, y lo que ya está en uso no se elimina: se desactiva,
// para no dejar clientes apuntando a la nada (MercadoService en .NET).

type MercadoDatos struct {
	Nombre    string  `json:"nombre"`
	Direccion *string `json:"direccion"`
	Distrito  *string `json:"distrito"`
	Activo    *bool   `json:"activo"`
}

func (d MercadoDatos) validar() error {
	return errores.Validar(
		errores.Si(strings.TrimSpace(d.Nombre) == "", "Falta el nombre"),
		errores.Si(largo(d.Nombre) > 80, "'Nombre' debe ser menor o igual que 80 caracteres."),
		errores.Si(d.Direccion != nil && largo(*d.Direccion) > 250, "'Direccion' debe ser menor o igual que 250 caracteres."),
		errores.Si(d.Distrito != nil && largo(*d.Distrito) > 80, "'Distrito' debe ser menor o igual que 80 caracteres."),
	)
}

type MercadoRespuesta struct {
	ID        int64       `json:"id"`
	Nombre    string      `json:"nombre"`
	Direccion *string     `json:"direccion"`
	Distrito  *string     `json:"distrito"`
	Activo    bool        `json:"activo"`
	Clientes  int64       `json:"clientes"`
	Rutas     []string    `json:"rutas"`
	VentasMes net.Decimal `json:"ventasMes"`
	PorCobrar net.Decimal `json:"porCobrar"`
}

func Mercados(ctx context.Context) ([]MercadoRespuesta, error) {
	mercados, err := db.Select[models.Mercado](ctx, "select * from Mercados order by Activo desc, Nombre")
	if err != nil {
		return nil, err
	}
	clientes, err := clientesPorMercado(ctx, nil)
	if err != nil {
		return nil, err
	}
	resumen, err := resumenPorMercado(ctx, zona.InicioDelMes(), nil)
	if err != nil {
		return nil, err
	}
	lista := make([]MercadoRespuesta, len(mercados))
	for i, m := range mercados {
		lista[i] = respuestaMercado(m, clientes[m.ID], resumen[m.ID])
	}
	return lista, nil
}

func Mercado(ctx context.Context, id int64) (MercadoRespuesta, error) {
	m, err := mercadoOError(ctx, id)
	if err != nil {
		return MercadoRespuesta{}, err
	}
	return mercadoCompleto(ctx, m)
}

func CrearMercado(ctx context.Context, d MercadoDatos) (MercadoRespuesta, error) {
	if err := d.validar(); err != nil {
		return MercadoRespuesta{}, err
	}
	nombre := strings.TrimSpace(d.Nombre)
	if err := nombreMercadoLibre(ctx, nombre, 0); err != nil {
		return MercadoRespuesta{}, err
	}

	m := models.Mercado{Nombre: nombre, Direccion: limpiar(d.Direccion), Distrito: limpiar(d.Distrito),
		Activo: true, FechaCreacion: net.Ahora()}
	if err := model.Create(ctx, &m); err != nil {
		return MercadoRespuesta{}, err
	}

	r := respuestaMercado(m, 0, nil)
	tiemporeal.Avisar("mercados", "creado", r)
	return r, nil
}

func EditarMercado(ctx context.Context, id int64, d MercadoDatos) (MercadoRespuesta, error) {
	if err := d.validar(); err != nil {
		return MercadoRespuesta{}, err
	}
	m, err := mercadoOError(ctx, id)
	if err != nil {
		return MercadoRespuesta{}, err
	}
	nombre := strings.TrimSpace(d.Nombre)
	if err := nombreMercadoLibre(ctx, nombre, id); err != nil {
		return MercadoRespuesta{}, err
	}

	m.Nombre, m.Direccion, m.Distrito = nombre, limpiar(d.Direccion), limpiar(d.Distrito)
	m.Activo = d.Activo == nil || *d.Activo
	if err := model.Save(ctx, &m); err != nil {
		return MercadoRespuesta{}, err
	}

	r, err := mercadoCompleto(ctx, m)
	if err != nil {
		return MercadoRespuesta{}, err
	}
	tiemporeal.Avisar("mercados", "actualizado", r)
	return r, nil
}

func mercadoOError(ctx context.Context, id int64) (models.Mercado, error) {
	lista, err := db.Select[models.Mercado](ctx, "select * from Mercados where Id = ?", id)
	if err != nil {
		return models.Mercado{}, err
	}
	if len(lista) == 0 {
		return models.Mercado{}, errores.NoEncontrado("No existe el mercado %d", id)
	}
	return lista[0], nil
}

func mercadoCompleto(ctx context.Context, m models.Mercado) (MercadoRespuesta, error) {
	clientes, err := clientesPorMercado(ctx, &m.ID)
	if err != nil {
		return MercadoRespuesta{}, err
	}
	resumen, err := resumenPorMercado(ctx, zona.InicioDelMes(), &m.ID)
	if err != nil {
		return MercadoRespuesta{}, err
	}
	return respuestaMercado(m, clientes[m.ID], resumen[m.ID]), nil
}

func nombreMercadoLibre(ctx context.Context, nombre string, excepto int64) error {
	n, err := db.SelectOne[int](ctx, "select count(*) from Mercados where Nombre = ? and Id <> ?", nombre, excepto)
	if err != nil {
		return err
	}
	if n > 0 {
		return errores.Conflicto("Ya existe un mercado con ese nombre")
	}
	return nil
}

func respuestaMercado(m models.Mercado, clientes int64, r *resumenMercado) MercadoRespuesta {
	resp := MercadoRespuesta{ID: m.ID, Nombre: m.Nombre, Direccion: m.Direccion, Distrito: m.Distrito,
		Activo: m.Activo, Clientes: clientes, Rutas: []string{}, VentasMes: net.DeEntero(0), PorCobrar: net.DeEntero(0)}
	if r != nil {
		resp.Rutas, resp.VentasMes, resp.PorCobrar = r.rutas, r.ventasMes, r.porCobrar
	}
	return resp
}

func clientesPorMercado(ctx context.Context, id *int64) (map[int64]int64, error) {
	type fila struct {
		MercadoID int64 `db:"MercadoId"`
		Cantidad  int64 `db:"Cantidad"`
	}
	filas, err := db.Select[fila](ctx, `select MercadoId, count(*) as Cantidad from Clientes
		where MercadoId is not null and (? is null or MercadoId = ?) group by MercadoId`, id, id)
	if err != nil {
		return nil, err
	}
	conteo := map[int64]int64{}
	for _, f := range filas {
		conteo[f.MercadoID] = f.Cantidad
	}
	return conteo, nil
}

type resumenMercado struct {
	rutas                []string
	ventasMes, porCobrar net.Decimal
}

// resumenPorMercado son las rutas de sus clientes activos, lo vendido en el mes y lo que deben a crédito,
// con la misma cuenta del total de una venta que en todo el sistema (líneas vigentes menos recojos, a
// centavos).
func resumenPorMercado(ctx context.Context, inicioMes time.Time, id *int64) (map[int64]*resumenMercado, error) {
	resumen := map[int64]*resumenMercado{}
	de := func(mercado int64) *resumenMercado {
		if resumen[mercado] == nil {
			resumen[mercado] = &resumenMercado{rutas: []string{}, ventasMes: net.DeEntero(0), porCobrar: net.DeEntero(0)}
		}
		return resumen[mercado]
	}

	type ruta struct {
		MercadoID int64  `db:"MercadoId"`
		Nombre    string `db:"Nombre"`
	}
	rutas, err := db.Select[ruta](ctx, `select distinct c.MercadoId, r.Nombre from Clientes c
		left join Rutas r on c.RutaId = r.Id
		where c.Activo = 1 and c.MercadoId is not null and c.RutaId is not null and (? is null or c.MercadoId = ?)`, id, id)
	if err != nil {
		return nil, err
	}
	for _, r := range rutas {
		de(r.MercadoID).rutas = append(de(r.MercadoID).rutas, r.Nombre)
	}

	type nota struct {
		MercadoID int64       `db:"MercadoId"`
		DelMes    bool        `db:"DelMes"`
		Credito   bool        `db:"Credito"`
		Total     net.Decimal `db:"Total"`
		Pagado    net.Decimal `db:"Pagado"`
	}
	notas, err := db.Select[nota](ctx, `select c.MercadoId, n.Fecha >= ? as DelMes, n.FormaPago = ? as Credito,
		coalesce((select sum(d.CantidadPresentacion * d.PrecioPresentacion) from NotaVentaDetalle d
			where d.NotaVentaId = n.Id and d.Anulado = 0), 0)
		- coalesce((select sum(r.Importe) from RecojosVenta r where r.NotaVentaId = n.Id and r.Estado <> ?), 0) as Total,
		coalesce((select sum(p.Monto) from PagoVenta p where p.NotaVentaId = n.Id and p.Anulado = 0), 0) as Pagado
		from NotasVenta n join Clientes c on c.Id = n.ClienteId
		where n.Estado = ? and c.MercadoId is not null and (? is null or c.MercadoId = ?)
			and (n.Fecha >= ? or n.FormaPago = ?)`,
		inicioMes, models.PagoCredito, models.RecojoAnulado, models.NotaVentaConfirmada, id, id, inicioMes, models.PagoCredito)
	if err != nil {
		return nil, err
	}
	for _, n := range notas {
		r := de(n.MercadoID)
		total := n.Total.Redondear(2)
		if n.DelMes {
			r.ventasMes = r.ventasMes.Mas(total)
		}
		if saldo := total.Menos(n.Pagado); n.Credito && saldo.Signo() > 0 {
			r.porCobrar = r.porCobrar.Mas(saldo)
		}
	}
	for _, r := range resumen {
		r.porCobrar = r.porCobrar.Redondear(2)
	}
	return resumen, nil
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
