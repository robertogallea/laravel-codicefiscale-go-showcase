package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/explore"
	"app/handlers/home"
	"app/handlers/people"
	"app/locale"
)

// Web registers the routes of the `web` middleware group.
func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Show)
	route.Get("/locale/{locale}", locale.Switch)
	route.Get("/birthplaces", home.Birthplaces)
	route.Post("/calculate", home.Calculate)
	route.Post("/decode/match", home.MatchPerson)
	route.Get("/explore/omocodia", explore.Omocodia)
	route.Get("/explore/validation-rule", explore.ValidationRule)
	route.Post("/explore/validation-rule", explore.StoreValidationRule)
	route.Get("/explore/birthplace-history", explore.BirthplaceHistory)
	route.Get("/explore/birth-date-resolver", explore.BirthDateResolver)
	route.Get("/explore/repositories", explore.RepositorySwap)
	route.Get("/people", people.Index)
	route.Get("/people/create", people.Create)
	route.Post("/people", people.Store)
	route.Get("/people/{id}", people.Show)
}
