package rules

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/validation"

	"app/services"
)

var defaultBlockedDomains = []string{
	"malware.testing.google.test",
	"phishing.testing.google.test",
	"testsafebrowsing.appspot.com",
}

var (
	cgnatPrefix    = netip.MustParsePrefix("100.64.0.0/10")
	thisNetPrefix  = netip.MustParsePrefix("0.0.0.0/8")
	reservedPrefix = netip.MustParsePrefix("240.0.0.0/4")
	broadcastAddr  = netip.MustParseAddr("255.255.255.255")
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

	if cfg := safeConfig(ctx); cfg != nil {
		appURL, err := url.Parse(cfg.App.URL)
		if err == nil && appURL.Hostname() != "" && strings.EqualFold(parsed.Hostname(), appURL.Hostname()) {
			if parsed.Port() == appURL.Port() {
				return errors.New("The destination URL cannot point to the shortener's own domain.")
			}
		}
	}

	host := strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))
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
			if isDisallowedAddr(addr) {
				return errors.New("Private, local, or reserved IP addresses are not allowed.")
			}
		} else if !strings.Contains(host, ".") {
			return errors.New("Private, local, or reserved hostnames are not allowed.")
		}
	}

	return nil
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

func isDisallowedAddr(addr netip.Addr) bool {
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
			addr == broadcastAddr {
			return true
		}
	}

	return false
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

// SafeHTTPTransport returns an http.Transport that pins DNS resolution to validated non-private IPs
// to prevent SSRF and DNS-rebinding attacks when BlockPrivateIPs is enabled.
func SafeHTTPTransport(ctx context.Context) *http.Transport {
	svc := safeServices(ctx)
	blockPrivate := svc == nil || svc.BlockPrivateIPs
	baseDialer := &net.Dialer{
		Timeout:   5 * time.Second,
		KeepAlive: 30 * time.Second,
	}

	return &http.Transport{
		Proxy:                 nil,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          10,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   5 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		DialContext: func(dialCtx context.Context, network, addr string) (net.Conn, error) {
			if !blockPrivate {
				return baseDialer.DialContext(dialCtx, network, addr)
			}

			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, errors.New("The URL format is invalid.")
			}

			cleanHost := strings.ToLower(strings.TrimSuffix(host, "."))
			if isBlockedLocalHostname(cleanHost) {
				return nil, errors.New("Private, local, or reserved hostnames are not allowed.")
			}

			if ip, ok := parseIPLiteral(cleanHost); ok {
				if isDisallowedAddr(ip) {
					return nil, errors.New("Private, local, or reserved IP addresses are not allowed.")
				}
				return baseDialer.DialContext(dialCtx, network, net.JoinHostPort(ip.String(), port))
			}

			ips, err := net.DefaultResolver.LookupIPAddr(dialCtx, cleanHost)
			if err != nil || len(ips) == 0 {
				return nil, errors.New("Unable to resolve destination hostname.")
			}

			validated := make([]netip.Addr, 0, len(ips))
			for _, ipAddr := range ips {
				a, ok := netip.AddrFromSlice(ipAddr.IP)
				if !ok {
					return nil, errors.New("Private, local, or reserved IP addresses are not allowed.")
				}
				a = a.Unmap()
				if isDisallowedAddr(a) {
					return nil, errors.New("Private, local, or reserved IP addresses are not allowed.")
				}
				validated = append(validated, a)
			}

			var lastErr error
			for _, a := range validated {
				conn, dialErr := baseDialer.DialContext(dialCtx, network, net.JoinHostPort(a.String(), port))
				if dialErr == nil {
					return conn, nil
				}
				lastErr = dialErr
			}
			return nil, lastErr
		},
	}
}

// SafeRedirectPolicy validates every HTTP redirect hop against CheckURLSafety and caps redirect count.
func SafeRedirectPolicy(ctx context.Context, maxRedirects int) func(req *http.Request, via []*http.Request) error {
	return func(req *http.Request, via []*http.Request) error {
		if maxRedirects <= 0 {
			return errors.New("Redirects are not allowed for this request.")
		}
		if len(via) > maxRedirects {
			return fmt.Errorf("stopped after %d redirects", maxRedirects)
		}
		if req == nil || req.URL == nil {
			return errors.New("The URL format is invalid.")
		}
		return CheckURLSafety(ctx, req.URL.String())
	}
}
