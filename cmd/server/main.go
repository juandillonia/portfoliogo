// El servidor del portfolio: entrega el contenido y manda las lechuzas.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/juandillonia/portfoliogo/internal/config"
	"github.com/juandillonia/portfoliogo/internal/database"
	"github.com/juandillonia/portfoliogo/internal/letters"
	"github.com/juandillonia/portfoliogo/internal/mail"
	"github.com/juandillonia/portfoliogo/internal/portfolio"
	"github.com/juandillonia/portfoliogo/internal/web"
)

const shutdownTimeout = 10 * time.Second

func main() {
	if err := run(); err != nil {
		slog.Error("el servidor se detuvo", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(
		context.Background(), os.Interrupt, syscall.SIGTERM,
	)
	defer stop()

	settings, err := config.Load()
	if err != nil {
		return err
	}

	// 1. Base de datos: conectar, crear tablas y cargar el contenido.
	db, err := database.Connect(ctx, settings.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	content := portfolio.NewStore(db)
	if err := content.SyncFromFile(ctx); err != nil {
		return err
	}

	// 2. Correo: la oficina reparte las cartas en segundo plano.
	letterStore := letters.NewStore(db)
	office := letters.NewOffice(letterStore, mail.NewSender(settings.Mail))
	go office.Run(ctx)

	// 3. API.
	server := &http.Server{
		Addr: settings.ListenAddr,
		Handler: web.NewRouter(web.Dependencies{
			Portfolio:     content,
			Letters:       letterStore,
			Office:        office,
			CVDir:         settings.CVDir,
			AllowedOrigin: settings.AllowedOrigin,
			TrustProxy:    settings.TrustProxy,
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	return serve(ctx, server)
}

// serve atiende pedidos hasta que llega la señal de apagado.
func serve(ctx context.Context, server *http.Server) error {
	failed := make(chan error, 1)
	go func() {
		slog.Info("API lista", "dirección", server.Addr)
		failed <- server.ListenAndServe()
	}()

	select {
	case err := <-failed:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		slog.Info("apagando")
		timeout, cancel := context.WithTimeout(
			context.Background(), shutdownTimeout,
		)
		defer cancel()
		return server.Shutdown(timeout)
	}
}
