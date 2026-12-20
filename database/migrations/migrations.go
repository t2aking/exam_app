package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_17_091406_create_exams_table", Run: createExamsTable},
	{Name: "2026_12_17_091408_create_categories_table", Run: createCategoriesTable},
	{Name: "2026_12_17_091409_create_questions_table", Run: createQuestionsTable},
	{Name: "2026_12_17_091410_create_choices_table", Run: createChoicesTable},
	{Name: "2026_12_17_091412_create_attempts_table", Run: createAttemptsTable},
	{Name: "2026_12_20_010221_add_bookmark_and_note_to_questions_table", Run: addBookmarkAndNoteToQuestionsTable},
}
