package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apilinks"
	"app/handlers/apilinkstats"
	"app/handlers/apitokens"
	"app/handlers/domains"
	"app/handlers/domainverifications"
	"app/handlers/linkmetadata"
	"app/handlers/linkqrcodes"
	"app/handlers/linktargets"
	"app/handlers/webhooks"
	"app/handlers/webhooktests"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Middleware(
		auth.Via(apitokens.User),
		middleware.ThrottlePerMinute(60).WithBucket("api-v1"),
	).Group(func(route *routing.Router) {
		route.Get("/me", apitokens.Me)

		route.Get("/links", apilinks.Index)
		route.Post("/links", apilinks.Store)
		route.Get("/links/{link}", apilinks.Show).Where("link", routing.Number)
		route.Patch("/links/{link}", apilinks.Update).Where("link", routing.Number)
		route.Delete("/links/{link}", apilinks.Destroy).Where("link", routing.Number)

		route.Get("/links/{link}/stats", apilinkstats.Show).Where("link", routing.Number)
		route.Get("/links/{link}/qr", linkqrcodes.Show).Where("link", routing.Number)
		route.Post("/links/{link}/metadata", linkmetadata.Store).
			Where("link", routing.Number).
			Middleware(middleware.ThrottlePerMinute(15).WithBucket("api-outbound"))

		route.Get("/links/{link}/targets", linktargets.Index).Where("link", routing.Number)
		route.Post("/links/{link}/targets", linktargets.Store).Where("link", routing.Number)
		route.Patch("/links/{link}/targets/{target}", linktargets.Update).
			Where("link", routing.Number).
			Where("target", routing.Number)
		route.Delete("/links/{link}/targets/{target}", linktargets.Destroy).
			Where("link", routing.Number).
			Where("target", routing.Number)

		route.Get("/domains", domains.Index)
		route.Post("/domains", domains.Store)
		route.Post("/domains/{domain}/verify", domainverifications.Store).
			Where("domain", routing.Number).
			Middleware(middleware.ThrottlePerMinute(15).WithBucket("api-outbound"))
		route.Delete("/domains/{domain}", domains.Destroy).Where("domain", routing.Number)

		route.Get("/webhooks", webhooks.Index)
		route.Post("/webhooks", webhooks.Store)
		route.Patch("/webhooks/{webhook}", webhooks.Update).Where("webhook", routing.Number)
		route.Delete("/webhooks/{webhook}", webhooks.Destroy).Where("webhook", routing.Number)
		route.Post("/webhooks/{webhook}/test", webhooktests.Store).
			Where("webhook", routing.Number).
			Middleware(middleware.ThrottlePerMinute(15).WithBucket("api-outbound"))
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
