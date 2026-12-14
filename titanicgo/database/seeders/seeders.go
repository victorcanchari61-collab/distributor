package seeders

import laravel "go.laravel.com"

// All arma una base nueva: `migrate --seed` crea las tablas y deja los catálogos con los que arranca el sistema.
var All = []laravel.Seeder{
	{Name: "datos-base", Run: datosBase, WithoutEvents: true},
}
