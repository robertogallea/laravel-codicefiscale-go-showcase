// Package home is the home page: the demonstration card with the hero tool,
// and the nine-feature list.
package home

import (
	"html/template"
	"strings"

	laravelcf "github.com/robertogallea/laravel-codicefiscale-go"
	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/birthplace"
	"app/features"
	"app/locale"
)

func page(r *web.Request, mode string, calculate CalculateState, decode DecodeState) *web.Response {
	return web.View("home", Page{
		Year:      date.Now(r).Year(),
		Features:  features.All,
		Mode:      mode,
		Calculate: calculate,
		Decode:    decode,
	})
}

// Show is `GET /`. An HTMX request for Decode gets only its panel, except when
// HTMX restores the page from history.
func Show(r *web.Request) *web.Response {
	query := r.URL.Query()
	state := Decode(r, laravelcf.From(r).Repository(), query.Get("cf"))
	if query.Get("match") == "1" && state.Result != nil {
		state.Matching = &Matching{}
	}

	mode := "calculate"
	if state.Input != "" {
		mode = "decode"
	} else if query.Get("mode") == "decode" {
		mode = "decode"
	}

	response := page(r, mode, NewCalculateState(), state)

	htmx := r.Header.Get("HX-Request") != "" && r.Header.Get("HX-History-Restore-Request") == ""
	// One URL, two bodies: caches must key on the HTMX header.
	if htmx && mode == "decode" {
		return response.Fragment("decode_panel").WithHeader("Vary", "hx-request")
	}

	return response.WithHeader("Vary", "hx-request")
}

// BirthplaceOption is one option of a birthplace search box.
type BirthplaceOption struct {
	Code  template.HTML
	Label template.HTML
}

// Birthplaces is `GET /birthplaces`: the options of a birthplace search box.
func Birthplaces(r *web.Request) *web.Response {
	query := strings.TrimSpace(r.URL.Query().Get("q"))

	var options []BirthplaceOption
	for _, option := range birthplace.Search(laravelcf.From(r).Repository(), query) {
		options = append(options, BirthplaceOption{Code: locale.Escape(option.Code), Label: locale.Escape(option.Label)})
	}

	return web.View("birthplaces", struct {
		Options []BirthplaceOption
		Query   template.HTML
	}{options, locale.Escape(query)}).Fragment("options")
}
