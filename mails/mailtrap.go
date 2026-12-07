package mails

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	mailtrap "github.com/mailtrap/mailtrap-go"
	"go.laravel.com/mail"
)

// Mailtrap implements [mail.Transport] using the official Mailtrap Go SDK.
type Mailtrap struct {
	Token      string
	Sandbox    bool
	SandboxID  int64
	Category   string
	BaseURL    string
	HTTPClient *http.Client
}

func (t *Mailtrap) Send(ctx context.Context, email *mail.Email) error {
	if strings.TrimSpace(t.Token) == "" {
		return errors.New("mailtrap: MAILTRAP_API_TOKEN is not set")
	}
	if t.Sandbox && t.SandboxID <= 0 {
		return errors.New("mailtrap: MAILTRAP_SANDBOX_ID must be set when MAILTRAP_USE_SANDBOX is true")
	}

	opts := []mailtrap.Option{}
	if t.Sandbox {
		opts = append(opts, mailtrap.WithSandbox(true), mailtrap.WithSandboxID(t.SandboxID))
	}
	if t.BaseURL != "" {
		host := mailtrap.HostSend
		if t.Sandbox {
			host = mailtrap.HostSandbox
		}
		opts = append(opts, mailtrap.WithBaseURL(host, t.BaseURL))
	}
	httpClient := t.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}
	opts = append(opts, mailtrap.WithHTTPClient(httpClient))

	client, err := mailtrap.NewClient(t.Token, opts...)
	if err != nil {
		return fmt.Errorf("mailtrap: failed to create client: %w", err)
	}

	req := &mailtrap.SendRequest{
		From:     toMailtrapAddress(email.From),
		To:       toMailtrapAddresses(email.To),
		Cc:       toMailtrapAddresses(email.CC),
		Bcc:      toMailtrapAddresses(email.BCC),
		Subject:  email.Subject,
		Text:     email.Text,
		HTML:     email.HTML,
		Category: cmp.Or(t.Category, email.Tags["category"], email.MailableName),
		Headers:  email.Headers,
	}
	if len(email.ReplyTo) > 0 {
		replyTo := toMailtrapAddress(email.ReplyTo[0])
		req.ReplyTo = &replyTo
	}

	if _, _, err := client.Send(ctx, req); err != nil {
		return fmt.Errorf("mailtrap: failed to send email: %w", err)
	}

	return nil
}

func toMailtrapAddress(addr mail.Address) mailtrap.Address {
	return mailtrap.Address{
		Email: addr.Email,
		Name:  addr.Name,
	}
}

func toMailtrapAddresses(addrs []mail.Address) []mailtrap.Address {
	if len(addrs) == 0 {
		return nil
	}

	out := make([]mailtrap.Address, len(addrs))
	for i, addr := range addrs {
		out[i] = toMailtrapAddress(addr)
	}
	return out
}
