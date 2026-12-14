package commands

import (
	"context"
	"log/slog"
	"time"

	laravel "go.laravel.com"

	"app/servicios"
	"app/whatsapp"
)

// Ticks son las tareas que corren dentro del proceso del servidor, como los HostedService de .NET.
var Ticks = []laravel.Tick{
	whatsapp.Tick,
	{
		// CategorizacionHostedService: al arrancar y cada 6 horas revisa si cambió el ciclo y, si toca,
		// recalcula la categoría de los clientes.
		Name:        "categorizacion-clientes",
		Every:       6 * time.Hour,
		Immediately: true,
		Run: func(ctx context.Context) error {
			recalculo, err := servicios.CalcularCategorizacionSiCorresponde(ctx)
			if recalculo && err == nil {
				slog.InfoContext(ctx, "Categorización de clientes recalculada por cambio de ciclo.")
			}
			return err
		},
	},
}
