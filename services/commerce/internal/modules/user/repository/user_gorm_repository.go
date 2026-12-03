package repository

import (
	"context"

	"github.com/bhukkad/commerce/internal/infrastructure/database"
	"github.com/bhukkad/commerce/internal/modules/user/entity"
	"gorm.io/gorm"
)

// UserGORMRepository implements UserRepository using GORM.
type UserGORMRepository struct {
	client *database.GORMClient
}

// NewUserGORMRepository creates a new UserGORMRepository.
func NewUserGORMRepository(client *database.GORMClient) *UserGORMRepository {
	return &UserGORMRepository{client: client}
}

// Create creates a new user.
func (r *UserGORMRepository) Create(ctx context.Context, user *entity.User) error {
	return r.client.Create(ctx, user)
}

// GetByID retrieves a user by ID.
func (r *UserGORMRepository) GetByID(ctx context.Context, id uint64) (*entity.User, error) {
	var user entity.User
	err := r.client.First(ctx, &user, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// GetByEmail retrieves a user by email.
func (r *UserGORMRepository) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	var user entity.User
	err := r.client.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// GetByPhone retrieves a user by phone.
func (r *UserGORMRepository) GetByPhone(ctx context.Context, phone string) (*entity.User, error) {
	var user entity.User
	err := r.client.WithContext(ctx).Where("phone = ?", phone).First(&user).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// Update updates a user.
func (r *UserGORMRepository) Update(ctx context.Context, user *entity.User) error {
	return r.client.Save(ctx, user)
}

// Delete soft deletes a user.
func (r *UserGORMRepository) Delete(ctx context.Context, id uint64) error {
	return r.client.Delete(ctx, &entity.User{}, id)
}

// ExistsByEmail checks if a user exists by email.
func (r *UserGORMRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var count int64
	err := r.client.WithContext(ctx).Model(&entity.User{}).Where("email = ?", email).Count(&count).Error
	return count > 0, err
}

// ExistsByPhone checks if a user exists by phone.
func (r *UserGORMRepository) ExistsByPhone(ctx context.Context, phone string) (bool, error) {
	var count int64
	err := r.client.WithContext(ctx).Model(&entity.User{}).Where("phone = ?", phone).Count(&count).Error
	return count > 0, err
}