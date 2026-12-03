package service

import (
	"context"

	"github.com/bhukkad/commerce/internal/modules/user/dto"
	"github.com/bhukkad/commerce/internal/modules/user/repository"
	"github.com/bhukkad/commerce/pkg/exception"
	"github.com/bhukkad/commerce/pkg/pagination"
)

// UpdateUser updates a user.
func (s *userServiceImpl) UpdateUser(ctx context.Context, id uint64, req *dto.UpdateUserRequest) (*dto.UserResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to get user")
	}
	if user == nil {
		return nil, exception.New(exception.ErrCodeUserNotFound, "user not found")
	}

	// Apply updates
	if req.FirstName != nil {
		user.FirstName = *req.FirstName
	}
	if req.LastName != nil {
		user.LastName = *req.LastName
	}
	if req.AvatarURL != nil {
		user.AvatarURL = *req.AvatarURL
	}
	if req.DateOfBirth != nil {
		user.DateOfBirth = req.DateOfBirth
	}
	if req.Gender != nil {
		user.Gender = *req.Gender
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}

	if err := s.repo.Update(ctx, user); err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to update user")
	}

	s.logger.Info(ctx, "user_updated", map[string]interface{}{
		"user_id": user.ID,
	})

	return dto.ToUserResponse(user), nil
}

// DeleteUser deletes a user.
func (s *userServiceImpl) DeleteUser(ctx context.Context, id uint64) error {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return exception.Wrap(err, exception.ErrCodeInternal, "failed to get user")
	}
	if user == nil {
		return exception.New(exception.ErrCodeUserNotFound, "user not found")
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return exception.Wrap(err, exception.ErrCodeInternal, "failed to delete user")
	}

	s.logger.Info(ctx, "user_deleted", map[string]interface{}{
		"user_id": id,
	})

	return nil
}

// ListUsers lists users with filtering and pagination.
func (s *userServiceImpl) ListUsers(ctx context.Context, filter dto.UserFilter) ([]*dto.UserResponse, pagination.PageResponse, error) {
	repoFilter := repository.UserFilter{
		Email:      filter.Email,
		Phone:      filter.Phone,
		FirstName:  filter.FirstName,
		LastName:   filter.LastName,
		IsActive:   filter.IsActive,
		IsVerified: filter.IsVerified,
		Page:       filter.Page,
		Size:       filter.Size,
		Sort:       []string{},
	}

	if filter.Sort != "" {
		repoFilter.Sort = []string{filter.Sort}
	}

	users, pageResp, err := s.repo.List(ctx, repoFilter)
	if err != nil {
		return nil, pagination.PageResponse{}, exception.Wrap(err, exception.ErrCodeInternal, "failed to list users")
	}

	return dto.ToUserResponses(users), pageResp, nil
}