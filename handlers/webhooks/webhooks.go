package webhooks

import (
	"net/http"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
)

type WebhookView struct {
	ID              int64      `json:"id"`
	UserID          int64      `json:"user_id"`
	Name            string     `json:"name"`
	URL             string     `json:"url"`
	SecretPreview   string     `json:"secret_preview"`
	Events          string     `json:"events"`
	IsActive        bool       `json:"is_active"`
	LastStatusCode  *int       `json:"last_status_code"`
	LastDeliveredAt *time.Time `json:"last_delivered_at"`
	LastError       *string    `json:"last_error"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func toWebhookView(w models.Webhook) WebhookView {
	return WebhookView{
		ID:              w.ID,
		UserID:          w.UserID,
		Name:            w.Name,
		URL:             w.URL,
		SecretPreview:   w.SecretPreview(),
		Events:          w.Events,
		IsActive:        w.IsActive,
		LastStatusCode:  w.LastStatusCode,
		LastDeliveredAt: w.LastDeliveredAt,
		LastError:       w.LastError,
		CreatedAt:       w.CreatedAt,
		UpdatedAt:       w.UpdatedAt,
	}
}

func toWebhookViews(items []models.Webhook) []WebhookView {
	views := make([]WebhookView, 0, len(items))
	for _, item := range items {
		views = append(views, toWebhookView(item))
	}
	return views
}

type StoreWebhook struct {
	Name   string   `json:"name"`
	URL    string   `json:"url"`
	Events []string `json:"events"`
	Secret *string  `json:"secret"`
}

func (f *StoreWebhook) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)).Label("name"),
		rule.Field(&f.URL, rule.Bail, rule.Required, rule.Max(2048), rule.URL, rules.SafeURL{}).Label("endpoint URL"),
		rule.Field(&f.Secret, rule.Min(16), rule.Max(128)).Label("signing secret"),
	)
}

type PatchWebhook struct {
	Name     validation.Sometimes[string]   `json:"name"`
	URL      validation.Sometimes[string]   `json:"url"`
	Events   validation.Sometimes[[]string] `json:"events"`
	IsActive validation.Sometimes[bool]     `json:"is_active"`
}

func (f *PatchWebhook) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)).Label("name"),
		rule.Field(&f.URL, rule.Bail, rule.Required, rule.Max(2048), rule.URL, rules.SafeURL{}).Label("endpoint URL"),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	items, err := model.Query[models.Webhook]().
		WhereEq("user_id", user.ID).
		Latest("created_at").
		Latest("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	deliveries := []models.WebhookDelivery{}
	if len(items) > 0 {
		ids := make([]int64, len(items))
		for i, item := range items {
			ids[i] = item.ID
		}
		deliveries, err = model.Query[models.WebhookDelivery]().
			WhereIn("webhook_id", ids).
			OrderByDesc("delivered_at").
			OrderByDesc("id").
			Limit(25).
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	views := toWebhookViews(items)

	if r.WantsJSON() || strings.HasPrefix(r.URL.Path, "/api/") {
		return web.JSON(map[string]any{
			"data":       views,
			"deliveries": deliveries,
		})
	}

	return inertia.Render("Settings/Webhooks", inertia.Props{
		"webhooks":        views,
		"deliveries":      deliveries,
		"availableEvents": actions.ValidWebhookEvents,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreWebhook]()
	if err != nil {
		return web.Fail(err)
	}

	events := actions.NormalizeWebhookEvents(form.Events)
	if len(events) == 0 {
		return web.Invalid("events", "Select at least one valid webhook event.")
	}

	secret := ""
	if form.Secret != nil {
		secret = strings.TrimSpace(*form.Secret)
	}
	if secret == "" {
		generated, genErr := actions.GenerateWebhookSecret()
		if genErr != nil {
			return web.Fail(genErr)
		}
		secret = generated
	}

	user := models.CurrentUser(r)
	webhook := models.Webhook{
		UserID:   user.ID,
		Name:     strings.TrimSpace(form.Name),
		URL:      strings.TrimSpace(form.URL),
		Secret:   secret,
		Events:   strings.Join(events, ","),
		IsActive: true,
	}

	if err := model.Create(r, &webhook); err != nil {
		return web.Fail(err)
	}

	if r.WantsJSON() || strings.HasPrefix(r.URL.Path, "/api/") {
		return web.JSON(map[string]any{
			"data":   toWebhookView(webhook),
			"secret": webhook.Secret,
		}).WithStatus(http.StatusCreated)
	}

	inertia.Flash(r, "newWebhookSecret", webhook.Secret)
	inertia.Flash(r, "toast", "Webhook endpoint created.")
	return web.Back()
}

func Update(r *web.Request) *web.Response {
	webhook, err := model.FromRoute[models.Webhook](r, "webhook")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageWebhook(&webhook)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[PatchWebhook]()
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{}
	if name, present := form.Name.Get(); present {
		values["name"] = strings.TrimSpace(name)
	}
	if targetURL, present := form.URL.Get(); present {
		values["url"] = strings.TrimSpace(targetURL)
	}
	if rawEvents, present := form.Events.Get(); present {
		events := actions.NormalizeWebhookEvents(rawEvents)
		if len(events) == 0 {
			return web.Invalid("events", "Select at least one valid webhook event.")
		}
		values["events"] = strings.Join(events, ",")
	}
	if isActive, present := form.IsActive.Get(); present {
		values["is_active"] = isActive
	}

	if len(values) > 0 {
		if err := model.Update(r, &webhook, values); err != nil {
			return web.Fail(err)
		}
	}

	if r.WantsJSON() || strings.HasPrefix(r.URL.Path, "/api/") {
		return web.JSON(map[string]any{
			"data": toWebhookView(webhook),
		})
	}

	inertia.Flash(r, "toast", "Webhook updated.")
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	webhook, err := model.FromRoute[models.Webhook](r, "webhook")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageWebhook(&webhook)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &webhook); err != nil {
		return web.Fail(err)
	}

	if r.WantsJSON() || strings.HasPrefix(r.URL.Path, "/api/") {
		return web.NoContent()
	}

	inertia.Flash(r, "toast", "Webhook deleted.")
	return web.Back()
}
