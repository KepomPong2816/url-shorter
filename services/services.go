package services

import (
	"context"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	AutoFetchMetadata       bool
	BlockPrivateIPs         bool
	BlockedDomains          []string
	CustomDomainCNAMETarget string
}

func New(env *config.Env, app *laravel.App) Services {
	rawBlocked := strings.Split(env.String("BLOCKED_URL_DOMAINS", ""), ",")
	blocked := make([]string, 0, len(rawBlocked))
	for _, entry := range rawBlocked {
		domain := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(entry)), ".")
		if domain != "" {
			blocked = append(blocked, domain)
		}
	}

	return Services{
		AutoFetchMetadata:       env.Bool("AUTO_FETCH_METADATA", true),
		BlockPrivateIPs:         env.Bool("BLOCK_PRIVATE_IPS", true),
		BlockedDomains:          blocked,
		CustomDomainCNAMETarget: strings.TrimSuffix(strings.ToLower(strings.TrimSpace(env.String("CUSTOM_DOMAIN_CNAME_TARGET", ""))), "."),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
