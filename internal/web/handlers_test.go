package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/juandillonia/portfoliogo/internal/letters"
)

// fakePost reemplaza a la base y a la oficina de correo en las pruebas.
type fakePost struct {
	saved []letters.Letter
	rings int
	err   error
}

func (f *fakePost) Save(
	_ context.Context, letter letters.Letter, _ string,
) error {
	if f.err == nil {
		f.saved = append(f.saved, letter)
	}
	return f.err
}

func (f *fakePost) Ring() { f.rings++ }

func (f *fakePost) Status() string { return letters.MailWorking }

func postLetter(post *fakePost, body string) int {
	router := NewRouter(Dependencies{Letters: post, Office: post})
	request := httptest.NewRequest(
		http.MethodPost, "/api/letters", strings.NewReader(body),
	)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response.Code
}

const goodLetter = `{"name":"Luna","email":"luna@example.com",
	"message":"Hola, me gustó tu portfolio","language":"es"}`

func TestLetterIsSavedAndAnnounced(t *testing.T) {
	post := &fakePost{}
	if status := postLetter(post, goodLetter); status != http.StatusAccepted {
		t.Fatalf("estado = %d", status)
	}
	if len(post.saved) != 1 || post.rings != 1 {
		t.Errorf("guardadas = %d, avisos = %d", len(post.saved), post.rings)
	}
}

func TestRobotLetterIsIgnored(t *testing.T) {
	post := &fakePost{}
	body := strings.Replace(goodLetter, `{`, `{"website":"spam.com",`, 1)
	if status := postLetter(post, body); status != http.StatusAccepted {
		t.Fatalf("estado = %d", status)
	}
	if len(post.saved) != 0 {
		t.Error("la carta de un robot no debería guardarse")
	}
}

func TestLetterErrors(t *testing.T) {
	cases := map[string]struct {
		body   string
		err    error
		status int
	}{
		"json roto":     {`{`, nil, http.StatusBadRequest},
		"incompleta":    {`{"name":"Luna"}`, nil, 422},
		"límite pasado": {goodLetter, letters.ErrTooMany, 429},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			post := &fakePost{err: test.err}
			if got := postLetter(post, test.body); got != test.status {
				t.Errorf("estado = %d, se esperaba %d", got, test.status)
			}
		})
	}
}

func TestClientIPIgnoresForgedHops(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.RemoteAddr = "10.0.0.1:1234"
	request.Header.Set("X-Forwarded-For", "1.1.1.1, 200.3.4.5")

	if ip := newSenderHasher(true).clientIP(request); ip != "200.3.4.5" {
		t.Errorf("con proxy: %s", ip)
	}
	if ip := newSenderHasher(false).clientIP(request); ip != "10.0.0.1" {
		t.Errorf("sin proxy: %s", ip)
	}
}
