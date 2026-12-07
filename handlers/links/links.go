package links

import (
	"errors"
	"log/slog"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
	"app/models"
	"app/rules"
)

type LinkFilters struct {
	Q        string `json:"q"`
	Status   string `json:"status"`
	Campaign string `json:"campaign"`
	Tag      string `json:"tag"`
}

type AnalyticsQuery struct {
	Range       string `json:"range"`
	From        string `json:"from"`
	To          string `json:"to"`
	ExcludeBots string `json:"exclude_bots"`
}

type StoreLink struct {
	OriginalURL    string     `json:"original_url"`
	Slug           *string    `json:"slug" transform:"lowercase"`
	Title          *string    `json:"title"`
	CampaignID     *int64     `json:"campaign_id"`
	CustomDomainID *int64     `json:"custom_domain_id"`
	Tags           []string   `json:"tags"`
	ExpiresAt      *time.Time `json:"expires_at"`
	MaxClicks      *int64     `json:"max_clicks"`
	Password       *string    `json:"password"`
}

func (f *StoreLink) Rules(r *web.Request) (validation.Rules, error) {
	now := date.Now(r)

	return validation.For(f,
		rule.Field(&f.OriginalURL, rule.Bail, rule.Required, rule.Max(2048), rule.URL, rules.SafeURL{}).Label("destination URL"),
		rule.Field(&f.Slug,
			rule.Bail,
			rule.Min(3),
			rule.Max(64),
			rule.Regex(`^(?i)[a-z0-9]+(?:-[a-z0-9]+)*$`).Message("Alias may only contain letters, numbers, and hyphens in the middle."),
			rules.NotReservedSlug{},
			model.Unique[models.Link]().IgnoreCase(),
		).Label("alias"),
		rule.Field(&f.Title, rule.Max(255)).Label("title"),
		rule.Field(&f.ExpiresAt, rule.After(now)).Label("expiration"),
		rule.Field(&f.MaxClicks, rule.Min(1), rule.Max(100000000)).Label("click limit"),
		rule.Field(&f.Password, rule.Min(4), hash.Password).Label("link password"),
	), nil
}

type UpdateLink struct {
	OriginalURL    validation.Sometimes[string]     `json:"original_url"`
	Slug           validation.Sometimes[string]     `json:"slug" transform:"lowercase"`
	Title          validation.Sometimes[*string]    `json:"title"`
	CampaignID     validation.Sometimes[*int64]     `json:"campaign_id"`
	CustomDomainID validation.Sometimes[*int64]     `json:"custom_domain_id"`
	Tags           validation.Sometimes[[]string]   `json:"tags"`
	ExpiresAt      validation.Sometimes[*time.Time] `json:"expires_at"`
	MaxClicks      validation.Sometimes[*int64]     `json:"max_clicks"`
	Password       validation.Sometimes[*string]    `json:"password"`
	RemovePassword bool                             `json:"remove_password"`
}

