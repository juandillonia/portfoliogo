// Package web expone la API HTTP que usa el frontend.
package web

import (
	"context"
	"net/http"

	"github.com/juandillonia/portfoliogo/internal/letters"
	"github.com/juandillonia/portfoliogo/internal/portfolio"
)

// PortfolioLoader entrega el contenido del sitio.
type PortfolioLoader interface {
	Load(ctx context.Context) (portfolio.Portfolio, error)
}

// LetterSaver guarda una carta nueva.
type LetterSaver interface {
	Save(ctx context.Context, letter letters.Letter, senderHash string) error
}

// LetterOffice se entera de que hay cartas por repartir.
type LetterOffice interface {
	Ring()
	Status() string
}

// Dependencies es lo que la API necesita para funcionar.
type Dependencies struct {
	Portfolio     PortfolioLoader
	Letters       LetterSaver
	Office        LetterOffice
	CVDir         string
	AllowedOrigin string
	TrustProxy    bool
}

// NewRouter conecta cada dirección con su función.
func NewRouter(deps Dependencies) http.Handler {
	routes := http.NewServeMux()
	senders := newSenderHasher(deps.TrustProxy)

	routes.HandleFunc("GET /api/health", handleHealth(deps.Office))
	routes.HandleFunc("GET /api/portfolio", handlePortfolio(deps.Portfolio))
	routes.HandleFunc("GET /api/cv/{language}", handleCV(deps.CVDir))
	routes.HandleFunc(
		"POST /api/letters",
		handleLetter(deps.Letters, deps.Office, senders),
	)

	return recoverPanics(
		secureHeaders(allowOrigin(deps.AllowedOrigin, routes)),
	)
}
