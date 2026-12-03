// Package home is the home page: the demonstration card with the hero tool,
// and the nine-feature list.
package home

import (
	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/features"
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
//
// PLACEHOLDER (ticket 03): the Decode tab echoes the code it was given and
// decodes nothing, because the codice fiscale library is not written yet.
func Show(r *web.Request) *web.Response {
	query := r.URL.Query()
	decode := DecodeState{Input: query.Get("cf")}

	mode := "calculate"
	if query.Get("mode") == "decode" || decode.Input != "" {
		mode = "decode"
	}

	response := page(r, mode, NewCalculateState(), decode)

	htmx := r.Header.Get("HX-Request") != "" && r.Header.Get("HX-History-Restore-Request") == ""
	// One URL, two bodies: caches must key on the HTMX header.
	if htmx && mode == "decode" {
		return response.Fragment("decode_panel").WithHeader("Vary", "hx-request")
	}

	return response.WithHeader("Vary", "hx-request")
}

// Calculate is `POST /calculate`: the Calculate form, answered with its panel
// for HTMX and with the whole page otherwise.
//
// PLACEHOLDER (ticket 03): it validates nothing and generates no code. It
// answers 200 with the panel holding the submitted values, so that the request
// goes through the real `web` middleware group (session, CSRF) exactly as the
// benchmark replays it. It never returns a code: a plausible wrong answer is
// worse than none.
func Calculate(r *web.Request) *web.Response {
	calculate := NewCalculateState()
	if err := r.ParseInput(); err == nil {
		calculate.FirstName = r.Form.Get("first_name")
		calculate.LastName = r.Form.Get("last_name")
		calculate.BirthDate = r.Form.Get("birth_date")
		calculate.BirthPlaceCode = r.Form.Get("birth_place_code")
		if gender := r.Form.Get("gender"); gender == "M" || gender == "F" {
			calculate.Gender = gender
		}
	}

	response := page(r, "calculate", calculate, DecodeState{})
	if r.Header.Get("HX-Request") != "" {
		return response.Fragment("calculate_panel")
	}

	return response
}

// BirthplaceOption is one option of a birthplace search box.
type BirthplaceOption struct {
	Code  string
	Label string
}

// Birthplaces is `GET /birthplaces`: the options of a birthplace search box.
//
// PLACEHOLDER (ticket 03): the search needs the birthplace dataset, so no
// option is offered.
func Birthplaces(r *web.Request) *web.Response {
	return web.View("birthplaces", struct {
		Options []BirthplaceOption
		Query   string
	}{Query: r.URL.Query().Get("q")}).Fragment("options")
}