func (f *UpdateLink) Rules(r *web.Request) (validation.Rules, error) {
	link, err := model.FromRoute[models.Link](r, "link")
	if err != nil {
		return validation.Rules{}, err
	}

	if err := auth.Authorize(r, models.UpdateLink(&link)); err != nil {
		return validation.Rules{}, err
	}

	now := date.Now(r)

	return validation.For(f,
		rule.Field(&f.OriginalURL, rule.Bail, rule.Required, rule.Max(2048), rule.URL, rules.SafeURL{}).Label("destination URL"),
		rule.Field(&f.Slug,
			rule.Bail,
			rule.Required,
			rule.Min(3),
			rule.Max(64),
			rule.Regex(`^(?i)[a-z0-9]+(?:-[a-z0-9]+)*$`).Message("Alias may only contain letters, numbers, and hyphens in the middle."),
			rules.NotReservedSlug{},
			model.Unique[models.Link]().IgnoreCase().Ignore(link.ID),
		).Label("alias"),
		rule.Field(&f.Title, rule.Max(255)).Label("title"),
		rule.Field(&f.ExpiresAt, rule.After(now)).Label("expiration"),
		rule.Field(&f.MaxClicks, rule.Min(1), rule.Max(100000000)).Label("click limit"),
		rule.Field(&f.Password, rule.Min(4), hash.Password).Label("link password"),
	), nil
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[LinkFilters]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	now := date.Now(r)

	query := model.Query[models.Link]().
		WhereEq("user_id", user.ID).
		With("campaign", "tags", "custom_domain")

	if q := strings.TrimSpace(filters.Q); q != "" {
		like := "%" + strings.ToLower(actions.EscapeLike(q)) + "%"
		query = query.WhereRaw(
			"(lower(slug) like ? escape '!' or lower(original_url) like ? escape '!' or lower(coalesce(title, '')) like ? escape '!')",
			like, like, like,
		)
	}

	if camp := strings.TrimSpace(filters.Campaign); camp != "" {
		query = query.WhereRelationEq("campaign", "slug", camp)
	}

	if tag := strings.TrimSpace(filters.Tag); tag != "" {
		query = query.WhereRelationEq("tags", "slug", tag)
	}

	switch filters.Status {
	case "active":
		query = query.WhereEq("is_active", true).
			WhereGroup(func(b *model.Builder[models.Link]) *model.Builder[models.Link] {
				return b.WhereNull("expires_at").OrWhereGt("expires_at", now)
			}).
			WhereRaw("(max_clicks is null or click_count < max_clicks)")
	case "inactive":
		query = query.WhereEq("is_active", false)
	case "expired":
		query = query.WhereNotNull("expires_at").WhereLe("expires_at", now)
	case "limit_reached":
		query = query.WhereNotNull("max_clicks").WhereColumn("click_count", ">=", "max_clicks")
	case "protected":
		query = query.WhereNotNull("password_hash")
	}

	paginated, err := query.Latest("created_at").Latest("id").Paginate(r, r.Page(10))
	if err != nil {
		return web.Fail(err)
	}

	items := paginated.WithQueryString().Map(func(link models.Link) actions.LinkView {
		return actions.BuildLinkView(r, link, true)
	})

	campaigns, err := model.Query[models.Campaign]().WhereEq("user_id", user.ID).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	tags, err := model.Query[models.Tag]().WhereEq("user_id", user.ID).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	domains, err := model.Query[models.CustomDomain]().
		WhereEq("user_id", user.ID).
		WhereEq("status", models.DomainStatusVerified).
		WhereEq("is_active", true).
		OrderBy("domain").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Links/Index", inertia.Props{
		"links":     items,
		"filters":   filters,
		"campaigns": campaigns,
		"tags":      tags,
		"domains":   domains,
	})
}

