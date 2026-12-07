package rules

import (
	"context"
	"encoding/binary"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"syscall"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/validation"

	"app/services"
)

var defaultBlockedDomains = []string{
	"malware.testing.google.test",
	"phishing.testing.google.test",
	"testsafebrowsing.appspot.com",
}

var (
	cgnatPrefix      = netip.MustParsePrefix("100.64.0.0/10")
	thisNetPrefix    = netip.MustParsePrefix("0.0.0.0/8")
	reservedPrefix   = netip.MustParsePrefix("240.0.0.0/4")
	testNet1Prefix   = netip.MustParsePrefix("192.0.2.0/24")
	testNet2Prefix   = netip.MustParsePrefix("198.51.100.0/24")
	testNet3Prefix   = netip.MustParsePrefix("203.0.113.0/24")
	benchmarkPrefix  = netip.MustParsePrefix("198.18.0.0/15")
	nat64WellKnown   = netip.MustParsePrefix("64:ff9b::/96")
	nat64Local       = netip.MustParsePrefix("64:ff9b:1::/48")
	ipv6DocPrefix    = netip.MustParsePrefix("2001:db8::/32")
	ipv6DiscardPrefx = netip.MustParsePrefix("100::/64")
	broadcastAddr    = netip.MustParseAddr("255.255.255.255")
)

type SafeURL struct{}

func (SafeURL) Validate(ctx context.Context, field validation.Field) error {
	raw := strings.TrimSpace(field.String())
	if raw == "" {
		return nil
	}

	if err := CheckURLSafety(ctx, raw); err != nil {
		return field.Fail(err.Error())
	}

	return nil
}

func CheckURLSafety(ctx context.Context, raw string) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return errors.New("The URL format is invalid.")
	}

	authorityPart := trimmed
	if idx := strings.IndexAny(authorityPart, "?#"); idx >= 0 {
		authorityPart = authorityPart[:idx]
	}
	for i := 0; i < len(authorityPart); i++ {
		b := authorityPart[i]
		if b < 0x20 || b == 0x7f || b == '\\' {
			return errors.New("The URL format is invalid.")
		}
	}

	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Host == "" || parsed.Hostname() == "" {
		return errors.New("The URL format is invalid.")
	}

	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return errors.New("The URL must use http or https.")
	}

	if parsed.User != nil {
		return errors.New("The destination URL cannot contain embedded credentials.")
	}

	host := strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))

	if cfg := safeConfig(ctx); cfg != nil {
		if appURL, err := url.Parse(cfg.App.URL); err == nil && appURL.Hostname() != "" {
			appHost := strings.ToLower(strings.TrimSuffix(appURL.Hostname(), "."))
			if host == appHost && effectivePort(parsed) == effectivePort(appURL) {
				return errors.New("The destination URL cannot point to the shortener's own domain.")
			}
		}
	}

	if safeHasVerifiedCustomDomain(ctx, host) {
		return errors.New("The destination URL cannot point to a registered custom shortener domain.")
	}

	svc := safeServices(ctx)

	if isBlockedDomain(host, defaultBlockedDomains) || (svc != nil && isBlockedDomain(host, svc.BlockedDomains)) {
		return errors.New("This destination domain is blocked for security reasons.")
	}

	blockPrivateIPs := svc == nil || svc.BlockPrivateIPs
	if blockPrivateIPs {
		if isBlockedLocalHostname(host) {
			return errors.New("Private, local, or reserved hostnames are not allowed.")
		}

		if addr, ok := parseIPLiteral(host); ok {
			if IsDisallowedAddr(addr) {
				return errors.New("Private, local, or reserved IP addresses are not allowed.")
			}
		} else if !strings.Contains(host, ".") {
			return errors.New("Private, local, or reserved hostnames are not allowed.")
		}
	}

	return nil
}

// NewSafeHTTPTransport blocks connections to private, local, or reserved IP addresses at dial time.
func NewSafeHTTPTransport(ctx context.Context) *http.Transport {
	svc := safeServices(ctx)
	blockPrivateIPs := svc == nil || svc.BlockPrivateIPs

	var base *http.Transport
	if t, ok := http.DefaultTransport.(*http.Transport); ok {
		base = t.Clone()
	} else {
		base = &http.Transport{}
	}

	dialer := &net.Dialer{
		Timeout:   4 * time.Second,
		KeepAlive: 30 * time.Second,
		Control: func(_, address string, _ syscall.RawConn) error {
			if !blockPrivateIPs {
				return nil
			}
			ap, err := netip.ParseAddrPort(address)
			if err != nil {
				return errors.New("invalid peer address")
			}
			if IsDisallowedAddr(ap.Addr()) {
				return errors.New("connection to private, local, or reserved IP addresses is not allowed")
			}
			return nil
		},
	}

	base.DialContext = dialer.DialContext
	return base
}

