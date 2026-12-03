package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPeopleTable(ctx context.Context) error {
	return schema.Create(ctx, "people", func(table *schema.Blueprint) {
		table.ID()
		table.String("first_name")
		table.String("last_name")
		table.String("codice_fiscale").Unique()
		table.Timestamps()
	})
}
