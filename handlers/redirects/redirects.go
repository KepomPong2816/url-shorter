package redirects

import (
	"fmt"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
)

func Show(r *web.Request) *web.Response {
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

	if link.PasswordHash != "" {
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

		sessionKey := fmt.Sprintf("unlocked_links.%d", link.ID)
		unlockedDigest, ok := r.Session().Value[string](sessionKey)
		if !ok || unlockedDigest != link.PasswordDigest {
			return web.RedirectRoute("links.unlock", "code", link.Slug)
		}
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

	return web.Redirect(dest.URL).WithHeader("Cache-Control", "no-store, private")
}
