package experiment

import (
	"context"
	"database/sql"
	"errors"
	"time"

	apperror "com.bhukkad/platform-lib/error"
)

// Experiment represents an experiment configuration.
type Experiment struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	StartDate   string    `json:"start_date"`
	EndDate     string    `json:"end_date"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ExperimentRepository is the interface for experiment data access.
type ExperimentRepository interface {
	Create(ctx context.Context, e *Experiment) error
	GetByID(ctx context.Context, id int64) (*Experiment, error)
	List(ctx context.Context, offset, limit int) ([]*Experiment, error)
}

type experimentRepository struct {
	db *sql.DB
}

func NewExperimentRepository(db *sql.DB) ExperimentRepository {
	return &experimentRepository{db: db}
}

func (r *experimentRepository) Create(ctx context.Context, e *Experiment) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO experiments (name, description, status, start_date, end_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, now(), now())
		RETURNING id, created_at, updated_at
	`, e.Name, e.Description, e.Status, e.StartDate, e.EndDate).Scan(&e.ID, &e.CreatedAt, &e.UpdatedAt)
	return err
}

func (r *experimentRepository) GetByID(ctx context.Context, id int64) (*Experiment, error) {
	var e Experiment
	err := r.db.QueryRowContext(ctx, `
		SELECT id, name, description, status, start_date, end_date, created_at, updated_at
		FROM experiments
		WHERE id = $1
	`, id).Scan(&e.ID, &e.Name, &e.Description, &e.Status, &e.StartDate, &e.EndDate, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, apperror.NewResourceNotFoundException("experiment")
		}
		return nil, err
	}
	return &e, nil
}

func (r *experimentRepository) List(ctx context.Context, offset, limit int) ([]*Experiment, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, description, status, start_date, end_date, created_at, updated_at
		FROM experiments
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var experiments []*Experiment
	for rows.Next() {
		var e Experiment
		if err := rows.Scan(&e.ID, &e.Name, &e.Description, &e.Status, &e.StartDate, &e.EndDate, &e.CreatedAt, &e.UpdatedAt); err != nil {
			return nil, err
		}
		experiments = append(experiments, &e)
	}
	return experiments, nil
}

var errExperimentNotFound = errors.New("experiment not found")
