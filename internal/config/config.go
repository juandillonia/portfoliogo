// Package config lee la configuración desde variables de entorno.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

// Config reúne todo lo que cambia entre desarrollo y producción.
type Config struct {
	ListenAddr    string
	DatabaseURL   string
	AllowedOrigin string
	TrustProxy    bool
	CVDir         string
	Mail          Mail
}

// Mail es la cuenta que envía las lechuzas y el buzón que las recibe.
type Mail struct {
	Host     string
	Port     int
	User     string
	Password string
	From     string
	To       string
}

// IsConfigured indica si hay datos suficientes para enviar correo.
func (m Mail) IsConfigured() bool {
	return m.Host != "" && m.From != "" && m.To != ""
}

// Load arma la configuración y avisa si falta algo obligatorio.
func Load() (Config, error) {
	port, err := strconv.Atoi(getEnv("SMTP_PORT", "587"))
	if err != nil {
		return Config{}, fmt.Errorf("SMTP_PORT no es un número: %w", err)
	}

	settings := Config{
		ListenAddr:    getEnv("LISTEN_ADDR", ":8080"),
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		AllowedOrigin: os.Getenv("ALLOWED_ORIGIN"),
		TrustProxy:    os.Getenv("TRUST_PROXY") == "true",
		CVDir:         getEnv("CV_DIR", "./cv"),
		Mail: Mail{
			Host:     os.Getenv("SMTP_HOST"),
			Port:     port,
			User:     os.Getenv("SMTP_USER"),
			Password: os.Getenv("SMTP_PASSWORD"),
			From:     os.Getenv("MAIL_FROM"),
			To:       os.Getenv("MAIL_TO"),
		},
	}
	if settings.DatabaseURL == "" {
		return Config{}, errors.New("falta DATABASE_URL")
	}
	return settings, nil
}

func getEnv(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
