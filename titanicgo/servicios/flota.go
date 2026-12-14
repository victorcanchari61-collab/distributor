package servicios

// Flota: tipos de vehículo, vehículos y conductores (FlotaService en .NET).
//
// El peso no está en el alta sino en los vencimientos (SOAT, revisión técnica, permiso de circulación,
// licencia): el estado de cada documento se calcula aquí, en un solo sitio, y de ahí lo toman la lista, el
// detalle y los resúmenes.

import (
	"context"
	"sort"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

// FlotaDiasAviso es desde cuándo un documento cuenta como "por vencer".
const FlotaDiasAviso = 30

const (
	VencimientoVencido   = "vencido"
	VencimientoPorVencer = "porVencer"
	VencimientoAlDia     = "alDia"
	VencimientoSinFecha  = "sinFecha"
)

type VencimientoRespuesta struct {
	Nombre        string     `json:"nombre"`
	Vence         *net.Fecha `json:"vence"`
	DiasRestantes *int       `json:"diasRestantes"`
	Estado        string     `json:"estado"`
}

// FlotaEvaluar dice en qué situación está una fecha de vencimiento. Se compara por día (el de hoy en UTC,
// como DateTime.UtcNow en .NET): un SOAT que vence hoy vale hoy.
func FlotaEvaluar(nombre string, vence *net.Fecha, hoy time.Time) VencimientoRespuesta {
	if vence == nil {
		return VencimientoRespuesta{Nombre: nombre, Estado: VencimientoSinFecha}
	}
	dia := func(t time.Time) time.Time { return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC) }
	v := vence.UTC()
	dias := int(dia(v).Sub(dia(hoy.UTC())).Hours() / 24)
	estado := VencimientoAlDia
	switch {
	case dias < 0:
		estado = VencimientoVencido
	case dias <= FlotaDiasAviso:
		estado = VencimientoPorVencer
	}
	return VencimientoRespuesta{Nombre: nombre, Vence: vence, DiasRestantes: &dias, Estado: estado}
}

// flotaPeor es el peor de todos. "Sin fecha" no es un problema (hay vehículos a los que no les aplica el
// permiso municipal), pero si no hay ninguna fecha tampoco se puede decir que esté al día.
func flotaPeor(vencimientos []VencimientoRespuesta) string {
	conFecha, vencido, porVencer := 0, false, false
	for _, v := range vencimientos {
		if v.Estado == VencimientoSinFecha {
			continue
		}
		conFecha++
		vencido = vencido || v.Estado == VencimientoVencido
		porVencer = porVencer || v.Estado == VencimientoPorVencer
	}
	switch {
	case conFecha == 0:
		return VencimientoSinFecha
	case vencido:
		return VencimientoVencido
	case porVencer:
		return VencimientoPorVencer
	}
	return VencimientoAlDia
}

// flotaTexto es el "?.Trim()" de .NET: nulo sigue nulo.
func flotaTexto(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	return &t
}

type flotaAviso struct {
	ID int64 `json:"id"`
}

// ------------------------------------------------------------------ Tipos de vehículo

type TipoVehiculoDatos struct {
	Nombre                string       `json:"nombre"`
	Descripcion           *string      `json:"descripcion"`
	CapacidadKgReferencia *net.Decimal `json:"capacidadKgReferencia"`
	Activo                *bool        `json:"activo"`
}

type TipoVehiculoRespuesta struct {
	ID                    int64        `json:"id" db:"Id"`
	Nombre                string       `json:"nombre" db:"Nombre"`
	Descripcion           *string      `json:"descripcion" db:"Descripcion"`
	CapacidadKgReferencia *net.Decimal `json:"capacidadKgReferencia" db:"CapacidadKgReferencia"`
	Activo                bool         `json:"activo" db:"Activo"`
	Vehiculos             int64        `json:"vehiculos" db:"Vehiculos"`
}

func TiposVehiculo(ctx context.Context) ([]TipoVehiculoRespuesta, error) {
	return db.Select[TipoVehiculoRespuesta](ctx, `
		select t.Id, t.Nombre, t.Descripcion, t.CapacidadKgReferencia, t.Activo,
			(select count(*) from Vehiculos v where v.TipoVehiculoId = t.Id) as Vehiculos
		from TiposVehiculo t order by t.Nombre`)
}

