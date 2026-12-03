package linkmetadata

import (
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	link, err := model.FromRoute[models.Link](r, "link")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateLink(&link)); err != nil {
		return web.Fail(err)
	}

	title, err := actions.PopulateLinkMetadata(r, link.ID, true)
	if r.WantsJSON() || strings.HasPrefix(r.URL.Path, "/api/") {
		if err != nil {
			return web.JSON(map[string]any{
				"message": err.Error(),
				"fetched": false,
			}).WithStatus(http.StatusUnprocessableEntity)
		}

		return web.JSON(map[string]any{
			"data": map[string]any{
				"title":   title,
				"fetched": title != "",
			},
		})
	}

	if err != nil || title == "" {
		inertia.Flash(r, "toast", "Could not detect a page title from the destination URL.")
		return web.Back()
	}

	inertia.Flash(r, "toast", "Page title fetched from destination URL.")
	return web.Back()
}
