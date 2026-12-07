package actions

import (
	"cmp"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"slices"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const slugAlphabet = "abcdefghjkmnpqrstuvwxyz23456789"

type CampaignSummary struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Slug  string `json:"slug"`
	Color string `json:"color"`
}

type TagSummary struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Slug  string `json:"slug"`
	Color string `json:"color"`
}

type DomainSummary struct {
	ID     int64  `json:"id"`
	Domain string `json:"domain"`
	Status string `json:"status"`
}

type LinkView struct {
	ID                  int64            `json:"id"`
	Slug                string           `json:"slug"`
	ShortURL            string           `json:"short_url"`
	QRSVGURL            string           `json:"qr_svg_url"`
	QRPNGURL            string           `json:"qr_png_url"`
	OriginalURL         string           `json:"original_url"`
	Title               *string          `json:"title"`
	IsCustomAlias       bool             `json:"is_custom_alias"`
	IsActive            bool             `json:"is_active"`
	HasPassword         bool             `json:"has_password"`
	ExpiresAt           *time.Time       `json:"expires_at"`
	IsExpired           bool             `json:"is_expired"`
	MaxClicks           *int64           `json:"max_clicks"`
	IsClickLimitReached bool             `json:"is_click_limit_reached"`
	ClickCount          int64            `json:"click_count"`
	LastClickedAt       *time.Time       `json:"last_clicked_at"`
	CreatedAt           time.Time        `json:"created_at"`
	Campaign            *CampaignSummary `json:"campaign"`
	CustomDomain        *DomainSummary   `json:"custom_domain"`
	Tags                []TagSummary     `json:"tags"`
}

type CreateLinkInput struct {
	UserID         *int64
	CampaignID     *int64
	CustomDomainID *int64
	GuestToken     *string
	OriginalURL    string
	Slug           *string
	Title          *string
	IsActive       *bool
	ExpiresAt      *time.Time
	MaxClicks      *int64
	Password       *string
}

type CachedLink struct {
	ID                   int64              `json:"id"`
	Slug                 string             `json:"slug"`
	OriginalURL          string             `json:"original_url"`
	Title                *string            `json:"title"`
	IsActive             bool               `json:"is_active"`
	ExpiresAt            *time.Time         `json:"expires_at"`
	MaxClicks            *int64             `json:"max_clicks"`
	CustomDomain         string             `json:"custom_domain"`
	CustomDomainVerified bool               `json:"custom_domain_verified"`
	CustomDomainActive   bool               `json:"custom_domain_active"`
	PasswordHash         string             `json:"password_hash"`
	PasswordDigest       string             `json:"password_digest"`
	Targets              []CachedLinkTarget `json:"targets,omitzero"`
}

func BuildLinkView(ctx context.Context, link models.Link, isOwner bool) LinkView {
	baseURL := strings.TrimRight(config.From(ctx).App.URL, "/")
	if link.CustomDomain != nil && link.CustomDomain.IsVerified() && link.CustomDomain.IsActive {
		baseURL = "https://" + link.CustomDomain.Domain
	}
	shortURL := baseURL + "/" + link.Slug

	qrBase := fmt.Sprintf("/qr/%s", link.Slug)
	if isOwner {
		qrBase = fmt.Sprintf("/links/%d/qr", link.ID)
	}

	var campaign *CampaignSummary
	if link.Campaign != nil {
		campaign = &CampaignSummary{
			ID:    link.Campaign.ID,
			Name:  link.Campaign.Name,
			Slug:  link.Campaign.Slug,
			Color: link.Campaign.Color,
		}
	}

	var customDomain *DomainSummary
	if link.CustomDomain != nil {
		customDomain = &DomainSummary{
			ID:     link.CustomDomain.ID,
			Domain: link.CustomDomain.Domain,
			Status: link.CustomDomain.Status,
		}
	}

	tags := make([]TagSummary, 0, len(link.Tags))
	for _, tag := range link.Tags {
		tags = append(tags, TagSummary{
			ID:    tag.ID,
			Name:  tag.Name,
			Slug:  tag.Slug,
			Color: tag.Color,
		})
	}

	return LinkView{
		ID:                  link.ID,
		Slug:                link.Slug,
		ShortURL:            shortURL,
		QRSVGURL:            qrBase + "?format=svg&size=512",
		QRPNGURL:            qrBase + "?format=png&size=512",
		OriginalURL:         link.OriginalURL,
		Title:               link.Title,
		IsCustomAlias:       link.IsCustomAlias,
		IsActive:            link.IsActive,
		HasPassword:         link.HasPassword(),
		ExpiresAt:           link.ExpiresAt,
		IsExpired:           link.IsExpired(date.Now(ctx)),
		MaxClicks:           link.MaxClicks,
		IsClickLimitReached: link.IsClickLimitReached(),
		ClickCount:          link.ClickCount,
		LastClickedAt:       link.LastClickedAt,
		CreatedAt:           link.CreatedAt,
		Campaign:            campaign,
		CustomDomain:        customDomain,
		Tags:                tags,
	}
}

