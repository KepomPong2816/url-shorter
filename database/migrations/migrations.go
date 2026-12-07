package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "0001_01_01_000003_create_sessions_table", Run: createSessionsTable},
	{Name: "2026_12_03_000001_create_links_table", Run: createLinksTable},
	{Name: "2026_12_03_000002_create_website_visits_table", Run: createWebsiteVisitsTable},
	{Name: "2026_12_03_000003_create_link_clicks_table", Run: createLinkClicksTable},
	{Name: "2026_12_03_000004_create_api_tokens_table", Run: createAPITokensTable},
	{Name: "2026_12_03_000005_create_campaigns_table", Run: createCampaignsTable},
	{Name: "2026_12_03_000006_add_campaign_id_to_links_table", Run: addCampaignIDToLinksTable},
	{Name: "2026_12_03_000007_create_tags_table", Run: createTagsTable},
	{Name: "2026_12_03_000008_create_link_tag_table", Run: createLinkTagTable},
	{Name: "2026_12_03_000009_add_geolocation_to_link_clicks_table", Run: addGeolocationToLinkClicksTable},
	{Name: "2026_12_03_000010_create_link_targets_table", Run: createLinkTargetsTable},
	{Name: "2026_12_03_000011_add_target_id_to_link_clicks_table", Run: addTargetIDToLinkClicksTable},
	{Name: "2026_12_03_000012_add_max_clicks_to_links_table", Run: addMaxClicksToLinksTable},
	{Name: "2026_12_03_000013_create_custom_domains_table", Run: createCustomDomainsTable},
	{Name: "2026_12_03_000014_add_custom_domain_id_to_links_table", Run: addCustomDomainIDToLinksTable},
	{Name: "2026_12_03_000015_create_link_daily_stats_table", Run: createLinkDailyStatsTable},
	{Name: "2026_12_03_000016_create_webhooks_table", Run: createWebhooksTable},
	{Name: "2026_12_03_000017_create_webhook_deliveries_table", Run: createWebhookDeliveriesTable},
	{Name: "2026_12_03_000018_add_is_admin_to_users_table", Run: addIsAdminToUsersTable},
	{Name: "2026_12_08_000019_update_custom_domains_uniqueness", Run: updateCustomDomainsUniqueness},
}
