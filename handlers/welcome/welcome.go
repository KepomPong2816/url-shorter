package welcome

import (
	"time"

	"go.laravel.com/date"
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

type ShortenURL struct {
	OriginalURL   string  `json:"original_url"`
	Slug          *string `json:"slug" transform:"lowercase"`
	ExpiresInDays *int    `json:"expires_in_days"`
}

func (f *ShortenURL) Rules() validation.Rules {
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
		rule.Field(&f.ExpiresInDays, rule.Between(1, 30)).Label("expiration"),
	)
}

func Show(r *web.Request) *web.Response {
	var recent []models.Link
	var err error
	isOwner := false

	if user := models.CurrentUser(r); user != nil {
		isOwner = user.EmailVerifiedAt != nil
		recent, err = model.Query[models.Link]().
			WhereEq("user_id", user.ID).
			With("custom_domain").
			Latest("created_at").
			Latest("id").
			Limit(5).
			Get(r)
	} else if guestToken, ok := r.Session().Value[string]("guest_token"); ok && guestToken != "" {
		recent, err = model.Query[models.Link]().
			WhereEq("guest_token", guestToken).
			WhereNull("user_id").
			Latest("created_at").
			Latest("id").
			Limit(10).
			Get(r)
	} else {
		recent = []models.Link{}
	}

	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Welcome", inertia.Props{
		"recentLinks": actions.BuildLinkViews(r, recent, isOwner),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ShortenURL]()
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	user := models.CurrentUser(r)

	var userID *int64
	var guestToken *string
	var expiresAt *time.Time
	isOwner := false

	if user != nil {
		isOwner = user.EmailVerifiedAt != nil
		userID = &user.ID
		if form.ExpiresInDays != nil {
			t := now.Add(time.Duration(*form.ExpiresInDays) * 24 * time.Hour)
			expiresAt = &t
		}
	} else {
		token, ok := r.Session().Value[string]("guest_token")
		if !ok || token == "" {
			token, err = actions.GenerateGuestToken()
			if err != nil {
				return web.Fail(err)
			}
			r.Session().Put("guest_token", token)
		}
		guestToken = &token

		days := 7
		if form.ExpiresInDays != nil {
			days = *form.ExpiresInDays
		}
		t := now.Add(time.Duration(days) * 24 * time.Hour)
		expiresAt = &t
	}

	link, err := actions.CreateLink(r, actions.CreateLinkInput{
		UserID:      userID,
		GuestToken:  guestToken,
		OriginalURL: form.OriginalURL,
		Slug:        form.Slug,
		ExpiresAt:   expiresAt,
	})
	if err != nil {
		return web.Fail(err)
	}

	if isOwner {
		jobs.DispatchMetadataFetchIfNeeded(r, link)
		if fresh, findErr := model.Find[models.Link](r, link.ID); findErr == nil {
			link = fresh
		}
	}

	view := actions.BuildLinkView(r, link, isOwner)
	if isOwner {
		jobs.DispatchWebhooksForUser(r, user.ID, models.WebhookEventLinkCreated, map[string]any{
			"link_id":      view.ID,
			"slug":         view.Slug,
			"short_url":    view.ShortURL,
			"original_url": view.OriginalURL,
			"max_clicks":   view.MaxClicks,
		})
	}

	inertia.Flash(r, "latestLink", view)
	inertia.Flash(r, "toast", "Your short link and QR code are ready!")

	return web.RedirectRoute("home")
}
