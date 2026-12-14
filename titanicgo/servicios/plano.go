package servicios

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

// El plano de cada piso: una cuadrícula de planoColumnas × planoFilas celdas donde se dibujan los lugares del piso y
// los pasillos y escaleras (PlanoService en .NET).
//
// Cada piso es un plano. Un almacén sin pisos tiene uno solo, con sus lugares sueltos. En un mismo plano nada se
// encima. La escalera une pisos: ocupa el mismo lugar en todos los que cruza (de P1 a P3 pasa por P2).
//
// Los pisos se manejan como int64 donde 0 es "sin piso" (el plano único de un almacén sin pisos): ningún Id es 0.

const (
	planoColumnas      = 24
	planoFilas         = 14
	planoMaximoPartes  = 30
	PlanoPasillo       = "PASILLO"
	PlanoEscalera      = "ESCALERA"
	planoSinNumeroPiso = math.MaxInt32
)

type ElementoPlanoRespuesta struct {
	ID          int64   `json:"id"`
	PisoID      *int64  `json:"pisoId"`
	HastaPisoID *int64  `json:"hastaPisoId"`
	Pisos       []int64 `json:"pisos"`
	Tipo        string  `json:"tipo"`
	Nombre      string  `json:"nombre"`
	X           int64   `json:"x"`
	Y           int64   `json:"y"`
	Ancho       int64   `json:"ancho"`
	Alto        int64   `json:"alto"`
}

type PlanoRespuesta struct {
	AlmacenID int64                    `json:"almacenId"`
	Columnas  int                      `json:"columnas"`
	Filas     int                      `json:"filas"`
	Elementos []ElementoPlanoRespuesta `json:"elementos"`
}

type PlanoPosicion struct {
	X           *int64      `json:"x"`
	Y           *int64      `json:"y"`
	Ancho       *int64      `json:"ancho"`
	Alto        *int64      `json:"alto"`
	Partes      []RectPlano `json:"partes"`
	HastaPisoID *int64      `json:"hastaPisoId"`
}

type PlanoElementoDatos struct {
	PisoID      *int64 `json:"pisoId"`
	Tipo        string `json:"tipo"`
	HastaPisoID *int64 `json:"hastaPisoId"`
	Nombre      string `json:"nombre"`
	X           int64  `json:"x"`
	Y           int64  `json:"y"`
	Ancho       int64  `json:"ancho"`
	Alto        int64  `json:"alto"`
}

func (d PlanoElementoDatos) validar() error {
	return errores.Validar(
		errores.Si(d.Tipo != PlanoPasillo && d.Tipo != PlanoEscalera, "Elige si es pasillo o escalera"),
		errores.Si(strings.TrimSpace(d.Nombre) == "", "Ponle un nombre"),
		catalogoMaximo("Nombre", d.Nombre, 80),
	)
}

func Plano(ctx context.Context, almacenID int64) (PlanoRespuesta, error) {
	if err := ubicacionExigirAlmacen(ctx, almacenID); err != nil {
		return PlanoRespuesta{}, err
	}
	orden, err := planoPisosEnOrden(ctx, almacenID)
	if err != nil {
		return PlanoRespuesta{}, err
	}
	elementos, err := db.Select[models.ElementoPlano](ctx, "select * from ElementosPlano where AlmacenId = ? order by Id", almacenID)
	if err != nil {
		return PlanoRespuesta{}, err
	}
	r := PlanoRespuesta{AlmacenID: almacenID, Columnas: planoColumnas, Filas: planoFilas, Elementos: []ElementoPlanoRespuesta{}}
	for _, e := range elementos {
		r.Elementos = append(r.Elementos, planoRespuesta(e, orden))
	}
	return r, nil
}

