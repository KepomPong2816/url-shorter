export interface AuthUser {
    id: number;
    name: string;
    email: string;
    email_verified_at: string | null;
    is_admin: boolean;
    created_at: string;
    updated_at: string;
}

export interface CampaignSummary {
    id: number;
    name: string;
    slug: string;
    color: string;
}

export interface DomainSummary {
    id: number;
    domain: string;
    status: string;
}

export interface CustomDomainItem extends DomainSummary {
    user_id: number;
    verification_token: string;
    verified_at: string | null;
    last_checked_at: string | null;
    last_error: string | null;
    is_active: boolean;
    created_at: string;
    updated_at: string;
}

export interface WebhookItem {
    id: number;
    user_id: number;
    name: string;
    url: string;
    secret_preview: string;
    events: string;
    is_active: boolean;
    last_status_code: number | null;
    last_delivered_at: string | null;
    last_error: string | null;
    created_at: string;
    updated_at: string;
}

export interface WebhookDeliveryItem {
    id: number;
    webhook_id: number;
    event_type: string;
    payload: string;
    status_code: number | null;
    response_excerpt: string | null;
    duration_ms: number;
    succeeded: boolean;
    error_message: string | null;
    delivered_at: string;
}

export interface TagSummary {
    id: number;
    name: string;
    slug: string;
    color: string;
}

export interface CampaignItem extends CampaignSummary {
    user_id: number;
    description: string | null;
    links_count: number;
    created_at: string;
    updated_at: string;
}

export interface TagItem extends TagSummary {
    user_id: number;
    links_count: number;
    created_at: string;
    updated_at: string;
}

export interface BulkImportRowResult {
    row: number;
    original_url: string;
    slug: string;
    short_url: string;
    title: string;
    campaign: string;
    tags: string;
    status: string;
    error?: string;
}

export interface BulkImportSummary {
    total_rows: number;
    created_count: number;
    failed_count: number;
    results: BulkImportRowResult[];
}

export interface LinkItem {
    id: number;
    slug: string;
    short_url: string;
    qr_svg_url: string;
    qr_png_url: string;
    original_url: string;
    title: string | null;
    is_custom_alias: boolean;
    is_active: boolean;
    has_password: boolean;
    expires_at: string | null;
    is_expired: boolean;
    max_clicks: number | null;
    is_click_limit_reached: boolean;
    click_count: number;
    last_clicked_at: string | null;
    created_at: string;
    campaign?: CampaignSummary | null;
    custom_domain?: DomainSummary | null;
    tags?: TagSummary[];
}

export interface CountryStat {
    country_code: string;
    country_name: string;
    visits: number;
    unique_visitors: number;
    percentage: number;
}

export interface PageStat {
    path: string;
    visits: number;
    unique_visitors: number;
}

export interface DeviceStat {
    device_type: string;
    visits: number;
}

export interface TimelinePoint {
    bucket: string;
    visits: number;
    unique_visitors: number;
}

export interface VisitLogItem {
    id: number;
    user_id: number | null;
    path: string;
    country_code: string;
    country_name: string;
    ip_hash: string;
    device_type: string;
    browser: string;
    os: string;
    referer_host: string | null;
    is_bot: boolean;
    visited_at: string;
}

export interface VisitOverview {
    total_visits: number;
    unique_visitors: number;
    today_visits: number;
    country_count: number;
    top_countries: CountryStat[];
}

export interface VisitReport {
    filters: {
        range: string;
        include_bots: boolean;
    };
    summary: {
        total_visits: number;
        unique_visitors: number;
        today_visits: number;
        country_count: number;
        bot_visits: number;
    };
    countries: CountryStat[];
    top_pages: PageStat[];
    devices: DeviceStat[];
    timeline: TimelinePoint[];
    recent_visits: VisitLogItem[];
}

export interface PaginatorLink {
    url: string | null;
    label: string;
    active: boolean;
}

export interface Paginated<T> {
    data: T[];
    current_page: number;
    last_page: number;
    per_page: number;
    total: number;
    from: number | null;
    to: number | null;
    prev_page_url: string | null;
    next_page_url: string | null;
    links?: PaginatorLink[];
}

export interface ClickTimelinePoint {
    bucket: string;
    clicks: number;
    unique_visitors: number;
}

export interface ClickDeviceStat {
    device_type: string;
    clicks: number;
}

export interface NameClickStat {
    name: string;
    clicks: number;
}

export interface TrafficSourceStat {
    source: string;
    clicks: number;
}

export interface ReferrerStat {
    host: string;
    clicks: number;
}

export interface UTMCampaignStat {
    source: string;
    medium: string;
    campaign: string;
    clicks: number;
}

export interface ClickCountryStat {
    country_code: string;
    country_name: string;
    clicks: number;
    unique_visitors: number;
    percentage: number;
}

export interface ClickCityStat {
    city: string;
    country_code: string;
    country_name: string;
    clicks: number;
}

export interface TargetStat {
    target_label: string;
    clicks: number;
    unique_visitors: number;
    percentage: number;
}

export interface LinkTargetItem {
    id: number;
    link_id: number;
    rule_type: 'device' | 'split';
    match_value: string | null;
    label: string;
    target_url: string;
    weight: number;
    priority: number;
    is_active: boolean;
    created_at: string;
    updated_at: string;
}

export interface LinkAnalyticsReport {
    filters: {
        range: string;
        from: string;
        to: string;
        exclude_bots: boolean;
    };
    summary: {
        total_clicks: number;
        unique_visitors: number;
        bot_clicks: number;
    };
    timeline: ClickTimelinePoint[];
    countries: ClickCountryStat[];
    cities: ClickCityStat[];
    targets: TargetStat[];
    devices: ClickDeviceStat[];
    browsers: NameClickStat[];
    operating_systems: NameClickStat[];
    traffic_sources: TrafficSourceStat[];
    top_referrers: ReferrerStat[];
    utm_campaigns: UTMCampaignStat[];
}

export interface APITokenItem {
    id: number;
    user_id: number;
    name: string;
    token_prefix: string;
    last_used_at: string | null;
    expires_at: string | null;
    created_at: string;
    updated_at: string;
}

export interface SharedProps {
    [key: string]: unknown;
    name: string;
    appUrl: string;
    status?: string | null;
    auth: {
        user: AuthUser | null;
    };
}