func Show(r *web.Request) *web.Response {
	link, err := model.FromRoute[models.Link](r, "link")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewLink(&link)); err != nil {
		return web.Fail(err)
	}

	if err := model.Load(r, &link, "campaign", "tags", "custom_domain"); err != nil {
		return web.Fail(err)
	}

	query, err := r.Query[AnalyticsQuery]()
	if err != nil {
		return web.Fail(err)
	}

	filter := actions.ParseAnalyticsFilter(query.Range, query.From, query.To, query.ExcludeBots)
	report, err := actions.GetLinkAnalytics(r, link.ID, filter)
	if err != nil {
		return web.Fail(err)
	}

	targets, err := model.Query[models.LinkTarget]().
		WhereEq("link_id", link.ID).
		OrderBy("rule_type").
		OrderBy("priority").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Links/Show", inertia.Props{
		"link":      actions.BuildLinkView(r, link, true),
		"analytics": report,
		"targets":   targets,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreLink]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	campaignID, err := actions.VerifyUserCampaignID(r, user.ID, form.CampaignID)
	if err != nil {
		return web.Fail(err)
	}

	customDomainID, err := actions.VerifyUserCustomDomainID(r, user.ID, form.CustomDomainID)
	if err != nil {
		if errors.Is(err, actions.ErrInvalidCustomDomain) {
			return web.Invalid("custom_domain_id", err.Error())
		}
		return web.Fail(err)
	}

	link, err := actions.CreateLink(r, actions.CreateLinkInput{
		UserID:         &user.ID,
		CampaignID:     campaignID,
		CustomDomainID: customDomainID,
		OriginalURL:    form.OriginalURL,
		Slug:           form.Slug,
		Title:          form.Title,
		ExpiresAt:      form.ExpiresAt,
		MaxClicks:      form.MaxClicks,
		Password:       form.Password,
	})
	if err != nil {
		return web.Fail(err)
	}

	if len(form.Tags) > 0 {
		if err := actions.SyncLinkTagsByNames(r, user.ID, &link, form.Tags); err != nil {
			return web.Fail(err)
		}
	}

	jobs.DispatchMetadataFetchIfNeeded(r, link)
	if fresh, findErr := model.Find[models.Link](r, link.ID); findErr == nil {
		link = fresh
	}

	if loadErr := model.Load(r, &link, "campaign", "tags", "custom_domain"); loadErr != nil {
		slog.WarnContext(r, "failed to load link relations", "link_id", link.ID, "error", loadErr)
	}
	view := actions.BuildLinkView(r, link, true)

	jobs.DispatchWebhooksForUser(r, user.ID, models.WebhookEventLinkCreated, map[string]any{
		"link_id":      view.ID,
		"slug":         view.Slug,
		"short_url":    view.ShortURL,
		"original_url": view.OriginalURL,
		"max_clicks":   view.MaxClicks,
	})

	inertia.Flash(r, "latestLink", view)
	inertia.Flash(r, "toast", "Short link and QR code created.")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	link, err := model.FromRoute[models.Link](r, "link")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateLink(&link)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateLink]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	oldSlug := link.Slug
	newSlug := oldSlug

	values := db.Values{}

	if originalURL, present := form.OriginalURL.Get(); present {
		values["original_url"] = strings.TrimSpace(originalURL)
	}
	if title, present := form.Title.Get(); present {
		values["title"] = title
	}
	if expiresAt, present := form.ExpiresAt.Get(); present {
		values["expires_at"] = expiresAt
	}
	if maxClicks, present := form.MaxClicks.Get(); present {
		values["max_clicks"] = maxClicks
	}

	if campaignID, present := form.CampaignID.Get(); present {
		verifiedID, verifyErr := actions.VerifyUserCampaignID(r, user.ID, campaignID)
		if verifyErr != nil {
			return web.Fail(verifyErr)
		}
		values["campaign_id"] = verifiedID
	}

	if customDomainID, present := form.CustomDomainID.Get(); present {
		verifiedDomainID, verifyErr := actions.VerifyUserCustomDomainID(r, user.ID, customDomainID)
		if verifyErr != nil {
			if errors.Is(verifyErr, actions.ErrInvalidCustomDomain) {
				return web.Invalid("custom_domain_id", verifyErr.Error())
			}
			return web.Fail(verifyErr)
		}
		values["custom_domain_id"] = verifiedDomainID
	}

	if slug, present := form.Slug.Get(); present {
		slug = strings.ToLower(strings.TrimSpace(slug))
		values["slug"] = slug
		values["is_custom_alias"] = true
		newSlug = slug
	}

	if form.RemovePassword {
		values["password_hash"] = nil
	} else if password, present := form.Password.Get(); present && password != nil && *password != "" {
		hashed, err := hash.Make(r, *password)
		if err != nil {
			return web.Fail(err)
		}
		values["password_hash"] = hashed
	}

	if err := model.Update(r, &link, values); err != nil {
		return web.Fail(err)
	}

	if tags, present := form.Tags.Get(); present {
		if err := actions.SyncLinkTagsByNames(r, user.ID, &link, tags); err != nil {
			return web.Fail(err)
		}
	}

	actions.InvalidateLinkCache(r, oldSlug, newSlug)
	inertia.Flash(r, "toast", "Link updated successfully.")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	link, err := model.FromRoute[models.Link](r, "link")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteLink(&link)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &link); err != nil {
		return web.Fail(err)
	}

	actions.InvalidateLinkCache(r, link.Slug)
	inertia.Flash(r, "toast", "Link deleted successfully.")

	return web.Back()
}
