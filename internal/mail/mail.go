// Package mail convierte las cartas del sitio en correos electrónicos.
package mail

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"html/template"
	netmail "net/mail"

	"github.com/resend/resend-go/v3"

	"github.com/juandillonia/portfoliogo/internal/config"
	"github.com/juandillonia/portfoliogo/internal/letters"
)

//go:embed letter.html
var letterHTML string

var letterTemplate = template.Must(
	template.New("carta").Parse(letterHTML),
)

// Sender envía las cartas con Resend.
type Sender struct {
	settings config.Mail
	client   *resend.Client
}

func NewSender(settings config.Mail) *Sender {
	return &Sender{
		settings: settings,
		client:   resend.NewClient(settings.APIKey),
	}
}

func (s *Sender) IsReady() bool {
	return s.settings.IsConfigured()
}

// Send manda la carta. Al responder el correo, la respuesta le llega
// directo a quien escribió.
func (s *Sender) Send(ctx context.Context, letter letters.Letter) error {
	email, err := s.compose(letter)
	if err != nil {
		return err
	}
	// Con la misma clave, Resend no manda dos veces la misma carta aunque
	// la API reintente.
	options := &resend.SendEmailOptions{
		IdempotencyKey: fmt.Sprintf(
			"lechuza-%d-%d", letter.ID, letter.CreatedAt.Unix(),
		),
	}
	_, err = s.client.Emails.SendWithOptions(ctx, email, options)
	return err
}

func (s *Sender) compose(
	letter letters.Letter,
) (*resend.SendEmailRequest, error) {
	var html bytes.Buffer
	if err := letterTemplate.Execute(&html, letter); err != nil {
		return nil, fmt.Errorf("armar el correo: %w", err)
	}
	// MAIL_FROM puede ser solo la dirección o traer también un nombre.
	from, err := netmail.ParseAddress(s.settings.From)
	if err != nil {
		return nil, fmt.Errorf("MAIL_FROM no es una dirección: %w", err)
	}
	return &resend.SendEmailRequest{
		From:    fmt.Sprintf("Lechuzas <%s>", from.Address),
		To:      []string{s.settings.To},
		ReplyTo: letter.Email,
		Subject: "🦉 Una lechuza de " + letter.Name,
		Html:    html.String(),
		Text: fmt.Sprintf(
			"%s\n\n%s\n%s\n", letter.Message, letter.Name, letter.Email,
		),
	}, nil
}