func TipoVehiculo(ctx context.Context, id int64) (TipoVehiculoRespuesta, error) {
	tipos, err := TiposVehiculo(ctx)
	if err != nil {
		return TipoVehiculoRespuesta{}, err
	}
	for _, t := range tipos {
		if t.ID == id {
			return t, nil
		}
	}
	return TipoVehiculoRespuesta{}, errores.NoEncontrado("Tipo de vehículo no encontrado")
}

func CrearTipoVehiculo(ctx context.Context, d TipoVehiculoDatos) (TipoVehiculoRespuesta, error) {
	nombre, err := tipoVehiculoNombre(ctx, d.Nombre, 0)
	if err != nil {
		return TipoVehiculoRespuesta{}, err
	}
	tipo := models.TipoVehiculo{FechaCreacion: net.Ahora()}
	tipoVehiculoAplicar(&tipo, nombre, d)
	if err := model.Create(ctx, &tipo); err != nil {
		return TipoVehiculoRespuesta{}, err
	}
	tiemporeal.Avisar("flota", "tipoCreado", flotaAviso{tipo.ID})
	return TipoVehiculo(ctx, tipo.ID)
}

func EditarTipoVehiculo(ctx context.Context, id int64, d TipoVehiculoDatos) (TipoVehiculoRespuesta, error) {
	tipo, err := flotaBuscar[models.TipoVehiculo](ctx, "TiposVehiculo", id, "Tipo de vehículo no encontrado")
	if err != nil {
		return TipoVehiculoRespuesta{}, err
	}
	nombre, err := tipoVehiculoNombre(ctx, d.Nombre, id)
	if err != nil {
		return TipoVehiculoRespuesta{}, err
	}
	tipoVehiculoAplicar(&tipo, nombre, d)
	if err := model.Save(ctx, &tipo); err != nil {
		return TipoVehiculoRespuesta{}, err
	}
	tiemporeal.Avisar("flota", "tipoActualizado", flotaAviso{tipo.ID})
	return TipoVehiculo(ctx, id)
}

func tipoVehiculoNombre(ctx context.Context, nombre string, excepto int64) (string, error) {
	nombre = strings.TrimSpace(nombre)
	if nombre == "" {
		return "", errores.Invalido("Ponle un nombre al tipo de vehículo")
	}
	usado, err := flotaExiste(ctx, "select count(*) from TiposVehiculo where Nombre = ? and Id <> ?", nombre, excepto)
	if err != nil {
		return "", err
	}
	if usado {
		return "", errores.Conflicto("Ya existe un tipo de vehículo con ese nombre")
	}
	return nombre, nil
}

func tipoVehiculoAplicar(t *models.TipoVehiculo, nombre string, d TipoVehiculoDatos) {
	t.Nombre = nombre
	t.Descripcion = flotaTexto(d.Descripcion)
	t.CapacidadKgReferencia = d.CapacidadKgReferencia
	t.Activo = d.Activo == nil || *d.Activo
}

// ------------------------------------------------------------------ Vehículos

type VehiculoDatos struct {
	Placa                   string       `json:"placa"`
	TipoVehiculoID          int64        `json:"tipoVehiculoId"`
	Marca                   *string      `json:"marca"`
	Modelo                  *string      `json:"modelo"`
	Anio                    *int64       `json:"anio"`
	Color                   *string      `json:"color"`
	CapacidadKg             *net.Decimal `json:"capacidadKg"`
	SoatNumero              *string      `json:"soatNumero"`
	SoatVence               *net.Fecha   `json:"soatVence"`
	RevisionTecnicaVence    *net.Fecha   `json:"revisionTecnicaVence"`
	PermisoCirculacionVence *net.Fecha   `json:"permisoCirculacionVence"`
	Foto                    *string      `json:"foto"`
	ConductorID             *int64       `json:"conductorId"`
	Observacion             *string      `json:"observacion"`
	Activo                  *bool        `json:"activo"`
}

