package actions

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"net/netip"
	"net/url"
	"sort"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type CountryInfo struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type GeoLocation struct {
	CountryCode string `json:"country_code"`
	CountryName string `json:"country_name"`
	City        string `json:"city"`
}

type RecordVisitInput struct {
	UserID        *int64
	Path          string
	IP            string
	HeaderCountry string
	UserAgent     string
	Referer       string
	VisitedAt     time.Time
}

type CountryStat struct {
	CountryCode    string  `json:"country_code"`
	CountryName    string  `json:"country_name"`
	Visits         int64   `json:"visits"`
	UniqueVisitors int64   `json:"unique_visitors"`
	Percentage     float64 `json:"percentage"`
}

type PageStat struct {
	Path           string `json:"path"`
	Visits         int64  `json:"visits"`
	UniqueVisitors int64  `json:"unique_visitors"`
}

type DeviceStat struct {
	DeviceType string `json:"device_type"`
	Visits     int64  `json:"visits"`
}

type TimelinePoint struct {
	Bucket         string `json:"bucket"`
	Visits         int64  `json:"visits"`
	UniqueVisitors int64  `json:"unique_visitors"`
}

type VisitSummary struct {
	TotalVisits    int64 `json:"total_visits"`
	UniqueVisitors int64 `json:"unique_visitors"`
	TodayVisits    int64 `json:"today_visits"`
	CountryCount   int   `json:"country_count"`
	BotVisits      int64 `json:"bot_visits"`
}

type WebsiteVisitOverview struct {
	TotalVisits    int64         `json:"total_visits"`
	UniqueVisitors int64         `json:"unique_visitors"`
	TodayVisits    int64         `json:"today_visits"`
	CountryCount   int           `json:"country_count"`
	TopCountries   []CountryStat `json:"top_countries"`
}

type VisitReportFilter struct {
	Range       string `json:"range"`
	IncludeBots bool   `json:"include_bots"`
}

type WebsiteVisitReport struct {
	Filters      VisitReportFilter     `json:"filters"`
	Summary      VisitSummary          `json:"summary"`
	Countries    []CountryStat         `json:"countries"`
	TopPages     []PageStat            `json:"top_pages"`
	Devices      []DeviceStat          `json:"devices"`
	Timeline     []TimelinePoint       `json:"timeline"`
	RecentVisits []models.WebsiteVisit `json:"recent_visits"`
}

type countryAPIResponse struct {
	Country string `json:"country"`
}

type ipWhoResponse struct {
	Success     bool   `json:"success"`
	CountryCode string `json:"country_code"`
	Country     string `json:"country"`
	City        string `json:"city"`
}

var rfc5737Prefixes = []netip.Prefix{
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
}

var countryNames = map[string]string{
	"AE": "United Arab Emirates",
	"AR": "Argentina",
	"AT": "Austria",
	"AU": "Australia",
	"BD": "Bangladesh",
	"BE": "Belgium",
	"BN": "Brunei Darussalam",
	"BR": "Brazil",
	"CA": "Canada",
	"CH": "Switzerland",
	"CL": "Chile",
	"CN": "China",
	"CO": "Colombia",
	"DE": "Germany",
	"DK": "Denmark",
	"EG": "Egypt",
	"ES": "Spain",
	"FI": "Finland",
	"FR": "France",
	"GB": "United Kingdom",
	"HK": "Hong Kong",
	"ID": "Indonesia",
	"IE": "Ireland",
	"IL": "Israel",
	"IN": "India",
	"IT": "Italy",
	"JP": "Japan",
	"KH": "Cambodia",
	"KR": "South Korea",
	"LA": "Laos",
	"MM": "Myanmar",
	"MX": "Mexico",
	"MY": "Malaysia",
	"NG": "Nigeria",
	"NL": "Netherlands",
	"NO": "Norway",
	"NZ": "New Zealand",
	"PH": "Philippines",
	"PK": "Pakistan",
	"PL": "Poland",
	"PT": "Portugal",
	"QA": "Qatar",
	"RU": "Russia",
	"SA": "Saudi Arabia",
	"SE": "Sweden",
	"SG": "Singapore",
	"TH": "Thailand",
	"TR": "Turkey",
	"TW": "Taiwan",
	"UA": "Ukraine",
	"US": "United States",
	"VN": "Vietnam",
	"ZA": "South Africa",
}

