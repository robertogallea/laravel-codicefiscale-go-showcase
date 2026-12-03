// Package people is the People directory's read side at `/people`.
package people

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/features"
	"app/models"
)

// perPage is the number of people per page of the index.
const perPage = 10

// Row is one row of the index.
type Row struct {
	ID            int64
	Name          string
	CodiceFiscale string
}

// Rows is one page of the index.
type Rows struct {
	Items       []Row
	CurrentPage int
	LastPage    int
}

// Previous is the number of the previous page.
func (r Rows) Previous() int { return r.CurrentPage - 1 }

// Next is the number of the next page.
func (r Rows) Next() int { return r.CurrentPage + 1 }

// Page is the data of the index view.
type Page struct {
	Frame  features.Frame
	People Rows
}

// Index is `GET /people`: the directory, ten per page, ordered by last then
// first name.
func Index(r *web.Request) *web.Response {
	paginator, err := model.Query[models.Person]().
		OrderBy("last_name").
		OrderBy("first_name").
		OrderBy("id").
		Paginate(r, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}

	rows := Rows{CurrentPage: paginator.CurrentPage(), LastPage: paginator.LastPage()}
	for _, person := range paginator.Items() {
		rows.Items = append(rows.Items, Row{
			ID:            person.ID,
			Name:          person.FirstName + " " + person.LastName,
			CodiceFiscale: person.CodiceFiscale.String(),
		})
	}

	return web.View("people.index", Page{Frame: features.FrameOf("people"), People: rows})
}
