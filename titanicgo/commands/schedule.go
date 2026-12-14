package commands

import (
	"context"
	"log/slog"

	"go.laravel.com/schedule"

	"app/servicios"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {

	// Revisa cada seis horas si empezó un ciclo de categorización y, si es así, recalcula la categoría de los
	// clientes: es lo que hace que el resultado cambie solo el día que dice la pantalla. Mientras nadie haya
	// calculado la primera vez, no hace nada. A las 00, 06, 12 y 18 UTC: la de las 06 cae a la 1 de la
	// madrugada en Perú, recién empezado el día.
	s.Call("categorizacion-clientes", func(ctx context.Context) error {
		recalculo, err := servicios.CalcularCategorizacionSiCorresponde(ctx)
		if recalculo && err == nil {
			slog.InfoContext(ctx, "Categorización de clientes recalculada por cambio de ciclo.")
		}
		return err
	}).EverySixHours()
}
