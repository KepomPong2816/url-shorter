package middleware

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type TrackVisit struct{}

func (TrackVisit) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)

	if !shouldTrackVisit(r, res) {
		return res
	}

	var userID *int64
	if user := models.CurrentUser(r); user != nil {
		id := user.ID
		userID = &id
	}

	input := actions.RecordVisitInput{
		UserID:        userID,
		Path:          r.URL.Path,
		IP:            r.IP(),
		HeaderCountry: firstNonEmptyHeader(r, "CF-IPCountry", "X-Vercel-IP-Country", "CloudFront-Viewer-Country", "X-Country-Code"),
		UserAgent:     r.Header.Get("User-Agent"),
		Referer:       r.Header.Get("Referer"),
		VisitedAt:     date.Now(r),
	}

	r.Background(func(ctx context.Context) error {
		return actions.RecordWebsiteVisit(ctx, input)
	})

	return res
}

func shouldTrackVisit(r *web.Request, res *web.Response) bool {
	if r.Method != http.MethodGet || res == nil || res.Status != http.StatusOK {
		return false
	}

	if r.Header.Get("X-Inertia-Partial-Data") != "" {
		return false
	}

	path := r.URL.Path
	switch path {
	case "/up", "/favicon.ico", "/robots.txt", "/visitors":
		return false
	}

	for _, prefix := range []string{"/qr/", "/email/", "/settings/", "/build/", "/assets/", "/storage/", "/api/"} {
		if strings.HasPrefix(path, prefix) {
			return false
		}
	}

	return true
}

func firstNonEmptyHeader(r *web.Request, keys ...string) string {
	for _, key := range keys {
		if val := strings.TrimSpace(r.Header.Get(key)); val != "" {
			return val
		}
	}
	return ""
}
