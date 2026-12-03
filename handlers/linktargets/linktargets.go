package linktargets

import (
	"net/http"
	"strings"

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

type StoreTarget struct {
	RuleType   string  `json:"rule_type" transform:"lowercase"`
	MatchValue *string `json:"match_value" transform:"lowercase"`
	Label      string  `json:"label"`
	TargetURL  string  `json:"target_url"`
	Weight     int     `json:"weight"`
	Priority   int     `json:"priority"`
	IsActive   *bool   `json:"is_active"`
}

func (f *StoreTarget) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.RuleType, rule.Required, rule.In(models.RuleTypeDevice, models.RuleTypeSplit)).Label("rule type"),
		rule.Field(&f.MatchValue, rule.In(
			models.MatchIOS,
			models.MatchAndroid,
			models.MatchDesktop,
			models.MatchMobile,
			models.MatchTablet,
		)).Label("device target"),
		rule.Field(&f.Label, rule.Required, rule.Max(100)).Label("label"),
		rule.Field(&f.TargetURL, rule.Bail, rule.Required, rule.Max(2048), rule.URL, rules.SafeURL{}).Label("target URL"),
		rule.Field(&f.Weight, rule.Min(0), rule.Max(1000)).Label("weight"),
		rule.Field(&f.Priority, rule.Min(0), rule.Max(1000)).Label("priority"),
	)
}

type PatchTarget struct {
	MatchValue validation.Sometimes[*string] `json:"match_value" transform:"lowercase"`
	Label      validation.Sometimes[string]  `json:"label"`
	TargetURL  validation.Sometimes[string]  `json:"target_url"`
	Weight     validation.Sometimes[int]     `json:"weight"`
	Priority   validation.Sometimes[int]     `json:"priority"`
	IsActive   validation.Sometimes[bool]    `json:"is_active"`
}

func (f *PatchTarget) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MatchValue, rule.In(
			models.MatchIOS,
			models.MatchAndroid,
			models.MatchDesktop,
			models.MatchMobile,
			models.MatchTablet,
		)).Label("device target"),
		rule.Field(&f.Label, rule.Required, rule.Max(100)).Label("label"),
		rule.Field(&f.TargetURL, rule.Bail, rule.Required, rule.Max(2048), rule.URL, rules.SafeURL{}).Label("target URL"),
		rule.Field(&f.Weight, rule.Min(1), rule.Max(1000)).Label("weight"),
		rule.Field(&f.Priority, rule.Min(0), rule.Max(1000)).Label("priority"),
	)
}

func Index(r *web.Request) *web.Response {
	link, err := model.FromRoute[models.Link](r, "link")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewLink(&link)); err != nil {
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

	return web.JSON(map[string]any{
		"data": targets,
	})
}

func Store(r *web.Request) *web.Response {
	link, err := model.FromRoute[models.Link](r, "link")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateLink(&link)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreTarget]()
	if err != nil {
		return web.Fail(err)
	}

	var matchValue *string
	if form.RuleType == models.RuleTypeDevice {
		if form.MatchValue == nil || strings.TrimSpace(*form.MatchValue) == "" {
			return web.Invalid("match_value", "Select a device or OS match condition.")
		}
		v := strings.ToLower(strings.TrimSpace(*form.MatchValue))
		matchValue = &v
	}

	weight := form.Weight
	if weight <= 0 {
		weight = 50
	}

	isActive := true
	if form.IsActive != nil {
		isActive = *form.IsActive
	}

	target := models.LinkTarget{
		LinkID:     link.ID,
		RuleType:   form.RuleType,
		MatchValue: matchValue,
		Label:      strings.TrimSpace(form.Label),
		TargetURL:  strings.TrimSpace(form.TargetURL),
		Weight:     weight,
		Priority:   form.Priority,
		IsActive:   isActive,
	}

	if err := model.Create(r, &target); err != nil {
		return web.Fail(err)
	}

	actions.InvalidateLinkCache(r, link.Slug)

	if r.ExpectsJSON() || strings.HasPrefix(r.URL.Path, "/api/") {
		return web.JSON(map[string]any{"data": target}).WithStatus(http.StatusCreated)
	}

	inertia.Flash(r, "toast", "Routing target added.")
	return web.Back()
}

func Update(r *web.Request) *web.Response {
	link, target, err := authorizeTarget(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[PatchTarget]()
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{}
	if mv, present := form.MatchValue.Get(); present && target.RuleType == models.RuleTypeDevice {
		if mv == nil || strings.TrimSpace(*mv) == "" {
			return web.Invalid("match_value", "Select a device or OS match condition.")
		}
		v := strings.ToLower(strings.TrimSpace(*mv))
		values["match_value"] = &v
	}
	if label, present := form.Label.Get(); present {
		values["label"] = strings.TrimSpace(label)
	}
	if targetURL, present := form.TargetURL.Get(); present {
		values["target_url"] = strings.TrimSpace(targetURL)
	}
	if weight, present := form.Weight.Get(); present {
		values["weight"] = weight
	}
	if priority, present := form.Priority.Get(); present {
		values["priority"] = priority
	}
	if isActive, present := form.IsActive.Get(); present {
		values["is_active"] = isActive
	}

	if len(values) > 0 {
		if err := model.Update(r, &target, values); err != nil {
			return web.Fail(err)
		}
		actions.InvalidateLinkCache(r, link.Slug)
	}

	if r.ExpectsJSON() || strings.HasPrefix(r.URL.Path, "/api/") {
		return web.JSON(map[string]any{"data": target})
	}

	inertia.Flash(r, "toast", "Routing target updated.")
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	link, target, err := authorizeTarget(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &target); err != nil {
		return web.Fail(err)
	}

	actions.InvalidateLinkCache(r, link.Slug)

	if r.ExpectsJSON() || strings.HasPrefix(r.URL.Path, "/api/") {
		return web.NoContent()
	}

	inertia.Flash(r, "toast", "Routing target removed.")
	return web.Back()
}

func authorizeTarget(r *web.Request) (models.Link, models.LinkTarget, error) {
	link, err := model.FromRoute[models.Link](r, "link")
	if err != nil {
		return models.Link{}, models.LinkTarget{}, err
	}

	if err := auth.Authorize(r, models.UpdateLink(&link)); err != nil {
		return models.Link{}, models.LinkTarget{}, err
	}

	target, err := model.FromRoute[models.LinkTarget](r, "target")
	if err != nil {
		return models.Link{}, models.LinkTarget{}, err
	}

	if target.LinkID != link.ID {
		return models.Link{}, models.LinkTarget{}, auth.DenyAsNotFound()
	}

	return link, target, nil
}
