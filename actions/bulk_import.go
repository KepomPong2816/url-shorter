package actions

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
	"app/rules"
)

type BulkImportRowResult struct {
	Row         int    `json:"row"`
	OriginalURL string `json:"original_url"`
	Slug        string `json:"slug"`
	ShortURL    string `json:"short_url"`
	Title       string `json:"title"`
	Campaign    string `json:"campaign"`
	Tags        string `json:"tags"`
	Status      string `json:"status"`
	Error       string `json:"error,omitempty"`
}

type BulkImportSummary struct {
	TotalRows    int                   `json:"total_rows"`
	CreatedCount int                   `json:"created_count"`
	FailedCount  int                   `json:"failed_count"`
	Results      []BulkImportRowResult `json:"results"`
	CreatedLinks []models.Link         `json:"-"`
}

type bulkRowInput struct {
	OriginalURL string     `json:"original_url"`
	Slug        *string    `json:"slug"`
	Title       *string    `json:"title"`
	ExpiresAt   *time.Time `json:"expires_at"`
	MaxClicks   *int64     `json:"max_clicks"`
}

func BuildBulkCSVTemplate() string {
	return strings.Join([]string{
		"original_url,slug,title,campaign,tags,expires_at,max_clicks,custom_domain",
		"https://example.com/launch-2026,launch-hub,Product Launch,Q4 Launch,social|twitter,,1000,",
		"https://example.com/promo/ramadan,,Ramadan Promo,Ramadan 2026,promo|instagram,2027-01-31,,",
		"",
	}, "\n")
}

