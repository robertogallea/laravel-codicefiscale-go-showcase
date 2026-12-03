// Package layout shares with every view what every page's layout needs besides
// the locale: the link to the same page on the PHP twin, and the birthplace
// data's freshness date.
package layout

import (
	"strings"

	"go.laravel.com/view"
	"go.laravel.com/web"

	"app/dataset"
	"app/services"
)

// Middleware shares `twin_url` (the twin's base URL plus this request's path
// and query) and `data_date` (the footer's date in the visitor's locale, or
// nothing when no dataset is loaded) with the views of the request.
func Middleware(r *web.Request, next web.Next) *web.Response {
	target := r.URL.RequestURI()
	r = view.Share(r, "twin_url", strings.TrimRight(services.From(r).TwinURL, "/")+target)
	r = view.Share(r, "data_date", dataset.LatestSourceDate(r))

	return next(r)
}