// PosicionarLugar dibuja un lugar en el plano de su piso, o lo saca si todo viene nulo.
func PosicionarLugar(ctx context.Context, ubicacionID int64, d PlanoPosicion) (UbicacionRespuesta, error) {
	todo := d.X != nil && d.Y != nil && d.Ancho != nil && d.Alto != nil
	nada := d.X == nil && d.Y == nil && d.Ancho == nil && d.Alto == nil
	if err := errores.Validar(errores.Si(!todo && !nada, "Falta la posición o el tamaño en el plano")); err != nil {
		return UbicacionRespuesta{}, err
	}

	lugar, err := ubicacionOError(ctx, ubicacionID)
	if err != nil {
		return UbicacionRespuesta{}, err
	}
	if lugar.Tipo == UbicacionPiso {
		return UbicacionRespuesta{}, errores.Invalido("Un piso no se dibuja: cada piso es un plano.")
	}

	if todo {
		partes := d.Partes
		if partes == nil {
			partes = []RectPlano{}
		}
		if len(partes) > planoMaximoPartes {
			return UbicacionRespuesta{}, errores.Invalido("Un lugar puede tener hasta %d partes.", planoMaximoPartes)
		}
		todas := append([]RectPlano{{*d.X, *d.Y, *d.Ancho, *d.Alto}}, partes...)
		for i := range todas {
			for j := i + 1; j < len(todas); j++ {
				if todas[i].choca(todas[j]) {
					return UbicacionRespuesta{}, errores.Invalido("Dos partes del lugar se enciman.")
				}
			}
		}
		if !planoConectadas(todas) {
			return UbicacionRespuesta{}, errores.Invalido("Cada parte tiene que tocar al resto del lugar, por un lado.")
		}

		// Doble altura: sin dato se queda como estaba; el mismo piso del lugar se la quita.
		orden, err := planoPisosEnOrden(ctx, lugar.AlmacenId)
		if err != nil {
			return UbicacionRespuesta{}, err
		}
		hasta := lugar.PlanoHastaPisoId
		if d.HastaPisoID != nil {
			if lugar.PadreId != nil && *d.HastaPisoID == *lugar.PadreId {
				hasta = nil
			} else {
				h, err := planoExigirEncima(planoClave(lugar.PadreId), *d.HastaPisoID, orden)
				if err != nil {
					return UbicacionRespuesta{}, err
				}
				hasta = &h
			}
		}

		pisos := planoPisosEntre(planoClave(lugar.PadreId), planoClave(hasta), orden)
		if err := planoExigirLibre(ctx, lugar.AlmacenId, pisos, todas, lugar.ID, 0); err != nil {
			return UbicacionRespuesta{}, err
		}
		lugar.PlanoX, lugar.PlanoY, lugar.PlanoAncho, lugar.PlanoAlto = d.X, d.Y, d.Ancho, d.Alto
		lugar.PlanoPartes = planoEscribirPartes(partes)
		lugar.PlanoHastaPisoId = hasta
	} else {
		lugar.PlanoX, lugar.PlanoY, lugar.PlanoAncho, lugar.PlanoAlto = nil, nil, nil, nil
		lugar.PlanoPartes, lugar.PlanoHastaPisoId = nil, nil
	}

	if err := model.Save(ctx, &lugar); err != nil {
		return UbicacionRespuesta{}, err
	}
	tiemporeal.Avisar("ubicaciones", "plano", ubicacionAviso{lugar.AlmacenId})
	return ubicacionUna(ctx, lugar.AlmacenId, lugar.ID)
}

func CrearElementoPlano(ctx context.Context, almacenID int64, d PlanoElementoDatos) (ElementoPlanoRespuesta, error) {
	if err := d.validar(); err != nil {
		return ElementoPlanoRespuesta{}, err
	}
	if err := ubicacionExigirAlmacen(ctx, almacenID); err != nil {
		return ElementoPlanoRespuesta{}, err
	}
	orden, err := planoPisosEnOrden(ctx, almacenID)
	if err != nil {
		return ElementoPlanoRespuesta{}, err
	}
	if d.PisoID != nil {
		if !slices.Contains(orden, *d.PisoID) {
			return ElementoPlanoRespuesta{}, errores.Invalido("Ese piso no es de este almacén")
		}
	} else if len(orden) > 0 {
		return ElementoPlanoRespuesta{}, errores.Invalido("Este almacén usa pisos: elige en qué piso va.")
	}

	// La escalera llega a otro piso; un pasillo puede estar abierto hasta un piso de arriba (doble altura).
	piso := planoClave(d.PisoID)
	var hasta *int64
	switch {
	case d.Tipo == PlanoEscalera:
		h, err := planoExigirLlegada(piso, d.HastaPisoID, orden)
		if err != nil {
			return ElementoPlanoRespuesta{}, err
		}
		hasta = &h
	case d.HastaPisoID != nil && (d.PisoID == nil || *d.HastaPisoID != *d.PisoID):
		h, err := planoExigirEncima(piso, *d.HastaPisoID, orden)
		if err != nil {
			return ElementoPlanoRespuesta{}, err
		}
		hasta = &h
	}

	rect := RectPlano{d.X, d.Y, d.Ancho, d.Alto}
	if err := planoExigirLibre(ctx, almacenID, planoPisosEntre(piso, planoClave(hasta), orden), []RectPlano{rect}, 0, 0); err != nil {
		return ElementoPlanoRespuesta{}, err
	}

	e := models.ElementoPlano{AlmacenId: almacenID, PisoId: d.PisoID, HastaPisoId: hasta, Tipo: d.Tipo,
		Nombre: strings.TrimSpace(d.Nombre), X: d.X, Y: d.Y, Ancho: d.Ancho, Alto: d.Alto, FechaCreacion: net.Ahora()}
	if err := model.Create(ctx, &e); err != nil {
		return ElementoPlanoRespuesta{}, err
	}
	tiemporeal.Avisar("ubicaciones", "plano", ubicacionAviso{almacenID})
	return planoRespuesta(e, orden), nil
}

