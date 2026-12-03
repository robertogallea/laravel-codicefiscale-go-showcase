// Package locale is the visitor's locale: stored in the session, read by a
// middleware that shares it with every view, and switched by
// `GET /locale/{en|it}`.
package locale

import (
	"context"
	"net/http"

	"go.laravel.com/view"
	"go.laravel.com/web"
)

// Locale is a locale the showcase is offered in.
type Locale string

// The supported locales, English first: the default.
const (
	En Locale = "en"
	It Locale = "it"
)

// All is every supported locale, in the order the switch lists them.
var All = []Locale{En, It}

// sessionKey is the session key holding the visitor's locale.
const sessionKey = "locale"

// FromCode returns the locale with this code, if it is supported.
func FromCode(code string) (Locale, bool) {
	for _, locale := range All {
		if string(locale) == code {
			return locale, true
		}
	}

	return En, false
}

// Of is the locale stored in the request's session: English when there is
// none or it is not supported.
func Of(r *web.Request) Locale {
	if !r.HasSession() {
		return En
	}
	code, _ := r.Session().Value[string](sessionKey)
	locale, _ := FromCode(code)

	return locale
}

type contextKey struct{}

// Middleware shares the visitor's locale with the views of the request.
func Middleware(r *web.Request, next web.Next) *web.Response {
	locale := Of(r)
	r = view.Share(r, "locale", string(locale))
	r = r.WithContext(context.WithValue(r.Context(), contextKey{}, locale))

	return next(r)
}

// From is the locale a view renders in, read from the context of its render.
func From(ctx context.Context) Locale {
	locale, ok := ctx.Value(contextKey{}).(Locale)
	if !ok {
		return En
	}

	return locale
}

// Switch is `GET /locale/{locale}`: it stores the locale and redirects back,
// answering 404 for anything but a supported locale.
func Switch(r *web.Request) *web.Response {
	locale, ok := FromCode(r.PathValue("locale"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	r.Session().Put(sessionKey, string(locale))

	return web.Back()
}
