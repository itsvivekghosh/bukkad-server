package service

import (
	"context"
	"errors"
	"strconv"
	"time"

	"com.bhukkad/catalog/internal/entity"
	"com.bhukkad/catalog/internal/repository"
)

// RestaurantService handles restaurant business logic.
type RestaurantService struct {
	repo    repository.RestaurantRepository
	outbox  OutboxClient
}

// OutboxClient is the minimal outbox enqueue interface.
type OutboxClient interface {
	Enqueue(ctx context.Context, aggregateID, aggregateType, eventType string, payload map[string]interface{}) error
}

// NewRestaurantService creates a new RestaurantService.
func NewRestaurantService(repo repository.RestaurantRepository) *RestaurantService {
	return &RestaurantService{repo: repo}
}

// SetOutbox sets the outbox client for event publishing.
func (s *RestaurantService) SetOutbox(c OutboxClient) { s.outbox = c }

func (s *RestaurantService) publish(ctx context.Context, eventType string, id int64) {
	if s.outbox == nil {
		return
	}
	_ = s.outbox.Enqueue(ctx, strconv.FormatInt(id, 10), "restaurant", eventType, nil)
}

// Create creates a new restaurant.
func (s *RestaurantService) Create(ctx context.Context, req *CreateRestaurantRequest) (*entity.Restaurant, error) {
	if req.Name == "" {
		return nil, errors.New("restaurant name is required")
	}
	if req.CuisineID <= 0 {
		return nil, errors.New("cuisine ID is required")
	}

	r := &entity.Restaurant{
		Name:               req.Name,
		Description:        req.Description,
		CuisineID:          req.CuisineID,
		Address:            req.Address,
		Phone:              req.Phone,
		ImageURL:           req.ImageURL,
		OpeningTime:        req.OpeningTime,
		ClosingTime:        req.ClosingTime,
		IsActive:           true,
		IsOpen:             true,
		IsPureVeg:          req.IsPureVeg,
		AvgRating:          0.0,
		TotalReviews:       0,
		Latitude:           req.Latitude,
		Longitude:          req.Longitude,
		DeliveryRadiusKm:   req.DeliveryRadiusKm,
		OwnerID:            req.OwnerID,
		LicenseNumber:      req.LicenseNumber,
		FssaiNumber:        req.FssaiNumber,
		OnboardingStatus:   string(entity.OnboardingStatusPendingVerification),
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}

	if err := s.repo.Create(ctx, r); err != nil {
		return nil, err
	}
	s.publish(ctx, "restaurant.created", r.ID)
	return r, nil
}

// GetByID returns a restaurant by ID.
func (s *RestaurantService) GetByID(ctx context.Context, id int64) (*entity.Restaurant, error) {
	return s.repo.FindByID(ctx, id)
}

// ListByCuisine returns restaurants by cuisine.
func (s *RestaurantService) ListByCuisine(ctx context.Context, cuisineID int64, offset, limit int) ([]*entity.Restaurant, error) {
	return s.repo.FindByCuisine(ctx, cuisineID, offset, limit)
}

// FindActiveAndOpen returns active and open restaurants.
func (s *RestaurantService) FindActiveAndOpen(ctx context.Context, offset, limit int) ([]*entity.Restaurant, error) {
	return s.repo.FindActiveAndOpen(ctx, offset, limit)
}

// Search searches restaurants by name or description.
func (s *RestaurantService) Search(ctx context.Context, query string, offset, limit int) ([]*entity.Restaurant, error) {
	return s.repo.Search(ctx, query, offset, limit)
}

// Update updates a restaurant.
func (s *RestaurantService) Update(ctx context.Context, id int64, req *UpdateRestaurantRequest) (*entity.Restaurant, error) {
	r, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		r.Name = req.Name
	}
	if req.Description != "" {
		r.Description = req.Description
	}
	if req.CuisineID > 0 {
		r.CuisineID = req.CuisineID
	}
	if req.Address != "" {
		r.Address = req.Address
	}
	if req.Phone != "" {
		r.Phone = req.Phone
	}
	if req.ImageURL != "" {
		r.ImageURL = req.ImageURL
	}
	if req.OpeningTime != "" {
		r.OpeningTime = req.OpeningTime
	}
	if req.ClosingTime != "" {
		r.ClosingTime = req.ClosingTime
	}
	if req.IsActive {
		r.IsActive = true
	}
	if req.IsOpen {
		r.IsOpen = true
	}

	if err := s.repo.Update(ctx, r); err != nil {
		return nil, err
	}
	return r, nil
}

