package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/support/errores"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Bare:     routes.Archivos,
			Health:   "/up",
		},
		Errors: web.Errors{Render: errores.Responder},
		// El API recibe los textos tal cual, como .NET: cada servicio decide qué recorta y qué deja en nulo
		// (p. ej. un tipoDoc "" es inválido, no "sin tipo").
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Remove(middleware.TrimStrings{})
			m.Remove(middleware.ConvertEmptyStrings{})
		},
		Users: []laravel.UserProvider{laravel.Users[models.Usuario](auth.ModelUsers[models.Usuario]{})},
		Views: resources.Views,

		Drivers:    []db.Driver{mysql.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Ticks:     commands.Ticks,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}
