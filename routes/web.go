package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/handlers/bulklinks"
	"app/handlers/campaigns"
	"app/handlers/dashboard"
	"app/handlers/domains"
	"app/handlers/domainverifications"
	"app/handlers/linkexports"
	"app/handlers/linkmetadata"
	"app/handlers/linkqrcodes"
	"app/handlers/links"
	"app/handlers/linkstatus"
	"app/handlers/linktargets"
	"app/handlers/linkunlocks"
	"app/handlers/redirects"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/tags"
	"app/handlers/verification"
	"app/handlers/visitors"
	"app/handlers/webhooks"
	"app/handlers/webhooktests"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")
	route.Post("/shorten", welcome.Store).
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("guest-shorten")).
		Name("guest.links.store")
	route.Get("/qr/{code}", linkqrcodes.PublicShow).
		Where("code", routing.Matches(`[a-zA-Z0-9-]+`)).
		Middleware(middleware.ThrottlePerMinute(60).WithBucket("public-qr")).
		Name("guest.links.qr")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Name("login.store")
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store).
			Middleware(middleware.ThrottlePerMinute(5).WithBucket("register")).
			Name("register.store")
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/email/verify", verification.Notice).Name("verification.notice")
		route.Post("/email/verification-notification", verification.Resend).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend")).
			Name("verification.send")
		route.Get("/email/verify/{id}/{hash}", verification.Verify).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify")).
			Name("verification.verify")
	})

	route.Middleware(auth.Authenticate{}, auth.RequireVerifiedEmail{}).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Index).Name("dashboard")

		route.Get("/links", links.Index).Name("links.index")
		route.Post("/links", links.Store).Name("links.store")
		route.Get("/links/bulk", bulklinks.Create).Name("links.bulk")
		route.Post("/links/bulk", bulklinks.Store).
			Middleware(middleware.ThrottlePerMinute(10).WithBucket("bulk-import")).
			Name("links.bulk.store")
		route.Get("/links/bulk/template", bulklinks.Template).Name("links.bulk.template")
		route.Get("/links/{link}", links.Show).Where("link", routing.Number).Name("links.show")
		route.Patch("/links/{link}", links.Update).Where("link", routing.Number).Name("links.update")
		route.Delete("/links/{link}", links.Destroy).Where("link", routing.Number).Name("links.destroy")

		route.Get("/campaigns", campaigns.Index).Name("campaigns.index")
		route.Post("/campaigns", campaigns.Store).Name("campaigns.store")
		route.Patch("/campaigns/{campaign}", campaigns.Update).Where("campaign", routing.Number).Name("campaigns.update")
		route.Delete("/campaigns/{campaign}", campaigns.Destroy).Where("campaign", routing.Number).Name("campaigns.destroy")

		route.Post("/tags", tags.Store).Name("tags.store")
		route.Delete("/tags/{tag}", tags.Destroy).Where("tag", routing.Number).Name("tags.destroy")

		route.Patch("/links/{link}/status", linkstatus.Update).Where("link", routing.Number).Name("links.status.update")
		route.Get("/links/{link}/qr", linkqrcodes.Show).Where("link", routing.Number).Name("links.qr")
		route.Get("/links/{link}/export", linkexports.Show).
			Where("link", routing.Number).
			Middleware(middleware.ThrottlePerMinute(10).WithBucket("link-export")).
			Name("links.export")

		route.Post("/links/{link}/targets", linktargets.Store).
			Where("link", routing.Number).
			Name("links.targets.store")
		route.Patch("/links/{link}/targets/{target}", linktargets.Update).
			Where("link", routing.Number).
			Where("target", routing.Number).
			Name("links.targets.update")
		route.Delete("/links/{link}/targets/{target}", linktargets.Destroy).
			Where("link", routing.Number).
			Where("target", routing.Number).
			Name("links.targets.destroy")

		route.Post("/links/{link}/metadata", linkmetadata.Store).
			Where("link", routing.Number).
			Middleware(middleware.ThrottlePerMinute(15).WithBucket("link-metadata")).
			Name("links.metadata.store")

		route.Get("/settings/tokens", apitokens.Index).Name("tokens.index")
		route.Post("/settings/tokens", apitokens.Store).Name("tokens.store")
		route.Delete("/settings/tokens/{token}", apitokens.Destroy).Where("token", routing.Number).Name("tokens.destroy")

		route.Get("/settings/domains", domains.Index).Name("domains.index")
		route.Post("/settings/domains", domains.Store).Name("domains.store")
		route.Post("/settings/domains/{domain}/verify", domainverifications.Store).
			Where("domain", routing.Number).
			Middleware(middleware.ThrottlePerMinute(15).WithBucket("domain-verify")).
			Name("domains.verify")
		route.Delete("/settings/domains/{domain}", domains.Destroy).
			Where("domain", routing.Number).
			Name("domains.destroy")

		route.Get("/settings/webhooks", webhooks.Index).Name("webhooks.index")
		route.Post("/settings/webhooks", webhooks.Store).Name("webhooks.store")
		route.Patch("/settings/webhooks/{webhook}", webhooks.Update).
			Where("webhook", routing.Number).
			Name("webhooks.update")
		route.Delete("/settings/webhooks/{webhook}", webhooks.Destroy).
			Where("webhook", routing.Number).
			Name("webhooks.destroy")
		route.Post("/settings/webhooks/{webhook}/test", webhooktests.Store).
			Where("webhook", routing.Number).
			Middleware(middleware.ThrottlePerMinute(15).WithBucket("webhook-test")).
			Name("webhooks.test")

		route.Get("/visitors", visitors.Index).Name("visitors.index")
	})

	route.Get("/unlock/{code}", linkunlocks.Create).
		Where("code", routing.Matches(`[a-zA-Z0-9-]+`)).
		Name("links.unlock")
	route.Post("/unlock/{code}", linkunlocks.Store).
		Where("code", routing.Matches(`[a-zA-Z0-9-]+`)).
		Middleware(middleware.ThrottlePerMinute(10).WithBucket("unlock-link")).
		Name("links.unlock.store")

	route.Get("/{code}", redirects.Show).
		Where("code", routing.Matches(`[a-zA-Z0-9-]+`)).
		Name("links.redirect")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
