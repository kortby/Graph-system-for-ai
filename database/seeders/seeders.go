package seeders

import laravel "go.laravel.com"

var All = []laravel.Seeder{
	{Name: "portfolio", Run: portfolios, WithoutEvents: true},
	{Name: "admin", Run: admin, WithoutEvents: true},
}