func CountryNameForCode(code string) string {
	upper := strings.ToUpper(strings.TrimSpace(code))
	if name, ok := countryNames[upper]; ok {
		return name
	}
	if len(upper) == 2 {
		return upper
	}
	return "Unknown"
}

func ExtractGeoHeaders(r *web.Request) (country, city string) {
	countryKeys := []string{"CF-IPCountry", "X-Vercel-IP-Country", "CloudFront-Viewer-Country", "X-Country-Code"}
	for _, key := range countryKeys {
		if val := strings.TrimSpace(r.Header.Get(key)); val != "" {
			country = val
			break
		}
	}

	cityKeys := []string{"CF-IPCity", "X-Vercel-IP-City", "CloudFront-Viewer-City", "X-City"}
	for _, key := range cityKeys {
		if val := strings.TrimSpace(r.Header.Get(key)); val != "" {
			if unescaped, err := url.QueryUnescape(val); err == nil {
				val = strings.TrimSpace(unescaped)
			}
			city = val
			break
		}
	}

	return country, city
}

func ResolveGeoLocation(ctx context.Context, rawIP, headerCountry, headerCity string) GeoLocation {
	cleanCity := cleanCityName(headerCity)
	if code := normalizeCountryCode(headerCountry); code != "" {
		return GeoLocation{
			CountryCode: code,
			CountryName: CountryNameForCode(code),
			City:        cleanCity,
		}
	}

	addr, ok := parseVisitorAddr(rawIP)
	if !ok {
		return GeoLocation{CountryCode: "UNKNOWN", CountryName: "Unknown"}
	}

	if isLocalOrReservedAddr(addr) {
		return GeoLocation{CountryCode: "LOCAL", CountryName: "Localhost / Local Network"}
	}

	cacheKey := "geo:city:ip:" + addr.String()
	if cached, found, err := cache.Get[GeoLocation](ctx, cacheKey); err == nil && found && cached.CountryCode != "" {
		return cached
	}

	res, err := httpclient.Timeout(2 * time.Second).GetJSON[ipWhoResponse](ctx, "https://ipwho.is/"+addr.String())
	if err == nil && res.Success {
		if code := normalizeCountryCode(res.CountryCode); code != "" {
			countryName := CountryNameForCode(code)
			if len(countryName) == 2 && strings.TrimSpace(res.Country) != "" {
				countryName = strings.TrimSpace(res.Country)
			}
			loc := GeoLocation{
				CountryCode: code,
				CountryName: countryName,
				City:        cleanCityName(res.City),
			}
			_ = cache.Put(ctx, cacheKey, loc, 24*time.Hour)
			return loc
		}
	}

	fallback := ResolveCountry(ctx, rawIP, "")
	return GeoLocation{
		CountryCode: fallback.Code,
		CountryName: fallback.Name,
	}
}

func cleanCityName(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if len(trimmed) > 100 {
		trimmed = trimmed[:100]
	}
	return trimmed
}

func ResolveCountry(ctx context.Context, rawIP string, headerCountry string) CountryInfo {
	if code := normalizeCountryCode(headerCountry); code != "" {
		return CountryInfo{
			Code: code,
			Name: CountryNameForCode(code),
		}
	}

	addr, ok := parseVisitorAddr(rawIP)
	if !ok {
		return CountryInfo{Code: "UNKNOWN", Name: "Unknown"}
	}

	if isLocalOrReservedAddr(addr) {
		return CountryInfo{Code: "LOCAL", Name: "Localhost / Local Network"}
	}

	cacheKey := "geo:ip:" + addr.String()
	if cached, found, err := cache.Get[CountryInfo](ctx, cacheKey); err == nil && found && cached.Code != "" {
		return cached
	}

	res, err := httpclient.Timeout(2 * time.Second).GetJSON[countryAPIResponse](ctx, "https://api.country.is/"+addr.String())
	if err == nil {
		if code := normalizeCountryCode(res.Country); code != "" {
			info := CountryInfo{
				Code: code,
				Name: CountryNameForCode(code),
			}
			_ = cache.Put(ctx, cacheKey, info, 24*time.Hour)
			return info
		}
	}

	return CountryInfo{Code: "UNKNOWN", Name: "Unknown"}
}

