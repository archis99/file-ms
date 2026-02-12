package repository

import (
	"context"

	"github.com/archis99/file-ms/internal/model"
	"github.com/jmoiron/sqlx"
)

type PostgresFileRepository struct {
	db *sqlx.DB
}

func NewPostgresFileRepository(db *sqlx.DB) *PostgresFileRepository {
	return &PostgresFileRepository{
		db: db,
	}
}

func (r *PostgresFileRepository) Save(
	ctx context.Context,
	file *model.File,
) error {

	query := `
		INSERT INTO files (
			id, filename, size, storage_key, created_at
		) VALUES (
			:id, :filename, :size, :storage_key, :created_at
		)
	`

	_, err := r.db.NamedExecContext(ctx, query, file)
	return err
}

func (r *PostgresFileRepository) GetByID(
	ctx context.Context,
	id string,
) (*model.File, error) {

	var file model.File

	query := `
		SELECT id, filename, size, storage_key, created_at
		FROM files
		WHERE id = $1
	`

	if err := r.db.GetContext(ctx, &file, query, id); err != nil {
		return nil, err
	}

	return &file, nil
}

func (r *PostgresFileRepository) DeleteByID(
	ctx context.Context,
	id string,
) error {

	_, err := r.db.ExecContext(
		ctx,
		`DELETE FROM files WHERE id = $1`,
		id,
	)

	return err
}
