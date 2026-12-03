package actions

import (
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"io"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type RecordLinkClickInput struct {
	LinkID        int64
	TargetID      *int64
	TargetLabel   string
	Counted       bool
	ClickedAt     time.Time
	IP            string
	HeaderCountry string
	HeaderCity    string
	UserAgent     string
	Referer       string
	UTMSource     string
	UTMMedium     string
	UTMCampaign   string
}

type AnalyticsFilter struct {
	Range       string `json:"range"`
	From        string `json:"from"`
	To          string `json:"to"`
	ExcludeBots bool   `json:"exclude_bots"`
}

type ClickAnalyticsSummary struct {
	TotalClicks    int64 `json:"total_clicks"`
	UniqueVisitors int64 `json:"unique_visitors"`
	BotClicks      int64 `json:"bot_clicks"`
}

type ClickTimelinePoint struct {
	Bucket         string `json:"bucket"`
	Clicks         int64  `json:"clicks"`
	UniqueVisitors int64  `json:"unique_visitors"`
}

type ClickDeviceStat struct {
	DeviceType string `json:"device_type"`
	Clicks     int64  `json:"clicks"`
}

type NameClickStat struct {
	Name   string `json:"name"`
	Clicks int64  `json:"clicks"`
}

type TrafficSourceStat struct {
	Source string `json:"source"`
	Clicks int64  `json:"clicks"`
}

type ReferrerStat struct {
	Host   string `json:"host"`
	Clicks int64  `json:"clicks"`
}

type UTMCampaignStat struct {
	Source   string `json:"source"`
	Medium   string `json:"medium"`
	Campaign string `json:"campaign"`
	Clicks   int64  `json:"clicks"`
}

type ClickCountryStat struct {
	CountryCode    string  `json:"country_code"`
	CountryName    string  `json:"country_name"`
	Clicks         int64   `json:"clicks"`
	UniqueVisitors int64   `json:"unique_visitors"`
	Percentage     float64 `json:"percentage"`
}

type ClickCityStat struct {
	City        string `json:"city"`
	CountryCode string `json:"country_code"`
	CountryName string `json:"country_name"`
	Clicks      int64  `json:"clicks"`
}

type TargetStat struct {
	TargetLabel    string  `json:"target_label"`
	Clicks         int64   `json:"clicks"`
	UniqueVisitors int64   `json:"unique_visitors"`
	Percentage     float64 `json:"percentage"`
}

type LinkAnalyticsReport struct {
	Filters          AnalyticsFilter       `json:"filters"`
	Summary          ClickAnalyticsSummary `json:"summary"`
	Timeline         []ClickTimelinePoint  `json:"timeline"`
	Countries        []ClickCountryStat    `json:"countries"`
	Cities           []ClickCityStat       `json:"cities"`
	Targets          []TargetStat          `json:"targets"`
	Devices          []ClickDeviceStat     `json:"devices"`
	Browsers         []NameClickStat       `json:"browsers"`
	OperatingSystems []NameClickStat       `json:"operating_systems"`
	TrafficSources   []TrafficSourceStat   `json:"traffic_sources"`
	TopReferrers     []ReferrerStat        `json:"top_referrers"`
	UTMCampaigns     []UTMCampaignStat     `json:"utm_campaigns"`
}

func ExtractUTMParams(r *web.Request, originalURL string) (utmSource, utmMedium, utmCampaign string) {
	q := r.URL.Query()
	utmSource = strings.TrimSpace(q.Get("utm_source"))
	utmMedium = strings.TrimSpace(q.Get("utm_medium"))
	utmCampaign = strings.TrimSpace(q.Get("utm_campaign"))

	if utmSource != "" && utmMedium != "" && utmCampaign != "" {
		return utmSource, utmMedium, utmCampaign
	}

	parsed, err := url.Parse(originalURL)
	if err != nil {
		return utmSource, utmMedium, utmCampaign
	}

	destQuery := parsed.Query()
	if utmSource == "" {
		utmSource = strings.TrimSpace(destQuery.Get("utm_source"))
	}
	if utmMedium == "" {
		utmMedium = strings.TrimSpace(destQuery.Get("utm_medium"))
	}
	if utmCampaign == "" {
		utmCampaign = strings.TrimSpace(destQuery.Get("utm_campaign"))
	}

	return utmSource, utmMedium, utmCampaign
}

func HashClickIP(ctx context.Context, rawIP string) string {
	key := config.From(ctx).App.Key
	addr, ok := parseVisitorAddr(rawIP)
	ipValue := strings.TrimSpace(rawIP)
	if ok {
		ipValue = addr.String()
	}

	sum := sha256.Sum256([]byte(key + ":click:" + ipValue))
	return hex.EncodeToString(sum[:])
}

func ClassifyTrafficSource(refererHost *string, utmSource string) string {
	if strings.TrimSpace(utmSource) != "" {
		return models.SourceUTM
	}
	if refererHost == nil || strings.TrimSpace(*refererHost) == "" {
		return models.SourceDirect
	}

	host := strings.ToLower(*refererHost)

	socialHosts := []string{
		"instagram.com", "facebook.com", "fb.com", "m.facebook.com", "l.facebook.com",
		"t.co", "twitter.com", "x.com", "tiktok.com", "linkedin.com", "lnkd.in",
		"youtube.com", "youtu.be", "reddit.com", "pinterest.com", "wa.me", "t.me", "threads.net",
	}
	if hostMatchesAny(host, socialHosts) {
		return models.SourceSocial
	}

	searchHosts := []string{
		"google.", "bing.com", "duckduckgo.com", "yahoo.com", "yandex.", "baidu.com", "ecosia.org",
	}
	if hostMatchesAny(host, searchHosts) {
		return models.SourceSearch
	}

	emailHosts := []string{
		"mail.google.com", "outlook.live.com", "outlook.office.com", "mail.yahoo.com", "proton.me", "mail.zoho.com",
	}
	if hostMatchesAny(host, emailHosts) {
		return models.SourceEmail
	}

	return models.SourceReferral
}

func RecordLinkClick(ctx context.Context, input RecordLinkClickInput) error {
	clickedAt := input.ClickedAt
	if clickedAt.IsZero() {
		clickedAt = date.Now(ctx)
	}

	refererURL := trimPtr(input.Referer, 500)
	refererHost := ExtractRefererHost(input.Referer)
	utmSource := trimPtr(input.UTMSource, 100)
	utmMedium := trimPtr(input.UTMMedium, 100)
	utmCampaign := trimPtr(input.UTMCampaign, 100)
	userAgent := trimPtr(input.UserAgent, 512)

	deviceType, browser, osName, isBot := ParseUserAgent(input.UserAgent)
	trafficSource := ClassifyTrafficSource(refererHost, input.UTMSource)
	geo := ResolveGeoLocation(ctx, input.IP, input.HeaderCountry, input.HeaderCity)

	click := models.LinkClick{
		LinkID:        input.LinkID,
		TargetID:      input.TargetID,
		TargetLabel:   trimPtr(input.TargetLabel, 100),
		ClickedAt:     clickedAt,
		CountryCode:   geo.CountryCode,
		CountryName:   geo.CountryName,
		City:          trimPtr(geo.City, 100),
		IPHash:        HashClickIP(ctx, input.IP),
		RefererURL:    refererURL,
		RefererHost:   refererHost,
		TrafficSource: trafficSource,
		UTMSource:     utmSource,
		UTMMedium:     utmMedium,
		UTMCampaign:   utmCampaign,
		UserAgent:     userAgent,
		DeviceType:    deviceType,
		Browser:       browser,
		OS:            osName,
		IsBot:         isBot,
	}

	if err := model.Create(ctx, &click); err != nil {
		return err
	}

	if input.Counted {
		return nil
	}

	_, err := db.Exec(
		ctx,
		"update links set click_count = click_count + 1, last_clicked_at = ?, updated_at = ? where id = ?",
		clickedAt,
		date.Now(ctx),
		input.LinkID,
	)

	return err
}

func ParseAnalyticsFilter(rawRange, rawFrom, rawTo, rawExcludeBots string) AnalyticsFilter {
	excludeBots := true
	lowerExclude := strings.ToLower(strings.TrimSpace(rawExcludeBots))
	if lowerExclude == "false" || lowerExclude == "0" || lowerExclude == "no" {
		excludeBots = false
	}

	rangeKey := strings.ToLower(strings.TrimSpace(rawRange))
	switch rangeKey {
	case "24h", "7d", "30d", "90d", "all", "custom":
	default:
		rangeKey = "7d"
	}

	return AnalyticsFilter{
		Range:       rangeKey,
		From:        strings.TrimSpace(rawFrom),
		To:          strings.TrimSpace(rawTo),
		ExcludeBots: excludeBots,
	}
}

func GetLinkAnalytics(ctx context.Context, linkID int64, filter AnalyticsFilter) (LinkAnalyticsReport, error) {
	now := date.Now(ctx)
	normalized, since, until := resolveAnalyticsBounds(now, filter)

	filtered := applyClickFilters(db.Table("link_clicks").WhereEq("link_id", linkID), since, until, normalized.ExcludeBots)

	totalClicks, err := filtered.Count(ctx)
	if err != nil {
		return LinkAnalyticsReport{}, err
	}

	uniqueVisitors, err := filtered.CountDistinct(ctx, "ip_hash")
	if err != nil {
		return LinkAnalyticsReport{}, err
	}

	botQuery := applyClickTimeBounds(db.Table("link_clicks").WhereEq("link_id", linkID).WhereEq("is_bot", true), since, until)
	botClicks, err := botQuery.Count(ctx)
	if err != nil {
		return LinkAnalyticsReport{}, err
	}

	hourly := normalized.Range == "24h"
	if normalized.Range == "custom" && since != nil && until != nil && until.Sub(*since) <= 48*time.Hour {
		hourly = true
	}

	timeline, err := queryClickTimeline(ctx, linkID, since, until, normalized.ExcludeBots, hourly)
	if err != nil {
		return LinkAnalyticsReport{}, err
	}

	devices, err := applyClickFilters(db.Table("link_clicks").WhereEq("link_id", linkID), since, until, normalized.ExcludeBots).
		Select("device_type").
		SelectRaw("count(*) as clicks").
		GroupBy("device_type").
		OrderByDesc("clicks").
		Get[ClickDeviceStat](ctx)
	if err != nil {
		return LinkAnalyticsReport{}, err
	}

	browsers, err := applyClickFilters(db.Table("link_clicks").WhereEq("link_id", linkID), since, until, normalized.ExcludeBots).
		Select("browser as name").
		SelectRaw("count(*) as clicks").
		GroupBy("browser").
		OrderByDesc("clicks").
		Limit(10).
		Get[NameClickStat](ctx)
	if err != nil {
		return LinkAnalyticsReport{}, err
	}

	operatingSystems, err := applyClickFilters(db.Table("link_clicks").WhereEq("link_id", linkID), since, until, normalized.ExcludeBots).
		Select("os as name").
		SelectRaw("count(*) as clicks").
		GroupBy("os").
		OrderByDesc("clicks").
		Limit(10).
		Get[NameClickStat](ctx)
	if err != nil {
		return LinkAnalyticsReport{}, err
	}

	trafficSources, err := applyClickFilters(db.Table("link_clicks").WhereEq("link_id", linkID), since, until, normalized.ExcludeBots).
		Select("traffic_source as source").
		SelectRaw("count(*) as clicks").
		GroupBy("traffic_source").
		OrderByDesc("clicks").
		Get[TrafficSourceStat](ctx)
	if err != nil {
		return LinkAnalyticsReport{}, err
	}

	topReferrers, err := applyClickFilters(db.Table("link_clicks").WhereEq("link_id", linkID), since, until, normalized.ExcludeBots).
		WhereNotNull("referer_host").
		Select("referer_host as host").
		SelectRaw("count(*) as clicks").
		GroupBy("referer_host").
		OrderByDesc("clicks").
		Limit(10).
		Get[ReferrerStat](ctx)
	if err != nil {
		return LinkAnalyticsReport{}, err
	}

	utmCampaigns, err := queryUTMCampaigns(ctx, linkID, since, until, normalized.ExcludeBots)
	if err != nil {
		return LinkAnalyticsReport{}, err
	}

	countries, err := queryClickCountries(ctx, linkID, since, until, normalized.ExcludeBots, int64(totalClicks), 25)
	if err != nil {
		return LinkAnalyticsReport{}, err
	}

	cities, err := applyClickFilters(db.Table("link_clicks").WhereEq("link_id", linkID), since, until, normalized.ExcludeBots).
		WhereNotNull("city").
		WhereNe("city", "").
		Select("city", "country_code", "country_name").
		SelectRaw("count(*) as clicks").
		GroupBy("city", "country_code", "country_name").
		OrderByDesc("clicks").
		Limit(15).
		Get[ClickCityStat](ctx)
	if err != nil {
		return LinkAnalyticsReport{}, err
	}

	targets, err := queryClickTargets(ctx, linkID, since, until, normalized.ExcludeBots, int64(totalClicks))
	if err != nil {
		return LinkAnalyticsReport{}, err
	}

	return LinkAnalyticsReport{
		Filters: normalized,
		Summary: ClickAnalyticsSummary{
			TotalClicks:    int64(totalClicks),
			UniqueVisitors: int64(uniqueVisitors),
			BotClicks:      int64(botClicks),
		},
		Timeline:         timeline,
		Countries:        countries,
		Cities:           cities,
		Targets:          targets,
		Devices:          devices,
		Browsers:         browsers,
		OperatingSystems: operatingSystems,
		TrafficSources:   trafficSources,
		TopReferrers:     topReferrers,
		UTMCampaigns:     utmCampaigns,
	}, nil
}

func GetUserClickTrend(ctx context.Context, userID int64, days int) (int64, []ClickTimelinePoint, error) {
	if days <= 0 {
		days = 7
	}
	now := date.Now(ctx)
	since := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -(days - 1))

	type userClickRow struct {
		ClickedAt time.Time `db:"clicked_at"`
		IPHash    string    `db:"ip_hash"`
	}

	rows, err := db.Table("link_clicks").
		Join("links", "links.id", "=", "link_clicks.link_id").
		WhereEq("links.user_id", userID).
		WhereEq("link_clicks.is_bot", false).
		WhereGe("link_clicks.clicked_at", since).
		Select("link_clicks.clicked_at as clicked_at", "link_clicks.ip_hash as ip_hash").
		OrderBy("link_clicks.clicked_at").
		Get[userClickRow](ctx)
	if err != nil {
		return 0, nil, err
	}

	type bucketAgg struct {
		clicks int64
		ips    map[string]struct{}
	}

	buckets := make(map[string]*bucketAgg)
	for _, row := range rows {
		key := row.ClickedAt.UTC().Format("2006-01-02")
		agg, exists := buckets[key]
		if !exists {
			agg = &bucketAgg{ips: make(map[string]struct{})}
			buckets[key] = agg
		}
		agg.clicks++
		agg.ips[row.IPHash] = struct{}{}
	}

	trend := make([]ClickTimelinePoint, 0, days)
	for offset := range days {
		dayKey := since.AddDate(0, 0, offset).Format("2006-01-02")
		agg := buckets[dayKey]
		var clicks, unique int64
		if agg != nil {
			clicks = agg.clicks
			unique = int64(len(agg.ips))
		}
		trend = append(trend, ClickTimelinePoint{
			Bucket:         dayKey,
			Clicks:         clicks,
			UniqueVisitors: unique,
		})
	}

	return int64(len(rows)), trend, nil
}