func BulkImportLinksCSV(
	ctx context.Context,
	userID int64,
	r io.Reader,
	defaultCampaignID *int64,
	defaultTags []string,
	maxRows int,
) (BulkImportSummary, error) {
	if maxRows <= 0 {
		maxRows = 200
	}

	rawBytes, err := io.ReadAll(io.LimitReader(r, 2*1024*1024+1))
	if err != nil {
		return BulkImportSummary{}, fmt.Errorf("read csv input: %w", err)
	}
	if len(rawBytes) > 2*1024*1024 {
		return BulkImportSummary{}, errors.New("CSV input exceeds the 2 MiB limit.")
	}

	text := strings.TrimPrefix(string(rawBytes), "\xEF\xBB\xBF")
	reader := csv.NewReader(strings.NewReader(text))
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true

	records, err := reader.ReadAll()
	if err != nil {
		return BulkImportSummary{}, fmt.Errorf("parse csv: %w", err)
	}

	colIndex := map[string]int{
		"original_url":  0,
		"slug":          1,
		"title":         2,
		"campaign":      3,
		"tags":          4,
		"expires_at":    5,
		"max_clicks":    6,
		"custom_domain": 7,
	}

	startRow := 0
	for startRow < len(records) && isBlankRecord(records[startRow]) {
		startRow++
	}

	if startRow < len(records) && looksLikeHeader(records[startRow]) {
		colIndex = buildHeaderIndex(records[startRow])
		startRow++
	}

	summary := BulkImportSummary{
		Results: make([]BulkImportRowResult, 0),
	}

	now := date.Now(ctx)
	baseURL := strings.TrimRight(config.From(ctx).App.URL, "/")

	processed := 0
	for idx := startRow; idx < len(records); idx++ {
		rec := records[idx]
		if isBlankRecord(rec) {
			continue
		}
		if processed >= maxRows {
			summary.FailedCount++
			summary.TotalRows++
			summary.Results = append(summary.Results, BulkImportRowResult{
				Row:    idx + 1,
				Status: "skipped",
				Error:  fmt.Sprintf("Row limit exceeded (maximum %d rows per import).", maxRows),
			})
			break
		}
		processed++
		summary.TotalRows++

		origURL := readCSVCell(rec, colIndex, "original_url")
		rawSlug := readCSVCell(rec, colIndex, "slug")
		rawTitle := readCSVCell(rec, colIndex, "title")
		rawCampaign := readCSVCell(rec, colIndex, "campaign")
		rawTags := readCSVCell(rec, colIndex, "tags")
		rawExpiresAt := readCSVCell(rec, colIndex, "expires_at")
		rawMaxClicks := readCSVCell(rec, colIndex, "max_clicks")
		rawCustomDomain := readCSVCell(rec, colIndex, "custom_domain")

		rowResult := BulkImportRowResult{
			Row:         idx + 1,
			OriginalURL: origURL,
			Slug:        strings.ToLower(rawSlug),
			Title:       rawTitle,
			Campaign:    rawCampaign,
			Tags:        rawTags,
		}

		var expiresPtr *time.Time
		if rawExpiresAt != "" {
			parsedExp, expErr := parseExpirationInput(rawExpiresAt)
			if expErr != nil {
				rowResult.Status = "skipped"
				rowResult.Error = "Invalid expires_at date (use YYYY-MM-DD or RFC3339)."
				summary.FailedCount++
				summary.Results = append(summary.Results, rowResult)
				continue
			}
			expiresPtr = &parsedExp
		}

		var maxClicksPtr *int64
		if rawMaxClicks != "" {
			parsedMax, maxErr := strconv.ParseInt(rawMaxClicks, 10, 64)
			if maxErr != nil || parsedMax < 1 || parsedMax > 100000000 {
				rowResult.Status = "skipped"
				rowResult.Error = "Invalid max_clicks (must be between 1 and 100000000)."
				summary.FailedCount++
				summary.Results = append(summary.Results, rowResult)
				continue
			}
			maxClicksPtr = &parsedMax
		}

		var slugPtr *string
		if rawSlug != "" {
			normalizedSlug := strings.ToLower(rawSlug)
			slugPtr = &normalizedSlug
		}

		var titlePtr *string
		if rawTitle != "" {
			t := rawTitle
			titlePtr = &t
		}

		rowInput := bulkRowInput{
			OriginalURL: origURL,
			Slug:        slugPtr,
			Title:       titlePtr,
			ExpiresAt:   expiresPtr,
			MaxClicks:   maxClicksPtr,
		}

		verrs, valErr := validation.Validate(ctx, &rowInput,
			rule.Field(&rowInput.OriginalURL, rule.Bail, rule.Required, rule.Max(2048), rule.URL, rules.SafeURL{}).Label("destination URL"),
			rule.Field(&rowInput.Slug,
				rule.Bail,
				rule.Min(3),
				rule.Max(64),
				rule.Regex(`^(?i)[a-z0-9]+(?:-[a-z0-9]+)*$`).Message("Alias may only contain letters, numbers, and hyphens in the middle."),
				rules.NotReservedSlug{},
				model.Unique[models.Link]().IgnoreCase(),
			).Label("alias"),
			rule.Field(&rowInput.Title, rule.Max(255)).Label("title"),
			rule.Field(&rowInput.ExpiresAt, rule.After(now)).Label("expiration"),
			rule.Field(&rowInput.MaxClicks, rule.Min(1), rule.Max(100000000)).Label("click limit"),
		)
		if valErr != nil {
			return summary, valErr
		}
		if len(verrs) > 0 {
			rowResult.Status = "skipped"
			rowResult.Error = firstValidationError(verrs)
			summary.FailedCount++
			summary.Results = append(summary.Results, rowResult)
			continue
		}

		campaignID := defaultCampaignID
		if rawCampaign != "" {
			campaign, campErr := FindOrCreateCampaign(ctx, userID, rawCampaign, nil, "indigo")
			if campErr != nil {
				return summary, campErr
			}
			campaignID = &campaign.ID
			rowResult.Campaign = campaign.Name
		}

		var customDomainID *int64
		var resolvedDomain *models.CustomDomain
		if rawCustomDomain != "" {
			normalizedDomain := NormalizeDomainHost(rawCustomDomain)
			dom, domErr := model.Query[models.CustomDomain]().
				WhereEq("user_id", userID).
				WhereEq("domain", normalizedDomain).
				WhereEq("status", models.DomainStatusVerified).
				WhereEq("is_active", true).
				First(ctx)
			if domErr != nil {
				if db.IsNotFound(domErr) {
					rowResult.Status = "skipped"
					rowResult.Error = fmt.Sprintf("Custom domain %q is not verified or not found.", normalizedDomain)
					summary.FailedCount++
					summary.Results = append(summary.Results, rowResult)
					continue
				}
				return summary, domErr
			}
			customDomainID = &dom.ID
			resolvedDomain = &dom
		}

		link, createErr := CreateLink(ctx, CreateLinkInput{
			UserID:         &userID,
			CampaignID:     campaignID,
			CustomDomainID: customDomainID,
			OriginalURL:    rowInput.OriginalURL,
			Slug:           rowInput.Slug,
			Title:          rowInput.Title,
			ExpiresAt:      rowInput.ExpiresAt,
			MaxClicks:      rowInput.MaxClicks,
		})
		if createErr != nil {
			rowResult.Status = "skipped"
			rowResult.Error = createErr.Error()
			summary.FailedCount++
			summary.Results = append(summary.Results, rowResult)
			continue
		}

		if resolvedDomain != nil {
			link.CustomDomain = resolvedDomain
		}

		mergedTags := append([]string{}, defaultTags...)
		if rawTags != "" {
			mergedTags = append(mergedTags, SplitTagNames(rawTags)...)
		}
		if len(mergedTags) > 0 {
			if tagErr := SyncLinkTagsByNames(ctx, userID, &link, mergedTags); tagErr != nil {
				return summary, tagErr
			}
		}

		rowBase := baseURL
		if resolvedDomain != nil {
			rowBase = "https://" + resolvedDomain.Domain
		}
		rowResult.Slug = link.Slug
		rowResult.ShortURL = rowBase + "/" + link.Slug
		rowResult.Status = "created"
		summary.CreatedCount++
		summary.Results = append(summary.Results, rowResult)
		summary.CreatedLinks = append(summary.CreatedLinks, link)
	}

	return summary, nil
}

