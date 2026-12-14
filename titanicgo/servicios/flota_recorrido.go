package servicios

// El recorrido semanal de cada vehículo: qué rutas hace cada día (RecorridoService en .NET). Se guarda
// entero cada vez: la pantalla es una grilla de lunes a domingo y quien la edita piensa en la semana del
// camión, no en filas sueltas.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/errores"
	"app/tiemporeal"
)

// RecorridoDia son las rutas de un día.
type RecorridoDia struct {
	Dia   string
	Rutas []int64
}

// RecorridoDias es el Dictionary<string, List<int>> de .NET: un objeto JSON cuyas llaves conservan el orden
// en que llegan o se arman (un map de Go las ordenaría alfabéticamente).
type RecorridoDias []RecorridoDia

func (d RecorridoDias) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, dia := range d {
		if i > 0 {
			b.WriteByte(',')
		}
		clave, _ := json.Marshal(dia.Dia)
		b.Write(clave)
		b.WriteByte(':')
		rutas := dia.Rutas
		if rutas == nil {
			rutas = []int64{}
		}
		valor, _ := json.Marshal(rutas)
		b.Write(valor)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

func (d *RecorridoDias) UnmarshalJSON(data []byte) error {
	*d = nil
	dec := json.NewDecoder(bytes.NewReader(data))
	inicio, err := dec.Token()
	if err != nil {
		return err
	}
	if inicio == nil {
		return nil
	}
	if delim, ok := inicio.(json.Delim); !ok || delim != '{' {
		return fmt.Errorf("se esperaba un objeto")
	}
	for dec.More() {
		clave, err := dec.Token()
		if err != nil {
			return err
		}
		var rutas []int64
		if err := dec.Decode(&rutas); err != nil {
			return err
		}
		*d = append(*d, RecorridoDia{Dia: clave.(string), Rutas: rutas})
	}
	_, err = dec.Token()
	return err
}

type RecorridoDatos struct {
	Dias RecorridoDias `json:"dias"`
}

type RecorridoRespuesta struct {
	VehiculoID int64         `json:"vehiculoId"`
	Dias       RecorridoDias `json:"dias"`
}

func RecorridoVehiculo(ctx context.Context, vehiculoID int64) (RecorridoRespuesta, error) {
	if err := recorridoExigirVehiculo(ctx, vehiculoID); err != nil {
		return RecorridoRespuesta{}, err
	}
	filas, err := db.Select[models.RecorridoVehiculo](ctx,
		"select * from RecorridosVehiculo where VehiculoId = ? order by RutaId, Id", vehiculoID)
	if err != nil {
		return RecorridoRespuesta{}, err
	}

	// GroupBy por día ordenado según la semana; un día que no lo fuera (IndexOf = -1) iría primero.
	var dias RecorridoDias
	for _, f := range filas {
		i := slices.IndexFunc(dias, func(d RecorridoDia) bool { return d.Dia == f.Dia })
		if i < 0 {
			dias = append(dias, RecorridoDia{Dia: f.Dia})
			i = len(dias) - 1
		}
		dias[i].Rutas = append(dias[i].Rutas, f.RutaId)
	}
	slices.SortStableFunc(dias, func(a, b RecorridoDia) int {
		return slices.Index(rutaDias, a.Dia) - slices.Index(rutaDias, b.Dia)
	})
	if dias == nil {
		dias = RecorridoDias{}
	}
	return RecorridoRespuesta{VehiculoID: vehiculoID, Dias: dias}, nil
}

func GuardarRecorridoVehiculo(ctx context.Context, vehiculoID int64, d RecorridoDatos) (RecorridoRespuesta, error) {
	if err := recorridoExigirVehiculo(ctx, vehiculoID); err != nil {
		return RecorridoRespuesta{}, err
	}

	// Los días llegan como los escribe la pantalla: se uniforman y se rechaza lo que no es un día. Si un día
	// viene dos veces escrito distinto, vale el último que traiga rutas.
	var dias RecorridoDias
	for _, entrada := range d.Dias {
		dia := recorridoNormalizarDia(entrada.Dia)
		if dia == "" || !slices.Contains(rutaDias, dia) {
			return RecorridoRespuesta{}, errores.Invalido("'%s' no es un día de la semana", entrada.Dia)
		}
		var limpias []int64
		for _, id := range entrada.Rutas {
			if id > 0 && !slices.Contains(limpias, id) {
				limpias = append(limpias, id)
			}
		}
		if len(limpias) == 0 {
			continue
		}
		if i := slices.IndexFunc(dias, func(x RecorridoDia) bool { return x.Dia == dia }); i >= 0 {
			dias[i].Rutas = limpias
		} else {
			dias = append(dias, RecorridoDia{Dia: dia, Rutas: limpias})
		}
	}

	var pedidas []int64
	for _, dia := range dias {
		for _, id := range dia.Rutas {
			if !slices.Contains(pedidas, id) {
				pedidas = append(pedidas, id)
			}
		}
	}
	if len(pedidas) > 0 {
		existentes, err := db.SelectOne[int](ctx, "select count(*) from Rutas where Id in (?)", db.In(pedidas))
		if err != nil {
			return RecorridoRespuesta{}, err
		}
		if existentes != len(pedidas) {
			return RecorridoRespuesta{}, errores.Invalido("Alguna de las rutas elegidas no existe")
		}
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		anteriores, err := db.Select[models.RecorridoVehiculo](ctx,
			"select * from RecorridosVehiculo where VehiculoId = ? order by Id for update", vehiculoID)
		if err != nil {
			return err
		}
		for i := range anteriores {
			if err := model.Delete(ctx, &anteriores[i]); err != nil {
				return err
			}
		}
		for _, dia := range dias {
			for _, rutaID := range dia.Rutas {
				fila := models.RecorridoVehiculo{VehiculoId: vehiculoID, Dia: dia.Dia, RutaId: rutaID}
				if err := model.Create(ctx, &fila); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return RecorridoRespuesta{}, err
	}

	respuesta, err := RecorridoVehiculo(ctx, vehiculoID)
	if err != nil {
		return RecorridoRespuesta{}, err
	}
	tiemporeal.Avisar("recorridos", "actualizado", respuesta)
	return respuesta, nil
}

func recorridoExigirVehiculo(ctx context.Context, id int64) error {
	existe, err := flotaExiste(ctx, "select count(*) from Vehiculos where Id = ?", id)
	if err != nil {
		return err
	}
	if !existe {
		return errores.NoEncontrado("No existe el vehículo %s", strconv.FormatInt(id, 10))
	}
	return nil
}

// recorridoNormalizarDia deja el día como se guarda: mayúsculas y sin tilde (DiaSemana.Normalizar).
func recorridoNormalizarDia(dia string) string {
	dia = strings.TrimSpace(dia)
	if dia == "" {
		return ""
	}
	return strings.NewReplacer("Á", "A", "É", "E", "Í", "I", "Ó", "O", "Ú", "U").Replace(strings.ToUpper(dia))
}
