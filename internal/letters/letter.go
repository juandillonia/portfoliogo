// Package letters recibe las cartas de los visitantes y las hace llegar.
package letters

import (
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxName    = 120
	maxEmail   = 200
	minMessage = 10
	maxMessage = 4000
)

// ErrInvalid indica que a la carta le falta algo o está mal escrita.
var ErrInvalid = errors.New("carta inválida")

// Letter es un mensaje enviado desde el sitio.
type Letter struct {
	ID        int64
	Name      string
	Email     string
	Message   string
	Language  string
	CreatedAt time.Time
	Attempts  int
}

// New limpia los datos y rechaza las cartas incompletas.
func New(name, email, message, language string) (Letter, error) {
	letter := Letter{
		Name:     strings.Join(strings.Fields(name), " "),
		Email:    strings.TrimSpace(email),
		Message:  strings.TrimSpace(message),
		Language: language,
	}
	if language != "en" {
		letter.Language = "es"
	}

	address, err := mail.ParseAddress(letter.Email)
	hasValidEmail := err == nil &&
		address.Address == letter.Email &&
		isBetween(letter.Email, 3, maxEmail)

	if !hasValidEmail ||
		!isBetween(letter.Name, 1, maxName) ||
		!isBetween(letter.Message, minMessage, maxMessage) {
		return Letter{}, ErrInvalid
	}
	return letter, nil
}

func isBetween(text string, minimum, maximum int) bool {
	length := utf8.RuneCountInString(text)
	return length >= minimum && length <= maximum
}
