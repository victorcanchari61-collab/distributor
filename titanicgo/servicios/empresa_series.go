package servicios

// Series de comprobantes de la empresa (SerieCpeService de .NET): F001, B001 y las de notas, con su último número.

import (
	"context"
	"slices"
	"strings"
	"unicode"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/tiemporeal"
)

const serieNumeroMaximo = 99_999_999

type SerieDatos struct {
	Tipo         *string `json:"tipo"`
	Serie        *string `json:"serie"`
	AplicaA      *string `json:"aplicaA"`
	UltimoNumero int64   `json:"ultimoNumero"`
	Activa       *bool   `json:"activa"`
}

type SerieRespuesta struct {
	ID           int64   `json:"id"`
	Tipo         string  `json:"tipo"`
	Serie        string  `json:"serie"`
	AplicaA      *string `json:"aplicaA"`
	UltimoNumero int64   `json:"ultimoNumero"`
	Activa       bool    `json:"activa"`
	Emitidos     int64   `json:"emitidos"`
}

func SeriesDeEmpresa(ctx context.Context, empresaID int64) ([]SerieRespuesta, error) {
	if err := serieExigirEmpresa(ctx, empresaID); err != nil {
		return nil, err
	}
	type fila struct {
		models.SerieCpe
		Emitidos int64 `db:"Emitidos"`
	}
	filas, err := db.Select[fila](ctx, `select s.*, (select count(*) from ComprobantesElectronicos c where c.Serie = s.Serie) as Emitidos
		from SeriesCpe s where s.EmpresaId = ? order by s.Tipo, s.AplicaA, s.Serie`, empresaID)
	if err != nil {
		return nil, err
	}
	lista := make([]SerieRespuesta, len(filas))
	for i, f := range filas {
		lista[i] = serieRespuesta(f.SerieCpe, f.Emitidos)
	}
	return lista, nil
}

func CrearSerie(ctx context.Context, empresaID int64, d SerieDatos) (SerieRespuesta, error) {
	if err := serieExigirEmpresa(ctx, empresaID); err != nil {
		return SerieRespuesta{}, err
	}
	tipo, serie, aplicaA, err := d.validar()
	if err != nil {
		return SerieRespuesta{}, err
	}
	if err := serieLibre(ctx, serie, 0); err != nil {
		return SerieRespuesta{}, err
	}
	maximo, err := serieMaximoEmitido(ctx, serie)
	if err != nil {
		return SerieRespuesta{}, err
	}
	if d.UltimoNumero < maximo {
		return SerieRespuesta{}, errores.Invalido("Ya hay comprobantes emitidos hasta el número %d con la serie %s", maximo, serie)
	}
	s := models.SerieCpe{EmpresaId: empresaID, Tipo: tipo, Serie: serie, AplicaA: aplicaA, UltimoNumero: d.UltimoNumero,
		Activa: d.Activa == nil || *d.Activa}
	if err := model.Create(ctx, &s); err != nil {
		return SerieRespuesta{}, err
	}
	serieAvisar(empresaID)
	return serieRespuesta(s, 0), nil
}

func EditarSerie(ctx context.Context, empresaID, id int64, d SerieDatos) (SerieRespuesta, error) {
	s, err := serieOError(ctx, empresaID, id)
	if err != nil {
		return SerieRespuesta{}, err
	}
	emitidos, err := db.SelectOne[int64](ctx, "select count(*) from ComprobantesElectronicos where Serie = ?", s.Serie)
	if err != nil {
		return SerieRespuesta{}, err
	}
	tipo, serie, aplicaA, err := d.validar()
	if err != nil {
		return SerieRespuesta{}, err
	}
	if emitidos > 0 && (tipo != s.Tipo || serie != s.Serie || !mismoTexto(aplicaA, s.AplicaA)) {
		return SerieRespuesta{}, errores.Conflicto(
			"La serie %s ya tiene comprobantes: solo se puede cambiar su numeración o desactivarla", s.Serie)
	}
	if serie != s.Serie {
		if err := serieLibre(ctx, serie, id); err != nil {
			return SerieRespuesta{}, err
		}
	}
	maximo, err := serieMaximoEmitido(ctx, s.Serie)
	if err != nil {
		return SerieRespuesta{}, err
	}
	if d.UltimoNumero < maximo {
		return SerieRespuesta{}, errores.Invalido(
			"No se puede bajar de %d: ya hay comprobantes emitidos hasta ese número con la serie %s", maximo, s.Serie)
	}
	s.Tipo, s.Serie, s.AplicaA, s.UltimoNumero, s.Activa = tipo, serie, aplicaA, d.UltimoNumero, d.Activa == nil || *d.Activa
	if err := model.Save(ctx, &s); err != nil {
		return SerieRespuesta{}, err
	}
	serieAvisar(empresaID)
	return serieRespuesta(s, emitidos), nil
}

func EliminarSerie(ctx context.Context, empresaID, id int64) error {
	s, err := serieOError(ctx, empresaID, id)
	if err != nil {
		return err
	}
	usada, err := db.SelectOne[int64](ctx, "select count(*) from ComprobantesElectronicos where Serie = ?", s.Serie)
	if err != nil {
		return err
	}
	if usada > 0 {
		return errores.Conflicto("La serie %s ya tiene comprobantes: desactívala en vez de eliminarla", s.Serie)
	}
	if err := model.Delete(ctx, &s); err != nil {
		return err
	}
	serieAvisar(empresaID)
	return nil
}

