package letters

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	// Límites para que nadie use la lechuza para inundar el buzón.
	maxPerSenderPerHour = 5
	maxTotalPerDay      = 200
	// rateLock ordena los pedidos simultáneos al contar y guardar.
	rateLock = 731_2000

	maxAttempts = 8
)

// ErrTooMany indica que se superó el límite de cartas.
var ErrTooMany = errors.New("demasiadas cartas")

// Store guarda las cartas en PostgreSQL.
type Store struct {
	db *pgxpool.Pool
}

func NewStore(db *pgxpool.Pool) *Store {
	return &Store{db: db}
}

// Save guarda una carta nueva, salvo que se haya superado el límite.
func (s *Store) Save(
	ctx context.Context, letter Letter, senderHash string,
) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		_, err := tx.Exec(
			ctx, `SELECT pg_advisory_xact_lock($1)`, rateLock,
		)
		if err != nil {
			return err
		}

		var fromSender, total int
		err = tx.QueryRow(ctx, `
			SELECT
				count(*) FILTER (
					WHERE sender_hash = $1
					AND created_at > now() - interval '1 hour'
				),
				count(*)
			FROM letters
			WHERE created_at > now() - interval '1 day'`,
			senderHash).Scan(&fromSender, &total)
		if err != nil {
			return err
		}
		if fromSender >= maxPerSenderPerHour || total >= maxTotalPerDay {
			return ErrTooMany
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO letters
				(name, email, message, language, sender_hash)
			VALUES ($1, $2, $3, $4, $5)`,
			letter.Name, letter.Email, letter.Message, letter.Language,
			senderHash)
		return err
	})
}

// Pending devuelve las cartas que ya se pueden intentar enviar.
func (s *Store) Pending(ctx context.Context) ([]Letter, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, name, email, message, language, created_at, attempts
		FROM letters
		WHERE sent_at IS NULL
			AND next_attempt_at <= now()
			AND attempts < $1
		ORDER BY id
		LIMIT 20`, maxAttempts)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[Letter])
}

// Retry vuelve a poner en la fila las cartas que no se pudieron enviar.
func (s *Store) Retry(ctx context.Context) error {
	_, err := s.db.Exec(ctx, `
		UPDATE letters
		SET attempts = 0, next_attempt_at = now()
		WHERE sent_at IS NULL`)
	return err
}

func (s *Store) MarkSent(ctx context.Context, id int64) error {
	_, err := s.db.Exec(ctx, `
		UPDATE letters
		SET sent_at = now(), attempts = attempts + 1, last_error = ''
		WHERE id = $1`, id)
	return err
}

// MarkFailed anota el error y espera antes del próximo intento.
func (s *Store) MarkFailed(
	ctx context.Context, id int64, cause error, wait time.Duration,
) error {
	_, err := s.db.Exec(ctx, `
		UPDATE letters
		SET attempts = attempts + 1,
			last_error = $2,
			next_attempt_at = now() + make_interval(secs => $3)
		WHERE id = $1`, id, cause.Error(), wait.Seconds())
	return err
}
