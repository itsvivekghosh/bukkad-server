package service

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/bhukkad/identity/internal/model"
	"github.com/bhukkad/identity/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserService struct {
	userRepo *repository.UserRepository
	db       *pgxpool.Pool
}

func NewUserService(userRepo *repository.UserRepository, db *pgxpool.Pool) *UserService {
	return &UserService{userRepo: userRepo, db: db}
}

func (s *UserService) ListUsers(ctx context.Context, offset, limit int) ([]*model.User, int, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return s.userRepo.ListUsers(ctx, offset, limit)
}

func (s *UserService) GetUserByID(ctx context.Context, id string) (*model.User, error) {
	return s.userRepo.GetUserByID(ctx, id)
}

func (s *UserService) VerifyUser(ctx context.Context, id string) error {
	return s.userRepo.VerifyUser(ctx, id)
}

func (s *UserService) ActivateUser(ctx context.Context, id string) error {
	return s.userRepo.ActivateUser(ctx, id)
}

func (s *UserService) DeactivateUser(ctx context.Context, id string) error {
	return s.userRepo.DeactivateUser(ctx, id)
}

func (s *UserService) EraseUser(ctx context.Context, id string) error {
	return s.userRepo.EraseUser(ctx, id)
}

func (s *UserService) GetUserBigIntID(ctx context.Context, userID uuid.UUID) (int64, error) {
	var bigIntID int64
	err := s.db.QueryRow(ctx, "SELECT id FROM users WHERE id_uuid = $1", userID).Scan(&bigIntID)
	if err != nil {
		return 0, err
	}
	return bigIntID, nil
}

// Address methods
var userPhoneRe = regexp.MustCompile(`^\+?[0-9\s\-()]{7,20}$`)

// validateAddress enforces the required fields the API contract declares
// (address_line1/city/postal_code/country). Fiber BodyParser does not run
// `validate:"required"` tags, so without this empty addresses were stored.
func validateAddress(line1, city, postalCode, country string) error {
	if strings.TrimSpace(line1) == "" || strings.TrimSpace(city) == "" || strings.TrimSpace(postalCode) == "" || strings.TrimSpace(country) == "" {
		return errors.New("address_line1, city, postal_code and country are required")
	}
	return nil
}

func (s *UserService) CreateAddress(ctx context.Context, userID uuid.UUID, req *model.CreateAddressRequest) (*model.Address, error) {
	if err := validateAddress(req.AddressLine1, req.City, req.PostalCode, req.Country); err != nil {
		return nil, err
	}
	addr := &model.Address{
		ID:            uuid.New(),
		UserID:        userID,
		AddressLine1:  req.AddressLine1,
		AddressLine2:  req.AddressLine2,
		City:          req.City,
		State:         req.State,
		PostalCode:    req.PostalCode,
		Country:       req.Country,
		IsDefault:     req.IsDefault,
		Type:          req.Type,
		CreatedAt:     time.Now().UTC(),
		UpdatedAt:     time.Now().UTC(),
	}

	if err := s.userRepo.CreateAddress(ctx, addr); err != nil {
		return nil, err
	}
	return addr, nil
}

// UpdateUserProfile updates user profile fields (empty values keep existing).
func (s *UserService) UpdateUserProfile(ctx context.Context, userID uuid.UUID, firstName, lastName, phone string) error {
	if phone != "" && !userPhoneRe.MatchString(phone) {
		return errors.New("invalid phone number format")
	}
	return s.userRepo.UpdateProfile(ctx, userID, firstName, lastName, phone)
}

func (s *UserService) GetAddresses(ctx context.Context, userID uuid.UUID) ([]*model.Address, error) {
	return s.userRepo.GetAddresses(ctx, userID)
}

func (s *UserService) GetAddressByID(ctx context.Context, userID, addressID uuid.UUID) (*model.Address, error) {
	return s.userRepo.GetAddressByID(ctx, userID, addressID)
}

