package servicios

import (
	"context"
	"time"

	"go.laravel.com/db"

	"app/models"
	"app/support/net"
)

// MiCajaDigital es un cobro o pago por Yape, Plin o transferencia de quien está logueado (MovimientoDigitalResponse).
// Un pago de compra puede no tener método: entonces método y cuenta van en null, como los proyectaba .NET.
type MiCajaDigital struct {
	ID                 int64       `json:"id" db:"Id"`
	Fecha              net.Fecha   `json:"fecha" db:"Fecha"`
	Tipo               string      `json:"tipo" db:"Tipo"`
	Documento          *string     `json:"documento" db:"Documento"`
	Contraparte        *string     `json:"contraparte" db:"Contraparte"`
	MetodoPago         *string     `json:"metodoPago" db:"MetodoPago"`
	MetodoTipo         *string     `json:"metodoTipo" db:"MetodoTipo"`
	Monto              net.Decimal `json:"monto" db:"Monto"`
	Cuenta             *string     `json:"cuenta" db:"Cuenta"`
	Anulado            bool        `json:"anulado" db:"Anulado"`
	NumeroOperacion    *string     `json:"numeroOperacion" db:"NumeroOperacion"`
	EstadoVerificacion *string     `json:"estadoVerificacion" db:"EstadoVerificacion"`
}

// MiCajaDigitales es lo que el usuario cobró o pagó sin efectivo: no pasa por su caja, pero es suyo. La cuenta es
// la del movimiento que dejó en el libro; si ya se anuló, la de su método de pago. Anular la venta reversa sus
// cobros sin marcarlos: para quien cobró es lo mismo, ese cobro ya no vale.
func MiCajaDigitales(ctx context.Context, usuarioID int64, desde, hasta *time.Time) ([]MiCajaDigital, error) {
	inicio, fin := inventarioRangoUtc(desde, hasta)
	const cuenta = `coalesce((select cf.Nombre from MovimientosCuenta mc join CuentasFinancieras cf on cf.Id = mc.CuentaFinancieraId
		where mc.Id = p.MovimientoCuentaId limit 1), cm.Nombre)`
	lista, err := db.Select[MiCajaDigital](ctx, `select * from (
		select p.Id, p.Fecha, 'COBRO' as Tipo, n.Numero as Documento, cl.Nombre as Contraparte, mp.Nombre as MetodoPago,
			mp.Tipo as MetodoTipo, p.Monto, `+cuenta+` as Cuenta, (p.Anulado or n.Estado = ?) as Anulado,
			p.NumeroOperacion, p.EstadoVerificacion
		from PagoVenta p
			join NotasVenta n on n.Id = p.NotaVentaId
			left join MetodosPago mp on mp.Id = p.MetodoPagoId
			left join Clientes cl on cl.Id = n.ClienteId
			left join CuentasFinancieras cm on cm.Id = mp.CuentaFinancieraId
		where p.UsuarioId = ? and p.Fecha >= ? and p.Fecha < ? and (mp.Tipo is null or mp.Tipo <> ?)
		union all
		select p.Id, p.Fecha, 'PAGO', c.Numero, pr.Nombre, mp.Nombre, mp.Tipo, p.Monto, `+cuenta+`, p.Anulado, null, null
		from CompraPago p
			join Compras c on c.Id = p.CompraId
			left join MetodosPago mp on mp.Id = p.MetodoPagoId
			left join Proveedores pr on pr.Id = c.ProveedorId
			left join CuentasFinancieras cm on cm.Id = mp.CuentaFinancieraId
		where p.UsuarioId = ? and p.Fecha >= ? and p.Fecha < ? and (mp.Tipo is null or mp.Tipo <> ?)
	) t order by Fecha desc, Id desc`,
		models.NotaVentaAnulada, usuarioID, inicio, fin, MetodoEfectivo, usuarioID, inicio, fin, MetodoEfectivo)
	if lista == nil {
		lista = []MiCajaDigital{}
	}
	return lista, err
}
