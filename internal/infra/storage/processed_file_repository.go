package storage

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/limon4ik-black/device-registry-service/internal/domain"
)

type ProcessedFileRepository struct {
	pool *pgxpool.Pool
}

func NewProcessedFileRepository(pool *pgxpool.Pool) domain.ProcessedFileRepository {
	return &ProcessedFileRepository{pool: pool}
}

func (r *ProcessedFileRepository) IsProcessed(ctx context.Context, filename string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM processed_files WHERE filename=$1)`, filename).Scan(&exists)
	return exists, err
}

func (r *ProcessedFileRepository) MarkProcessed(ctx context.Context, filename string) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO processed_files (filename) VALUES ($1)`, filename)
	return err
}