type VehiculoRespuesta struct {
	ID                      int64                  `json:"id"`
	Placa                   string                 `json:"placa"`
	TipoVehiculoID          int64                  `json:"tipoVehiculoId"`
	TipoVehiculo            string                 `json:"tipoVehiculo"`
	Marca                   *string                `json:"marca"`
	Modelo                  *string                `json:"modelo"`
	Anio                    *int64                 `json:"anio"`
	Color                   *string                `json:"color"`
	CapacidadKg             *net.Decimal           `json:"capacidadKg"`
	SoatNumero              *string                `json:"soatNumero"`
	SoatVence               *net.Fecha             `json:"soatVence"`
	RevisionTecnicaVence    *net.Fecha             `json:"revisionTecnicaVence"`
	PermisoCirculacionVence *net.Fecha             `json:"permisoCirculacionVence"`
	Foto                    *string                `json:"foto"`
	ConductorID             *int64                 `json:"conductorId"`
	Conductor               *string                `json:"conductor"`
	Observacion             *string                `json:"observacion"`
	Activo                  bool                   `json:"activo"`
	FechaCreacion           net.Fecha              `json:"fechaCreacion"`
	Vencimientos            []VencimientoRespuesta `json:"vencimientos"`
	EstadoDocumentos        string                 `json:"estadoDocumentos"`
}

type ResumenFlotaRespuesta struct {
	Vehiculos           int `json:"vehiculos"`
	Activos             int `json:"activos"`
	ConDocumentoVencido int `json:"conDocumentoVencido"`
	PorVencer           int `json:"porVencer"`
}

type vehiculoFila struct {
	models.Vehiculo
	TipoNombre *string `db:"TipoNombre"`
	Conductor  *string `db:"ConductorNombre"`
}

func Vehiculos(ctx context.Context) ([]VehiculoRespuesta, error) {
	return vehiculos(ctx, nil)
}

func Vehiculo(ctx context.Context, id int64) (VehiculoRespuesta, error) {
	lista, err := vehiculos(ctx, &id)
	if err != nil {
		return VehiculoRespuesta{}, err
	}
	if len(lista) == 0 {
		return VehiculoRespuesta{}, errores.NoEncontrado("Vehículo no encontrado")
	}
	return lista[0], nil
}

func vehiculos(ctx context.Context, id *int64) ([]VehiculoRespuesta, error) {
	consulta := `
		select v.*, t.Nombre as TipoNombre, c.Nombre as ConductorNombre
		from Vehiculos v
		left join TiposVehiculo t on t.Id = v.TipoVehiculoId
		left join Conductores c on c.Id = v.ConductorId`
	args := []any{}
	if id != nil {
		consulta += " where v.Id = ?"
		args = append(args, *id)
	}
	filas, err := db.Select[vehiculoFila](ctx, consulta+" order by v.Placa", args...)
	if err != nil {
		return nil, err
	}
	hoy := time.Now().UTC()
	lista := make([]VehiculoRespuesta, len(filas))
	for i, f := range filas {
		lista[i] = vehiculoRespuesta(f, hoy)
	}
	return lista, nil
}

func vehiculoRespuesta(f vehiculoFila, hoy time.Time) VehiculoRespuesta {
	v := f.Vehiculo
	vencimientos := []VencimientoRespuesta{
		FlotaEvaluar("SOAT", v.SoatVence, hoy),
		FlotaEvaluar("Revisión técnica", v.RevisionTecnicaVence, hoy),
		FlotaEvaluar("Permiso de circulación", v.PermisoCirculacionVence, hoy),
	}
	tipo := ""
	if f.TipoNombre != nil {
		tipo = *f.TipoNombre
	}
	return VehiculoRespuesta{
		ID: v.ID, Placa: v.Placa, TipoVehiculoID: v.TipoVehiculoId, TipoVehiculo: tipo,
		Marca: v.Marca, Modelo: v.Modelo, Anio: v.Anio, Color: v.Color, CapacidadKg: v.CapacidadKg,
		SoatNumero: v.SoatNumero, SoatVence: v.SoatVence, RevisionTecnicaVence: v.RevisionTecnicaVence,
		PermisoCirculacionVence: v.PermisoCirculacionVence, Foto: v.Foto,
		ConductorID: v.ConductorId, Conductor: f.Conductor, Observacion: v.Observacion, Activo: v.Activo,
		FechaCreacion: v.FechaCreacion, Vencimientos: vencimientos, EstadoDocumentos: flotaPeor(vencimientos),
	}
}