func SanitizeCSVCell(value string) string {
	if value == "" {
		return ""
	}
	switch value[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + value
	default:
		return value
	}
}

func WriteLinkClicksCSV(ctx context.Context, w io.Writer, linkID int64, filter AnalyticsFilter) error {
	now := date.Now(ctx)
	normalized, since, until := resolveAnalyticsBounds(now, filter)

	writer := csv.NewWriter(w)
	if err := writer.Write([]string{
		"clicked_at_utc",
		"country_code",
		"country_name",
		"city",
		"target_label",
		"device_type",
		"browser",
		"os",
		"traffic_source",
		"referer_host",
		"utm_source",
		"utm_medium",
		"utm_campaign",
		"is_bot",
		"visitor_hash",
	}); err != nil {
		return err
	}

	const batchSize = 500
	var lastID int64

	for {
		query := model.Query[models.LinkClick]().
			WhereEq("link_id", linkID).
			WhereGt("id", lastID)
		if since != nil {
			query = query.WhereGe("clicked_at", *since)
		}
		if until != nil {
			query = query.WhereLe("clicked_at", *until)
		}
		if normalized.ExcludeBots {
			query = query.WhereEq("is_bot", false)
		}

		batch, err := query.OrderBy("id").Limit(batchSize).Get(ctx)
		if err != nil {
			return err
		}
		if len(batch) == 0 {
			break
		}

		for _, row := range batch {
			lastID = row.ID
			visitorHash := row.IPHash
			if len(visitorHash) > 12 {
				visitorHash = visitorHash[:12]
			}

			targetLabel := derefString(row.TargetLabel)
			if targetLabel == "" {
				targetLabel = "Default"
			}

			record := []string{
				row.ClickedAt.UTC().Format(time.RFC3339),
				SanitizeCSVCell(row.CountryCode),
				SanitizeCSVCell(row.CountryName),
				SanitizeCSVCell(derefString(row.City)),
				SanitizeCSVCell(targetLabel),
				SanitizeCSVCell(row.DeviceType),
				SanitizeCSVCell(row.Browser),
				SanitizeCSVCell(row.OS),
				SanitizeCSVCell(row.TrafficSource),
				SanitizeCSVCell(derefString(row.RefererHost)),
				SanitizeCSVCell(derefString(row.UTMSource)),
				SanitizeCSVCell(derefString(row.UTMMedium)),
				SanitizeCSVCell(derefString(row.UTMCampaign)),
				strconv.FormatBool(row.IsBot),
				visitorHash,
			}
			if err := writer.Write(record); err != nil {
				return err
			}
		}

		if len(batch) < batchSize {
			break
		}
	}

	writer.Flush()
	return writer.Error()
}

