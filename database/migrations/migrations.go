package migrations

import "go.laravel.com/db"

// All lists the migrations, in order. The one migration has the name and
// columns of the Rust showcase's.
var All = []db.Migration{
	{Name: "2026_08_11_123440_create_people_table", Run: createPeopleTable},
}