func CrearVehiculo(ctx context.Context, d VehiculoDatos) (VehiculoRespuesta, error) {
	placa, err := vehiculoPlaca(ctx, d.Placa, 0)
	if err != nil {
		return VehiculoRespuesta{}, err
	}
	if err := vehiculoReferencias(ctx, d); err != nil {
		return VehiculoRespuesta{}, err
	}
	v := models.Vehiculo{Placa: placa, FechaCreacion: net.Ahora()}
	vehiculoAplicar(&v, d)
	if err := model.Create(ctx, &v); err != nil {
		return VehiculoRespuesta{}, err
	}
	tiemporeal.Avisar("flota", "creado", flotaAviso{v.ID})
	return Vehiculo(ctx, v.ID)
}

func EditarVehiculo(ctx context.Context, id int64, d VehiculoDatos) (VehiculoRespuesta, error) {
	v, err := flotaBuscar[models.Vehiculo](ctx, "Vehiculos", id, "Vehículo no encontrado")
	if err != nil {
		return VehiculoRespuesta{}, err
	}
	placa, err := vehiculoPlaca(ctx, d.Placa, id)
	if err != nil {
		return VehiculoRespuesta{}, err
	}
	if err := vehiculoReferencias(ctx, d); err != nil {
		return VehiculoRespuesta{}, err
	}
	v.Placa = placa
	vehiculoAplicar(&v, d)
	if err := model.Save(ctx, &v); err != nil {
		return VehiculoRespuesta{}, err
	}
	tiemporeal.Avisar("flota", "actualizado", flotaAviso{v.ID})
	return Vehiculo(ctx, id)
}

func ResumenFlota(ctx context.Context) (ResumenFlotaRespuesta, error) {
	lista, err := Vehiculos(ctx)
	if err != nil {
		return ResumenFlotaRespuesta{}, err
	}
	r := ResumenFlotaRespuesta{Vehiculos: len(lista)}
	for _, v := range lista {
		if v.Activo {
			r.Activos++
		}
		switch v.EstadoDocumentos {
		case VencimientoVencido:
			r.ConDocumentoVencido++
		case VencimientoPorVencer:
			r.PorVencer++
		}
	}
	return r, nil
}

// vehiculoPlaca deja la placa sin espacios y en mayúsculas ("abc 123" y "ABC123" son la misma) y revisa que
// no la tenga otro vehículo.
func vehiculoPlaca(ctx context.Context, placa string, excepto int64) (string, error) {
	limpia := strings.ReplaceAll(strings.ToUpper(strings.TrimSpace(placa)), " ", "")
	if limpia == "" {
		return "", errores.Invalido("La placa es obligatoria")
	}
	usada, err := flotaExiste(ctx, "select count(*) from Vehiculos where Placa = ? and Id <> ?", limpia, excepto)
	if err != nil {
		return "", err
	}
	if usada {
		return "", errores.Conflicto("Ya hay un vehículo con la placa %s", limpia)
	}
	return limpia, nil
}

func vehiculoReferencias(ctx context.Context, d VehiculoDatos) error {
	tipo, err := flotaExiste(ctx, "select count(*) from TiposVehiculo where Id = ?", d.TipoVehiculoID)
	if err != nil {
		return err
	}
	if !tipo {
		return errores.Invalido("Elige el tipo de vehículo")
	}
	if d.ConductorID != nil {
		conductor, err := flotaExiste(ctx, "select count(*) from Conductores where Id = ?", *d.ConductorID)
		if err != nil {
			return err
		}
		if !conductor {
			return errores.Invalido("El conductor elegido no existe")
		}
	}
	return nil
}

func vehiculoAplicar(v *models.Vehiculo, d VehiculoDatos) {
	v.TipoVehiculoId = d.TipoVehiculoID
	v.Marca = flotaTexto(d.Marca)
	v.Modelo = flotaTexto(d.Modelo)
	v.Anio = d.Anio
	v.Color = flotaTexto(d.Color)
	v.CapacidadKg = d.CapacidadKg
	v.SoatNumero = flotaTexto(d.SoatNumero)
	v.SoatVence = d.SoatVence
	v.RevisionTecnicaVence = d.RevisionTecnicaVence
	v.PermisoCirculacionVence = d.PermisoCirculacionVence
	v.Foto = d.Foto
	v.ConductorId = d.ConductorID
	v.Observacion = flotaTexto(d.Observacion)
	v.Activo = d.Activo == nil || *d.Activo
}

