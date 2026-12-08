package repository

import (
	"context"
	"strings"

	"github.com/bhukkad/commerce/internal/modules/user/entity"
	"github.com/bhukkad/commerce/pkg/pagination"
)

// List retrieves users with filtering and pagination.
func (r *UserGORMRepository) List(ctx context.Context, filter UserFilter) ([]*entity.User, pagination.PageResponse, error) {
	db := r.client.WithContext(ctx).Model(&entity.User{})

	// Apply filters
	if filter.Email != "" {
		db = db.Where("email ILIKE ?", "%"+filter.Email+"%")
	}
	if filter.Phone != "" {
		db = db.Where("phone = ?", filter.Phone)
	}
	if filter.FirstName != "" {
		db = db.Where("first_name ILIKE ?", "%"+filter.FirstName+"%")
	}
	if filter.LastName != "" {
		db = db.Where("last_name ILIKE ?", "%"+filter.LastName+"%")
	}
	if filter.IsActive != nil {
		db = db.Where("is_active = ?", *filter.IsActive)
	}
	if filter.IsVerified != nil {
		db = db.Where("is_verified = ?", *filter.IsVerified)
	}

	// Apply sorting
	if len(filter.Sort) > 0 {
		for _, s := range filter.Sort {
			parts := strings.Split(s, ":")
			if len(parts) == 2 && parts[1] == "desc" {
				db = db.Order(parts[0] + " DESC")
			} else {
				db = db.Order(parts[0] + " ASC")
			}
		}
	} else {
		db = db.Order("created_at DESC")
	}

	// Count total
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, pagination.PageResponse{}, err
	}

	// Apply pagination
	page := filter.Page
	if page < 1 {
		page = 1
	}
	size := filter.Size
	if size < 1 || size > 100 {
		size = 20
	}
	offset := (page - 1) * size

	var users []*entity.User
	if err := db.Offset(offset).Limit(size).Find(&users).Error; err != nil {
		return nil, pagination.PageResponse{}, err
	}

	pageResp := pagination.NewPageResponse(page, size, total)
	return users, pageResp, nil
}