func (s *UserService) UpdateAddress(ctx context.Context, userID, addressID uuid.UUID, req *model.UpdateAddressRequest) (*model.Address, error) {
	addr, err := s.userRepo.GetAddressByID(ctx, userID, addressID)
	if err != nil {
		return nil, err
	}

	if req.AddressLine1 != "" {
		addr.AddressLine1 = req.AddressLine1
	}
	if req.AddressLine2 != "" {
		addr.AddressLine2 = req.AddressLine2
	}
	if req.City != "" {
		addr.City = req.City
	}
	if req.State != "" {
		addr.State = req.State
	}
	if req.PostalCode != "" {
		addr.PostalCode = req.PostalCode
	}
	if req.Country != "" {
		addr.Country = req.Country
	}
	if req.IsDefault != nil {
		addr.IsDefault = *req.IsDefault
	}

	addr.UpdatedAt = time.Now().UTC()

	if err := s.userRepo.UpdateAddress(ctx, addr); err != nil {
		return nil, err
	}
	return addr, nil
}

func (s *UserService) DeleteAddress(ctx context.Context, userID, addressID uuid.UUID) error {
	return s.userRepo.DeleteAddress(ctx, userID, addressID)
}

func (s *UserService) SetDefaultAddress(ctx context.Context, userID, addressID uuid.UUID) error {
	return s.userRepo.SetDefaultAddress(ctx, userID, addressID)
}

// Favorite methods
func (s *UserService) AddFavorite(ctx context.Context, userID, restaurantID uuid.UUID) error {
	fav := &model.Favorite{
		ID:           uuid.New(),
		UserID:       userID,
		RestaurantID: restaurantID,
		CreatedAt:    time.Now().UTC(),
	}
	return s.userRepo.AddFavorite(ctx, fav)
}

func (s *UserService) RemoveFavorite(ctx context.Context, userID, restaurantID uuid.UUID) error {
	return s.userRepo.RemoveFavorite(ctx, userID, restaurantID)
}

func (s *UserService) GetFavorites(ctx context.Context, userID uuid.UUID) ([]*model.Favorite, error) {
	return s.userRepo.GetFavorites(ctx, userID)
}

func (s *UserService) IsFavorite(ctx context.Context, userID, restaurantID uuid.UUID) (bool, error) {
	return s.userRepo.IsFavorite(ctx, userID, restaurantID)
}

// Device token methods
func (s *UserService) CreateDeviceToken(ctx context.Context, userID uuid.UUID, token, platform string) (*model.DeviceToken, error) {
	dt := &model.DeviceToken{
		ID:        uuid.New(),
		UserID:     userID,
		Token:      token,
		Platform:   platform,
		IsActive:   true,
		CreatedAt:  time.Now().UTC(),
		UpdatedAt:  time.Now().UTC(),
	}
	if err := s.userRepo.CreateDeviceToken(ctx, dt); err != nil {
		return nil, err
	}
	return dt, nil
}

func (s *UserService) GetDeviceTokens(ctx context.Context, userID uuid.UUID) ([]*model.DeviceToken, error) {
	return s.userRepo.GetDeviceTokens(ctx, userID)
}

func (s *UserService) DeactivateDeviceToken(ctx context.Context, userID uuid.UUID, token string) error {
	return s.userRepo.DeactivateDeviceToken(ctx, userID, token)
}

func (s *UserService) DeleteDeviceToken(ctx context.Context, userID uuid.UUID, token string) error {
	return s.userRepo.DeleteDeviceToken(ctx, userID, token)
}

// Notification preferences
func (s *UserService) GetNotificationPreferences(ctx context.Context, userID uuid.UUID) (*model.NotificationPreferences, error) {
	return s.userRepo.GetNotificationPreferences(ctx, userID)
}

func (s *UserService) UpdateNotificationPreferences(ctx context.Context, userID uuid.UUID, prefs *model.NotificationPreferences) error {
	prefs.UserID = userID.String()
	return s.userRepo.UpsertNotificationPreferences(ctx, prefs)
}

// Data export
func (s *UserService) GetUserDataForExport(ctx context.Context, userID uuid.UUID) (map[string]interface{}, error) {
	return s.userRepo.GetUserDataForExport(ctx, userID)
}

// Erase user data (GDPR)
func (s *UserService) EraseUserData(ctx context.Context, userID uuid.UUID) error {
	return s.userRepo.EraseUserData(ctx, userID)
}