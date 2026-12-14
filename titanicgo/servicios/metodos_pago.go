package servicios

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/tiemporeal"
)

// Métodos de pago (la parte de FinanzasService en .NET): Efectivo es único y fijo; los demás apuntan a una
// cuenta bancaria, y la billetera digital además se identifica por su número.

type MetodoPagoDatos struct {
	Nombre             string  `json:"nombre"`
	Tipo               string  `json:"tipo"`
	Numero             *string `json:"numero"`
	CuentaFinancieraID *int64  `json:"cuentaFinancieraId"`
	Activo             *bool   `json:"activo"`
}

// MetodoPagoOpcion es lo que ve quien cobra o paga al elegir el método.
type MetodoPagoOpcion struct {
	ID       int64  `json:"id"`
	Nombre   string `json:"nombre"`
	Tipo     string `json:"tipo"`
	Etiqueta string `json:"etiqueta"`
}

func MetodosPago(ctx context.Context) ([]MetodoPagoRespuesta, error) { return metodosPago(ctx, nil) }

func MetodosPagoOpciones(ctx context.Context) ([]MetodoPagoOpcion, error) {
	metodos, err := metodosPago(ctx, nil)
	if err != nil {
		return nil, err
	}
	opciones := []MetodoPagoOpcion{}
	for _, m := range metodos {
		if m.Activo {
			opciones = append(opciones, MetodoPagoOpcion{m.ID, m.Nombre, m.Tipo, m.Etiqueta})
		}
	}
	return opciones, nil
}

func CrearMetodoPago(ctx context.Context, d MetodoPagoDatos) (MetodoPagoRespuesta, error) {
	if err := d.validar(); err != nil {
		return MetodoPagoRespuesta{}, err
	}
	nombre := strings.TrimSpace(d.Nombre)
	if err := metodoPagoNombreLibre(ctx, nombre, 0); err != nil {
		return MetodoPagoRespuesta{}, err
	}
	if d.Tipo == MetodoEfectivo {
		n, err := db.SelectOne[int](ctx, "select count(*) from MetodosPago where Tipo = ?", MetodoEfectivo)
		if err != nil {
			return MetodoPagoRespuesta{}, err
		}
		if n > 0 {
			return MetodoPagoRespuesta{}, errores.Conflicto("Ya existe el método Efectivo: no se puede crear otro")
		}
	} else if err := metodoPagoCuentaValida(ctx, *d.CuentaFinancieraID); err != nil {
		return MetodoPagoRespuesta{}, err
	}

	m := models.MetodoPago{Nombre: nombre, Activo: true}
	d.aplicar(&m)
	if err := model.Create(ctx, &m); err != nil {
		return MetodoPagoRespuesta{}, err
	}
	r, err := FinanzasMetodoPago(ctx, m.ID)
	if err != nil {
		return MetodoPagoRespuesta{}, err
	}
	tiemporeal.Avisar("metodospago", "creado", r)
	return r, nil
}

func EditarMetodoPago(ctx context.Context, id int64, d MetodoPagoDatos) (MetodoPagoRespuesta, error) {
	if err := d.validar(); err != nil {
		return MetodoPagoRespuesta{}, err
	}
	m, err := metodoPagoOError(ctx, id)
	if err != nil {
		return MetodoPagoRespuesta{}, err
	}
	if m.Tipo == MetodoEfectivo {
		return MetodoPagoRespuesta{}, errores.Invalido("Efectivo es fijo: no se puede editar")
	}
	nombre := strings.TrimSpace(d.Nombre)
	if err := metodoPagoNombreLibre(ctx, nombre, id); err != nil {
		return MetodoPagoRespuesta{}, err
	}
	if d.Tipo != MetodoEfectivo {
		if err := metodoPagoCuentaValida(ctx, *d.CuentaFinancieraID); err != nil {
			return MetodoPagoRespuesta{}, err
		}
	}

	m.Nombre = nombre
	m.Activo = d.Activo == nil || *d.Activo
	d.aplicar(&m)
	if err := model.Save(ctx, &m); err != nil {
		return MetodoPagoRespuesta{}, err
	}
	r, err := FinanzasMetodoPago(ctx, id)
	if err != nil {
		return MetodoPagoRespuesta{}, err
	}
	tiemporeal.Avisar("metodospago", "actualizado", r)
	return r, nil
}

func EliminarMetodoPago(ctx context.Context, id int64) error {
	m, err := metodoPagoOError(ctx, id)
	if err != nil {
		return err
	}
	if m.Tipo == MetodoEfectivo {
		return errores.Invalido("Efectivo es fijo: no se puede eliminar")
	}
	usos, err := db.SelectOne[int](ctx, "select count(*) from CompraPago where MetodoPagoId = ?", id)
	if err != nil {
		return err
	}
	if usos > 0 {
		return errores.Invalido("El método de pago tiene %d documento(s). Desactívalo en vez de eliminarlo.", usos)
	}
	if err := model.Delete(ctx, &m); err != nil {
		return err
	}
	tiemporeal.Avisar("metodospago", "eliminado", struct {
		ID int64 `json:"id"`
	}{id})
	return nil
}