func EditarElementoPlano(ctx context.Context, id int64, d PlanoElementoDatos) (ElementoPlanoRespuesta, error) {
	if err := d.validar(); err != nil {
		return ElementoPlanoRespuesta{}, err
	}
	e, err := planoElementoOError(ctx, id)
	if err != nil {
		return ElementoPlanoRespuesta{}, err
	}
	orden, err := planoPisosEnOrden(ctx, e.AlmacenId)
	if err != nil {
		return ElementoPlanoRespuesta{}, err
	}

	// A dónde llega la escalera, o hasta dónde está abierto el pasillo: sin dato, lo de siempre. En un pasillo, su
	// mismo piso le quita la doble altura.
	piso := planoClave(e.PisoId)
	hasta := e.HastaPisoId
	if d.HastaPisoID != nil {
		switch {
		case e.Tipo == PlanoEscalera:
			h, err := planoExigirLlegada(piso, d.HastaPisoID, orden)
			if err != nil {
				return ElementoPlanoRespuesta{}, err
			}
			hasta = &h
		case e.PisoId != nil && *d.HastaPisoID == *e.PisoId:
			hasta = nil
		default:
			h, err := planoExigirEncima(piso, *d.HastaPisoID, orden)
			if err != nil {
				return ElementoPlanoRespuesta{}, err
			}
			hasta = &h
		}
	}

	rect := RectPlano{d.X, d.Y, d.Ancho, d.Alto}
	if err := planoExigirLibre(ctx, e.AlmacenId, planoPisosEntre(piso, planoClave(hasta), orden), []RectPlano{rect}, 0, id); err != nil {
		return ElementoPlanoRespuesta{}, err
	}

	e.Nombre, e.HastaPisoId = strings.TrimSpace(d.Nombre), hasta
	e.X, e.Y, e.Ancho, e.Alto = d.X, d.Y, d.Ancho, d.Alto
	if err := model.Save(ctx, &e); err != nil {
		return ElementoPlanoRespuesta{}, err
	}
	tiemporeal.Avisar("ubicaciones", "plano", ubicacionAviso{e.AlmacenId})
	return planoRespuesta(e, orden), nil
}

func EliminarElementoPlano(ctx context.Context, id int64) error {
	e, err := planoElementoOError(ctx, id)
	if err != nil {
		return err
	}
	if err := model.Delete(ctx, &e); err != nil {
		return err
	}
	tiemporeal.Avisar("ubicaciones", "plano", ubicacionAviso{e.AlmacenId})
	return nil
}

func planoElementoOError(ctx context.Context, id int64) (models.ElementoPlano, error) {
	filas, err := db.Select[models.ElementoPlano](ctx, "select * from ElementosPlano where Id = ?", id)
	if err != nil {
		return models.ElementoPlano{}, err
	}
	if len(filas) == 0 {
		return models.ElementoPlano{}, errores.NoEncontrado("Ese pasillo o escalera ya no existe")
	}
	return filas[0], nil
}

// ------------------------------------------------------------- Pisos y escaleras

// planoPisosEnOrden son los pisos del almacén de abajo hacia arriba, por el número de su código (P2 antes que P10).
func planoPisosEnOrden(ctx context.Context, almacenID int64) ([]int64, error) {
	pisos, err := db.Select[models.UbicacionAlmacen](ctx,
		"select * from UbicacionesAlmacen where AlmacenId = ? and PadreId is null and Tipo = ?", almacenID, UbicacionPiso)
	if err != nil {
		return nil, err
	}
	return planoOrdenarPisos(pisos), nil
}

