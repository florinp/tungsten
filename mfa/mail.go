package mfa

import (
	"context"
	"html"

	"go.laravel.com/mail"
)

// CodeMail is the email with a sign-in code.
type CodeMail struct {
	// Code is the six-digit code.
	Code string
	// Subject and the other texts are in the locale of the request that
	// sent the code.
	Subject, Intro, Expires, Ignore string
}

// Build returns the email.
func (m CodeMail) Build(context.Context) mail.Message {
	body := "<p>" + html.EscapeString(m.Intro) + "</p>" +
		`<p style="font-size:24px;font-weight:600;letter-spacing:4px">` + html.EscapeString(m.Code) + "</p>" +
		"<p>" + html.EscapeString(m.Expires) + "</p>" +
		"<p>" + html.EscapeString(m.Ignore) + "</p>"
	text := m.Intro + "\n\n" + m.Code + "\n\n" + m.Expires + "\n\n" + m.Ignore + "\n"

	return mail.Message{Subject: m.Subject, HTML: body, Text: text}
}
