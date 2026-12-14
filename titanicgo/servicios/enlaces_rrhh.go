package servicios

import (
	"context"
	"time"
)

// Enlaces de la planilla con asistencia, feriados y adelantos, que se escriben por separado. La planilla los
// llena en un init() de su archivo.

// PlanillaCambiarDias corre un cambio de asistencia o de feriados de esos días: si su semana ya está pagada lo
// rechaza; si está en borrador, la recalcula en la misma transacción.
var PlanillaCambiarDias func(ctx context.Context, dias []time.Time, cambio func(ctx context.Context) error) error

// PlanillaCambiarAdelantos corre un cambio de adelantos (darlo, cambiar cómo se descuenta, anularlo) con los
// borradores bloqueados, y los recalcula en la misma transacción.
var PlanillaCambiarAdelantos func(ctx context.Context, cambio func(ctx context.Context) error) error
