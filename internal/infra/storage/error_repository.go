package storage

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/limon4ik-black/device-registry-service/internal/domain"
)

type ParseErrorRepository struct {
	pool *pgxpool.Pool
}

func NewParseErrorRepository(pool *pgxpool.Pool) domain.ParseErrorRepository {
	return &ParseErrorRepository{pool: pool}
}

func (r *ParseErrorRepository) Save(ctx context.Context, e *domain.ParseError) error {
	if e.ID == "" {
		e.ID = uuid.NewString()
	}
	_, err := r.pool.Exec(ctx,
		`INSERT INTO parse_errors (id, filename, line, error_msg, created_at) VALUES ($1,$2,$3,$4,NOW())`,
		e.ID, e.FileName, e.Line, e.ErrorMsg,
	)
	return err
}
