package web

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"path/filepath"

	"github.com/juandillonia/portfoliogo/internal/letters"
)

const maxLetterBytes = 32 << 10

func handleHealth(office LetterOffice) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"status": "ok",
			"mail":   office.Status(),
		})
	}
}

func handlePortfolio(store PortfolioLoader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		content, err := store.Load(r.Context())
		if err != nil {
			slog.Error("no se pudo leer el portfolio", "error", err)
			writeError(w, http.StatusInternalServerError, "error interno")
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=60")
		writeJSON(w, http.StatusOK, content)
	}
}

// handleCV descarga el CV en el idioma pedido.
func handleCV(dir string) http.HandlerFunc {
	files := map[string]string{"es": "cv-es.pdf", "en": "cv-en.pdf"}
	names := map[string]string{
		"es": "CV-Juan-Cruz-Dillon.pdf",
		"en": "Juan-Cruz-Dillon-Resume.pdf",
	}
	return func(w http.ResponseWriter, r *http.Request) {
		language := r.PathValue("language")
		file, exists := files[language]
		if !exists {
			writeError(w, http.StatusNotFound, "no existe ese CV")
			return
		}
		w.Header().Set(
			"Content-Disposition",
			`attachment; filename="`+names[language]+`"`,
		)
		http.ServeFile(w, r, filepath.Join(dir, file))
	}
}

type letterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Message  string `json:"message"`
	Language string `json:"language"`
	// Website es una trampa: está oculto y solo lo completan los robots.
	Website string `json:"website"`
}

func handleLetter(
	store LetterSaver, office LetterOffice, senders *senderHasher,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request letterRequest
		body := http.MaxBytesReader(w, r.Body, maxLetterBytes)
		if err := json.NewDecoder(body).Decode(&request); err != nil {
			writeError(w, http.StatusBadRequest, "no se entiende la carta")
			return
		}
		if request.Website != "" {
			// Al robot se le dice que salió todo bien y se lo ignora.
			w.WriteHeader(http.StatusAccepted)
			return
		}

		letter, err := letters.New(
			request.Name, request.Email, request.Message, request.Language,
		)
		if err != nil {
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}

		err = store.Save(r.Context(), letter, senders.hash(r))
		switch {
		case errors.Is(err, letters.ErrTooMany):
			writeError(w, http.StatusTooManyRequests, err.Error())
		case err != nil:
			slog.Error("no se pudo guardar la carta", "error", err)
			writeError(w, http.StatusInternalServerError, "error interno")
		default:
			office.Ring()
			w.WriteHeader(http.StatusAccepted)
		}
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.Warn("no se pudo responder", "error", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
