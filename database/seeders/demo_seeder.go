package seeders

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

func demo(ctx context.Context) error {
	if cfg := config.From(ctx); cfg != nil && cfg.App.Env == "production" {
		return errors.New("refusing to run demo seeder in production environment")
	}

	now := date.Now(ctx)

	user, err := model.Query[models.User]().WhereEq("email", "demo@shortify.test").First(ctx)
	if err != nil {
		if !db.IsNotFound(err) {
			return err
		}

		hashed, hashErr := hash.Make(ctx, "password")
		if hashErr != nil {
			return hashErr
		}

		verifiedAt := now
		user = models.User{
			Name:            "Demo Admin",
			Email:           "demo@shortify.test",
			EmailVerifiedAt: &verifiedAt,
			IsAdmin:         true,
			Password:        hashed,
		}
		if err := model.Create(ctx, &user); err != nil {
			return err
		}
	} else if !user.IsAdmin {
		if err := model.Update(ctx, &user, db.Values{"is_admin": true}); err != nil {
			return err
		}
	}

	campDesc := "Primary launch links and marketing assets"
	campaign, err := actions.FindOrCreateCampaign(ctx, user.ID, "Product Launch 2026", &campDesc, "indigo")
	if err != nil {
		return err
	}

	demoDomain, err := model.Query[models.CustomDomain]().WhereEq("domain", "go.demo-brand.test").First(ctx)
	if db.IsNotFound(err) {
		demoDomain = models.CustomDomain{
			UserID:            user.ID,
			Domain:            "go.demo-brand.test",
			VerificationToken: "shortify-verify=demo2026token",
			Status:            models.DomainStatusVerified,
			VerifiedAt:        &now,
			LastCheckedAt:     &now,
			IsActive:          true,
		}
		if err := model.Create(ctx, &demoDomain); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}

	title1 := "Product Launch Landing Page"
	title2 := "Spring Promo Campaign"
	title3 := "Developer Documentation"
	title4 := "Internal Brief (Protected)"
	title5 := "Flash Offer (Limited Quota)"
	expiresFuture := now.Add(14 * 24 * time.Hour)
	expiresPast := now.Add(-48 * time.Hour)
	maxQuota := int64(25)
	protectedHash, err := hash.Make(ctx, "secret123")
	if err != nil {
		return err
	}

	samples := []struct {
		slug        string
		url         string
		title       *string
		isCustom    bool
		isActive    bool
		campaignID  *int64
		domainID    *int64
		expiresAt   *time.Time
		maxClicks   *int64
		password    *string
		tags        []string
		clicksCount int
	}{
		{"launch-2026", "https://example.com/launch?utm_source=twitter&utm_medium=social&utm_campaign=launch", &title1, true, true, &campaign.ID, &demoDomain.ID, &expiresFuture, nil, nil, []string{"launch", "social"}, 48},
		{"spring-sale", "https://example.com/promo/spring", &title2, true, true, &campaign.ID, nil, &expiresFuture, nil, nil, []string{"promo", "social"}, 36},
		{"docs-guide", "https://go.laravel.com/docs", &title3, true, true, nil, nil, nil, nil, nil, []string{"launch"}, 24},
		{"team-brief", "https://example.com/internal/brief", &title4, true, true, nil, nil, nil, nil, &protectedHash, nil, 8},
		{"limited-flash", "https://example.com/flash-deal", &title5, true, true, &campaign.ID, nil, nil, &maxQuota, nil, []string{"promo"}, 5},
		{"paused-link", "https://example.com/paused", nil, true, false, nil, nil, nil, nil, nil, nil, 4},
		{"expired-deal", "https://example.com/old-deal", nil, true, true, nil, nil, &expiresPast, nil, nil, nil, 0},
	}

	devices := []struct {
		device  string
		browser string
		os      string
		source  string
		host    string
		code    string
		country string
		city    string
	}{
		{models.DeviceMobile, "Chrome", "Android", models.SourceSocial, "l.instagram.com", "ID", "Indonesia", "Jakarta"},
		{models.DeviceMobile, "Safari", "iOS", models.SourceSocial, "t.co", "SG", "Singapore", "Singapore"},
		{models.DeviceDesktop, "Chrome", "Windows", models.SourceSearch, "www.google.com", "ID", "Indonesia", "Surabaya"},
		{models.DeviceDesktop, "Safari", "macOS", models.SourceDirect, "", "US", "United States", "San Francisco"},
		{models.DeviceTablet, "Safari", "iOS", models.SourceReferral, "news.ycombinator.com", "JP", "Japan", "Tokyo"},
	}

	for _, s := range samples {
		existing, findErr := model.Query[models.Link]().WhereEq("slug", s.slug).First(ctx)
		if findErr == nil && existing.ID > 0 {
			continue
		}
		if findErr != nil && !db.IsNotFound(findErr) {
			return findErr
		}

		link := models.Link{
			UserID:         &user.ID,
			CampaignID:     s.campaignID,
			CustomDomainID: s.domainID,
			Slug:           s.slug,
			OriginalURL:    s.url,
			Title:          s.title,
			IsCustomAlias:  s.isCustom,
			IsActive:       s.isActive,
			PasswordHash:   s.password,
			ExpiresAt:      s.expiresAt,
			MaxClicks:      s.maxClicks,
			ClickCount:     int64(s.clicksCount),
		}
		if s.clicksCount > 0 {
			t := now.Add(-1 * time.Hour)
			link.LastClickedAt = &t
		}
		if err := model.Create(ctx, &link); err != nil {
			return err
		}

		if len(s.tags) > 0 {
			if err := actions.SyncLinkTagsByNames(ctx, user.ID, &link, s.tags); err != nil {
				return err
			}
		}

		if s.slug == "launch-2026" {
			iosMatch := models.MatchIOS
			androidMatch := models.MatchAndroid
			sampleTargets := []models.LinkTarget{
				{LinkID: link.ID, RuleType: models.RuleTypeDevice, MatchValue: &iosMatch, Label: "iOS App Store", TargetURL: "https://apps.apple.com/app/shortify-demo", Weight: 100, Priority: 1, IsActive: true},
				{LinkID: link.ID, RuleType: models.RuleTypeDevice, MatchValue: &androidMatch, Label: "Google Play", TargetURL: "https://play.google.com/store/apps/details?id=shortify.demo", Weight: 100, Priority: 2, IsActive: true},
				{LinkID: link.ID, RuleType: models.RuleTypeSplit, Label: "Hero Variant A", TargetURL: "https://example.com/launch?variant=a", Weight: 50, Priority: 1, IsActive: true},
				{LinkID: link.ID, RuleType: models.RuleTypeSplit, Label: "Hero Variant B", TargetURL: "https://example.com/launch?variant=b", Weight: 50, Priority: 2, IsActive: true},
			}
			for i := range sampleTargets {
				if err := model.Create(ctx, &sampleTargets[i]); err != nil {
					return err
				}
			}
		}

		for i := range s.clicksCount {
			d := devices[i%len(devices)]
			clickedAt := now.Add(-time.Duration((i*13)%700) * time.Hour)
			ipSum := sha256.Sum256([]byte(fmt.Sprintf("demo-visitor-%d", i%18)))

			var hostPtr *string
			if d.host != "" {
				h := d.host
				hostPtr = &h
			}

			src := d.source
			var utmSrc, utmMed, utmCamp *string
			if s.slug == "launch-2026" && i%3 == 0 {
				src = models.SourceUTM
				u1, u2, u3 := "twitter", "social", "launch"
				utmSrc, utmMed, utmCamp = &u1, &u2, &u3
			}

			cityCopy := d.city
			click := models.LinkClick{
				LinkID:        link.ID,
				ClickedAt:     clickedAt,
				CountryCode:   d.code,
				CountryName:   d.country,
				City:          &cityCopy,
				IPHash:        hex.EncodeToString(ipSum[:]),
				RefererHost:   hostPtr,
				TrafficSource: src,
				UTMSource:     utmSrc,
				UTMMedium:     utmMed,
				UTMCampaign:   utmCamp,
				DeviceType:    d.device,
				Browser:       d.browser,
				OS:            d.os,
				IsBot:         false,
			}
			if err := model.Create(ctx, &click); err != nil {
				return err
			}
		}
	}

	hookCount, err := db.Table("webhooks").WhereEq("user_id", user.ID).Count(ctx)
	if err != nil {
		return err
	}
	if hookCount == 0 {
		secret, secErr := actions.GenerateWebhookSecret()
		if secErr != nil {
			return secErr
		}
		sampleHook := models.Webhook{
			UserID:   user.ID,
			Name:     "Demo Analytics Webhook",
			URL:      "https://example.com/webhooks/shortify",
			Secret:   secret,
			Events:   models.WebhookEventLinkCreated + "," + models.WebhookEventLinkClicked + "," + models.WebhookEventLinkLimitReached,
			IsActive: false,
		}
		if err := model.Create(ctx, &sampleHook); err != nil {
			return err
		}
	}

	if _, err := actions.AggregateDailyStats(ctx, 30); err != nil {
		return err
	}

	return nil
}
