package repository

import (
	"context"
	"github.com/google/uuid"
)

// Repository defines the base repository interface
type Repository interface {
	// GetByID retrieves an entity by ID
	GetByID(ctx context.Context, id uuid.UUID) (interface{}, error)

	// GetByIDs retrieves multiple entities by IDs (batch)
	GetByIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]interface{}, error)

	// Create inserts a new entity
	Create(ctx context.Context, entity interface{}) error

	// Update modifies an existing entity
	Update(ctx context.Context, entity interface{}) error

	// Delete removes an entity
	Delete(ctx context.Context, id uuid.UUID) error

	// List retrieves entities with pagination
	List(ctx context.Context, offset, limit int) ([]interface{}, int, error)
}

// TransactionManager handles database transactions
type TransactionManager interface {
	WithTx(ctx context.Context, fn func(ctx context.Context, tx interface{}) error) error
	WithReadOnlyTx(ctx context.Context, fn func(ctx context.Context, tx interface{}) error) error
}

// BatchRepository defines batch operations for bulk operations
type BatchRepository interface {
	// GetByIDs retrieves multiple entities by IDs efficiently
	GetByIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]interface{}, error)

	// CreateBatch inserts multiple entities
	CreateBatch(ctx context.Context, entities []interface{}) error

	// UpdateBatch updates multiple entities
	UpdateBatch(ctx context.Context, entities []interface{}) error

	// DeleteBatch deletes multiple entities
	DeleteBatch(ctx context.Context, ids []uuid.UUID) error
}

// ReadReplicaRepository extends Repository with read replica support
type ReadReplicaRepository interface {
	Repository
	// UseReadReplica forces the next query to use a read replica
	UseReadReplica()
	// UsePrimary forces the next query to use primary
	UsePrimary()
}