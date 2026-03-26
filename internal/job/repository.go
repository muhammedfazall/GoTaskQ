package job

import (
	"context"

	"github.com/jmoiron/sqlx"
)

type Repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, j *Job) error {
	query := `
		INSERT INTO jobs (type, payload, priority, max_retries, run_at)
		VALUES (:type, :payload, :priority, :max_retries, :run_at)
		RETURNING id, status, retries, created_at, updated_at`
	rows, err := r.db.NamedQueryContext(ctx, query, j)
	if err != nil {
		return err
	}
	defer rows.Close()
	if rows.Next() {
		return rows.StructScan(j)
	}
	return nil
}

func (r *Repository) GetByID(ctx context.Context, id string) (*Job, error) {
	var j Job
	err := r.db.GetContext(ctx, &j, `SELECT * FROM jobs WHERE id = $1`, id)
	if err != nil {
		return nil, err
	}
	return &j, nil
}

func (r *Repository) UpdateStatus(ctx context.Context, id string, status Status, lastError *string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE jobs SET status = $1, last_error = $2, updated_at = NOW()
		WHERE id = $3`,
		status, lastError, id,
	)
	return err
}