// SafeRedirectPolicy validates redirect targets against SSRF rules before following hops.
func SafeRedirectPolicy(ctx context.Context, maxRedirects int) func(*http.Request, []*http.Request) error {
	return func(req *http.Request, via []*http.Request) error {
		if maxRedirects <= 0 {
			return errors.New("redirects are not allowed")
		}
		if len(via) >= maxRedirects {
			return errors.New("stopped after too many redirects")
		}
		if err := CheckURLSafety(ctx, req.URL.String()); err != nil {
			return err
		}
		return nil
	}
}

func isBlockedDomain(host string, blocked []string) bool {
	for _, domain := range blocked {
		if domain == "" {
			continue
		}
		if host == domain || strings.HasSuffix(host, "."+domain) {
			return true
		}
	}
	return false
}

func isBlockedLocalHostname(host string) bool {
	switch host {
	case "localhost", "ip6-localhost", "ip6-loopback", "metadata.google.internal", "instance-data":
		return true
	}

	for _, suffix := range []string{".localhost", ".local", ".internal", ".home.arpa"} {
		if strings.HasSuffix(host, suffix) {
			return true
		}
	}

	return false
}

func parseIPLiteral(host string) (netip.Addr, bool) {
	if addr, err := netip.ParseAddr(host); err == nil {
		return addr.Unmap(), true
	}

	return parseLegacyIPv4Literal(host)
}

func parseLegacyIPv4Literal(host string) (netip.Addr, bool) {
	if host == "" {
		return netip.Addr{}, false
	}

	parts := strings.Split(host, ".")
	if len(parts) < 1 || len(parts) > 4 {
		return netip.Addr{}, false
	}

	vals := make([]uint64, len(parts))
	for i, part := range parts {
		if part == "" {
			return netip.Addr{}, false
		}
		v, err := strconv.ParseUint(part, 0, 32)
		if err != nil {
			return netip.Addr{}, false
		}
		vals[i] = v
	}

	var ip32 uint32
	switch len(vals) {
	case 1:
		ip32 = uint32(vals[0])
	case 2:
		if vals[0] > 0xff || vals[1] > 0xffffff {
			return netip.Addr{}, false
		}
		ip32 = uint32(vals[0]<<24 | vals[1])
	case 3:
		if vals[0] > 0xff || vals[1] > 0xff || vals[2] > 0xffff {
			return netip.Addr{}, false
		}
		ip32 = uint32(vals[0]<<24 | vals[1]<<16 | vals[2])
	case 4:
		for _, v := range vals {
			if v > 0xff {
				return netip.Addr{}, false
			}
		}
		ip32 = uint32(vals[0]<<24 | vals[1]<<16 | vals[2]<<8 | vals[3])
	}

	var raw [4]byte
	binary.BigEndian.PutUint32(raw[:], ip32)
	return netip.AddrFrom4(raw), true
}

func IsDisallowedAddr(addr netip.Addr) bool {
	addr = addr.Unmap()
	if addr.IsLoopback() ||
		addr.IsPrivate() ||
		addr.IsLinkLocalUnicast() ||
		addr.IsLinkLocalMulticast() ||
		addr.IsMulticast() ||
		addr.IsUnspecified() {
		return true
	}

	if addr.Is4() {
		if cgnatPrefix.Contains(addr) ||
			thisNetPrefix.Contains(addr) ||
			reservedPrefix.Contains(addr) ||
			testNet1Prefix.Contains(addr) ||
			testNet2Prefix.Contains(addr) ||
			testNet3Prefix.Contains(addr) ||
			benchmarkPrefix.Contains(addr) ||
			addr == broadcastAddr {
			return true
		}
		return false
	}

	if nat64WellKnown.Contains(addr) ||
		nat64Local.Contains(addr) ||
		ipv6DocPrefix.Contains(addr) ||
		ipv6DiscardPrefx.Contains(addr) {
		return true
	}

	return false
}

func effectivePort(u *url.URL) string {
	if p := u.Port(); p != "" {
		return p
	}
	switch strings.ToLower(u.Scheme) {
	case "http":
		return "80"
	case "https":
		return "443"
	default:
		return ""
	}
}

func safeHasVerifiedCustomDomain(ctx context.Context, host string) (matched bool) {
	if ctx == nil || host == "" {
		return false
	}
	defer func() {
		if recover() != nil {
			matched = false
		}
	}()

	exists, err := db.Table("custom_domains").
		WhereEq("domain", host).
		WhereEq("status", "verified").
		WhereEq("is_active", true).
		Exists(ctx)
	if err != nil {
		return false
	}
	return exists
}

func safeServices(ctx context.Context) (svc *services.Services) {
	if ctx == nil {
		return nil
	}
	defer func() {
		if recover() != nil {
			svc = nil
		}
	}()
	return services.From(ctx)
}

func safeConfig(ctx context.Context) (cfg *config.Config) {
	if ctx == nil {
		return nil
	}
	defer func() {
		if recover() != nil {
			cfg = nil
		}
	}()
	return config.From(ctx)
}
