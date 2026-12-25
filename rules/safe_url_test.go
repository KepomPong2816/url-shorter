package rules

import (
	"context"
	"net/http"
	"net/url"
	"testing"
)

func TestSafeHTTPTransportRejectsInternalTargets(t *testing.T) {
	tr := SafeHTTPTransport(context.Background())
	targets := []string{
		"127.0.0.1:2019",
		"localhost:80",
		"169.254.169.254:80",
		"[::1]:8081",
	}

	for _, addr := range targets {
		t.Run(addr, func(t *testing.T) {
			conn, err := tr.DialContext(context.Background(), "tcp", addr)
			if err == nil {
				_ = conn.Close()
				t.Fatalf("expected DialContext to reject %q", addr)
			}
		})
	}
}

func TestSafeRedirectPolicy(t *testing.T) {
	makeReq := func(raw string) *http.Request {
		u, err := url.Parse(raw)
		if err != nil {
			t.Fatalf("parse url %q: %v", raw, err)
		}
		return &http.Request{URL: u}
	}

	noRedirect := SafeRedirectPolicy(context.Background(), 0)
	if err := noRedirect(makeReq("https://example.com/ok"), []*http.Request{makeReq("https://example.com/start")}); err == nil {
		t.Fatal("expected maxRedirects=0 to reject redirect")
	}

	allowThree := SafeRedirectPolicy(context.Background(), 3)
	via := []*http.Request{makeReq("https://example.com/start")}

	for _, bad := range []string{
		"http://127.0.0.1:2019/config/",
		"http://169.254.169.254/latest/meta-data/",
		"http://localhost:3306/",
	} {
		if err := allowThree(makeReq(bad), via); err == nil {
			t.Fatalf("expected redirect policy to reject %q", bad)
		}
	}

	if err := allowThree(makeReq("https://example.com/ok"), via); err != nil {
		t.Fatalf("expected redirect policy to allow https://example.com/ok, got %v", err)
	}

	tooMany := []*http.Request{
		makeReq("https://example.com/1"),
		makeReq("https://example.com/2"),
		makeReq("https://example.com/3"),
		makeReq("https://example.com/4"),
	}
	if err := allowThree(makeReq("https://example.com/5"), tooMany); err == nil {
		t.Fatal("expected redirect policy to stop after 3 redirects")
	}
}
