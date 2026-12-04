package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_03_000000_create_posts_table", Run: createPostsTable},
	{Name: "2026_12_04_000000_add_slug_and_published_at_to_posts_table", Run: addSlugAndPublishedAtToPostsTable},
	{Name: "2026_12_04_000001_create_kitchen_sinks_table", Run: createKitchenSinksTable},
	{Name: "2026_12_05_000000_create_categories_table", Run: createCategoriesTable},
	{Name: "2026_12_06_000000_create_tags_and_comments_tables", Run: createTagsAndCommentsTables},
	{Name: "2026_12_07_000000_create_teams_and_pitches_tables", Run: createTeamsAndPitchesTables},
	{Name: "2026_12_08_000000_add_content_to_kitchen_sinks_table", Run: addContentToKitchenSinksTable},
	{Name: "2026_12_09_000000_add_views_and_sort_order", Run: addViewsAndSortOrder},
}