func queryClickTargets(ctx context.Context, linkID int64, since, until *time.Time, excludeBots bool, totalClicks int64) ([]TargetStat, error) {
	type targetRow struct {
		TargetLabel    *string `db:"target_label"`
		Clicks         int64   `db:"clicks"`
		UniqueVisitors int64   `db:"unique_visitors"`
	}

	rows, err := applyClickFilters(db.Table("link_clicks").WhereEq("link_id", linkID), since, until, excludeBots).
		Select("target_label").
		SelectRaw("count(*) as clicks").
		SelectRaw("count(distinct ip_hash) as unique_visitors").
		GroupBy("target_label").
		OrderByDesc("clicks").
		Get[targetRow](ctx)
	if err != nil {
		return nil, err
	}

	agg := make(map[string]*TargetStat)
	order := make([]string, 0, len(rows))
	for _, r := range rows {
		label := "Default"
		if r.TargetLabel != nil && strings.TrimSpace(*r.TargetLabel) != "" {
			label = strings.TrimSpace(*r.TargetLabel)
		}
		stat, exists := agg[label]
		if !exists {
			stat = &TargetStat{TargetLabel: label}
			agg[label] = stat
			order = append(order, label)
		}
		stat.Clicks += r.Clicks
		stat.UniqueVisitors += r.UniqueVisitors
	}

	out := make([]TargetStat, 0, len(order))
	for _, label := range order {
		stat := agg[label]
		if totalClicks > 0 {
			stat.Percentage = float64(stat.Clicks*1000/totalClicks) / 10.0
		}
		out = append(out, *stat)
	}

	return out, nil
}

