package commands

import (
	"context"

	"go.laravel.com/schedule"
)

// Schedule son las tareas con hora fija (las que corre schedule:run). Las que acompañan al servidor, como el
// recálculo de la categorización, están en Ticks.
func Schedule(ctx context.Context, s *schedule.Schedule) {}