func BuildLinkViews(ctx context.Context, items []models.Link, isOwner bool) []LinkView {
	views := make([]LinkView, 0, len(items))
	for _, item := range items {
		views = append(views, BuildLinkView(ctx, item, isOwner))
	}

	return views
}

func GenerateSlug(length int) (string, error) {
	if length <= 0 {
		length = 7
	}

	max := big.NewInt(int64(len(slugAlphabet)))
	out := make([]byte, length)
	for i := range out {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", fmt.Errorf("generate random slug: %w", err)
		}
		out[i] = slugAlphabet[n.Int64()]
	}

	return string(out), nil
}

func GenerateGuestToken() (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate guest token: %w", err)
	}

	return hex.EncodeToString(buf), nil
}

func CreateLink(ctx context.Context, input CreateLinkInput) (models.Link, error) {
	var passwordHash *string
	if input.Password != nil && *input.Password != "" {
		hashed, err := hash.Make(ctx, *input.Password)
		if err != nil {
			return models.Link{}, fmt.Errorf("hash link password: %w", err)
		}
		passwordHash = &hashed
	}

	isActive := true
	if input.IsActive != nil {
		isActive = *input.IsActive
	}

	isCustom := input.Slug != nil && strings.TrimSpace(*input.Slug) != ""
	if isCustom {
		slug := strings.ToLower(strings.TrimSpace(*input.Slug))
		link := models.Link{
			UserID:         input.UserID,
			CampaignID:     input.CampaignID,
			CustomDomainID: input.CustomDomainID,
			GuestToken:     input.GuestToken,
			Slug:           slug,
			OriginalURL:    strings.TrimSpace(input.OriginalURL),
			Title:          input.Title,
			IsCustomAlias:  true,
			IsActive:       isActive,
			PasswordHash:   passwordHash,
			ExpiresAt:      input.ExpiresAt,
			MaxClicks:      input.MaxClicks,
		}
		if err := model.Create(ctx, &link); err != nil {
			return models.Link{}, err
		}
		return link, nil
	}

	const maxAttempts = 5
	for range maxAttempts {
		slug, err := GenerateSlug(7)
		if err != nil {
			return models.Link{}, err
		}

		link := models.Link{
			UserID:         input.UserID,
			CampaignID:     input.CampaignID,
			CustomDomainID: input.CustomDomainID,
			GuestToken:     input.GuestToken,
			Slug:           slug,
			OriginalURL:    strings.TrimSpace(input.OriginalURL),
			Title:          input.Title,
			IsCustomAlias:  false,
			IsActive:       isActive,
			PasswordHash:   passwordHash,
			ExpiresAt:      input.ExpiresAt,
			MaxClicks:      input.MaxClicks,
		}

		err = model.Create(ctx, &link)
		if err == nil {
			return link, nil
		}
		if !db.IsUniqueViolation(err) {
			return models.Link{}, err
		}
	}

	return models.Link{}, errors.New("failed to generate a unique slug after several attempts")
}

func ClaimGuestLinks(ctx context.Context, userID int64, guestToken string) error {
	if guestToken == "" {
		return nil
	}

	_, err := db.Exec(
		ctx,
		"update links set user_id = ?, guest_token = null, updated_at = ? where guest_token = ? and user_id is null",
		userID,
		date.Now(ctx),
		guestToken,
	)

	return err
}

func ResolveLinkBySlug(ctx context.Context, slug string) (CachedLink, error) {
	normalized := strings.ToLower(strings.TrimSpace(slug))
	if normalized == "" {
		return CachedLink{}, &db.NotFoundError{Table: "links"}
	}

	key := linkCacheKey(normalized)
	if cached, ok, err := cache.Get[CachedLink](ctx, key); err == nil && ok {
		return cached, nil
	}

	link, err := model.Query[models.Link]().
		With("targets", "custom_domain").
		WhereEq("slug", normalized).
		First(ctx)
	if err != nil {
		return CachedLink{}, err
	}

	cached := toCachedLink(link)
	ttl := 10 * time.Minute
	if link.ExpiresAt != nil {
		remaining := link.ExpiresAt.Sub(date.Now(ctx))
		if remaining <= 0 {
			return cached, nil
		}
		if remaining < ttl {
			ttl = remaining
		}
	}

	_ = cache.Put(ctx, key, cached, ttl)

	return cached, nil
}

func RequestHost(r *web.Request) string {
	if r == nil {
		return ""
	}
	if hostHeader := strings.TrimSpace(r.Header.Get("Host")); hostHeader != "" {
		return NormalizeDomainHost(hostHeader)
	}
	return NormalizeDomainHost(r.Host)
}

