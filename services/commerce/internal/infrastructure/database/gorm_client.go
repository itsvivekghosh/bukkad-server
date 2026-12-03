package database

import (
	"context"
	"gorm.io/gorm"
)

type GORMClient struct {
	db *gorm.DB
}

func NewGORMClient(db *gorm.DB) *GORMClient {
	return &GORMClient{db: db}
}

func (g *GORMClient) DB() *gorm.DB {
	return g.db
}

func (g *GORMClient) WithContext(ctx context.Context) *gorm.DB {
	return g.db.WithContext(ctx)
}

func (g *GORMClient) Create(ctx context.Context, value interface{}) error {
	return g.db.WithContext(ctx).Create(value).Error
}

func (g *GORMClient) First(ctx context.Context, dest interface{}, conds ...interface{}) error {
	return g.db.WithContext(ctx).First(dest, conds...).Error
}

func (g *GORMClient) Save(ctx context.Context, value interface{}) error {
	return g.db.WithContext(ctx).Save(value).Error
}

func (g *GORMClient) Delete(ctx context.Context, value interface{}, conds ...interface{}) error {
	return g.db.WithContext(ctx).Delete(value, conds...).Error
}

func (g *GORMClient) Transaction(ctx context.Context, fc func(tx *gorm.DB) error) error {
	return g.db.WithContext(ctx).Transaction(fc)
}

func (g *GORMClient) HealthCheck(ctx context.Context) error {
	sqlDB, err := g.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}

// CreateInBatches inserts records in batches.
func (c *GORMClient) CreateInBatches(ctx context.Context, value interface{}, batchSize int) error {
	return c.db.WithContext(ctx).CreateInBatches(value, batchSize).Error
}
