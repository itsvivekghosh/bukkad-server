package gormx

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// BaseModel embeds common fields for all entities
type BaseModel struct {
	ID        uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	CreatedAt time.Time      `gorm:"autoCreateTime;not null;index" json:"created_at"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime;not null" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	Version   int            `gorm:"default:0" json:"version"` // Optimistic locking
}

// BigIntBaseModel embeds common fields for all entities using bigint ID
type BigIntBaseModel struct {
	ID        int64          `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedAt time.Time      `gorm:"autoCreateTime;not null;index" json:"created_at"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime;not null" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	Version   int            `gorm:"default:0" json:"version"` // Optimistic locking
}

// BaseRepository provides common repository operations
type BaseRepository[T any] struct {
	db *gorm.DB
}

func NewBaseRepository[T any](db *gorm.DB) *BaseRepository[T] {
	return &BaseRepository[T]{db: db}
}

func (r *BaseRepository[T]) Create(ctx context.Context, entity *T) error {
	return r.db.WithContext(ctx).Create(entity).Error
}

func (r *BaseRepository[T]) GetByID(ctx context.Context, id uuid.UUID) (*T, error) {
	var entity T
	err := r.db.WithContext(ctx).First(&entity, "id = ?", id).Error
	return &entity, err
}

func (r *BaseRepository[T]) GetByIDInt64(ctx context.Context, id int64) (*T, error) {
	var entity T
	err := r.db.WithContext(ctx).First(&entity, "id = ?", id).Error
	return &entity, err
}

func (r *BaseRepository[T]) Update(ctx context.Context, entity *T) error {
	return r.db.WithContext(ctx).Save(entity).Error
}

func (r *BaseRepository[T]) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(new(T), "id = ?", id).Error
}

func (r *BaseRepository[T]) DeleteInt64(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(new(T), "id = ?", id).Error
}

func (r *BaseRepository[T]) List(ctx context.Context, opts ...QueryOption) ([]*T, error) {
	query := r.db.WithContext(ctx)
	for _, opt := range opts {
		query = opt(query)
	}
	var entities []*T
	err := query.Find(&entities).Error
	return entities, err
}

func (r *BaseRepository[T]) Count(ctx context.Context, opts ...QueryOption) (int64, error) {
	query := r.db.WithContext(ctx).Model(new(T))
	for _, opt := range opts {
		query = opt(query)
	}
	var count int64
	err := query.Count(&count).Error
	return count, err
}

// QueryOption allows flexible query building
type QueryOption func(*gorm.DB) *gorm.DB

func WithWhere(query string, args ...interface{}) QueryOption {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where(query, args...)
	}
}

func WithOrder(order string) QueryOption {
	return func(db *gorm.DB) *gorm.DB {
		return db.Order(order)
	}
}

func WithLimit(limit int) QueryOption {
	return func(db *gorm.DB) *gorm.DB {
		return db.Limit(limit)
	}
}

func WithOffset(offset int) QueryOption {
	return func(db *gorm.DB) *gorm.DB {
		return db.Offset(offset)
	}
}

func WithPreload(associations ...string) QueryOption {
	return func(db *gorm.DB) *gorm.DB {
		for _, assoc := range associations {
			db = db.Preload(assoc)
		}
		return db
	}
}

// Pagination helper
type Pagination struct {
	Page     int
	PageSize int
}

func (p *Pagination) Normalize() {
	if p.Page <= 0 {
		p.Page = 1
	}
	if p.PageSize <= 0 {
		p.PageSize = 20
	}
	if p.PageSize > 100 {
		p.PageSize = 100
	}
}

func (p *Pagination) Offset() int {
	return (p.Page - 1) * p.PageSize
}

func (p *Pagination) Limit() int {
	return p.PageSize
}

type PaginatedResult[T any] struct {
	Data       []*T
	Total      int64
	Page       int
	PageSize   int
	TotalPages int
}

func (r *BaseRepository[T]) Paginate(ctx context.Context, pagination *Pagination, opts ...QueryOption) (*PaginatedResult[T], error) {
	pagination.Normalize()

	var total int64
	countQuery := r.db.WithContext(ctx).Model(new(T))
	for _, opt := range opts {
		countQuery = opt(countQuery)
	}
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, err
	}

	query := r.db.WithContext(ctx)
	for _, opt := range opts {
		query = opt(query)
	}

	var data []*T
	err := query.Offset(pagination.Offset()).Limit(pagination.Limit()).Find(&data).Error
	if err != nil {
		return nil, err
	}

	totalPages := int((total + int64(pagination.PageSize) - 1) / int64(pagination.PageSize))

	return &PaginatedResult[T]{
		Data:       data,
		Total:      total,
		Page:       pagination.Page,
		PageSize:   pagination.PageSize,
		TotalPages: totalPages,
	}, nil
}