// ------------------------------------------------------------------ Conductores

type ConductorDatos struct {
	Nombre            string     `json:"nombre"`
	Documento         string     `json:"documento"`
	Telefono          *string    `json:"telefono"`
	Direccion         *string    `json:"direccion"`
	LicenciaNumero    *string    `json:"licenciaNumero"`
	LicenciaCategoria *string    `json:"licenciaCategoria"`
	LicenciaVence     *net.Fecha `json:"licenciaVence"`
	Foto              *string    `json:"foto"`
	FechaIngreso      *net.Fecha `json:"fechaIngreso"`
	Observacion       *string    `json:"observacion"`
	Activo            *bool      `json:"activo"`
}

type ConductorRespuesta struct {
	ID                int64                  `json:"id"`
	Nombre            string                 `json:"nombre"`
	Documento         string                 `json:"documento"`
	Telefono          *string                `json:"telefono"`
	Direccion         *string                `json:"direccion"`
	LicenciaNumero    *string                `json:"licenciaNumero"`
	LicenciaCategoria *string                `json:"licenciaCategoria"`
	LicenciaVence     *net.Fecha             `json:"licenciaVence"`
	Foto              *string                `json:"foto"`
	FechaIngreso      *net.Fecha             `json:"fechaIngreso"`
	Observacion       *string                `json:"observacion"`
	Activo            bool                   `json:"activo"`
	FechaCreacion     net.Fecha              `json:"fechaCreacion"`
	Vehiculos         []string               `json:"vehiculos"`
	Vencimientos      []VencimientoRespuesta `json:"vencimientos"`
	EstadoDocumentos  string                 `json:"estadoDocumentos"`
}

type ResumenConductoresRespuesta struct {
	Conductores        int `json:"conductores"`
	Activos            int `json:"activos"`
	ConLicenciaVencida int `json:"conLicenciaVencida"`
	PorVencer          int `json:"porVencer"`
}

func Conductores(ctx context.Context) ([]ConductorRespuesta, error) {
	return conductores(ctx, nil)
}

func Conductor(ctx context.Context, id int64) (ConductorRespuesta, error) {
	lista, err := conductores(ctx, &id)
	if err != nil {
		return ConductorRespuesta{}, err
	}
	if len(lista) == 0 {
		return ConductorRespuesta{}, errores.NoEncontrado("Conductor no encontrado")
	}
	return lista[0], nil
}

func conductores(ctx context.Context, id *int64) ([]ConductorRespuesta, error) {
	consulta, args := "select * from Conductores", []any{}
	placas := "select ConductorId, Placa from Vehiculos where ConductorId is not null"
	if id != nil {
		consulta += " where Id = ?"
		placas += " and ConductorId = ?"
		args = append(args, *id)
	}
	filas, err := db.Select[models.Conductor](ctx, consulta+" order by Nombre", args...)
	if err != nil {
		return nil, err
	}
	asignados, err := db.Select[struct {
		ConductorID int64  `db:"ConductorId"`
		Placa       string `db:"Placa"`
	}](ctx, placas, args...)
	if err != nil {
		return nil, err
	}
	porConductor := map[int64][]string{}
	for _, a := range asignados {
		porConductor[a.ConductorID] = append(porConductor[a.ConductorID], a.Placa)
	}

	hoy := time.Now().UTC()
	lista := make([]ConductorRespuesta, len(filas))
	for i, c := range filas {
		vehiculos := porConductor[c.ID]
		if vehiculos == nil {
			vehiculos = []string{}
		}
		sort.Strings(vehiculos)
		vencimientos := []VencimientoRespuesta{FlotaEvaluar("Licencia", c.LicenciaVence, hoy)}
		lista[i] = ConductorRespuesta{
			ID: c.ID, Nombre: c.Nombre, Documento: c.Documento, Telefono: c.Telefono, Direccion: c.Direccion,
			LicenciaNumero: c.LicenciaNumero, LicenciaCategoria: c.LicenciaCategoria, LicenciaVence: c.LicenciaVence,
			Foto: c.Foto, FechaIngreso: c.FechaIngreso, Observacion: c.Observacion, Activo: c.Activo,
			FechaCreacion: c.FechaCreacion, Vehiculos: vehiculos, Vencimientos: vencimientos,
			EstadoDocumentos: flotaPeor(vencimientos),
		}
	}
	return lista, nil
}

