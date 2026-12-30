package portfolio

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed portfolio.json
var contentFile []byte

// Store lee y escribe el contenido en PostgreSQL.
type Store struct {
	db *pgxpool.Pool
}

func NewStore(db *pgxpool.Pool) *Store {
	return &Store{db: db}
}

// Load trae el contenido completo, en el orden en que se muestra.
func (s *Store) Load(ctx context.Context) (Portfolio, error) {
	var content Portfolio
	var err error

	content.Profile, err = queryOne[Profile](ctx, s.db, `
		SELECT name, role, location, summary, about, languages,
			availability, linkedin
		FROM profile`)
	if err != nil {
		return content, fmt.Errorf("leer perfil: %w", err)
	}
	content.Experiences, err = queryAll[Experience](ctx, s.db, `
		SELECT id, company, role, period, highlights, tags
		FROM experiences ORDER BY position`)
	if err != nil {
		return content, fmt.Errorf("leer experiencia: %w", err)
	}
	content.Projects, err = queryAll[Project](ctx, s.db, `
		SELECT id, name, kind, tagline, description, tags, url
		FROM projects ORDER BY position`)
	if err != nil {
		return content, fmt.Errorf("leer proyectos: %w", err)
	}
	content.Hobbies, err = queryAll[Hobby](ctx, s.db, `
		SELECT id, patronus, name, description
		FROM hobbies ORDER BY position`)
	if err != nil {
		return content, fmt.Errorf("leer hobbies: %w", err)
	}
	content.Education, err = queryAll[Education](ctx, s.db, `
		SELECT id, title, place, period
		FROM education ORDER BY position`)
	if err != nil {
		return content, fmt.Errorf("leer formación: %w", err)
	}
	content.Skills, err = queryAll[SkillGroup](ctx, s.db, `
		SELECT id, name, items
		FROM skills ORDER BY position`)
	if err != nil {
		return content, fmt.Errorf("leer habilidades: %w", err)
	}
	return content, nil
}

// SyncFromFile deja la base igual a portfolio.json. Corre al arrancar:
// para cambiar un texto alcanza con editar ese archivo y volver a desplegar.
func (s *Store) SyncFromFile(ctx context.Context) error {
	var content Portfolio
	if err := json.Unmarshal(contentFile, &content); err != nil {
		return fmt.Errorf("portfolio.json no es válido: %w", err)
	}
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		return replaceAll(ctx, tx, content)
	})
	if err != nil {
		return fmt.Errorf("cargar portfolio.json: %w", err)
	}
	return nil
}

// replaceAll borra y vuelve a escribir todo dentro de una transacción,
// así quien visita el sitio nunca ve el contenido a medias.
func replaceAll(ctx context.Context, tx pgx.Tx, content Portfolio) error {
	batch := &pgx.Batch{}
	for _, table := range []string{
		"profile", "experiences", "projects",
		"hobbies", "education", "skills",
	} {
		batch.Queue("DELETE FROM " + table)
	}

	p := content.Profile
	batch.Queue(`
		INSERT INTO profile
			(name, role, location, summary, about, languages,
			availability, linkedin)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		p.Name, p.Role, p.Location, p.Summary, p.About, p.Languages,
		p.Availability, p.LinkedIn)

	for i, e := range content.Experiences {
		batch.Queue(`
			INSERT INTO experiences
				(position, id, company, role, period, highlights, tags)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			i, e.ID, e.Company, e.Role, e.Period, e.Highlights, e.Tags)
	}
	for i, p := range content.Projects {
		batch.Queue(`
			INSERT INTO projects
				(position, id, name, kind, tagline, description, tags, url)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			i, p.ID, p.Name, p.Kind, p.Tagline, p.Description, p.Tags, p.URL)
	}
	for i, h := range content.Hobbies {
		batch.Queue(`
			INSERT INTO hobbies (position, id, patronus, name, description)
			VALUES ($1, $2, $3, $4, $5)`,
			i, h.ID, h.Patronus, h.Name, h.Description)
	}
	for i, e := range content.Education {
		batch.Queue(`
			INSERT INTO education (position, id, title, place, period)
			VALUES ($1, $2, $3, $4, $5)`,
			i, e.ID, e.Title, e.Place, e.Period)
	}
	for i, g := range content.Skills {
		batch.Queue(`
			INSERT INTO skills (position, id, name, items)
			VALUES ($1, $2, $3, $4)`,
			i, g.ID, g.Name, g.Items)
	}
	return tx.SendBatch(ctx, batch).Close()
}

func queryAll[T any](
	ctx context.Context, db *pgxpool.Pool, sql string,
) ([]T, error) {
	rows, err := db.Query(ctx, sql)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[T])
}

func queryOne[T any](
	ctx context.Context, db *pgxpool.Pool, sql string,
) (T, error) {
	rows, err := db.Query(ctx, sql)
	if err != nil {
		var empty T
		return empty, err
	}
	return pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[T])
}
