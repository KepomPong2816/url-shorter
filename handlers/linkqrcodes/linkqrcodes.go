package linkqrcodes

import (
	"bytes"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type QRQuery struct {
	Format   string `json:"format"`
	Size     int    `json:"size"`
	Download string `json:"download"`
}

func Show(r *web.Request) *web.Response {
	link, err := model.FromRoute[models.Link](r, "link")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewLink(&link)); err != nil {
		return web.Fail(err)
	}

	if loadErr := model.Load(r, &link, "custom_domain"); loadErr != nil {
		slog.WarnContext(r, "failed to load custom domain for QR code", "link_id", link.ID, "error", loadErr)
	}
	shortURL := actions.BuildLinkView(r, link, true).ShortURL

	return renderQRResponse(r, link.Slug, shortURL, false)
}

func PublicShow(r *web.Request) *web.Response {
	code := strings.ToLower(strings.TrimSpace(r.PathValue("code")))
	if code == "" {
		return web.Abort(http.StatusNotFound)
	}

	link, err := actions.ResolveLinkForHost(r, actions.RequestHost(r), code)
	if err != nil {
		return web.Fail(err)
	}

	if !link.IsActive || (link.ExpiresAt != nil && !link.ExpiresAt.After(date.Now(r))) {
		return web.Abort(http.StatusNotFound)
	}

	limitReached, err := actions.IsLinkClickLimitReached(r, link)
	if err != nil {
		return web.Fail(err)
	}
	if limitReached {
		return web.Abort(http.StatusNotFound)
	}

	shortURL := strings.TrimRight(config.From(r).App.URL, "/") + "/" + link.Slug
	if link.CustomDomain != "" && link.CustomDomainVerified && link.CustomDomainActive {
		shortURL = "https://" + link.CustomDomain + "/" + link.Slug
	}

	return renderQRResponse(r, link.Slug, shortURL, true)
}

func renderQRResponse(r *web.Request, slug, shortURL string, isPublic bool) *web.Response {
	query, err := r.Query[QRQuery]()
	if err != nil {
		return web.Fail(err)
	}

	format := strings.ToLower(strings.TrimSpace(query.Format))
	if format != "png" {
		format = "svg"
	}

	size := actions.NormalizeQRSize(query.Size)
	download := query.Download == "1" || strings.EqualFold(query.Download, "true")
	cacheControl := "private, max-age=3600"
	if isPublic {
		cacheControl = "public, max-age=3600"
	}

	if format == "png" {
		pngBytes, err := actions.GenerateQRPNG(shortURL, size)
		if err != nil {
			return web.Fail(err)
		}

		if download {
			return web.Attachment(fmt.Sprintf("qr-%s-%d.png", slug, size), bytes.NewReader(pngBytes)).
				WithHeader("Content-Type", "image/png").
				WithHeader("Cache-Control", cacheControl)
		}

		return web.Stream(func(w io.Writer) error {
			_, err := w.Write(pngBytes)
			return err
		}).
			WithHeader("Content-Type", "image/png").
			WithHeader("Content-Length", strconv.Itoa(len(pngBytes))).
			WithHeader("Cache-Control", cacheControl)
	}

	svg, err := actions.GenerateQRSVG(shortURL, size)
	if err != nil {
		return web.Fail(err)
	}

	if download {
		return web.Attachment(fmt.Sprintf("qr-%s-%d.svg", slug, size), strings.NewReader(svg)).
			WithHeader("Content-Type", "image/svg+xml; charset=utf-8").
			WithHeader("Cache-Control", cacheControl)
	}

	return web.Text(svg).
		WithHeader("Content-Type", "image/svg+xml; charset=utf-8").
		WithHeader("Cache-Control", cacheControl)
}
