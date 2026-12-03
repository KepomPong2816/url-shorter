package actions

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"strings"

	"app/models"
)

type CachedLinkTarget struct {
	ID         int64  `json:"id"`
	RuleType   string `json:"rule_type"`
	MatchValue string `json:"match_value"`
	Label      string `json:"label"`
	TargetURL  string `json:"target_url"`
	Weight     int    `json:"weight"`
	Priority   int    `json:"priority"`
}

type ResolvedDestination struct {
	URL         string
	TargetID    *int64
	TargetLabel string
}

func ResolveRedirectDestination(link CachedLink, userAgent, visitorKey string) ResolvedDestination {
	if len(link.Targets) == 0 {
		return ResolvedDestination{
			URL:         link.OriginalURL,
			TargetLabel: "Default",
		}
	}

	deviceType, _, osName, _ := ParseUserAgent(userAgent)

	for _, target := range link.Targets {
		if target.RuleType != models.RuleTypeDevice {
			continue
		}
		if matchesDeviceTarget(target.MatchValue, deviceType, osName) {
			id := target.ID
			return ResolvedDestination{
				URL:         target.TargetURL,
				TargetID:    &id,
				TargetLabel: target.Label,
			}
		}
	}

	var splitTargets []CachedLinkTarget
	totalWeight := 0
	for _, target := range link.Targets {
		if target.RuleType == models.RuleTypeSplit && target.Weight > 0 {
			splitTargets = append(splitTargets, target)
			totalWeight += target.Weight
		}
	}

	if totalWeight > 0 && len(splitTargets) > 0 {
		sum := sha256.Sum256([]byte(fmt.Sprintf("%d:%s", link.ID, visitorKey)))
		bucket := int(binary.BigEndian.Uint64(sum[:8]) % uint64(totalWeight))

		cumulative := 0
		for _, target := range splitTargets {
			cumulative += target.Weight
			if bucket < cumulative {
				id := target.ID
				return ResolvedDestination{
					URL:         target.TargetURL,
					TargetID:    &id,
					TargetLabel: target.Label,
				}
			}
		}
	}

	return ResolvedDestination{
		URL:         link.OriginalURL,
		TargetLabel: "Default",
	}
}

func matchesDeviceTarget(matchValue, deviceType, osName string) bool {
	switch strings.ToLower(strings.TrimSpace(matchValue)) {
	case models.MatchIOS:
		return strings.EqualFold(osName, "iOS")
	case models.MatchAndroid:
		return strings.EqualFold(osName, "Android")
	case models.MatchDesktop:
		return deviceType == models.DeviceDesktop
	case models.MatchMobile:
		return deviceType == models.DeviceMobile
	case models.MatchTablet:
		return deviceType == models.DeviceTablet
	default:
		return false
	}
}
