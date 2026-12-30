// Package mail convierte las cartas del sitio en correos electrónicos.
package mail

import (
	"context"
	_ "embed"
	"fmt"
	"html/template"

	gomail "github.com/wneessen/go-mail"

	"github.com/juandillonia/portfoliogo/internal/config"
	"github.com/juandillonia/portfoliogo/internal/letters"
)

//go:embed letter.html
var letterHTML string

var letterTemplate = template.Must(
	template.New("carta").Parse(letterHTML),
)

// Sender envía las cartas por SMTP.
type Sender struct {
	settings config.Mail
}

func NewSender(settings config.Mail) *Sender {
	return &Sender{settings: settings}
}

func (s *Sender) IsReady() bool {
	return s.settings.IsConfigured()
}

// Send manda la carta. Al responder el correo, la respuesta le llega
// directo a quien escribió.
func (s *Sender) Send(ctx context.Context, letter letters.Letter) error {
	message, err := s.compose(letter)
	if err != nil {
		return err
	}
	client, err := s.connect()
	if err != nil {
		return err
	}
	return client.DialAndSendWithContext(ctx, message)
}

func (s *Sender) compose(letter letters.Letter) (*gomail.Msg, error) {
	message := gomail.NewMsg()
	if err := message.FromFormat("Lechuzas", s.settings.From); err != nil {
		return nil, fmt.Errorf("MAIL_FROM: %w", err)
	}
	if err := message.To(s.settings.To); err != nil {
		return nil, fmt.Errorf("MAIL_TO: %w", err)
	}
	if err := message.ReplyTo(letter.Email); err != nil {
		return nil, fmt.Errorf("mail del remitente: %w", err)
	}
	message.Subject("🦉 Una lechuza de " + letter.Name)
	message.SetDate()
	message.SetMessageID()

	message.SetBodyString(gomail.TypeTextPlain, fmt.Sprintf(
		"%s\n\n%s\n%s\n", letter.Message, letter.Name, letter.Email,
	))
	err := message.AddAlternativeHTMLTemplate(letterTemplate, letter)
	if err != nil {
		return nil, fmt.Errorf("armar el correo: %w", err)
	}
	return message, nil
}

func (s *Sender) connect() (*gomail.Client, error) {
	options := []gomail.Option{gomail.WithPort(s.settings.Port)}
	if s.settings.Port == 465 {
		options = append(options, gomail.WithSSL())
	} else {
		options = append(
			options, gomail.WithTLSPolicy(tlsPolicy(s.settings.Host)),
		)
	}
	if s.settings.User != "" {
		options = append(options,
			gomail.WithSMTPAuth(gomail.SMTPAuthAutoDiscover),
			gomail.WithUsername(s.settings.User),
			gomail.WithPassword(s.settings.Password),
		)
	}
	return gomail.NewClient(s.settings.Host, options...)
}

// tlsPolicy exige cifrado, salvo con un servidor de pruebas local.
func tlsPolicy(host string) gomail.TLSPolicy {
	if host == "localhost" || host == "127.0.0.1" {
		return gomail.TLSOpportunistic
	}
	return gomail.TLSMandatory
}
