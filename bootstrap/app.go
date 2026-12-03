// Package bootstrap configures the application: the same wiring for the
// binary and for the tests.
package bootstrap

import (
	"context"
	"html/template"

	laravelcf "github.com/robertogallea/laravel-codicefiscale-go"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/web"

	"app/database/migrations"
	"app/database/seeders"
	"app/layout"
	"app/locale"
	"app/resources"
	"app/routes"
	"app/services"
)

// appName is the application's name, unless APP_NAME says otherwise.
const appName = "Codice Fiscale Studio · Go"

// Options is the application's wiring.
func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			Health: "/up",
		},
		Configure: func(cfg *config.Config, env *config.Env) {
			if env.String("APP_NAME", "") == "" {
				cfg.App.Name = appName
			}
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(web.MiddlewareFunc(locale.Middleware))
			m.Web.Append(web.MiddlewareFunc(layout.Middleware))
		},
		Views: resources.Views,
		ViewFuncs: func(ctx context.Context) template.FuncMap {
			return locale.Funcs(func() locale.Locale { return locale.From(ctx) })
		},

		Packages: []laravel.Package{laravelcf.New()},

		Drivers:    []db.Driver{sqlite.Driver},
		Migrations: migrations.All,
		Seeders:    seeders.All,

		Services: laravel.BuildServices(services.New),
	}
}
