package actions

import (
	"context"
	"html"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"

	"app/models"
	"app/rules"
)

var (
	htmlTitleRe    = regexp.MustCompile(`(?is)<title\b[^>]*>(.*?)</title>`)
	metaTagRe      = regexp.MustCompile(`(?is)<meta\b[^>]*>`)
	metaAttrDouble = regexp.MustCompile(`(?is)\b([a-zA-Z0-9_:-]+)\s*=\s*"([^"]*)"`)
	metaAttrSingle = regexp.MustCompile(`(?is)\b([a-zA-Z0-9_:-]+)\s*=\s*'([^']*)'`)
)

func ExtractHTMLTitle(rawHTML string) string {
	if rawHTML == "" {
		return ""
	}

	if matches := htmlTitleRe.FindStringSubmatch(rawHTML); len(matches) >= 2 {
		if title := normalizeExtractedTitle(matches[1]); title != "" {
			return title
		}
	}

	for _, tag := range metaTagRe.FindAllString(rawHTML, -1) {
		attrs := parseHTMLAttrs(tag)
		prop := strings.ToLower(strings.TrimSpace(attrs["property"]))
		name := strings.ToLower(strings.TrimSpace(attrs["name"]))
		if prop == "og:title" || name == "twitter:title" {
			if title := normalizeExtractedTitle(attrs["content"]); title != "" {
				return title
			}
		}
	}

	return ""
}

func FetchURLTitle(ctx context.Context, rawURL string) (string, error) {
	if err := rules.CheckURLSafety(ctx, rawURL); err != nil {
		return "", err
	}

	res, err := httpclient.Timeout(4*time.Second).
		Transport(rules.NewSafeHTTPTransport(ctx)).
		CheckRedirect(rules.SafeRedirectPolicy(ctx, 3)).
		Header("User-Agent", "ShortifyBot/1.0 (+metadata-fetcher)").
		Accept("text/html,application/xhtml+xml;q=0.9,*/*;q=0.1").
		Stream(ctx, http.MethodGet, rawURL)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return "", nil
	}

	if res.Request != nil && res.Request.URL != nil {
		if err := rules.CheckURLSafety(ctx, res.Request.URL.String()); err != nil {
			return "", err
		}
	}

	contentType := strings.ToLower(strings.TrimSpace(res.Header.Get("Content-Type")))
	if contentType != "" &&
		!strings.Contains(contentType, "text/html") &&
		!strings.Contains(contentType, "application/xhtml") {
		return "", nil
	}

	body, err := io.ReadAll(io.LimitReader(res.Body, 128*1024))
	if err != nil {
		return "", err
	}

	return ExtractHTMLTitle(string(body)), nil
}

func PopulateLinkMetadata(ctx context.Context, linkID int64, overwrite bool) (string, error) {
	link, err := model.Find[models.Link](ctx, linkID)
	if err != nil {
		if db.IsNotFound(err) {
			return "", nil
		}
		return "", err
	}

	if !overwrite && link.Title != nil && strings.TrimSpace(*link.Title) != "" {
		return *link.Title, nil
	}

	title, err := FetchURLTitle(ctx, link.OriginalURL)
	if err != nil || title == "" {
		return "", err
	}

	if err := model.Update(ctx, &link, db.Values{"title": title}); err != nil {
		return "", err
	}

	InvalidateLinkCache(ctx, link.Slug)

	return title, nil
}

func parseHTMLAttrs(tag string) map[string]string {
	attrs := make(map[string]string)
	for _, m := range metaAttrDouble.FindAllStringSubmatch(tag, -1) {
		attrs[strings.ToLower(m[1])] = m[2]
	}
	for _, m := range metaAttrSingle.FindAllStringSubmatch(tag, -1) {
		k := strings.ToLower(m[1])
		if _, exists := attrs[k]; !exists {
			attrs[k] = m[2]
		}
	}
	return attrs
}

func normalizeExtractedTitle(raw string) string {
	unescaped := html.UnescapeString(raw)
	collapsed := strings.TrimSpace(strings.Join(strings.Fields(unescaped), " "))
	if collapsed == "" {
		return ""
	}
	runes := []rune(collapsed)
	if len(runes) > 255 {
		return strings.TrimSpace(string(runes[:255]))
	}
	return collapsed
}
