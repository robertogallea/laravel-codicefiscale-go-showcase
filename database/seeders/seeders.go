package seeders

import laravel "go.laravel.com"

// All lists the seeders. `people` is the production seeder the container runs.
var All = []laravel.Seeder{
	{Name: "people", Run: people},
}