func isBlankRecord(rec []string) bool {
	for _, cell := range rec {
		if strings.TrimSpace(cell) != "" {
			return false
		}
	}
	return true
}

func looksLikeHeader(rec []string) bool {
	for _, raw := range rec {
		col := strings.ToLower(strings.TrimSpace(raw))
		if slices.Contains([]string{"original_url", "url", "destination_url", "long_url", "slug", "alias", "custom_alias"}, col) {
			return true
		}
	}
	return false
}

func buildHeaderIndex(header []string) map[string]int {
	index := make(map[string]int, len(header))
	for i, raw := range header {
		col := strings.ToLower(strings.TrimSpace(raw))
		switch col {
		case "original_url", "url", "destination_url", "long_url":
			index["original_url"] = i
		case "slug", "alias", "custom_alias":
			index["slug"] = i
		case "title", "label":
			index["title"] = i
		case "campaign", "folder":
			index["campaign"] = i
		case "tags", "tag":
			index["tags"] = i
		case "expires_at", "expiry":
			index["expires_at"] = i
		case "max_clicks", "click_limit":
			index["max_clicks"] = i
		case "custom_domain", "domain":
			index["custom_domain"] = i
		}
	}
	if _, ok := index["original_url"]; !ok {
		index["original_url"] = 0
	}
	return index
}

func readCSVCell(rec []string, colIndex map[string]int, name string) string {
	pos, ok := colIndex[name]
	if !ok || pos < 0 || pos >= len(rec) {
		return ""
	}
	return strings.TrimSpace(rec[pos])
}

func parseExpirationInput(raw string) (time.Time, error) {
	if parsed, err := time.Parse(time.RFC3339, raw); err == nil {
		return parsed.UTC(), nil
	}
	if parsed, err := time.Parse("2006-01-02", raw); err == nil {
		return parsed.Add(24*time.Hour - time.Second).UTC(), nil
	}
	return time.Time{}, errors.New("invalid expiration date")
}

func firstValidationError(verrs validation.Errors) string {
	for _, fe := range verrs {
		if len(fe.Messages) > 0 {
			return fe.Messages[0]
		}
	}
	return "Invalid row data."
}