func queryClickCountries(ctx context.Context, linkID int64, since, until *time.Time, excludeBots bool, totalClicks int64, limit int) ([]ClickCountryStat, error) {
	rows, err := applyClickFilters(db.Table("link_clicks").WhereEq("link_id", linkID), since, until, excludeBots).
		Select("country_code", "country_name").
		SelectRaw("count(*) as clicks").
		SelectRaw("count(distinct ip_hash) as unique_visitors").
		GroupBy("country_code", "country_name").
		OrderByDesc("clicks").
		Limit(limit).
		Get[ClickCountryStat](ctx)
	if err != nil {
		return nil, err
	}

	if totalClicks > 0 {
		for i := range rows {
			rows[i].Percentage = float64(rows[i].Clicks*1000/totalClicks) / 10.0
		}
	}

	return rows, nil
}

func queryClickTimeline(ctx context.Context, linkID int64, since, until *time.Time, excludeBots, hourly bool) ([]ClickTimelinePoint, error) {
	type timelineRow struct {
		ClickedAt time.Time `db:"clicked_at"`
		IPHash    string    `db:"ip_hash"`
	}

	rows, err := applyClickFilters(db.Table("link_clicks").WhereEq("link_id", linkID), since, until, excludeBots).
		Select("clicked_at", "ip_hash").
		OrderBy("clicked_at").
		Get[timelineRow](ctx)
	if err != nil {
		return nil, err
	}

	type bucketAgg struct {
		clicks int64
		ips    map[string]struct{}
	}

	buckets := make(map[string]*bucketAgg)
	layout := "2006-01-02"
	if hourly {
		layout = "2006-01-02 15:00"
	}

	for _, row := range rows {
		key := row.ClickedAt.UTC().Format(layout)
		agg, exists := buckets[key]
		if !exists {
			agg = &bucketAgg{ips: make(map[string]struct{})}
			buckets[key] = agg
		}
		agg.clicks++
		agg.ips[row.IPHash] = struct{}{}
	}

	keys := make([]string, 0, len(buckets))
	for k := range buckets {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	out := make([]ClickTimelinePoint, 0, len(keys))
	for _, k := range keys {
		agg := buckets[k]
		out = append(out, ClickTimelinePoint{
			Bucket:         k,
			Clicks:         agg.clicks,
			UniqueVisitors: int64(len(agg.ips)),
		})
	}

	return out, nil
}

func queryUTMCampaigns(ctx context.Context, linkID int64, since, until *time.Time, excludeBots bool) ([]UTMCampaignStat, error) {
	type utmRow struct {
		Source   *string `db:"utm_source"`
		Medium   *string `db:"utm_medium"`
		Campaign *string `db:"utm_campaign"`
		Clicks   int64   `db:"clicks"`
	}

	rows, err := applyClickFilters(db.Table("link_clicks").WhereEq("link_id", linkID), since, until, excludeBots).
		WhereRaw("(utm_source is not null or utm_medium is not null or utm_campaign is not null)").
		Select("utm_source", "utm_medium", "utm_campaign").
		SelectRaw("count(*) as clicks").
		GroupBy("utm_source", "utm_medium", "utm_campaign").
		OrderByDesc("clicks").
		Limit(10).
		Get[utmRow](ctx)
	if err != nil {
		return nil, err
	}

	out := make([]UTMCampaignStat, 0, len(rows))
	for _, r := range rows {
		out = append(out, UTMCampaignStat{
			Source:   derefString(r.Source),
			Medium:   derefString(r.Medium),
			Campaign: derefString(r.Campaign),
			Clicks:   r.Clicks,
		})
	}

	return out, nil
}

func resolveAnalyticsBounds(now time.Time, filter AnalyticsFilter) (AnalyticsFilter, *time.Time, *time.Time) {
	out := filter
	switch filter.Range {
	case "24h":
		t := now.Add(-24 * time.Hour)
		out.From = t.UTC().Format("2006-01-02")
		out.To = now.UTC().Format("2006-01-02")
		return out, &t, &now
	case "7d":
		t := now.Add(-7 * 24 * time.Hour)
		out.From = t.UTC().Format("2006-01-02")
		out.To = now.UTC().Format("2006-01-02")
		return out, &t, &now
	case "30d":
		t := now.Add(-30 * 24 * time.Hour)
		out.From = t.UTC().Format("2006-01-02")
		out.To = now.UTC().Format("2006-01-02")
		return out, &t, &now
	case "90d":
		t := now.Add(-90 * 24 * time.Hour)
		out.From = t.UTC().Format("2006-01-02")
		out.To = now.UTC().Format("2006-01-02")
		return out, &t, &now
	case "all":
		out.From = ""
		out.To = ""
		return out, nil, nil
	case "custom":
		fromPtr, _ := parseBoundTime(filter.From, false)
		toPtr, _ := parseBoundTime(filter.To, true)
		if fromPtr == nil && toPtr == nil {
			fallback := now.Add(-7 * 24 * time.Hour)
			out.Range = "7d"
			out.From = fallback.UTC().Format("2006-01-02")
			out.To = now.UTC().Format("2006-01-02")
			return out, &fallback, &now
		}
		return out, fromPtr, toPtr
	default:
		t := now.Add(-7 * 24 * time.Hour)
		out.Range = "7d"
		out.From = t.UTC().Format("2006-01-02")
		out.To = now.UTC().Format("2006-01-02")
		return out, &t, &now
	}
}

func parseBoundTime(raw string, endOfDay bool) (*time.Time, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, false
	}

	if parsed, err := time.Parse(time.RFC3339, trimmed); err == nil {
		u := parsed.UTC()
		return &u, true
	}

	if parsed, err := time.Parse("2006-01-02", trimmed); err == nil {
		if endOfDay {
			parsed = parsed.Add(24*time.Hour - time.Nanosecond)
		}
		u := parsed.UTC()
		return &u, true
	}

	return nil, false
}

func applyClickTimeBounds(q *db.Query, since, until *time.Time) *db.Query {
	if since != nil {
		q = q.WhereGe("clicked_at", *since)
	}
	if until != nil {
		q = q.WhereLe("clicked_at", *until)
	}
	return q
}

func applyClickFilters(q *db.Query, since, until *time.Time, excludeBots bool) *db.Query {
	q = applyClickTimeBounds(q, since, until)
	if excludeBots {
		q = q.WhereEq("is_bot", false)
	}
	return q
}

func hostMatchesAny(host string, patterns []string) bool {
	for _, p := range patterns {
		if strings.HasSuffix(p, ".") {
			if strings.Contains(host, "."+p) || strings.HasPrefix(host, p) {
				return true
			}
			continue
		}
		if host == p || strings.HasSuffix(host, "."+p) {
			return true
		}
	}
	return false
}

func trimPtr(raw string, maxLen int) *string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	if len(trimmed) > maxLen {
		trimmed = trimmed[:maxLen]
	}
	return &trimmed
}

func derefString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