// CreateRestaurantRequest represents a restaurant creation request.
type CreateRestaurantRequest struct {
	Name               string  `json:"name" validate:"required,max=200"`
	Description          string  `json:"description,omitempty" db:"description"`
	CuisineID          int64     `json:"cuisine_id" db:"cuisine_id"`
	Address         string    `json:"address" db:"address"`
	Phone       string    `json:"phone" db:"phone"`
	ImageURL    string    `json:"image_url,omitempty" db:"image_url"`
	OpeningTime     string    `json:"opening_time,omitempty" db:"opening_time"`
	ClosingTime     string    `json:"closing_time,omitempty" db:"closing_time"`
	IsPureVeg   bool      `json:"is_pure_veg" db:"is_pure_veg"`
	Latitude        float64   `json:"latitude,omitempty" db:"latitude"`
	Longitude       float64   `json:"longitude,omitempty" db:"longitude"`
	DeliveryRadiusKm   int      `json:"delivery_radius_km,omitempty" db:"delivery_radius_km"`
	OwnerID         int64     `json:"owner_id,omitempty" db:"owner_id"`
	LicenseNumber   string    `json:"license_number,omitempty" db:"license_number"`
	FssaiNumber     string    `json:"fssai_number,omitempty" db:"fssai_number"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

// UpdateRestaurantRequest represents a restaurant update request.
type UpdateRestaurantRequest struct {
	Name               string  `json:"name,omitempty" db:"name"`
	Description        string  `json:"description,omitempty" db:"description"`
	CuisineID          int64   `json:"cuisine_id,omitempty" db:"cuisine_id"`
	Address            string  `json:"address,omitempty" db:"address"`
	Phone              string  `json:"phone,omitempty" db:"phone"`
	ImageURL           string  `json:"image_url,omitempty" db:"image_url"`
	OpeningTime        string  `json:"opening_time,omitempty" db:"opening_time"`
	ClosingTime        string  `json:"closing_time,omitempty" db:"closing_time"`
	IsActive           bool    `json:"is_active" db:"is_active"`
	IsOpen             bool    `json:"is_open" db:"is_open"`
	IsPureVeg          bool    `json:"is_pure_veg" db:"is_pure_veg"`
	MinimumOrderAmount float64 `json:"minimum_order_amount,omitempty" db:"minimum_order_amount"`
	DeliveryFee        float64 `json:"delivery_fee,omitempty" db:"delivery_fee"`
}

// ListAll returns all restaurants with pagination.
func (s *RestaurantService) ListAll(ctx context.Context, offset, limit int) ([]*entity.Restaurant, error) {
	return s.repo.ListAll(ctx, offset, limit)
}

// Deactivate deactivates a restaurant.
func (s *RestaurantService) Deactivate(ctx context.Context, id int64) error {
	r, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	r.IsActive = false
	return s.repo.Update(ctx, r)
}

// Activate activates a restaurant.
func (s *RestaurantService) Activate(ctx context.Context, id int64) error {
	r, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	r.IsActive = true
	return s.repo.Update(ctx, r)
}

// Approve approves a restaurant.
func (s *RestaurantService) Approve(ctx context.Context, id int64) error {
	r, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	r.OnboardingStatus = "APPROVED"
	r.IsActive = true
	r.UpdatedAt = time.Now().UTC()
	return s.repo.Update(ctx, r)
}

// Suspend suspends a restaurant.
func (s *RestaurantService) Suspend(ctx context.Context, id int64) error {
	r, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	r.IsActive = false
	r.OnboardingStatus = "SUSPENDED"
	r.UpdatedAt = time.Now().UTC()
	return s.repo.Update(ctx, r)
}

// UpdateOnboardingStatus updates the onboarding status of a restaurant.
func (s *RestaurantService) UpdateOnboardingStatus(ctx context.Context, id int64, status string) error {
	r, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	r.OnboardingStatus = status
	r.UpdatedAt = time.Now().UTC()
	return s.repo.Update(ctx, r)
}

// UpdateCommission updates the commission percentage for a restaurant.
func (s *RestaurantService) UpdateCommission(ctx context.Context, id int64, commissionPercent float64) error {
	r, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	r.CommissionPercent = commissionPercent
	r.UpdatedAt = time.Now().UTC()
	return s.repo.Update(ctx, r)
}

// SettlePayouts marks payouts as settled for a restaurant.
func (s *RestaurantService) SettlePayouts(ctx context.Context, id int64) error {
	r, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	// In a real implementation, this would trigger payout settlement
	// For now, just update the updated_at timestamp
	r.UpdatedAt = time.Now().UTC()
	return s.repo.Update(ctx, r)
}