// CrearSeriesEstandar crea F001, B001 y las series de notas que falten. Las notas llevan la letra del
// comprobante que corrigen, como exige SUNAT.
func CrearSeriesEstandar(ctx context.Context, empresaID int64) ([]SerieRespuesta, error) {
	if err := serieExigirEmpresa(ctx, empresaID); err != nil {
		return nil, err
	}
	factura, boleta := CpeFactura, CpeBoleta
	estandar := []struct {
		tipo, serie string
		aplicaA     *string
	}{
		{CpeFactura, "F001", nil}, {CpeBoleta, "B001", nil},
		{CpeNotaCredito, "FC01", &factura}, {CpeNotaCredito, "BC01", &boleta},
		{CpeNotaDebito, "FD01", &factura}, {CpeNotaDebito, "BD01", &boleta},
	}
	existentes, err := db.Select[string](ctx, "select Serie from SeriesCpe")
	if err != nil {
		return nil, err
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		for _, e := range estandar {
			if slices.Contains(existentes, e.serie) {
				continue
			}
			s := models.SerieCpe{EmpresaId: empresaID, Tipo: e.tipo, Serie: e.serie, AplicaA: e.aplicaA, Activa: true}
			if err := model.Create(ctx, &s); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	serieAvisar(empresaID)
	return SeriesDeEmpresa(ctx, empresaID)
}

func serieAvisar(empresaID int64) {
	tiemporeal.Avisar("comprobantes", "series", struct {
		EmpresaID int64 `json:"empresaId"`
	}{empresaID})
}

func serieExigirEmpresa(ctx context.Context, empresaID int64) error {
	n, err := db.SelectOne[int](ctx, "select count(*) from Empresas where Id = ?", empresaID)
	if err != nil {
		return err
	}
	if n == 0 {
		return errores.NoEncontrado("Empresa no encontrada")
	}
	return nil
}

func serieOError(ctx context.Context, empresaID, id int64) (models.SerieCpe, error) {
	lista, err := db.Select[models.SerieCpe](ctx, "select * from SeriesCpe where Id = ? and EmpresaId = ?", id, empresaID)
	if err != nil {
		return models.SerieCpe{}, err
	}
	if len(lista) == 0 {
		return models.SerieCpe{}, errores.NoEncontrado("Serie no encontrada")
	}
	return lista[0], nil
}

func serieLibre(ctx context.Context, serie string, excepto int64) error {
	n, err := db.SelectOne[int](ctx, "select count(*) from SeriesCpe where Serie = ? and Id <> ?", serie, excepto)
	if err != nil {
		return err
	}
	if n > 0 {
		return errores.Conflicto("La serie %s ya existe", serie)
	}
	return nil
}

func serieMaximoEmitido(ctx context.Context, serie string) (int64, error) {
	return db.SelectOne[int64](ctx, "select coalesce(max(Numero), 0) from ComprobantesElectronicos where Serie = ?", serie)
}

// validar normaliza y revisa lo que SUNAT exige de una serie según su tipo.
func (d SerieDatos) validar() (tipo, serie string, aplicaA *string, err error) {
	if d.Tipo != nil {
		tipo = strings.TrimSpace(*d.Tipo)
	}
	if !cpeTipoValido(tipo) {
		return "", "", nil, errores.Invalido("El tipo debe ser factura, boleta, nota de crédito o nota de débito")
	}
	if d.Serie != nil {
		serie = strings.ToUpper(strings.TrimSpace(*d.Serie))
	}
	if largoUtf16(serie) != 4 || strings.IndexFunc(serie, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) >= 0 {
		return "", "", nil, errores.Invalido("La serie tiene cuatro caracteres, por ejemplo F001")
	}
	if d.UltimoNumero < 0 || d.UltimoNumero > serieNumeroMaximo {
		return "", "", nil, errores.Invalido("El último número va de 0 a 99,999,999")
	}
	letra := 'B'
	if cpeEsNota(tipo) {
		var a string
		if d.AplicaA != nil {
			a = strings.TrimSpace(*d.AplicaA)
		}
		if a != CpeFactura && a != CpeBoleta {
			return "", "", nil, errores.Invalido("Indica si la serie corrige facturas o boletas")
		}
		aplicaA = &a
		if a == CpeFactura {
			letra = 'F'
		}
	} else if tipo == CpeFactura {
		letra = 'F'
	}
	if []rune(serie)[0] != letra {
		return "", "", nil, errores.Invalido("La serie debe empezar con %c: así lo exige SUNAT para este documento", letra)
	}
	return tipo, serie, aplicaA, nil
}

func serieRespuesta(s models.SerieCpe, emitidos int64) SerieRespuesta {
	return SerieRespuesta{ID: s.ID, Tipo: s.Tipo, Serie: s.Serie, AplicaA: s.AplicaA, UltimoNumero: s.UltimoNumero,
		Activa: s.Activa, Emitidos: emitidos}
}

func mismoTexto(a, b *string) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
