// Package services builds the settings and services every handler shares.
package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

// Services is what the application builds once at startup.
type Services struct {
	// TwinURL is the base URL of the PHP showcase, the twin the header links to
	// at the same path.
	TwinURL string
}

// New builds the services from the environment.
func New(env *config.Env, app *laravel.App) Services {
	return Services{
		TwinURL: env.String("SHOWCASE_TWIN_URL", "https://laravel-codicefiscale-showcase.onrender.com"),
	}
}

// From returns the services of the application a context belongs to.
func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