func ParseUserAgent(ua string) (deviceType, browser, os string, isBot bool) {
	lower := strings.ToLower(strings.TrimSpace(ua))
	if lower == "" {
		return "unknown", "Unknown", "Unknown", false
	}

	botSignatures := []string{
		"bot", "crawler", "spider", "slurp", "curl/", "wget/", "python-requests",
		"go-http-client", "headless", "whatsapp", "telegrambot", "facebookexternalhit",
		"twitterbot", "slackbot", "discordbot",
	}
	for _, sig := range botSignatures {
		if strings.Contains(lower, sig) {
			return "bot", "Bot", "Bot", true
		}
	}

	switch {
	case strings.Contains(lower, "ipad") || strings.Contains(lower, "tablet") || (strings.Contains(lower, "android") && !strings.Contains(lower, "mobile")):
		deviceType = "tablet"
	case strings.Contains(lower, "mobi") || strings.Contains(lower, "iphone") || strings.Contains(lower, "android"):
		deviceType = "mobile"
	default:
		deviceType = "desktop"
	}

	switch {
	case strings.Contains(lower, "edg/") || strings.Contains(lower, "edge/"):
		browser = "Edge"
	case strings.Contains(lower, "opr/") || strings.Contains(lower, "opera"):
		browser = "Opera"
	case strings.Contains(lower, "chrome") && !strings.Contains(lower, "edg"):
		browser = "Chrome"
	case strings.Contains(lower, "firefox"):
		browser = "Firefox"
	case strings.Contains(lower, "safari") && !strings.Contains(lower, "chrome"):
		browser = "Safari"
	default:
		browser = "Other"
	}

	switch {
	case strings.Contains(lower, "iphone") || strings.Contains(lower, "ipad") || strings.Contains(lower, "ios"):
		os = "iOS"
	case strings.Contains(lower, "android"):
		os = "Android"
	case strings.Contains(lower, "windows"):
		os = "Windows"
	case strings.Contains(lower, "mac os") || strings.Contains(lower, "macintosh"):
		os = "macOS"
	case strings.Contains(lower, "linux"):
		os = "Linux"
	default:
		os = "Other"
	}

	return deviceType, browser, os, false
}

func ExtractRefererHost(rawReferer string) *string {
	trimmed := strings.TrimSpace(rawReferer)
	if trimmed == "" {
		return nil
	}

	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Hostname() == "" {
		return nil
	}

	host := strings.ToLower(parsed.Hostname())
	if len(host) > 255 {
		host = host[:255]
	}

	return &host
}

func HashVisitorIP(ctx context.Context, rawIP string) string {
	key := config.From(ctx).App.Key
	addr, ok := parseVisitorAddr(rawIP)
	ipValue := strings.TrimSpace(rawIP)
	if ok {
		ipValue = addr.String()
	}

	sum := sha256.Sum256([]byte(key + ":visit:" + ipValue))
	return hex.EncodeToString(sum[:])
}

func RecordWebsiteVisit(ctx context.Context, input RecordVisitInput) error {
	path := strings.TrimSpace(input.Path)
	if path == "" {
		path = "/"
	}
	if len(path) > 255 {
		path = path[:255]
	}

	visitedAt := input.VisitedAt
	if visitedAt.IsZero() {
		visitedAt = date.Now(ctx)
	}

	country := ResolveCountry(ctx, input.IP, input.HeaderCountry)
	deviceType, browser, osName, isBot := ParseUserAgent(input.UserAgent)

	visit := models.WebsiteVisit{
		UserID:      input.UserID,
		Path:        path,
		CountryCode: country.Code,
		CountryName: country.Name,
		IPHash:      HashVisitorIP(ctx, input.IP),
		DeviceType:  deviceType,
		Browser:     browser,
		OS:          osName,
		RefererHost: ExtractRefererHost(input.Referer),
		IsBot:       isBot,
		VisitedAt:   visitedAt,
	}

	if err := model.Create(ctx, &visit); err != nil {
		return err
	}

	slog.InfoContext(
		ctx,
		"website visit",
		"path", visit.Path,
		"country_code", visit.CountryCode,
		"country_name", visit.CountryName,
		"device_type", visit.DeviceType,
		"is_bot", visit.IsBot,
	)

	return nil
}

