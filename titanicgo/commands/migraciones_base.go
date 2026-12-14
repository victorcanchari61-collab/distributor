package commands

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/db"

	"app/database/migrations"
)

// MigracionesBase marca como aplicadas las migraciones del esquema en una base que ya está en uso. Esas tablas
// existen desde antes de Go (las creó el sistema anterior, que dejó su __EFMigrationsHistory), así que
// `migrate` fallaría al intentar crearlas otra vez. Las migraciones del framework (users, cache, jobs) y las que
// vengan después quedan pendientes y las corre `migrate` como siempre.
type MigracionesBase struct{}

// esquemaHeredado es el prefijo de las migraciones que reproducen el esquema que ya existía.
const esquemaHeredado = "2026_12_13_1"

func (*MigracionesBase) Name() string { return "migraciones:base" }
func (*MigracionesBase) Description() string {
	return "Marca como aplicadas las migraciones del esquema en la base que ya está en uso"
}

func (*MigracionesBase) Run(ctx context.Context, c *console.Console) error {
	conn := db.From(ctx)
	esquema := conn.Schema()

	heredada, err := esquema.HasTable(ctx, "__EFMigrationsHistory")
	if err != nil {
		return err
	}
	if !heredada {
		return errors.New("esta base no es la que ya estaba en uso: créala con `migrate`")
	}

	existe, err := esquema.HasTable(ctx, "migrations")
	if err != nil {
		return err
	}
	if !existe {
		if err := esquema.Create(ctx, "migrations", func(t *db.Blueprint) {
			t.Increments("id")
			t.String("migration")
			t.Integer("batch")
		}); err != nil {
			return err
		}
	}
	if hay, err := db.Table("migrations").On(conn).Exists(ctx); err != nil || hay {
		if err == nil {
			c.Warn("La tabla migrations ya tiene filas: no se cambia nada.")
		}
		return err
	}

	marcadas := 0
	for _, m := range migrations.All {
		if !strings.HasPrefix(m.Name, esquemaHeredado) {
			continue
		}
		if err := db.Table("migrations").On(conn).Insert(ctx, db.Values{"migration": m.Name, "batch": 1}); err != nil {
			return err
		}
		marcadas++
	}
	c.Successf("%d migraciones marcadas como aplicadas. Corre `migrate` para las que faltan.", marcadas)

	return nil
}