// planoOrdenarPisos toma de la lista solo los pisos de la raíz y los ordena por número de código y luego por Id.
func planoOrdenarPisos(filas []models.UbicacionAlmacen) []int64 {
	type piso struct {
		id     int64
		numero int64
	}
	pisos := []piso{}
	for _, u := range filas {
		if u.PadreId == nil && u.Tipo == UbicacionPiso {
			pisos = append(pisos, piso{u.ID, planoNumeroDePiso(u.Codigo)})
		}
	}
	slices.SortStableFunc(pisos, func(a, b piso) int {
		if a.numero != b.numero {
			return cmpInt(a.numero, b.numero)
		}
		return cmpInt(a.id, b.id)
	})
	orden := make([]int64, len(pisos))
	for i, p := range pisos {
		orden[i] = p.id
	}
	return orden
}

func cmpInt(a, b int64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// planoNumeroDePiso es el número de un piso por su código (P2 → 2); los que no siguen la serie van al final.
func planoNumeroDePiso(codigo string) int64 {
	if len(codigo) > 1 && (codigo[0] == 'P' || codigo[0] == 'p') {
		if n, err := strconv.ParseInt(strings.TrimSpace(codigo[1:]), 10, 32); err == nil {
			return n
		}
	}
	return planoSinNumeroPiso
}

// planoPisosEntre son los pisos que ocupa algo que va de un piso a otro, de abajo hacia arriba y con los del medio.
// Sin el otro piso, solo el suyo; en un almacén sin pisos, su único plano (0).
func planoPisosEntre(desde, hasta int64, orden []int64) []int64 {
	if desde == 0 || hasta == 0 {
		return []int64{desde}
	}
	i, j := slices.Index(orden, desde), slices.Index(orden, hasta)
	if i < 0 || j < 0 {
		return []int64{desde}
	}
	menor, mayor := min(i, j), max(i, j)
	return slices.Clone(orden[menor : mayor+1])
}

// planoSoloPisos quita el "sin piso" (0) de una lista de pisos.
func planoSoloPisos(pisos []int64) []int64 {
	lista := []int64{}
	for _, p := range pisos {
		if p != 0 {
			lista = append(lista, p)
		}
	}
	return lista
}

func planoClave(id *int64) int64 {
	if id == nil {
		return 0
	}
	return *id
}

// planoExigirEncima: una doble altura llega a un piso de arriba del suyo, de este mismo almacén.
func planoExigirEncima(piso, hasta int64, orden []int64) (int64, error) {
	if piso == 0 {
		return 0, errores.Invalido("La doble altura se usa en un almacén con pisos.")
	}
	i, j := slices.Index(orden, piso), slices.Index(orden, hasta)
	if !(i >= 0 && j > i) {
		return 0, errores.Invalido("La doble altura llega a un piso de arriba de este.")
	}
	return hasta, nil
}

// planoExigirLlegada: una escalera une pisos, así que tiene que llegar a otro piso de este mismo almacén.
func planoExigirLlegada(piso int64, hasta *int64, orden []int64) (int64, error) {
	if piso == 0 || len(orden) < 2 {
		return 0, errores.Invalido("La escalera une pisos: crea al menos dos pisos para ponerla.")
	}
	if hasta == nil {
		return 0, errores.Invalido("Elige a qué piso llega la escalera.")
	}
	if !slices.Contains(orden, *hasta) {
		return 0, errores.Invalido("Ese piso de llegada no es de este almacén.")
	}
	if *hasta == piso {
		return 0, errores.Invalido("La escalera tiene que llegar a otro piso.")
	}
	return *hasta, nil
}

// planoExigirLibre revisa que lo que se dibuja quepa en la cuadrícula y no se encime con nada en ninguno de los
// planos que ocupa: los lugares de cada piso con sus partes, sus pasillos y las escaleras que lo cruzan. Lo que se
// está moviendo (lugarID o elementoID, 0 si ninguno) no choca consigo mismo.
func planoExigirLibre(ctx context.Context, almacenID int64, pisos []int64, rects []RectPlano, lugarID, elementoID int64) error {
	for _, r := range rects {
		if !r.cabe() {
			return errores.Invalido("No cabe en el plano: queda fuera de la cuadrícula.")
		}
	}

	todos, err := db.Select[models.UbicacionAlmacen](ctx, "select * from UbicacionesAlmacen where AlmacenId = ? order by Id", almacenID)
	if err != nil {
		return err
	}
	orden := planoOrdenarPisos(todos)
	codigos := map[int64]string{}
	for _, u := range todos {
		if u.PadreId == nil && u.Tipo == UbicacionPiso {
			codigos[u.ID] = u.Codigo
		}
	}

	type otro struct {
		pisos  []int64
		nombre string
		rects  []RectPlano
	}
	otros := []otro{}
	for _, u := range todos {
		if u.Tipo == UbicacionPiso || u.PlanoX == nil || u.ID == lugarID {
			continue
		}
		nombre := u.Codigo
		if u.Nombre != nil {
			nombre = u.Codigo + " · " + *u.Nombre
		}
		rs := append([]RectPlano{{*u.PlanoX, *u.PlanoY, *u.PlanoAncho, *u.PlanoAlto}}, planoLeerPartes(u.PlanoPartes)...)
		otros = append(otros, otro{planoPisosEntre(planoClave(u.PadreId), planoClave(u.PlanoHastaPisoId), orden), nombre, rs})
	}
	elementos, err := db.Select[models.ElementoPlano](ctx, "select * from ElementosPlano where AlmacenId = ? and Id <> ? order by Id", almacenID, elementoID)
	if err != nil {
		return err
	}
	for _, e := range elementos {
		otros = append(otros, otro{planoPisosEntre(planoClave(e.PisoId), planoClave(e.HastaPisoId), orden), e.Nombre,
			[]RectPlano{{e.X, e.Y, e.Ancho, e.Alto}}})
	}

	for _, o := range otros {
		comun, hay := int64(0), false
		for _, p := range o.pisos {
			if slices.Contains(pisos, p) {
				comun, hay = p, true
				break
			}
		}
		if !hay {
			continue
		}
		choca := false
		for _, a := range o.rects {
			for _, r := range rects {
				if r.choca(a) {
					choca = true
				}
			}
		}
		if !choca {
			continue
		}
		// Si el choque es en otro piso que el de siempre (una escalera que cruza), se dice en cuál.
		enPiso := ""
		if codigo, ok := codigos[comun]; len(pisos) > 1 && comun != 0 && ok {
			enPiso = " en " + codigo
		}
		return errores.Conflicto("%s", fmt.Sprintf("Se encima con %s%s.", o.nombre, enPiso))
	}
	return nil
}

func planoRespuesta(e models.ElementoPlano, orden []int64) ElementoPlanoRespuesta {
	return ElementoPlanoRespuesta{ID: e.ID, PisoID: e.PisoId, HastaPisoID: e.HastaPisoId,
		Pisos: planoSoloPisos(planoPisosEntre(planoClave(e.PisoId), planoClave(e.HastaPisoId), orden)),
		Tipo:  e.Tipo, Nombre: e.Nombre, X: e.X, Y: e.Y, Ancho: e.Ancho, Alto: e.Alto}
}

func planoEscribirPartes(partes []RectPlano) *string {
	if len(partes) == 0 {
		return nil
	}
	b, _ := json.Marshal(partes)
	texto := string(b)
	return &texto
}

// planoConectadas dice si todas las partes forman una sola figura: desde la primera se llega a cada una tocándose
// por un lado.
func planoConectadas(partes []RectPlano) bool {
	if len(partes) <= 1 {
		return true
	}
	visto := make([]bool, len(partes))
	pila := []int{0}
	visto[0] = true
	for len(pila) > 0 {
		i := pila[len(pila)-1]
		pila = pila[:len(pila)-1]
		for j := range partes {
			if !visto[j] && partes[i].toca(partes[j]) {
				visto[j] = true
				pila = append(pila, j)
			}
		}
	}
	return !slices.Contains(visto, false)
}

// choca: se enciman, comparten al menos una celda.
func (r RectPlano) choca(o RectPlano) bool {
	return r.X < o.X+o.Ancho && o.X < r.X+r.Ancho && r.Y < o.Y+o.Alto && o.Y < r.Y+r.Alto
}

// toca: se tocan por un lado (comparten un tramo de borde); por una esquina no cuenta.
func (r RectPlano) toca(o RectPlano) bool {
	return ((r.X+r.Ancho == o.X || o.X+o.Ancho == r.X) && r.Y < o.Y+o.Alto && o.Y < r.Y+r.Alto) ||
		((r.Y+r.Alto == o.Y || o.Y+o.Alto == r.Y) && r.X < o.X+o.Ancho && o.X < r.X+r.Ancho)
}

// cabe: entra entero en la cuadrícula y mide al menos una celda.
func (r RectPlano) cabe() bool {
	return r.X >= 0 && r.Y >= 0 && r.Ancho >= 1 && r.Alto >= 1 && r.X+r.Ancho <= planoColumnas && r.Y+r.Alto <= planoFilas
}
