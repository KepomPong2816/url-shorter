package mails

import "go.laravel.com/mail"

type VerifyEmail struct {
	Name    string
	URL     string
	Minutes int
}

func (m VerifyEmail) Build() mail.Message {
	return mail.Message{
		Subject: "Verify your email address",
		View:    "mails.verify-email",
		Data:    m,
		Tags: map[string]string{
			"category": "email_verification",
		},
	}
}