func (d MetodoPagoDatos) validar() error {
	tipoValido := d.Tipo == MetodoEfectivo || d.Tipo == MetodoBilletera || d.Tipo == MetodoTransferencia
	numeroVacio := d.Numero == nil || strings.TrimSpace(*d.Numero) == ""
	problemas := []string{
		catalogoNoVacio("Nombre", d.Nombre),
		catalogoMaximo("Nombre", d.Nombre, 60),
		errores.Si(!tipoValido, "El tipo debe ser EFECTIVO, BILLETERA_DIGITAL o TRANSFERENCIA"),
		errores.Si(d.Tipo != MetodoEfectivo && d.CuentaFinancieraID == nil, "Elige a qué cuenta financiera va este método"),
		errores.Si(d.Tipo == MetodoEfectivo && d.CuentaFinancieraID != nil, "Efectivo no se enlaza a ninguna cuenta"),
	}
	if d.Tipo == MetodoBilletera {
		problemas = append(problemas, errores.Si(numeroVacio, "Indica el número asociado a esta billetera"))
		if d.Numero != nil {
			problemas = append(problemas, catalogoMaximo("Numero", *d.Numero, 20))
		}
	} else {
		problemas = append(problemas, errores.Si(!numeroVacio, "El número solo aplica a billetera digital"))
	}
	return errores.Validar(problemas...)
}

// aplicar pone tipo, cuenta y número: Efectivo no se enlaza a nada y solo la billetera lleva número.
func (d MetodoPagoDatos) aplicar(m *models.MetodoPago) {
	m.Tipo = d.Tipo
	m.CuentaFinancieraId = nil
	if d.Tipo != MetodoEfectivo {
		m.CuentaFinancieraId = d.CuentaFinancieraID
	}
	m.Numero = nil
	if d.Tipo == MetodoBilletera {
		numero := strings.TrimSpace(*d.Numero)
		m.Numero = &numero
	}
}

func metodoPagoOError(ctx context.Context, id int64) (models.MetodoPago, error) {
	lista, err := db.Select[models.MetodoPago](ctx, "select * from MetodosPago where Id = ?", id)
	if err != nil {
		return models.MetodoPago{}, err
	}
	if len(lista) == 0 {
		return models.MetodoPago{}, errores.NoEncontrado("No existe el método de pago %d", id)
	}
	return lista[0], nil
}

func metodoPagoNombreLibre(ctx context.Context, nombre string, excepto int64) error {
	n, err := db.SelectOne[int](ctx, "select count(*) from MetodosPago where Nombre = ? and Id <> ?", nombre, excepto)
	if err != nil {
		return err
	}
	if n > 0 {
		return errores.Conflicto("Ya existe un método de pago con ese nombre")
	}
	return nil
}

// metodoPagoCuentaValida: no apunta a la Bóveda ni a la caja de un vendedor; eso es Efectivo.
func metodoPagoCuentaValida(ctx context.Context, cuentaID int64) error {
	cuenta, err := CuentaObtener(ctx, cuentaID)
	if err != nil {
		return err
	}
	if cuenta.Naturaleza == CuentaNaturalezaCaja {
		return errores.Invalido("Este método no puede apuntar a la Bóveda ni a una caja: elige una cuenta bancaria")
	}
	return nil
}

// metodosPago son los métodos (uno si se da el id) con la etiqueta de a dónde va la plata y sus usos,
// activos primero y por nombre.
func metodosPago(ctx context.Context, id *int64) ([]MetodoPagoRespuesta, error) {
	type fila struct {
		models.MetodoPago
		Cuenta       *string `db:"CuentaNombre"`
		NumeroCuenta *string `db:"CuentaNumero"`
		Titular      *string `db:"CuentaTitular"`
		Banco        *string `db:"BancoNombre"`
		Usos         int     `db:"Usos"`
	}
	filas, err := db.Select[fila](ctx, `select m.*, c.Nombre as CuentaNombre, c.NumeroCuenta as CuentaNumero,
			c.Titular as CuentaTitular, b.Nombre as BancoNombre,
			(select count(*) from CompraPago p where p.MetodoPagoId = m.Id) as Usos
		from MetodosPago m
		left join CuentasFinancieras c on c.Id = m.CuentaFinancieraId
		left join Bancos b on b.Id = c.BancoId
		where (? is null or m.Id = ?)
		order by m.Activo desc, m.Nombre`, id, id)
	if err != nil {
		return nil, err
	}
	lista := make([]MetodoPagoRespuesta, len(filas))
	for i, m := range filas {
		var partes []*string
		switch {
		case m.Tipo == MetodoBilletera:
			partes = []*string{&m.Nombre, m.Titular, m.Numero}
		case m.Tipo == MetodoTransferencia && m.Cuenta != nil:
			partes = []*string{m.Banco, m.Cuenta, m.NumeroCuenta, m.Titular}
		default:
			partes = []*string{&m.Nombre}
		}
		lista[i] = MetodoPagoRespuesta{ID: m.ID, Nombre: m.Nombre, Etiqueta: metodoPagoEtiqueta(m.Nombre, partes),
			Tipo: m.Tipo, Numero: m.Numero, CuentaFinancieraID: m.CuentaFinancieraId, CuentaFinanciera: m.Cuenta,
			Activo: m.Activo, Usos: m.Usos}
	}
	return lista, nil
}

// metodoPagoEtiqueta junta las partes sin vacíos ni repetidas: una cuenta que se llama igual que su banco no
// se dice dos veces.
func metodoPagoEtiqueta(nombre string, partes []*string) string {
	var limpias []string
	for _, p := range partes {
		if p == nil || strings.TrimSpace(*p) == "" {
			continue
		}
		texto := strings.TrimSpace(*p)
		repetida := false
		for _, ya := range limpias {
			if strings.EqualFold(ya, texto) {
				repetida = true
				break
			}
		}
		if !repetida {
			limpias = append(limpias, texto)
		}
	}
	if len(limpias) == 0 {
		return nombre
	}
	return strings.Join(limpias, " · ")
}
