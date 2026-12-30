package mail

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/juandillonia/portfoliogo/internal/config"
	"github.com/juandillonia/portfoliogo/internal/letters"
)

var testLetter = letters.Letter{
	ID:        7,
	Name:      "Hermione <b>",
	Email:     "hermione@example.com",
	Message:   "Me gustó mucho tu portfolio.",
	CreatedAt: time.Unix(1700000000, 0),
}

// newTestSender apunta el envío a un Resend de mentira.
func newTestSender(t *testing.T, handler http.HandlerFunc) *Sender {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	sender := NewSender(config.Mail{
		APIKey: "re_prueba",
		From:   "lechuzas@example.com",
		To:     "juan@example.com",
	})
	address, err := url.Parse(server.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	sender.client.BaseURL = address
	return sender
}

func TestSendDeliversLetter(t *testing.T) {
	var received map[string]any
	var headers http.Header
	sender := newTestSender(t, func(
		w http.ResponseWriter, r *http.Request,
	) {
		headers = r.Header
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"1"}`))
	})

	if err := sender.Send(context.Background(), testLetter); err != nil {
		t.Fatal(err)
	}
	if received["reply_to"] != testLetter.Email {
		t.Errorf("reply_to = %v", received["reply_to"])
	}
	if html := received["html"].(string); strings.Contains(html, "<b>") {
		t.Error("el nombre no se escapó en el HTML")
	}
	if key := headers.Get("Idempotency-Key"); key != "lechuza-7-1700000000" {
		t.Errorf("Idempotency-Key = %q", key)
	}
	if key := headers.Get("Authorization"); key != "Bearer re_prueba" {
		t.Errorf("Authorization = %q", key)
	}
}

// MAIL_FROM sirve con nombre o sin nombre.
func TestComposeAcceptsNamedSender(t *testing.T) {
	const want = "Lechuzas <lechuza@example.com>"
	for _, from := range []string{
		"lechuza@example.com",
		"Lechuza <lechuza@example.com>",
	} {
		sender := NewSender(config.Mail{APIKey: "x", From: from, To: "y"})
		email, err := sender.compose(testLetter)
		if err != nil {
			t.Fatal(err)
		}
		if email.From != want {
			t.Errorf("con %q, From = %q", from, email.From)
		}
	}
}

func TestSendReportsFailure(t *testing.T) {
	sender := newTestSender(t, func(
		w http.ResponseWriter, _ *http.Request,
	) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"message":"dominio sin verificar"}`))
	})
	if err := sender.Send(context.Background(), testLetter); err == nil {
		t.Fatal("se esperaba un error")
	}
}
