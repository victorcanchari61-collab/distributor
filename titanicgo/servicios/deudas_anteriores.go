package servicios

// Las deudas que quedaron vivas en el sistema anterior (DeudaAnteriorService): se importan una vez, con su
// detalle y los pagos de allá como historial fijo, y se cobran o pagan aquí con los métodos de pago de este
// sistema hasta que el saldo llega a cero.

import (
	"context"
	"fmt"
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

const (
	DeudaCobrar = "COBRAR"
	DeudaPagar  = "PAGAR"

	deudaSubmodulo     = "finanzas.deudasanteriores"
	deudaMaximoPorLote = 300
)

type DeudaAnteriorRespuesta struct {
	ID               int64       `json:"id"`
	Tipo             string      `json:"tipo"`
	OrigenID         int64       `json:"origenId"`
	Documento        string      `json:"documento"`
	Nombre           string      `json:"nombre"`
	Fecha            net.Fecha   `json:"fecha"`
	Vencimiento      *net.Fecha  `json:"vencimiento"`
	Total            net.Decimal `json:"total"`
	Pagado           net.Decimal `json:"pagado"`
	Saldo            net.Decimal `json:"saldo"`
	Ruta             *string     `json:"ruta"`
	DiasVencida      int         `json:"diasVencida"`
	FechaImportacion net.Fecha   `json:"fechaImportacion"`
}

type DeudaAnteriorDetalleRespuesta struct {
	Producto string      `json:"producto"`
	Unidad   *string     `json:"unidad"`
	Cantidad net.Decimal `json:"cantidad"`
	Precio   net.Decimal `json:"precio"`
	Subtotal net.Decimal `json:"subtotal"`
}

type DeudaAnteriorPagoRespuesta struct {
	ID                 int64       `json:"id"`
	Fecha              net.Fecha   `json:"fecha"`
	Monto              net.Decimal `json:"monto"`
	Metodo             string      `json:"metodo"`
	DelSistemaAnterior bool        `json:"delSistemaAnterior"`
	Anulado            bool        `json:"anulado"`
	Usuario            *string     `json:"usuario"`
	Nota               *string     `json:"nota"`
}

// DeudaAnteriorFicha es DeudaAnteriorFichaResponse: System.Text.Json escribe primero lo de la clase derivada.
type DeudaAnteriorFicha struct {
	Detalle []DeudaAnteriorDetalleRespuesta `json:"detalle"`
	Pagos   []DeudaAnteriorPagoRespuesta    `json:"pagos"`
	DeudaAnteriorRespuesta
}

type ResumenDeudasAnteriores struct {
	PorCobrar       net.Decimal `json:"porCobrar"`
	DeudasPorCobrar int         `json:"deudasPorCobrar"`
	PorPagar        net.Decimal `json:"porPagar"`
	DeudasPorPagar  int         `json:"deudasPorPagar"`
	SoloMisRutas    bool        `json:"soloMisRutas"`
	Cobrado         net.Decimal `json:"cobrado"`
	Pagado          net.Decimal `json:"pagado"`
}

type ImportarDeudasDatos struct {
	Deudas []DeudaImportada `json:"deudas"`
}

type DeudaImportada struct {
	Tipo             string                  `json:"tipo"`
	OrigenID         int64                   `json:"origenId"`
	Documento        string                  `json:"documento"`
	Nombre           string                  `json:"nombre"`
	Fecha            net.Fecha               `json:"fecha"`
	Vencimiento      *net.Fecha              `json:"vencimiento"`
	Total            net.Decimal             `json:"total"`
	DocumentoCliente *string                 `json:"documentoCliente"`
	RutaAnterior     *string                 `json:"rutaAnterior"`
	Detalle          []DeudaImportadaDetalle `json:"detalle"`
	Pagos            []DeudaImportadaPago    `json:"pagos"`
}

type DeudaImportadaDetalle struct {
	Producto string      `json:"producto"`
	Unidad   *string     `json:"unidad"`
	Cantidad net.Decimal `json:"cantidad"`
	Precio   net.Decimal `json:"precio"`
	Subtotal net.Decimal `json:"subtotal"`
}

type DeudaImportadaPago struct {
	Fecha  net.Fecha   `json:"fecha"`
	Monto  net.Decimal `json:"monto"`
	Metodo *string     `json:"metodo"`
}

type ImportarDeudasRespuesta struct {
	Creadas           int `json:"creadas"`
	YaEstaban         int `json:"yaEstaban"`
	Omitidas          int `json:"omitidas"`
	RutasActualizadas int `json:"rutasActualizadas"`
}

type PagoDeudaAnteriorDatos struct {
	MetodoPagoID int64       `json:"metodoPagoId"`
	Monto        net.Decimal `json:"monto"`
	DesdeBoveda  bool        `json:"desdeBoveda"`
	Nota         *string     `json:"nota"`
}

// deudaVisibles es el filtro de lo que ve quien pide: todas (la oficina) o solo las de cobrar de los clientes
// de sus rutas. Una deuda sin ruta solo la ve quien ve todas; sin usuario no se ve nada.
func deudaVisibles(ctx context.Context, alias string) (string, []any, bool, error) {
	alcance, hay, err := extrasAlcanceDe(ctx, deudaSubmodulo)
	if err != nil || !hay {
		return "1 = 0", nil, false, err
	}
	if alcance.todos {
		return "1 = 1", nil, true, nil
	}
	if len(alcance.rutas) == 0 {
		return "1 = 0", nil, false, nil
	}
	return alias + ".Tipo = ? and " + alias + ".RutaId in (?)", []any{DeudaCobrar, db.In(alcance.rutas)}, false, nil
}

type deudaFila struct {
	models.DeudaAnterior
	Ruta *string `db:"Ruta"`
}

const deudaSelect = "select d.*, r.Nombre as Ruta from DeudasAnteriores d left join Rutas r on r.Id = d.RutaId"

func deudaMapear(d deudaFila) DeudaAnteriorRespuesta {
	pendiente := d.Total.Menos(d.Pagado)
	r := DeudaAnteriorRespuesta{ID: d.ID, Tipo: d.Tipo, OrigenID: d.OrigenId, Documento: d.Documento, Nombre: d.Nombre,
		Fecha: d.Fecha, Vencimiento: d.Vencimiento, Total: d.Total, Pagado: d.Pagado, Saldo: pendiente.Redondear(2),
		Ruta: d.Ruta, FechaImportacion: d.FechaImportacion}
	if pendiente.Signo() > 0 {
		desde := d.Fecha.Time
		if d.Vencimiento != nil {
			desde = d.Vencimiento.Time
		}
		desde = time.Date(desde.Year(), desde.Month(), desde.Day(), 0, 0, 0, 0, time.UTC)
		if dias := int(zona.Hoy().Sub(desde).Hours() / 24); dias > 0 {
			r.DiasVencida = dias
		}
	}
	return r
}

func DeudasAnteriores(ctx context.Context, tipo string, incluirSaldadas bool) ([]DeudaAnteriorRespuesta, error) {
	if tipo != DeudaCobrar && tipo != DeudaPagar {
		return nil, errores.Invalido("Elige COBRAR o PAGAR.")
	}
	visible, args, _, err := deudaVisibles(ctx, "d")
	if err != nil {
		return nil, err
	}
	where := visible + " and d.Tipo = ?"
	args = append(args, tipo)
	if !incluirSaldadas {
		where += " and d.Total - d.Pagado > 0"
	}
	filas, err := db.Select[deudaFila](ctx, deudaSelect+" where "+where+" order by d.Fecha, d.Id", args...)
	if err != nil {
		return nil, err
	}
	lista := make([]DeudaAnteriorRespuesta, 0, len(filas))
	for _, f := range filas {
		lista = append(lista, deudaMapear(f))
	}
	return lista, nil
}

func FichaDeudaAnterior(ctx context.Context, id int64) (DeudaAnteriorFicha, error) {
	visible, args, _, err := deudaVisibles(ctx, "d")
	if err != nil {
		return DeudaAnteriorFicha{}, err
	}
	filas, err := db.Select[deudaFila](ctx, deudaSelect+" where "+visible+" and d.Id = ?", append(args, id)...)
	if err != nil {
		return DeudaAnteriorFicha{}, err
	}
	if len(filas) == 0 {
		return DeudaAnteriorFicha{}, errores.NoEncontrado("Esa deuda no existe o no es de tus rutas.")
	}
	ficha := DeudaAnteriorFicha{DeudaAnteriorRespuesta: deudaMapear(filas[0]),
		Detalle: []DeudaAnteriorDetalleRespuesta{}, Pagos: []DeudaAnteriorPagoRespuesta{}}

	detalle, err := db.Select[models.DeudaAnteriorDetalle](ctx,
		"select * from DeudaAnteriorDetalle where DeudaAnteriorId = ? order by Id", id)
	if err != nil {
		return ficha, err
	}
	for _, x := range detalle {
		ficha.Detalle = append(ficha.Detalle, DeudaAnteriorDetalleRespuesta{Producto: x.Producto, Unidad: x.Unidad,
			Cantidad: x.Cantidad, Precio: x.Precio, Subtotal: x.Subtotal})
	}
	type pago struct {
		models.DeudaAnteriorPago
		Usuario *string `db:"UsuarioNombre"`
	}
	pagos, err := db.Select[pago](ctx, `select p.*, u.Nombre as UsuarioNombre from DeudaAnteriorPagos p
		left join Usuarios u on u.Id = p.UsuarioId where p.DeudaAnteriorId = ? order by p.Fecha, p.Id`, id)
	if err != nil {
		return ficha, err
	}
	for _, p := range pagos {
		ficha.Pagos = append(ficha.Pagos, DeudaAnteriorPagoRespuesta{ID: p.ID, Fecha: p.Fecha, Monto: p.Monto,
			Metodo: p.Metodo, DelSistemaAnterior: p.DelSistemaAnterior, Anulado: p.Anulado, Usuario: p.Usuario, Nota: p.Nota})
	}
	return ficha, nil
}

func ResumenDeudaAnterior(ctx context.Context) (ResumenDeudasAnteriores, error) {
	visible, args, todo, err := deudaVisibles(ctx, "d")
	if err != nil {
		return ResumenDeudasAnteriores{}, err
	}
	type porTipo struct {
		Tipo     string      `db:"Tipo"`
		Monto    net.Decimal `db:"Monto"`
		Cantidad int         `db:"Cantidad"`
	}
	saldos, err := db.Select[porTipo](ctx, `select d.Tipo, sum(d.Total - d.Pagado) as Monto, count(*) as Cantidad
		from DeudasAnteriores d where `+visible+` and d.Total - d.Pagado > 0 group by d.Tipo`, args...)
	if err != nil {
		return ResumenDeudasAnteriores{}, err
	}
	aqui, err := db.Select[porTipo](ctx, `select d.Tipo, sum(p.Monto) as Monto, count(*) as Cantidad
		from DeudaAnteriorPagos p join DeudasAnteriores d on d.Id = p.DeudaAnteriorId
		where `+visible+` and p.DelSistemaAnterior = 0 and p.Anulado = 0 group by d.Tipo`, args...)
	if err != nil {
		return ResumenDeudasAnteriores{}, err
	}
	cero := net.DeEntero(0)
	r := ResumenDeudasAnteriores{PorCobrar: cero, PorPagar: cero, Cobrado: cero, Pagado: cero, SoloMisRutas: !todo}
	for _, s := range saldos {
		switch s.Tipo {
		case DeudaCobrar:
			r.PorCobrar, r.DeudasPorCobrar = s.Monto.Redondear(2), s.Cantidad
		case DeudaPagar:
			r.PorPagar, r.DeudasPorPagar = s.Monto.Redondear(2), s.Cantidad
		}
	}
	for _, s := range aqui {
		switch s.Tipo {
		case DeudaCobrar:
			r.Cobrado = s.Monto.Redondear(2)
		case DeudaPagar:
			r.Pagado = s.Monto.Redondear(2)
		}
	}
	return r, nil
}

// deudaTexto recorta, pone el valor por defecto si quedó vacío y corta al largo de la columna.
func deudaTexto(valor *string, largoMax int, porDefecto string) string {
	t := ""
	if valor != nil {
		t = strings.TrimSpace(*valor)
	}
	if t == "" {
		t = porDefecto
	}
	if runas := []rune(t); len(runas) > largoMax {
		t = string(runas[:largoMax])
	}
	return t
}

func deudaDia(f net.Fecha) net.Fecha {
	return net.Fecha{Time: time.Date(f.Year(), f.Month(), f.Day(), 0, 0, 0, 0, time.UTC)}
}

// ImportarDeudasAnteriores trae un lote del respaldo del sistema anterior. No duplica: lo que ya estaba solo
// completa su ruta. Solo entra lo que de verdad se debe; lo saldado o absurdo se omite.
func ImportarDeudasAnteriores(ctx context.Context, d ImportarDeudasDatos) (ImportarDeudasRespuesta, error) {
	var r ImportarDeudasRespuesta
	if len(d.Deudas) > deudaMaximoPorLote {
		return r, errores.Invalido("Manda hasta %d deudas por vez.", deudaMaximoPorLote)
	}
	type llave struct {
		tipo   string
		origen int64
	}
	existentes := map[llave]*models.DeudaAnterior{}
	origenes, documentos := []int64{}, []string{}
	for _, x := range d.Deudas {
		origenes = append(origenes, x.OrigenID)
		if x.DocumentoCliente != nil && strings.TrimSpace(*x.DocumentoCliente) != "" {
			documentos = append(documentos, strings.TrimSpace(*x.DocumentoCliente))
		}
	}
	if len(origenes) > 0 {
		filas, err := db.Select[models.DeudaAnterior](ctx, "select * from DeudasAnteriores where OrigenId in (?)", db.In(origenes))
		if err != nil {
			return r, err
		}
		for i := range filas {
			existentes[llave{filas[i].Tipo, filas[i].OrigenId}] = &filas[i]
		}
	}

	// La ruta de cada cliente: la que tiene HOY aquí (por su documento) y, si no está, la de su ruta en el
	// sistema anterior (las rutas se migraron con el mismo nombre).
	rutaPorDocumento := map[string]int64{}
	if len(documentos) > 0 {
		type cliente struct {
			Documento string `db:"Documento"`
			RutaID    int64  `db:"RutaId"`
		}
		clientes, err := db.Select[cliente](ctx,
			"select Documento, RutaId from Clientes where Documento in (?) and RutaId is not null order by Id", db.In(documentos))
		if err != nil {
			return r, err
		}
		for _, c := range clientes {
			if _, ya := rutaPorDocumento[c.Documento]; !ya {
				rutaPorDocumento[c.Documento] = c.RutaID
			}
		}
	}
	type ruta struct {
		ID     int64  `db:"Id"`
		Nombre string `db:"Nombre"`
	}
	rutas, err := db.Select[ruta](ctx, "select Id, Nombre from Rutas order by Id")
	if err != nil {
		return r, err
	}
	rutaPorNombre := map[string]int64{}
	for _, x := range rutas {
		if _, ya := rutaPorNombre[strings.TrimSpace(x.Nombre)]; !ya {
			rutaPorNombre[strings.TrimSpace(x.Nombre)] = x.ID
		}
	}
	rutaDe := func(x DeudaImportada) *int64 {
		if strings.ToUpper(strings.TrimSpace(x.Tipo)) != DeudaCobrar {
			return nil
		}
		documento, anterior := "", ""
		if x.DocumentoCliente != nil {
			documento = strings.TrimSpace(*x.DocumentoCliente)
		}
		if x.RutaAnterior != nil {
			anterior = strings.TrimSpace(*x.RutaAnterior)
		}
		if id, ok := rutaPorDocumento[documento]; ok {
			return &id
		}
		if id, ok := rutaPorNombre[anterior]; ok {
			return &id
		}
		return nil
	}

	var uid *int64
	if u := models.UsuarioActual(ctx); u != nil {
		id := u.ID
		uid = &id
	}
	ahora := net.Ahora()
	vistas := map[llave]bool{}
	actualizar := []*models.DeudaAnterior{}
	type nueva struct {
		deuda   models.DeudaAnterior
		detalle []models.DeudaAnteriorDetalle
		pagos   []models.DeudaAnteriorPago
	}
	nuevas := []nueva{}
	for _, x := range d.Deudas {
		tipo := strings.ToUpper(strings.TrimSpace(x.Tipo))
		clave := llave{tipo, x.OrigenID}
		if ya, ok := existentes[clave]; ok {
			r.YaEstaban++
			vistas[clave] = true
			if id := rutaDe(x); id != nil && (ya.RutaId == nil || *ya.RutaId != *id) {
				ya.RutaId = id
				r.RutasActualizadas++
				actualizar = append(actualizar, ya)
			}
			continue
		}
		if vistas[clave] {
			r.YaEstaban++
			continue
		}
		vistas[clave] = true

		pagado := net.DeEntero(0)
		pagos := []DeudaImportadaPago{}
		for _, p := range x.Pagos {
			if p.Monto.Signo() > 0 {
				pagos = append(pagos, p)
				pagado = pagado.Mas(p.Monto)
			}
		}
		pagado = pagado.Redondear(2)
		total := x.Total.Redondear(2)
		if (tipo != DeudaCobrar && tipo != DeudaPagar) || total.Signo() <= 0 || pagado.Cmp(total.Decimal) >= 0 || x.OrigenID <= 0 {
			r.Omitidas++
			continue
		}

		documento, nombre := x.Documento, x.Nombre
		n := nueva{deuda: models.DeudaAnterior{Tipo: tipo, OrigenId: x.OrigenID,
			Documento: deudaTexto(&documento, 40, fmt.Sprintf("#%d", x.OrigenID)),
			Nombre:    deudaTexto(&nombre, 200, "Sin nombre"), Fecha: deudaDia(x.Fecha), RutaId: rutaDe(x),
			Total: total, Pagado: pagado, FechaImportacion: ahora, ImportadoPorId: uid}}
		if x.Vencimiento != nil {
			v := deudaDia(*x.Vencimiento)
			n.deuda.Vencimiento = &v
		}
		for _, l := range x.Detalle {
			producto := l.Producto
			var unidad *string
			if l.Unidad != nil && strings.TrimSpace(*l.Unidad) != "" {
				u := deudaTexto(l.Unidad, 60, "")
				unidad = &u
			}
			n.detalle = append(n.detalle, models.DeudaAnteriorDetalle{Producto: deudaTexto(&producto, 250, "Producto"),
				Unidad: unidad, Cantidad: l.Cantidad.Redondear(4), Precio: l.Precio.Redondear(4), Subtotal: l.Subtotal.Redondear(2)})
		}
		for _, p := range pagos {
			n.pagos = append(n.pagos, models.DeudaAnteriorPago{Fecha: p.Fecha, Monto: p.Monto.Redondear(2),
				Metodo: deudaTexto(p.Metodo, 100, "Sin método"), DelSistemaAnterior: true})
		}
		nuevas = append(nuevas, n)
		r.Creadas++
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		for _, ya := range actualizar {
			if err := model.Save(ctx, ya); err != nil {
				return err
			}
		}
		for i := range nuevas {
			n := &nuevas[i]
			if err := model.Create(ctx, &n.deuda); err != nil {
				return err
			}
			for j := range n.detalle {
				n.detalle[j].DeudaAnteriorId = n.deuda.ID
				if err := model.Create(ctx, &n.detalle[j]); err != nil {
					return err
				}
			}
			for j := range n.pagos {
				n.pagos[j].DeudaAnteriorId = n.deuda.ID
				if err := model.Create(ctx, &n.pagos[j]); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return ImportarDeudasRespuesta{}, err
	}
	if r.Creadas > 0 || r.RutasActualizadas > 0 {
		tiemporeal.Avisar("deudasanteriores", "importadas", struct {
			Creadas int `json:"creadas"`
		}{r.Creadas})
	}
	return r, nil
}

// RegistrarPagoDeudaAnterior cobra o paga parte de una deuda. Misma regla que el resto del sistema: el efectivo
// entra (o sale) de la caja de quien cobra o paga —o de la bóveda, si se paga desde ahí— y los demás métodos, de
// la cuenta a la que apuntan.
func RegistrarPagoDeudaAnterior(ctx context.Context, id int64, d PagoDeudaAnteriorDatos) (DeudaAnteriorFicha, error) {
	u := models.UsuarioActual(ctx)
	if u == nil {
		return DeudaAnteriorFicha{}, errores.NoAutorizado("Inicia sesión para registrar el pago.")
	}
	usuarioID := u.ID
	visible, args, _, err := deudaVisibles(ctx, "d")
	if err != nil {
		return DeudaAnteriorFicha{}, err
	}
	deudas, err := db.Select[models.DeudaAnterior](ctx, "select d.* from DeudasAnteriores d where "+visible+" and d.Id = ?",
		append(args, id)...)
	if err != nil {
		return DeudaAnteriorFicha{}, err
	}
	if len(deudas) == 0 {
		return DeudaAnteriorFicha{}, errores.NoEncontrado("Esa deuda no existe o no es de tus rutas.")
	}
	deuda := deudas[0]

	monto := d.Monto.Redondear(2)
	saldo := deuda.Total.Menos(deuda.Pagado).Redondear(2)
	if monto.Signo() <= 0 {
		return DeudaAnteriorFicha{}, errores.Invalido("El monto tiene que ser mayor que cero.")
	}
	if saldo.Signo() <= 0 {
		return DeudaAnteriorFicha{}, errores.Conflicto("Esta deuda ya está saldada.")
	}
	if monto.Cmp(saldo.Decimal) > 0 {
		return DeudaAnteriorFicha{}, errores.Invalido("Solo falta S/ %s: no se puede registrar más que eso.", deudaN2(saldo))
	}

	cobrar := deuda.Tipo == DeudaCobrar
	metodo, err := FinanzasMetodoPago(ctx, d.MetodoPagoID)
	if err != nil {
		return DeudaAnteriorFicha{}, err
	}
	if !metodo.Activo {
		return DeudaAnteriorFicha{}, errores.Invalido("El método %s está desactivado.", metodo.Nombre)
	}

	var cuentaID int64
	desdeBoveda := !cobrar && d.DesdeBoveda && metodo.Tipo == MetodoEfectivo
	switch {
	case desdeBoveda:
		boveda, err := CuentaExigirBoveda(ctx)
		if err != nil {
			return DeudaAnteriorFicha{}, err
		}
		cuentaID = boveda.ID
	case metodo.Tipo == MetodoEfectivo:
		caja, err := CuentaCajaDeUsuario(ctx, usuarioID)
		if err != nil {
			return DeudaAnteriorFicha{}, err
		}
		if caja == nil {
			return DeudaAnteriorFicha{}, errores.Invalido(
				"No tienes una caja asignada: no puedes registrarlo en efectivo. Pídele a un administrador que te cree una en Finanzas > Cajas.")
		}
		cuentaID = caja.ID
	default:
		if metodo.CuentaFinancieraID == nil {
			return DeudaAnteriorFicha{}, errores.Invalido(
				"El método %s no tiene una cuenta asignada: elígela en Finanzas > Métodos de pago.", metodo.Nombre)
		}
		cuentaID = *metodo.CuentaFinancieraID
	}
	if !cobrar {
		if err := CuentaExigirSaldo(ctx, cuentaID, monto); err != nil {
			return DeudaAnteriorFicha{}, err
		}
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		etiqueta := metodo.Etiqueta
		metodoID := metodo.ID
		pago := models.DeudaAnteriorPago{DeudaAnteriorId: deuda.ID, Fecha: net.Ahora(), Monto: monto,
			Metodo: deudaTexto(&etiqueta, 100, metodo.Nombre), MetodoPagoId: &metodoID, DesdeBoveda: desdeBoveda,
			UsuarioId: &usuarioID}
		if d.Nota != nil && strings.TrimSpace(*d.Nota) != "" {
			nota := deudaTexto(d.Nota, 250, "")
			pago.Nota = &nota
		}
		if err := model.Create(ctx, &pago); err != nil {
			return err
		}
		deuda.Pagado = deuda.Pagado.Mas(monto).Redondear(2)
		if err := model.Save(ctx, &deuda); err != nil {
			return err
		}

		tipo, origen, accion := CuentaEgreso, CuentaOrigenPagoDeudaAnterior, "Pago"
		if cobrar {
			tipo, origen, accion = CuentaIngreso, CuentaOrigenCobroDeudaAnterior, "Cobro"
		}
		observacion := fmt.Sprintf("%s de deuda anterior %s · %s", accion, deuda.Documento, deuda.Nombre)
		pagoID, fecha := pago.ID, pago.Fecha
		movimiento, err := CuentaPostear(ctx, CuentaAsiento{CuentaID: cuentaID, Tipo: tipo, Monto: monto,
			DocumentoOrigen: origen, OrigenID: &pagoID, UsuarioID: &usuarioID, Fecha: &fecha, Observacion: &observacion})
		if err != nil {
			return err
		}
		pago.MovimientoCuentaId = &movimiento.ID
		return model.Save(ctx, &pago)
	})
	if err != nil {
		return DeudaAnteriorFicha{}, err
	}
	tiemporeal.Avisar("deudasanteriores", "pago", struct {
		ID int64 `json:"id"`
	}{deuda.ID})
	return FichaDeudaAnterior(ctx, deuda.ID)
}

// AnularPagoDeudaAnterior: la plata vuelve a donde salió (o sale de donde entró) con el espejo del movimiento.
func AnularPagoDeudaAnterior(ctx context.Context, pagoID int64) (DeudaAnteriorFicha, error) {
	pagos, err := db.Select[models.DeudaAnteriorPago](ctx, "select * from DeudaAnteriorPagos where Id = ?", pagoID)
	if err != nil {
		return DeudaAnteriorFicha{}, err
	}
	if len(pagos) == 0 {
		return DeudaAnteriorFicha{}, errores.NoEncontrado("Ese pago no existe.")
	}
	pago := pagos[0]
	visible, args, _, err := deudaVisibles(ctx, "d")
	if err != nil {
		return DeudaAnteriorFicha{}, err
	}
	deudas, err := db.Select[models.DeudaAnterior](ctx, "select d.* from DeudasAnteriores d where "+visible+" and d.Id = ?",
		append(args, pago.DeudaAnteriorId)...)
	if err != nil {
		return DeudaAnteriorFicha{}, err
	}
	if len(deudas) == 0 {
		return DeudaAnteriorFicha{}, errores.NoEncontrado("Ese pago no existe o no es de tus rutas.")
	}
	if pago.DelSistemaAnterior {
		return DeudaAnteriorFicha{}, errores.Invalido("Los pagos del sistema anterior son historial: no se anulan aquí.")
	}
	if pago.Anulado {
		return DeudaAnteriorFicha{}, errores.Conflicto("Ese pago ya está anulado.")
	}
	deuda := deudas[0]

	var uid *int64
	if u := models.UsuarioActual(ctx); u != nil {
		id := u.ID
		uid = &id
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if pago.MovimientoCuentaId != nil {
			if _, err := CuentaReversar(ctx, *pago.MovimientoCuentaId, uid); err != nil {
				return err
			}
		}
		pago.Anulado = true
		if err := model.Save(ctx, &pago); err != nil {
			return err
		}
		deuda.Pagado = deuda.Pagado.Menos(pago.Monto).Redondear(2)
		return model.Save(ctx, &deuda)
	})
	if err != nil {
		return DeudaAnteriorFicha{}, err
	}
	tiemporeal.Avisar("deudasanteriores", "pagoAnulado", struct {
		DeudaAnteriorID int64 `json:"deudaAnteriorId"`
	}{pago.DeudaAnteriorId})
	return FichaDeudaAnterior(ctx, pago.DeudaAnteriorId)
}

// deudaN2 es el formato "N2" de .NET: miles con coma y dos decimales.
func deudaN2(d net.Decimal) string {
	s := d.Redondear(2).Round(2).String()
	signo := ""
	if strings.HasPrefix(s, "-") {
		signo, s = "-", s[1:]
	}
	entero, decimales, _ := strings.Cut(s, ".")
	decimales = (decimales + "00")[:2]
	for i := len(entero) - 3; i > 0; i -= 3 {
		entero = entero[:i] + "," + entero[i:]
	}
	return signo + entero + "." + decimales
}
