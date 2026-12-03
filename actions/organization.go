package actions

import (
	"context"
	"slices"
	"strings"
	"unicode"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

var allowedColors = []string{
	"indigo",
	"emerald",
	"sky",
	"amber",
	"rose",
	"violet",
	"slate",
}

func NormalizeColor(raw, fallback string) string {
	c := strings.ToLower(strings.TrimSpace(raw))
	if slices.Contains(allowedColors, c) {
		return c
	}
	if slices.Contains(allowedColors, fallback) {
		return fallback
	}
	return "indigo"
}

func SlugifyLabel(raw string) string {
	var b strings.Builder
	lastDash := false

	for _, r := range strings.ToLower(strings.TrimSpace(raw)) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash && b.Len() > 0 {
			b.WriteByte('-')
			lastDash = true
		}
	}

	out := strings.Trim(b.String(), "-")
	if len(out) > 60 {
		out = strings.Trim(out[:60], "-")
	}
	if out == "" {
		return "item"
	}
	return out
}

func SplitTagNames(raw string) []string {
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ';' || r == '|'
	})
	return NormalizeTagNames(parts)
}

func NormalizeTagNames(raw []string) []string {
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))

	for _, item := range raw {
		for _, piece := range strings.FieldsFunc(item, func(r rune) bool {
			return r == ',' || r == ';' || r == '|'
		}) {
			trimmed := strings.TrimSpace(piece)
			if trimmed == "" {
				continue
			}
			if len(trimmed) > 50 {
				trimmed = trimmed[:50]
			}
			slug := SlugifyLabel(trimmed)
			if _, exists := seen[slug]; exists {
				continue
			}
			seen[slug] = struct{}{}
			out = append(out, trimmed)
			if len(out) >= 10 {
				return out
			}
		}
	}

	return out
}

func VerifyUserCampaignID(ctx context.Context, userID int64, campaignID *int64) (*int64, error) {
	if campaignID == nil || *campaignID <= 0 {
		return nil, nil
	}

	campaign, err := model.Find[models.Campaign](ctx, *campaignID)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, &web.InputError{
				Fields: validation.Errors{{Field: "campaign_id", Messages: []string{"Selected campaign was not found."}}},
			}
		}
		return nil, err
	}

	if campaign.UserID != userID {
		return nil, &web.InputError{
			Fields: validation.Errors{{Field: "campaign_id", Messages: []string{"Selected campaign was not found."}}},
		}
	}

	id := campaign.ID
	return &id, nil
}

func FindOrCreateCampaign(ctx context.Context, userID int64, name string, description *string, color string) (models.Campaign, error) {
	trimmedName := strings.TrimSpace(name)
	if len(trimmedName) > 100 {
		trimmedName = trimmedName[:100]
	}
	slug := SlugifyLabel(trimmedName)

	existing, err := model.Query[models.Campaign]().
		WhereEq("user_id", userID).
		WhereEq("slug", slug).
		First(ctx)
	if err == nil {
		return existing, nil
	}
	if !db.IsNotFound(err) {
		return models.Campaign{}, err
	}

	campaign := models.Campaign{
		UserID:      userID,
		Name:        trimmedName,
		Slug:        slug,
		Description: description,
		Color:       NormalizeColor(color, "indigo"),
	}

	if err := model.Create(ctx, &campaign); err != nil {
		if db.IsUniqueViolation(err) {
			return model.Query[models.Campaign]().
				WhereEq("user_id", userID).
				WhereEq("slug", slug).
				First(ctx)
		}
		return models.Campaign{}, err
	}

	return campaign, nil
}

func FindOrCreateTag(ctx context.Context, userID int64, name, color string) (models.Tag, error) {
	trimmedName := strings.TrimSpace(name)
	if len(trimmedName) > 50 {
		trimmedName = trimmedName[:50]
	}
	slug := SlugifyLabel(trimmedName)

	existing, err := model.Query[models.Tag]().
		WhereEq("user_id", userID).
		WhereEq("slug", slug).
		First(ctx)
	if err == nil {
		return existing, nil
	}
	if !db.IsNotFound(err) {
		return models.Tag{}, err
	}

	tag := models.Tag{
		UserID: userID,
		Name:   trimmedName,
		Slug:   slug,
		Color:  NormalizeColor(color, "slate"),
	}

	if err := model.Create(ctx, &tag); err != nil {
		if db.IsUniqueViolation(err) {
			return model.Query[models.Tag]().
				WhereEq("user_id", userID).
				WhereEq("slug", slug).
				First(ctx)
		}
		return models.Tag{}, err
	}

	return tag, nil
}

func SyncLinkTagsByNames(ctx context.Context, userID int64, link *models.Link, rawNames []string) error {
	names := NormalizeTagNames(rawNames)
	tagIDs := make([]int64, 0, len(names))

	for _, name := range names {
		tag, err := FindOrCreateTag(ctx, userID, name, "slate")
		if err != nil {
			return err
		}
		tagIDs = append(tagIDs, tag.ID)
	}

	_, err := model.Sync(ctx, link, "tags", tagIDs)
	return err
}
