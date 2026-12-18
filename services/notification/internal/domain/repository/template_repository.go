package repository

import (
	"context"

	"github.com/bhukkad/notification/internal/domain"
)

type TemplateRepository interface {
	Create(ctx context.Context, template *domain.Template) error
	GetByID(ctx context.Context, id string) (*domain.Template, error)
	GetByNameAndChannel(ctx context.Context, name string, channel domain.ChannelType) (*domain.Template, error)
	List(ctx context.Context, channel domain.ChannelType, limit, offset int) ([]*domain.Template, error)
	Update(ctx context.Context, template *domain.Template) error
	Delete(ctx context.Context, id string) error
}