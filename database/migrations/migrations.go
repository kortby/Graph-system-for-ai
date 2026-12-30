package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_29_100000_create_organizations_table", Run: createOrganizationsTable},
	{Name: "2026_12_29_110000_create_portfolio_tables", Run: createPortfolioTables},
	{Name: "2026_12_29_120000_create_graph_tables", Run: createGraphTables},
	{Name: "2026_12_29_130000_create_triage_notes_table", Run: createTriageNotesTable},
}
