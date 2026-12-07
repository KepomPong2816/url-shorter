package mails_test

import (
	"context"
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.laravel.com/mail"

	"app/mails"
)

func TestMailtrapRequiresAPIToken(t *testing.T) {
	transport := &mails.Mailtrap{Token: ""}

	err := transport.Send(context.Background(), &mail.Email{
		From:    mail.Address{Email: "hello@demomailtrap.co", Name: "Shortify"},
		To:      []mail.Address{{Email: "user@example.com"}},
		Subject: "Verify your email address",
		Text:    "Verify",
	})
	if err == nil || !strings.Contains(err.Error(), "MAILTRAP_API_TOKEN is not set") {
		t.Fatalf("expected missing token error, got %v", err)
	}
}

func TestMailtrapRequiresSandboxIDWhenSandboxEnabled(t *testing.T) {
	transport := &mails.Mailtrap{
		Token:   "test-token",
		Sandbox: true,
	}

	err := transport.Send(context.Background(), &mail.Email{
		From:    mail.Address{Email: "hello@demomailtrap.co", Name: "Shortify"},
		To:      []mail.Address{{Email: "user@example.com"}},
		Subject: "Verify your email address",
		Text:    "Verify",
	})
	if err == nil || !strings.Contains(err.Error(), "MAILTRAP_SANDBOX_ID") {
		t.Fatalf("expected missing sandbox ID error, got %v", err)
	}
}

func TestMailtrapSendsPayloadViaAPI(t *testing.T) {
	var authHeader string
	var requestPath string
	var payload map[string]any

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader = r.Header.Get("Authorization")
		requestPath = r.URL.Path
		if err := json.UnmarshalRead(r.Body, &payload); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"success":true,"message_ids":["msg-123"]}`))
	}))
	defer server.Close()

	transport := &mails.Mailtrap{
		Token:   "secret-api-token",
		BaseURL: server.URL,
	}

	err := transport.Send(context.Background(), &mail.Email{
		From:    mail.Address{Email: "hello@demomailtrap.co", Name: "Shortify"},
		To:      []mail.Address{{Email: "user@example.com", Name: "User"}},
		Subject: "Verify your email address",
		Text:    "Plain body",
		HTML:    "<p>HTML body</p>",
		Tags:    map[string]string{"category": "Email Verification"},
	})
	if err != nil {
		t.Fatalf("expected send to succeed, got %v", err)
	}

	if authHeader != "Bearer secret-api-token" {
		t.Fatalf("unexpected Authorization header: %q", authHeader)
	}
	if requestPath != "/api/send" {
		t.Fatalf("unexpected request path: %q", requestPath)
	}
	if payload["subject"] != "Verify your email address" {
		t.Fatalf("unexpected subject: %v", payload["subject"])
	}
	if payload["category"] != "Email Verification" {
		t.Fatalf("unexpected category: %v", payload["category"])
	}
}

func TestMailtrapReturnsErrorOnAPIFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"errors":["Unauthorized"]}`))
	}))
	defer server.Close()

	transport := &mails.Mailtrap{
		Token:   "bad-token",
		BaseURL: server.URL,
	}

	err := transport.Send(context.Background(), &mail.Email{
		From:    mail.Address{Email: "hello@demomailtrap.co"},
		To:      []mail.Address{{Email: "user@example.com"}},
		Subject: "Verify your email address",
		Text:    "Verify",
	})
	if err == nil || !strings.Contains(err.Error(), "mailtrap: failed to send email") {
		t.Fatalf("expected wrapped API failure error, got %v", err)
	}
}

func TestMailtrapCategoryConfigOverridesEmailTag(t *testing.T) {
	var payload map[string]any

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.UnmarshalRead(r.Body, &payload); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"success":true,"message_ids":["msg-456"]}`))
	}))
	defer server.Close()

	transport := &mails.Mailtrap{
		Token:    "secret-api-token",
		BaseURL:  server.URL,
		Category: "custom_ops_category",
	}

	err := transport.Send(context.Background(), &mail.Email{
		From:    mail.Address{Email: "hello@demomailtrap.co"},
		To:      []mail.Address{{Email: "user@example.com"}},
		Subject: "Test Category",
		Text:    "Hello",
		Tags:    map[string]string{"category": "email_verification"},
	})
	if err != nil {
		t.Fatalf("expected send to succeed, got %v", err)
	}
	if payload["category"] != "custom_ops_category" {
		t.Fatalf("expected configured category to take precedence, got %v", payload["category"])
	}
}
