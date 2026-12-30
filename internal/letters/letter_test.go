package letters

import (
	"errors"
	"strings"
	"testing"
)

func TestNewCleansTheLetter(t *testing.T) {
	letter, err := New("  Luna \n Rojas ", " luna@example.com ",
		"  Hola, me gustó tu portfolio.  ", "en")
	if err != nil {
		t.Fatalf("no debería fallar: %v", err)
	}
	if letter.Name != "Luna Rojas" {
		t.Errorf("nombre = %q", letter.Name)
	}
	if letter.Email != "luna@example.com" {
		t.Errorf("mail = %q", letter.Email)
	}
	if letter.Message != "Hola, me gustó tu portfolio." {
		t.Errorf("mensaje = %q", letter.Message)
	}
}

func TestNewRejectsInvalidLetters(t *testing.T) {
	const message = "Un mensaje suficientemente largo"
	cases := map[string][3]string{
		"sin nombre":      {" ", "a@b.com", message},
		"mail incompleto": {"Luna", "luna@", message},
		"mail con nombre": {"Luna", "Luna <a@b.com>", message},
		"cabecera extra":  {"Luna", "a@b.com\r\nBcc: c@d.com", message},
		"mensaje corto":   {"Luna", "a@b.com", "hola"},
		"mensaje larguísimo": {
			"Luna", "a@b.com", strings.Repeat("a", maxMessage+1),
		},
	}
	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := New(data[0], data[1], data[2], "es")
			if !errors.Is(err, ErrInvalid) {
				t.Errorf("se esperaba ErrInvalid, llegó %v", err)
			}
		})
	}
}
