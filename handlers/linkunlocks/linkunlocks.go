package linkunlocks

import (
	"fmt"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
)

type UnlockLink struct {
	Password string `json:"password"`
}

func (f *UnlockLink) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password, rule.Required, rule.Max(72)).Label("password"),
	)
}

func Create(r *web.Request) *web.Response {
	link, err := actions.ResolveLinkForHost(r, actions.RequestHost(r), r.PathValue("code"))
	if err != nil {
		return web.Fail(err)
	}

	if !link.IsActive {
		return inertia.Render("Links/Inactive", inertia.Props{"slug": link.Slug}).WithStatus(http.StatusGone)
	}

	if link.ExpiresAt != nil && !link.ExpiresAt.After(date.Now(r)) {
		return web.Abort(http.StatusNotFound)
	}

	limitReached, err := actions.IsLinkClickLimitReached(r, link)
	if err != nil {
		return web.Fail(err)
	}
	if limitReached {
		return inertia.Render("Links/Inactive", inertia.Props{
			"slug":   link.Slug,
			"reason": "limit_reached",
		}).WithStatus(http.StatusGone)
	}

	if link.PasswordHash == "" {
		return web.RedirectRoute("links.redirect", "code", link.Slug)
	}

	return inertia.Render("Links/Unlock", inertia.Props{
		"slug":  link.Slug,
		"title": link.Title,
	})
}

func Store(r *web.Request) *web.Response {
	link, err := actions.ResolveLinkForHost(r, actions.RequestHost(r), r.PathValue("code"))
	if err != nil {
		return web.Fail(err)
	}

	if !link.IsActive {
		return inertia.Render("Links/Inactive", inertia.Props{"slug": link.Slug}).WithStatus(http.StatusGone)
	}

	if link.ExpiresAt != nil && !link.ExpiresAt.After(date.Now(r)) {
		return web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[UnlockLink]()
	if err != nil {
		return web.Fail(err)
	}

	if link.PasswordHash == "" {
		return inertia.Location(link.OriginalURL)
	}

	if !hash.Check(form.Password, link.PasswordHash) {
		return web.Invalid("password", "Incorrect link password.")
	}

	counted := link.MaxClicks != nil && *link.MaxClicks > 0
	if counted {
		reserved, err := actions.ReserveLinkClickSlot(r, link)
		if err != nil {
			return web.Fail(err)
		}
		if !reserved {
			return inertia.Render("Links/Inactive", inertia.Props{
				"slug":   link.Slug,
				"reason": "limit_reached",
			}).WithStatus(http.StatusGone)
		}
	}

	r.Session().Put(fmt.Sprintf("unlocked_links.%d", link.ID), link.PasswordDigest)

	ua := r.Header.Get("User-Agent")
	dest := actions.ResolveRedirectDestination(link, ua, r.IP()+"|"+ua)
	headerCountry, headerCity := actions.ExtractGeoHeaders(r)
	utmSource, utmMedium, utmCampaign := actions.ExtractUTMParams(r, dest.URL)
	_, _ = queue.Dispatch(r, jobs.RecordClick{
		LinkID:        link.ID,
		TargetID:      dest.TargetID,
		TargetLabel:   dest.TargetLabel,
		Counted:       counted,
		ClickedAt:     date.Now(r),
		IP:            r.IP(),
		HeaderCountry: headerCountry,
		HeaderCity:    headerCity,
		UserAgent:     ua,
		Referer:       r.Header.Get("Referer"),
		UTMSource:     utmSource,
		UTMMedium:     utmMedium,
		UTMCampaign:   utmCampaign,
	})

	return inertia.Location(dest.URL)
}