func CrearConductor(ctx context.Context, d ConductorDatos) (ConductorRespuesta, error) {
	nombre, documento, err := conductorIdentidad(ctx, d, 0)
	if err != nil {
		return ConductorRespuesta{}, err
	}
	c := models.Conductor{Nombre: nombre, Documento: documento, FechaCreacion: net.Ahora()}
	conductorAplicar(&c, d)
	if err := model.Create(ctx, &c); err != nil {
		return ConductorRespuesta{}, err
	}
	tiemporeal.Avisar("conductores", "creado", flotaAviso{c.ID})
	return Conductor(ctx, c.ID)
}

func EditarConductor(ctx context.Context, id int64, d ConductorDatos) (ConductorRespuesta, error) {
	c, err := flotaBuscar[models.Conductor](ctx, "Conductores", id, "Conductor no encontrado")
	if err != nil {
		return ConductorRespuesta{}, err
	}
	nombre, documento, err := conductorIdentidad(ctx, d, id)
	if err != nil {
		return ConductorRespuesta{}, err
	}
	c.Nombre, c.Documento = nombre, documento
	conductorAplicar(&c, d)
	if err := model.Save(ctx, &c); err != nil {
		return ConductorRespuesta{}, err
	}
	tiemporeal.Avisar("conductores", "actualizado", flotaAviso{c.ID})
	return Conductor(ctx, id)
}

func ResumenConductores(ctx context.Context) (ResumenConductoresRespuesta, error) {
	lista, err := Conductores(ctx)
	if err != nil {
		return ResumenConductoresRespuesta{}, err
	}
	r := ResumenConductoresRespuesta{Conductores: len(lista)}
	for _, c := range lista {
		if c.Activo {
			r.Activos++
		}
		switch c.EstadoDocumentos {
		case VencimientoVencido:
			r.ConLicenciaVencida++
		case VencimientoPorVencer:
			r.PorVencer++
		}
	}
	return r, nil
}

func conductorIdentidad(ctx context.Context, d ConductorDatos, excepto int64) (string, string, error) {
	documento := strings.TrimSpace(d.Documento)
	nombre := strings.TrimSpace(d.Nombre)
	if nombre == "" {
		return "", "", errores.Invalido("Ponle el nombre del conductor")
	}
	if documento == "" {
		return "", "", errores.Invalido("El documento es obligatorio")
	}
	usado, err := flotaExiste(ctx, "select count(*) from Conductores where Documento = ? and Id <> ?", documento, excepto)
	if err != nil {
		return "", "", err
	}
	if usado {
		return "", "", errores.Conflicto("Ya hay un conductor con el documento %s", documento)
	}
	return nombre, documento, nil
}

func conductorAplicar(c *models.Conductor, d ConductorDatos) {
	c.Telefono = flotaTexto(d.Telefono)
	c.Direccion = flotaTexto(d.Direccion)
	c.LicenciaNumero = flotaTexto(d.LicenciaNumero)
	c.LicenciaCategoria = flotaTexto(d.LicenciaCategoria)
	c.LicenciaVence = d.LicenciaVence
	c.Foto = d.Foto
	c.FechaIngreso = d.FechaIngreso
	c.Observacion = flotaTexto(d.Observacion)
	c.Activo = d.Activo == nil || *d.Activo
}

// ------------------------------------------------------------------ Comunes

func flotaBuscar[M any](ctx context.Context, tabla string, id int64, noExiste string) (M, error) {
	lista, err := db.Select[M](ctx, "select * from "+tabla+" where Id = ?", id)
	if err != nil {
		var cero M
		return cero, err
	}
	if len(lista) == 0 {
		var cero M
		return cero, errores.NoEncontrado("%s", noExiste)
	}
	return lista[0], nil
}

func flotaExiste(ctx context.Context, consulta string, args ...any) (bool, error) {
	n, err := db.SelectOne[int64](ctx, consulta, args...)
	return n > 0, err
}