func GetWebsiteVisitOverview(ctx context.Context) (WebsiteVisitOverview, error) {
	now := date.Now(ctx)
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	base := db.Table("website_visits").WhereEq("is_bot", false)

	totalVisits, err := base.Count(ctx)
	if err != nil {
		return WebsiteVisitOverview{}, err
	}

	uniqueVisitors, err := base.CountDistinct(ctx, "ip_hash")
	if err != nil {
		return WebsiteVisitOverview{}, err
	}

	todayVisits, err := base.WhereGe("visited_at", todayStart).Count(ctx)
	if err != nil {
		return WebsiteVisitOverview{}, err
	}

	countryCount, err := base.CountDistinct(ctx, "country_code")
	if err != nil {
		return WebsiteVisitOverview{}, err
	}

	topCountries, err := queryCountryStats(ctx, nil, false, int64(totalVisits), 5)
	if err != nil {
		return WebsiteVisitOverview{}, err
	}

	return WebsiteVisitOverview{
		TotalVisits:    int64(totalVisits),
		UniqueVisitors: int64(uniqueVisitors),
		TodayVisits:    int64(todayVisits),
		CountryCount:   countryCount,
		TopCountries:   topCountries,
	}, nil
}

func GetWebsiteVisitReport(ctx context.Context, filter VisitReportFilter) (WebsiteVisitReport, error) {
	now := date.Now(ctx)
	rangeKey := normalizeVisitRange(filter.Range)
	since := visitRangeStart(now, rangeKey)
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	base := applyVisitFilters(db.Table("website_visits"), since, filter.IncludeBots)

	totalVisits, err := base.Count(ctx)
	if err != nil {
		return WebsiteVisitReport{}, err
	}

	uniqueVisitors, err := base.CountDistinct(ctx, "ip_hash")
	if err != nil {
		return WebsiteVisitReport{}, err
	}

	todayVisits, err := applyVisitFilters(db.Table("website_visits"), &todayStart, filter.IncludeBots).Count(ctx)
	if err != nil {
		return WebsiteVisitReport{}, err
	}

	countryCount, err := base.CountDistinct(ctx, "country_code")
	if err != nil {
		return WebsiteVisitReport{}, err
	}

	botQuery := db.Table("website_visits").WhereEq("is_bot", true)
	if since != nil {
		botQuery = botQuery.WhereGe("visited_at", *since)
	}
	botVisits, err := botQuery.Count(ctx)
	if err != nil {
		return WebsiteVisitReport{}, err
	}

	countries, err := queryCountryStats(ctx, since, filter.IncludeBots, int64(totalVisits), 50)
	if err != nil {
		return WebsiteVisitReport{}, err
	}

	topPages, err := queryTopPages(ctx, since, filter.IncludeBots, 10)
	if err != nil {
		return WebsiteVisitReport{}, err
	}

	devices, err := queryDeviceStats(ctx, since, filter.IncludeBots)
	if err != nil {
		return WebsiteVisitReport{}, err
	}

	timeline, err := queryTimeline(ctx, since, filter.IncludeBots, rangeKey == "24h")
	if err != nil {
		return WebsiteVisitReport{}, err
	}

	recentQuery := model.Query[models.WebsiteVisit]()
	if since != nil {
		recentQuery = recentQuery.WhereGe("visited_at", *since)
	}
	if !filter.IncludeBots {
		recentQuery = recentQuery.WhereEq("is_bot", false)
	}
	recentVisits, err := recentQuery.Latest("visited_at").Latest("id").Limit(25).Get(ctx)
	if err != nil {
		return WebsiteVisitReport{}, err
	}

	return WebsiteVisitReport{
		Filters: VisitReportFilter{
			Range:       rangeKey,
			IncludeBots: filter.IncludeBots,
		},
		Summary: VisitSummary{
			TotalVisits:    int64(totalVisits),
			UniqueVisitors: int64(uniqueVisitors),
			TodayVisits:    int64(todayVisits),
			CountryCount:   countryCount,
			BotVisits:      int64(botVisits),
		},
		Countries:    countries,
		TopPages:     topPages,
		Devices:      devices,
		Timeline:     timeline,
		RecentVisits: recentVisits,
	}, nil
}

func queryCountryStats(ctx context.Context, since *time.Time, includeBots bool, totalVisits int64, limit int) ([]CountryStat, error) {
	rows, err := applyVisitFilters(db.Table("website_visits"), since, includeBots).
		Select("country_code", "country_name").
		SelectRaw("count(*) as visits").
		SelectRaw("count(distinct ip_hash) as unique_visitors").
		GroupBy("country_code", "country_name").
		OrderByDesc("visits").
		Limit(limit).
		Get[CountryStat](ctx)
	if err != nil {
		return nil, err
	}

	if totalVisits > 0 {
		for i := range rows {
			rows[i].Percentage = float64(rows[i].Visits*1000/totalVisits) / 10.0
		}
	}

	return rows, nil
}