func ResolveLinkForHost(ctx context.Context, rawHost, slug string) (CachedLink, error) {
	cached, err := ResolveLinkBySlug(ctx, slug)
	if err != nil {
		return CachedLink{}, err
	}

	reqHost := NormalizeDomainHost(rawHost)
	appHost := ""
	isTestingEnv := false
	if cfg := config.From(ctx); cfg != nil {
		appHost = NormalizeDomainHost(cfg.App.URL)
		isTestingEnv = cfg.App.Env == "testing"
	}

	isDefaultHost := reqHost == "" ||
		reqHost == appHost ||
		reqHost == "localhost" ||
		reqHost == "127.0.0.1" ||
		reqHost == "::1" ||
		(reqHost == "example.com" && isTestingEnv)

	if isDefaultHost {
		return cached, nil
	}

	if cached.CustomDomain == "" || !cached.CustomDomainVerified || !cached.CustomDomainActive || cached.CustomDomain != reqHost {
		return CachedLink{}, &db.NotFoundError{Table: "links"}
	}

	return cached, nil
}

func InvalidateLinkCache(ctx context.Context, slugs ...string) {
	seen := make(map[string]struct{}, len(slugs))
	for _, slug := range slugs {
		normalized := strings.ToLower(strings.TrimSpace(slug))
		if normalized == "" {
			continue
		}
		if _, exists := seen[normalized]; exists {
			continue
		}
		seen[normalized] = struct{}{}
		_ = cache.Forget(ctx, linkCacheKey(normalized))
	}
}

func RecordClickCount(ctx context.Context, linkID int64) error {
	now := date.Now(ctx)
	_, err := db.Exec(
		ctx,
		"update links set click_count = click_count + 1, last_clicked_at = ?, updated_at = ? where id = ?",
		now,
		now,
		linkID,
	)

	return err
}

func IsLinkClickLimitReached(ctx context.Context, link CachedLink) (bool, error) {
	if link.MaxClicks == nil || *link.MaxClicks <= 0 {
		return false, nil
	}

	fresh, err := model.Find[models.Link](ctx, link.ID)
	if err != nil {
		if db.IsNotFound(err) {
			return true, nil
		}
		return false, err
	}

	return fresh.ClickCount >= *link.MaxClicks, nil
}

func ReserveLinkClickSlot(ctx context.Context, link CachedLink) (reserved bool, limitReachedNow bool, err error) {
	if link.MaxClicks == nil || *link.MaxClicks <= 0 {
		return true, false, nil
	}

	now := date.Now(ctx)
	err = db.Transaction(ctx, func(txCtx context.Context) error {
		res, execErr := db.Exec(
			txCtx,
			"update links set click_count = click_count + 1, last_clicked_at = ?, updated_at = ? where id = ? and (max_clicks is null or click_count < max_clicks)",
			now,
			now,
			link.ID,
		)
		if execErr != nil {
			return execErr
		}

		affected, affErr := res.RowsAffected()
		if affErr != nil {
			return affErr
		}
		if affected == 0 {
			return nil
		}

		reserved = true

		type clickState struct {
			ClickCount int64  `db:"click_count"`
			MaxClicks  *int64 `db:"max_clicks"`
		}
		state, selErr := db.SelectOne[clickState](
			txCtx,
			"select click_count, max_clicks from links where id = ?",
			link.ID,
		)
		if selErr == nil && state.MaxClicks != nil && *state.MaxClicks > 0 && state.ClickCount == *state.MaxClicks {
			limitReachedNow = true
		}

		return nil
	})
	if err != nil {
		return false, false, err
	}

	return reserved, limitReachedNow, nil
}

func linkCacheKey(slug string) string {
	return "link:slug:" + slug
}

func toCachedLink(link models.Link) CachedLink {
	var passwordHash, passwordDigest string
	if link.PasswordHash != nil && *link.PasswordHash != "" {
		passwordHash = *link.PasswordHash
		sum := sha256.Sum256([]byte(passwordHash))
		passwordDigest = hex.EncodeToString(sum[:8])
	}

	targets := make([]CachedLinkTarget, 0, len(link.Targets))
	for _, target := range link.Targets {
		if !target.IsActive {
			continue
		}
		var matchValue string
		if target.MatchValue != nil {
			matchValue = *target.MatchValue
		}
		targets = append(targets, CachedLinkTarget{
			ID:         target.ID,
			RuleType:   target.RuleType,
			MatchValue: matchValue,
			Label:      target.Label,
			TargetURL:  target.TargetURL,
			Weight:     target.Weight,
			Priority:   target.Priority,
		})
	}
	slices.SortFunc(targets, func(a, b CachedLinkTarget) int {
		if c := cmp.Compare(a.Priority, b.Priority); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})

	var customDomain string
	var customDomainVerified, customDomainActive bool
	if link.CustomDomain != nil {
		customDomain = NormalizeDomainHost(link.CustomDomain.Domain)
		customDomainVerified = link.CustomDomain.IsVerified()
		customDomainActive = link.CustomDomain.IsActive
	}

	return CachedLink{
		ID:                   link.ID,
		Slug:                 link.Slug,
		OriginalURL:          link.OriginalURL,
		Title:                link.Title,
		IsActive:             link.IsActive,
		ExpiresAt:            link.ExpiresAt,
		MaxClicks:            link.MaxClicks,
		CustomDomain:         customDomain,
		CustomDomainVerified: customDomainVerified,
		CustomDomainActive:   customDomainActive,
		PasswordHash:         passwordHash,
		PasswordDigest:       passwordDigest,
		Targets:              targets,
	}
}
