package actions

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"sync"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

type DNSResolver interface {
	LookupCNAME(ctx context.Context, host string) (string, error)
	LookupTXT(ctx context.Context, name string) ([]string, error)
}

type netDNSResolver struct{}

func (netDNSResolver) LookupCNAME(ctx context.Context, host string) (string, error) {
	return net.DefaultResolver.LookupCNAME(ctx, host)
}

func (netDNSResolver) LookupTXT(ctx context.Context, name string) ([]string, error) {
	return net.DefaultResolver.LookupTXT(ctx, name)
}

var (
	dnsResolverMu     sync.RWMutex
	activeDNSResolver DNSResolver = netDNSResolver{}

	domainHostRe = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)+$`)

	ErrInvalidCustomDomain = errors.New("Selected custom domain does not exist or is not verified.")
)

func SetDNSResolver(resolver DNSResolver) func() {
	dnsResolverMu.Lock()
	previous := activeDNSResolver
	if resolver == nil {
		activeDNSResolver = netDNSResolver{}
	} else {
		activeDNSResolver = resolver
	}
	dnsResolverMu.Unlock()

	return func() {
		dnsResolverMu.Lock()
		activeDNSResolver = previous
		dnsResolverMu.Unlock()
	}
}

func currentDNSResolver() DNSResolver {
	dnsResolverMu.RLock()
	defer dnsResolverMu.RUnlock()
	return activeDNSResolver
}

func CNAMEVerificationTarget(ctx context.Context) string {
	if svc := services.From(ctx); svc != nil && strings.TrimSpace(svc.CustomDomainCNAMETarget) != "" {
		return NormalizeDomainHost(svc.CustomDomainCNAMETarget)
	}

	if cfg := config.From(ctx); cfg != nil {
		if appHost := NormalizeDomainHost(cfg.App.URL); appHost != "" {
			return appHost
		}
	}

	return "shortify.local"
}

func NormalizeDomainHost(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}

	if strings.Contains(trimmed, "://") {
		if parsed, err := url.Parse(trimmed); err == nil && parsed.Host != "" {
			trimmed = parsed.Host
		}
	}

	if idx := strings.IndexAny(trimmed, "/?#"); idx >= 0 {
		trimmed = trimmed[:idx]
	}

	if host, _, err := net.SplitHostPort(trimmed); err == nil {
		trimmed = host
	} else if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
		trimmed = strings.TrimSuffix(strings.TrimPrefix(trimmed, "["), "]")
	} else if strings.Count(trimmed, ":") == 1 {
		if colon := strings.LastIndex(trimmed, ":"); colon > 0 {
			trimmed = trimmed[:colon]
		}
	}

	trimmed = strings.ToLower(strings.TrimSpace(trimmed))
	return strings.TrimSuffix(trimmed, ".")
}

func ValidateCustomDomainHostname(ctx context.Context, raw string) (string, error) {
	host := NormalizeDomainHost(raw)
	if host == "" || len(host) > 253 {
		return "", errors.New("Please enter a valid domain name (for example go.mybrand.com).")
	}

	if _, err := netip.ParseAddr(host); err == nil {
		return "", errors.New("IP addresses cannot be used as custom domains.")
	}

	if !domainHostRe.MatchString(host) {
		return "", errors.New("Custom domain must be a valid fully qualified domain name.")
	}

	for _, suffix := range []string{".localhost", ".local", ".internal", ".home.arpa"} {
		if strings.HasSuffix(host, suffix) || host == strings.TrimPrefix(suffix, ".") {
			return "", errors.New("Local or internal domains cannot be registered.")
		}
	}

	if cfg := config.From(ctx); cfg != nil {
		if appHost := NormalizeDomainHost(cfg.App.URL); appHost != "" && host == appHost {
			return "", errors.New("You cannot register the shortener's own primary domain.")
		}
	}

	return host, nil
}

func GenerateDomainVerificationToken() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate domain verification token: %w", err)
	}
	return "shortify-verify=" + hex.EncodeToString(buf), nil
}

func CreateCustomDomain(ctx context.Context, userID int64, rawDomain string) (models.CustomDomain, error) {
	host, err := ValidateCustomDomainHostname(ctx, rawDomain)
	if err != nil {
		return models.CustomDomain{}, err
	}

	token, err := GenerateDomainVerificationToken()
	if err != nil {
		return models.CustomDomain{}, err
	}

	domain := models.CustomDomain{
		UserID:            userID,
		Domain:            host,
		VerificationToken: token,
		Status:            models.DomainStatusPending,
		IsActive:          true,
	}

	if err := model.Create(ctx, &domain); err != nil {
		return models.CustomDomain{}, err
	}

	return domain, nil
}

func VerifyCustomDomain(ctx context.Context, domain *models.CustomDomain) (bool, error) {
	now := date.Now(ctx)
	resolver := currentDNSResolver()
	txtHost := "_shortify." + domain.Domain

	txtMatched := false
	if txtRecords, txtErr := resolver.LookupTXT(ctx, txtHost); txtErr == nil {
		for _, rec := range txtRecords {
			if strings.TrimSpace(rec) == domain.VerificationToken {
				txtMatched = true
				break
			}
		}
	}

	verified := false
	err := db.Transaction(ctx, func(txCtx context.Context) error {
		values := db.Values{
			"last_checked_at": now,
		}

		if txtMatched {
			conflict, checkErr := db.Table("custom_domains").
				WhereEq("domain", domain.Domain).
				WhereEq("status", models.DomainStatusVerified).
				WhereNe("id", domain.ID).
				Exists(txCtx)
			if checkErr != nil {
				return checkErr
			}

			if conflict {
				msg := "This custom domain is already verified by another account."
				values["status"] = models.DomainStatusFailed
				values["last_error"] = TruncateRunes(msg, 255)
				return model.Update(txCtx, domain, values)
			}

			if _, delErr := db.Table("custom_domains").
				WhereEq("domain", domain.Domain).
				WhereNe("id", domain.ID).
				WhereNe("status", models.DomainStatusVerified).
				Delete(txCtx); delErr != nil {
				return delErr
			}

			verified = true
			values["status"] = models.DomainStatusVerified
			values["verified_at"] = now
			values["last_error"] = nil
			return model.Update(txCtx, domain, values)
		}

		msg := fmt.Sprintf("Expected TXT verification record on %s (%s).", txtHost, domain.VerificationToken)
		values["status"] = models.DomainStatusFailed
		values["last_error"] = TruncateRunes(msg, 255)
		return model.Update(txCtx, domain, values)
	})
	if err != nil {
		return false, err
	}

	InvalidateLinksForCustomDomain(ctx, domain.ID)

	return verified, nil
}

func VerifyUserCustomDomainID(ctx context.Context, userID int64, domainID *int64) (*int64, error) {
	if domainID == nil {
		return nil, nil
	}

	domain, err := model.Query[models.CustomDomain]().
		WhereEq("id", *domainID).
		WhereEq("user_id", userID).
		WhereEq("status", models.DomainStatusVerified).
		WhereEq("is_active", true).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, ErrInvalidCustomDomain
		}
		return nil, err
	}

	return &domain.ID, nil
}

// SlugsForCustomDomain returns all link slugs currently bound to domainID.
func SlugsForCustomDomain(ctx context.Context, domainID int64) []string {
	type slugRow struct {
		Slug string `db:"slug"`
	}

	rows, err := db.Table("links").
		WhereEq("custom_domain_id", domainID).
		Select("slug").
		Get[slugRow](ctx)
	if err != nil || len(rows) == 0 {
		return nil
	}

	slugs := make([]string, len(rows))
	for i, row := range rows {
		slugs[i] = row.Slug
	}
	return slugs
}

func InvalidateLinksForCustomDomain(ctx context.Context, domainID int64) {
	if slugs := SlugsForCustomDomain(ctx, domainID); len(slugs) > 0 {
		InvalidateLinkCache(ctx, slugs...)
	}
}