func queryTopPages(ctx context.Context, since *time.Time, includeBots bool, limit int) ([]PageStat, error) {
	return applyVisitFilters(db.Table("website_visits"), since, includeBots).
		Select("path").
		SelectRaw("count(*) as visits").
		SelectRaw("count(distinct ip_hash) as unique_visitors").
		GroupBy("path").
		OrderByDesc("visits").
		Limit(limit).
		Get[PageStat](ctx)
}

func queryDeviceStats(ctx context.Context, since *time.Time, includeBots bool) ([]DeviceStat, error) {
	return applyVisitFilters(db.Table("website_visits"), since, includeBots).
		Select("device_type").
		SelectRaw("count(*) as visits").
		GroupBy("device_type").
		OrderByDesc("visits").
		Get[DeviceStat](ctx)
}

func queryTimeline(ctx context.Context, since *time.Time, includeBots bool, hourly bool) ([]TimelinePoint, error) {
	type timelineRow struct {
		VisitedAt time.Time `db:"visited_at"`
		IPHash    string    `db:"ip_hash"`
	}

	rows, err := applyVisitFilters(db.Table("website_visits"), since, includeBots).
		Select("visited_at", "ip_hash").
		OrderBy("visited_at").
		Get[timelineRow](ctx)
	if err != nil {
		return nil, err
	}

	type bucketAgg struct {
		visits int64
		ips    map[string]struct{}
	}

	buckets := make(map[string]*bucketAgg)
	layout := "2006-01-02"
	if hourly {
		layout = "2006-01-02 15:00"
	}

	for _, row := range rows {
		key := row.VisitedAt.UTC().Format(layout)
		agg, exists := buckets[key]
		if !exists {
			agg = &bucketAgg{ips: make(map[string]struct{})}
			buckets[key] = agg
		}
		agg.visits++
		agg.ips[row.IPHash] = struct{}{}
	}

	keys := make([]string, 0, len(buckets))
	for k := range buckets {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	out := make([]TimelinePoint, 0, len(keys))
	for _, k := range keys {
		agg := buckets[k]
		out = append(out, TimelinePoint{
			Bucket:         k,
			Visits:         agg.visits,
			UniqueVisitors: int64(len(agg.ips)),
		})
	}

	return out, nil
}

func applyVisitFilters(q *db.Query, since *time.Time, includeBots bool) *db.Query {
	if since != nil {
		q = q.WhereGe("visited_at", *since)
	}
	if !includeBots {
		q = q.WhereEq("is_bot", false)
	}
	return q
}

func normalizeVisitRange(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "24h", "7d", "30d", "all":
		return strings.ToLower(strings.TrimSpace(raw))
	default:
		return "30d"
	}
}

func visitRangeStart(now time.Time, rangeKey string) *time.Time {
	switch rangeKey {
	case "24h":
		t := now.Add(-24 * time.Hour)
		return &t
	case "7d":
		t := now.Add(-7 * 24 * time.Hour)
		return &t
	case "30d":
		t := now.Add(-30 * 24 * time.Hour)
		return &t
	default:
		return nil
	}
}

func normalizeCountryCode(raw string) string {
	code := strings.ToUpper(strings.TrimSpace(raw))
	if len(code) != 2 || code == "XX" || code == "T1" {
		return ""
	}
	for _, r := range code {
		if r < 'A' || r > 'Z' {
			return ""
		}
	}
	return code
}

func parseVisitorAddr(rawIP string) (netip.Addr, bool) {
	trimmed := strings.TrimSpace(rawIP)
	if trimmed == "" {
		return netip.Addr{}, false
	}

	if addrPort, err := netip.ParseAddrPort(trimmed); err == nil {
		return addrPort.Addr().Unmap(), true
	}

	if addr, err := netip.ParseAddr(trimmed); err == nil {
		return addr.Unmap(), true
	}

	return netip.Addr{}, false
}

func isLocalOrReservedAddr(addr netip.Addr) bool {
	if addr.IsLoopback() || addr.IsPrivate() || addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() || addr.IsUnspecified() {
		return true
	}

	for _, prefix := range rfc5737Prefixes {
		if prefix.Contains(addr) {
			return true
		}
	}

	return false
}
