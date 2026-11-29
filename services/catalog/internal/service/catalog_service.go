package service

import (
	"context"
	"errors"
	"time"

	"com.bhukkad/catalog/internal/entity"
	"com.bhukkad/catalog/internal/repository"
)

// CuisineService handles cuisine business logic.
type CuisineService struct {
	repo repository.CuisineRepository
}

// NewCuisineService creates a new CuisineService.
func NewCuisineService(repo repository.CuisineRepository) *CuisineService {
	return &CuisineService{repo: repo}
}

// All returns all cuisines.
func (s *CuisineService) All(ctx context.Context) ([]*entity.Cuisine, error) {
	return s.repo.All(ctx)
}

// Create creates a new cuisine.
func (s *CuisineService) Create(ctx context.Context, req *CreateCuisineRequest) (*entity.Cuisine, error) {
	if req.Name == "" {
		return nil, errors.New("cuisine name is required")
	}

	c := &entity.Cuisine{
		Name:      req.Name,
		IsActive:  req.IsActive,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.repo.Create(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

// MenuCategoryService handles menu category business logic.
type MenuCategoryService struct {
	repo repository.MenuCategoryRepository
}

// NewMenuCategoryService creates a new MenuCategoryService.
func NewMenuCategoryService(repo repository.MenuCategoryRepository) *MenuCategoryService {
	return &MenuCategoryService{repo: repo}
}

// ListByRestaurant returns menu categories for a restaurant.
func (s *MenuCategoryService) ListByRestaurant(ctx context.Context, restaurantID int64) ([]*entity.MenuCategory, error) {
	return s.repo.ListByRestaurant(ctx, restaurantID)
}

// Create creates a new menu category.
func (s *MenuCategoryService) Create(ctx context.Context, restaurantID int64, name string) (*entity.MenuCategory, error) {
	if name == "" {
		return nil, errors.New("category name is required")
	}
	c := &entity.MenuCategory{RestaurantID: restaurantID, Name: name, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := s.repo.Create(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

// GetByID returns a menu category by ID.
func (s *MenuCategoryService) GetByID(ctx context.Context, id int64) (*entity.MenuCategory, error) {
	return s.repo.FindByID(ctx, id)
}

// Update updates a menu category.
func (s *MenuCategoryService) Update(ctx context.Context, id int64, name string) (*entity.MenuCategory, error) {
	c, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if name != "" {
		c.Name = name
	}
	if err := s.repo.Update(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

// Delete deletes a menu category.
func (s *MenuCategoryService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

// ListAll returns all menu categories with pagination.
func (s *MenuCategoryService) ListAll(ctx context.Context, offset, limit int) ([]*entity.MenuCategory, error) {
	return s.repo.FindAll(ctx, offset, limit)
}

// ReviewService handles review business logic.
type ReviewService struct {
	repo repository.ReviewRepository
}

// NewReviewService creates a new ReviewService.
func NewReviewService(repo repository.ReviewRepository) *ReviewService {
	return &ReviewService{repo: repo}
}

// Submit creates a new review.
func (s *ReviewService) Submit(ctx context.Context, req *CreateReviewRequest) (*entity.Review, error) {
	if req.RestaurantID <= 0 {
		return nil, errors.New("restaurant ID is required")
	}
	if req.CustomerID == "" {
		return nil, errors.New("customer ID is required")
	}
	if req.Rating < 1 || req.Rating > 5 {
		return nil, errors.New("rating must be between 1 and 5")
	}

	review := &entity.Review{
		RestaurantID: req.RestaurantID,
		CustomerID:   req.CustomerID,
		Rating:       req.Rating,
		Comment:      req.Comment,
		Status:       entity.ReviewStatusPending,
		CreatedAt:    time.Now(),
	}

	if err := s.repo.Create(ctx, review); err != nil {
		return nil, err
	}
	return review, nil
}

// AllByRestaurant returns reviews for a restaurant.
func (s *ReviewService) AllByRestaurant(ctx context.Context, restaurantID int64, offset, limit int) ([]*entity.Review, error) {
	return s.repo.FindByRestaurantID(ctx, restaurantID, offset, limit)
}

// Moderate moderates a review (admin only).
func (s *ReviewService) Moderate(ctx context.Context, reviewID int64, status string) error {
	if status != entity.ReviewStatusApproved && status != entity.ReviewStatusRejected {
		return errors.New("invalid review status")
	}
	return s.repo.Moderate(ctx, reviewID, status)
}

// ListReviewsForModeration returns all pending reviews for moderation.
func (s *ReviewService) ListReviewsForModeration(ctx context.Context, offset, limit int) ([]*entity.Review, error) {
	return s.repo.ListForModeration(ctx, offset, limit)
}

// ApproveReview approves a review.
func (s *ReviewService) ApproveReview(ctx context.Context, reviewID int64) error {
	return s.repo.Moderate(ctx, reviewID, entity.ReviewStatusApproved)
}

// DeleteReview handles review deletion.
func (s *ReviewService) DeleteReview(ctx context.Context, reviewID int64) error {
	return s.repo.Delete(ctx, reviewID)
}

// InventoryAlertService handles inventory alert business logic.
type InventoryAlertService struct {
	repo repository.InventoryAlertRepository
}

// NewInventoryAlertService creates a new InventoryAlertService.
func NewInventoryAlertService(repo repository.InventoryAlertRepository) *InventoryAlertService {
	return &InventoryAlertService{repo: repo}
}

// Create creates a new inventory alert.
func (s *InventoryAlertService) Create(ctx context.Context, req CreateInventoryAlertRequest) (*entity.InventoryAlert, error) {
	if req.MenuItemID <= 0 {
		return nil, errors.New("menu item ID is required")
	}
	if req.Threshold <= 0 {
		return nil, errors.New("threshold must be positive")
	}
	if req.CurrentStock < 0 {
		return nil, errors.New("current stock cannot be negative")
	}

	ia := &entity.InventoryAlert{
		MenuItemID:   req.MenuItemID,
		Threshold:    req.Threshold,
		CurrentStock: req.CurrentStock,
		AlertType:    req.AlertType,
		CreatedAt:    time.Now(),
	}

	if err := s.repo.Create(ctx, ia); err != nil {
		return nil, err
	}
	return ia, nil
}

// GetByID returns an inventory alert by ID.
func (s *InventoryAlertService) GetByID(ctx context.Context, id int64) (*entity.InventoryAlert, error) {
	return s.repo.FindByID(ctx, id)
}

// FindByMenuItemID returns inventory alerts for a menu item.
func (s *InventoryAlertService) FindByMenuItemID(ctx context.Context, menuItemID int64) ([]*entity.InventoryAlert, error) {
	return s.repo.FindByMenuItemID(ctx, menuItemID)
}

// FindActiveAlerts returns active inventory alerts.
func (s *InventoryAlertService) FindActiveAlerts(ctx context.Context, offset, limit int) ([]*entity.InventoryAlert, error) {
	return s.repo.FindActiveAlerts(ctx, offset, limit)
}

// FindAll returns all inventory alerts with pagination.
func (s *InventoryAlertService) FindAll(ctx context.Context, offset, limit int) ([]*entity.InventoryAlert, error) {
	return s.repo.FindAll(ctx, offset, limit)
}

// Resolve resolves an inventory alert.
func (s *InventoryAlertService) Resolve(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

// DynamicPricingService handles dynamic pricing rule business logic.
type DynamicPricingService struct {
	repo repository.DynamicPricingRuleRepository
}

// NewDynamicPricingService creates a new DynamicPricingService.
func NewDynamicPricingService(repo repository.DynamicPricingRuleRepository) *DynamicPricingService {
	return &DynamicPricingService{repo: repo}
}

// Create creates a new dynamic pricing rule.
func (s *DynamicPricingService) Create(ctx context.Context, req *CreateDynamicPricingRuleRequest) (*entity.DynamicPricingRule, error) {
	if req.RestaurantID <= 0 {
		return nil, errors.New("restaurant ID is required")
	}
	if req.RuleName == "" {
		return nil, errors.New("rule name is required")
	}
	if req.Multiplier <= 0 {
		return nil, errors.New("multiplier must be positive")
	}

	dpr := &entity.DynamicPricingRule{
		RestaurantID: req.RestaurantID,
		RuleName:     req.RuleName,
		Multiplier:   req.Multiplier,
		StartTime:    req.StartTime,
		EndTime:      req.EndTime,
		Active:       true,
		CreatedAt:    time.Now(),
	}

	if err := s.repo.Create(ctx, dpr); err != nil {
		return nil, err
	}
	return dpr, nil
}

// GetByID returns a dynamic pricing rule by ID.
func (s *DynamicPricingService) GetByID(ctx context.Context, id int64) (*entity.DynamicPricingRule, error) {
	return s.repo.FindByID(ctx, id)
}

// FindByRestaurantID returns dynamic pricing rules for a restaurant.
func (s *DynamicPricingService) FindByRestaurantID(ctx context.Context, restaurantID int64, activeOnly bool) ([]*entity.DynamicPricingRule, error) {
	return s.repo.FindByRestaurantID(ctx, restaurantID, activeOnly)
}

// Update updates a dynamic pricing rule.
func (s *DynamicPricingService) Update(ctx context.Context, id int64, req *UpdateDynamicPricingRuleRequest) (*entity.DynamicPricingRule, error) {
	dpr, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.RuleName != "" {
		dpr.RuleName = req.RuleName
	}
	if req.Multiplier > 0 {
		dpr.Multiplier = req.Multiplier
	}
	if req.StartTime != "" {
		dpr.StartTime = req.StartTime
	}
	if req.EndTime != "" {
		dpr.EndTime = req.EndTime
	}
	dpr.Active = req.Active

	if err := s.repo.Update(ctx, dpr); err != nil {
		return nil, err
	}
	return dpr, nil
}

// Delete deletes a dynamic pricing rule.
func (s *DynamicPricingService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

type ExperimentExposureService struct {
	repo repository.ExperimentExposureRepository
}

func NewExperimentExposureService(repo repository.ExperimentExposureRepository) *ExperimentExposureService {
	return &ExperimentExposureService{repo: repo}
}

func (s *ExperimentExposureService) Create(ctx context.Context, req *CreateExperimentExposureRequest) (*entity.ExperimentExposure, error) {
	if req.ExperimentKey == "" {
		return nil, errors.New("experiment key is required")
	}
	if req.CustomerID <= 0 {
		return nil, errors.New("customer ID is required")
	}
	if req.Variant == "" {
		return nil, errors.New("variant is required")
	}

	ee := &entity.ExperimentExposure{
		ExperimentKey: req.ExperimentKey,
		UserID:        req.CustomerID,
		Variant:       req.Variant,
		Bucket:        req.Bucket,
		ExposedAt:     time.Now(),
	}

	if err := s.repo.Create(ctx, ee); err != nil {
		return nil, err
	}
	return ee, nil
}

func (s *ExperimentExposureService) GetByID(ctx context.Context, id int64) (*entity.ExperimentExposure, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *ExperimentExposureService) FindByExperiment(ctx context.Context, experimentKey string, offset, limit int) ([]*entity.ExperimentExposure, error) {
	return s.repo.FindByExperiment(ctx, experimentKey, offset, limit)
}

func (s *ExperimentExposureService) FindByUser(ctx context.Context, userID int64, offset, limit int) ([]*entity.ExperimentExposure, error) {
	return s.repo.FindByUser(ctx, userID, offset, limit)
}

type CampaignUsageService struct {
	repo repository.CampaignUsageRepository
}

func NewCampaignUsageService(repo repository.CampaignUsageRepository) *CampaignUsageService {
	return &CampaignUsageService{repo: repo}
}

func (s *CampaignUsageService) Create(ctx context.Context, req *CreateCampaignUsageRequest) (*entity.CampaignUsage, error) {
	if req.CampaignID <= 0 {
		return nil, errors.New("campaign ID is required")
	}
	if req.CustomerID <= 0 {
		return nil, errors.New("customer ID is required")
	}

	cu := &entity.CampaignUsage{
		CampaignID:  req.CampaignID,
		CustomerID:  req.CustomerID,
		OrderID:     req.OrderID,
		UsedAt:      time.Now(),
	}

	if err := s.repo.Create(ctx, cu); err != nil {
		return nil, err
	}
	return cu, nil
}

func (s *CampaignUsageService) GetByID(ctx context.Context, id int64) (*entity.CampaignUsage, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *CampaignUsageService) FindByCampaignID(ctx context.Context, campaignID int64, offset, limit int) ([]*entity.CampaignUsage, error) {
	return s.repo.FindByCampaignID(ctx, campaignID, offset, limit)
}

func (s *CampaignUsageService) FindByCustomerID(ctx context.Context, customerID int64, offset, limit int) ([]*entity.CampaignUsage, error) {
	return s.repo.FindByCustomerID(ctx, customerID, offset, limit)
}

type MenuItemService struct {
	repo repository.MenuItemRepository
}

func NewMenuItemService(repo repository.MenuItemRepository) *MenuItemService {
	return &MenuItemService{repo: repo}
}

func (s *MenuItemService) Create(ctx context.Context, req *CreateMenuItemRequest) (*entity.MenuItem, error) {
	if req.RestaurantID <= 0 {
		return nil, errors.New("restaurant ID is required")
	}
	if req.Name == "" {
		return nil, errors.New("menu item name is required")
	}
	if req.Price <= 0 {
		return nil, errors.New("price must be positive")
	}

	item := &entity.MenuItem{
		RestaurantID: req.RestaurantID,
		Name:         req.Name,
		Description:  req.Description,
		Price:        req.Price,
		Category:     req.Category,
		IsAvailable:  true,
		IsVeg:        req.IsVeg,
		IsSpicy:      req.IsSpicy,
		ImageURL:     req.ImageURL,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.repo.Create(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *MenuItemService) GetByID(ctx context.Context, id int64) (*entity.MenuItem, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *MenuItemService) ListByRestaurant(ctx context.Context, restaurantID int64, offset, limit int) ([]*entity.MenuItem, error) {
	return s.repo.FindByRestaurantID(ctx, restaurantID, offset, limit)
}

func (s *MenuItemService) ListAvailableByRestaurant(ctx context.Context, restaurantID int64, offset, limit int) ([]*entity.MenuItem, error) {
	return s.repo.FindAvailableByRestaurantID(ctx, restaurantID, offset, limit)
}

func (s *MenuItemService) Update(ctx context.Context, id int64, req *UpdateMenuItemRequest) (*entity.MenuItem, error) {
	item, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		item.Name = req.Name
	}
	if req.Description != "" {
		item.Description = req.Description
	}
	if req.Price > 0 {
		item.Price = req.Price
	}
	if req.Category != "" {
		item.Category = req.Category
	}
	if req.IsAvailable {
		item.IsAvailable = true
	}
	if req.IsVeg {
		item.IsVeg = true
	}
	if req.IsSpicy {
		item.IsSpicy = true
	}
	if req.ImageURL != "" {
		item.ImageURL = req.ImageURL
	}

	if err := s.repo.Update(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *MenuItemService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

type MenuVersionService struct {
	repo repository.MenuVersionRepository
}

func NewMenuVersionService(repo repository.MenuVersionRepository) *MenuVersionService {
	return &MenuVersionService{repo: repo}
}

func (s *MenuVersionService) Create(ctx context.Context, req *CreateMenuVersionRequest) (*entity.MenuVersion, error) {
	if req.RestaurantID <= 0 {
		return nil, errors.New("restaurant ID is required")
	}

	mv := &entity.MenuVersion{
		RestaurantID: req.RestaurantID,
		Version:      req.Version,
		Label:        req.Label,
		SnapshotJSON: req.SnapshotJSON,
		Status:       string(entity.MenuVersionStatusDraft),
		CreatedAt:    time.Now(),
	}

	if err := s.repo.Create(ctx, mv); err != nil {
		return nil, err
	}
	return mv, nil
}

func (s *MenuVersionService) GetByID(ctx context.Context, id int64) (*entity.MenuVersion, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *MenuVersionService) FindByRestaurantID(ctx context.Context, restaurantID int64, offset, limit int) ([]*entity.MenuVersion, error) {
	return s.repo.FindByRestaurantID(ctx, restaurantID, offset, limit)
}

func (s *MenuVersionService) Publish(ctx context.Context, id int64) error {
	return s.repo.Publish(ctx, id)
}

// Preview returns a preview of the menu version without publishing.
func (s *MenuVersionService) Preview(ctx context.Context, id int64) (*entity.MenuVersion, error) {
	mv, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	// Return the draft version with a preview flag
	mv.Status = string(entity.MenuVersionStatusDraft) + "_preview"
	return mv, nil
}

// ListAll returns all menu versions with pagination.
func (s *MenuVersionService) ListAll(ctx context.Context, offset, limit int) ([]*entity.MenuVersion, error) {
	return s.repo.FindAll(ctx, offset, limit)
}

type PromotionCampaignService struct {
	repo repository.PromotionCampaignRepository
}

func NewPromotionCampaignService(repo repository.PromotionCampaignRepository) *PromotionCampaignService {
	return &PromotionCampaignService{repo: repo}
}

func (s *PromotionCampaignService) Create(ctx context.Context, req *CreatePromotionCampaignRequest) (*entity.PromotionCampaign, error) {
	if req.Name == "" {
		return nil, errors.New("campaign name is required")
	}

	pc := &entity.PromotionCampaign{
		Name:                req.Name,
		Description:         req.Description,
		DiscountPercent:     req.DiscountPercent,
		MaxDiscount:         req.MaxDiscount,
		StartsAt:            req.StartsAt,
		EndsAt:              req.EndsAt,
		Active:              true,
		CampaignType:        req.CampaignType,
		DiscountPercent2:    req.DiscountPercent2,
		MinOrderAmount:      req.MinOrderAmount,
		RestaurantID:        req.RestaurantID,
		MaxDiscountAmount2:  req.MaxDiscountAmount2,
		FlatDiscountAmount:  req.FlatDiscountAmount,
		FreeDelivery:        req.FreeDelivery,
		Priority:            req.Priority,
		UsageLimit:          req.UsageLimit,
		BuyQuantity:         req.BuyQuantity,
		GetQuantity:         req.GetQuantity,
		GetDiscountPercent:  req.GetDiscountPercent,
		TargetSegment:       req.TargetSegment,
		ApplicableMenuItemID: req.ApplicableMenuItemID,
		CreatedAt:           time.Now(),
	}

	if err := s.repo.Create(ctx, pc); err != nil {
		return nil, err
	}
	return pc, nil
}

func (s *PromotionCampaignService) GetByID(ctx context.Context, id int64) (*entity.PromotionCampaign, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *PromotionCampaignService) ListActive(ctx context.Context, offset, limit int) ([]*entity.PromotionCampaign, error) {
	return s.repo.FindActive(ctx, offset, limit)
}

func (s *PromotionCampaignService) FindByRestaurantID(ctx context.Context, restaurantID int64, offset, limit int) ([]*entity.PromotionCampaign, error) {
	return s.repo.FindByRestaurantID(ctx, restaurantID, offset, limit)
}

func (s *PromotionCampaignService) Update(ctx context.Context, id int64, req *UpdatePromotionCampaignRequest) (*entity.PromotionCampaign, error) {
	pc, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		pc.Name = req.Name
	}
	if req.Description != "" {
		pc.Description = req.Description
	}
	if req.DiscountPercent > 0 {
		pc.DiscountPercent = req.DiscountPercent
	}
	if req.MaxDiscount > 0 {
		pc.MaxDiscount = req.MaxDiscount
	}
	if !req.StartsAt.IsZero() {
		pc.StartsAt = req.StartsAt
	}
	if !req.EndsAt.IsZero() {
		pc.EndsAt = req.EndsAt
	}
	if req.Active {
		pc.Active = true
	}
	if req.CampaignType != "" {
		pc.CampaignType = req.CampaignType
	}
	if req.DiscountPercent2 > 0 {
		pc.DiscountPercent2 = req.DiscountPercent2
	}
	if req.MinOrderAmount > 0 {
		pc.MinOrderAmount = req.MinOrderAmount
	}
	if req.RestaurantID > 0 {
		pc.RestaurantID = req.RestaurantID
	}
	if req.MaxDiscountAmount2 > 0 {
		pc.MaxDiscountAmount2 = req.MaxDiscountAmount2
	}
	if req.FlatDiscountAmount > 0 {
		pc.FlatDiscountAmount = req.FlatDiscountAmount
	}
	if req.FreeDelivery {
		pc.FreeDelivery = true
	}
	if req.Priority > 0 {
		pc.Priority = req.Priority
	}
	if req.UsageLimit > 0 {
		pc.UsageLimit = req.UsageLimit
	}
	if req.PerUserLimit > 0 {
		pc.PerUserLimit = req.PerUserLimit
	}
	if req.BuyQuantity > 0 {
		pc.BuyQuantity = req.BuyQuantity
	}
	if req.GetQuantity > 0 {
		pc.GetQuantity = req.GetQuantity
	}
	if req.GetDiscountPercent > 0 {
		pc.GetDiscountPercent = req.GetDiscountPercent
	}
	if req.TargetSegment != "" {
		pc.TargetSegment = req.TargetSegment
	}
	if req.ApplicableMenuItemID > 0 {
		pc.ApplicableMenuItemID = req.ApplicableMenuItemID
	}

	if err := s.repo.Update(ctx, pc); err != nil {
		return nil, err
	}
	return pc, nil
}

// PromoBannerService handles promo banner business logic.
type PromoBannerService struct {
	repo repository.PromoBannerRepository
}

// NewPromoBannerService creates a new PromoBannerService.
func NewPromoBannerService(repo repository.PromoBannerRepository) *PromoBannerService {
	return &PromoBannerService{repo: repo}
}

// Create creates a new promo banner.
func (s *PromoBannerService) Create(ctx context.Context, req *CreatePromoBannerRequest) (*entity.PromoBanner, error) {
	if req.Name == "" {
		return nil, errors.New("banner name is required")
	}
	pb := &entity.PromoBanner{
		Name:       req.Name,
		ImageURL:   req.ImageURL,
		CampaignID: req.CampaignID,
		Active:     req.Active,
		CreatedAt:  time.Now(),
	}
	if err := s.repo.Create(ctx, pb); err != nil {
		return nil, err
	}
	return pb, nil
}

// GetByID returns a promo banner by ID.
func (s *PromoBannerService) GetByID(ctx context.Context, id int64) (*entity.PromoBanner, error) {
	return s.repo.FindByID(ctx, id)
}

// ListActive returns active promo banners.
func (s *PromoBannerService) ListActive(ctx context.Context, offset, limit int) ([]*entity.PromoBanner, error) {
	return s.repo.FindActive(ctx, offset, limit)
}

// Update updates a promo banner.
func (s *PromoBannerService) Update(ctx context.Context, id int64, req *UpdatePromoBannerRequest) (*entity.PromoBanner, error) {
	pb, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Name != "" {
		pb.Name = req.Name
	}
	if req.ImageURL != "" {
		pb.ImageURL = req.ImageURL
	}
	if req.CampaignID > 0 {
		pb.CampaignID = req.CampaignID
	}
	pb.Active = req.Active
	if err := s.repo.Update(ctx, pb); err != nil {
		return nil, err
	}
	return pb, nil
}

// Delete deletes a promo banner.
func (s *PromoBannerService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

// CreatePromoBannerRequest represents a promo banner creation request.
type CreatePromoBannerRequest struct {
	Name       string `json:"name" validate:"required,max=200"`
	ImageURL   string `json:"image_url,omitempty" db:"image_url"`
	CampaignID int64  `json:"campaign_id,omitempty" db:"campaign_id"`
	Active     bool   `json:"active" db:"active"`
}

// UpdatePromoBannerRequest represents a promo banner update request.
type UpdatePromoBannerRequest struct {
	Name       string `json:"name,omitempty"`
	ImageURL   string `json:"image_url,omitempty"`
	CampaignID int64  `json:"campaign_id,omitempty"`
	Active     bool   `json:"active"`
}

// MenuItemRatingService handles menu item rating business logic.
type MenuItemRatingService struct {
	repo repository.MenuItemRatingRepository
}

// NewMenuItemRatingService creates a new MenuItemRatingService.
func NewMenuItemRatingService(repo repository.MenuItemRatingRepository) *MenuItemRatingService {
	return &MenuItemRatingService{repo: repo}
}

// Create creates a new menu item rating.
func (s *MenuItemRatingService) Create(ctx context.Context, req *CreateMenuItemRatingRequest) (*entity.MenuItemRating, error) {
	if req.MenuItemID <= 0 {
		return nil, errors.New("menu item ID is required")
	}
	if req.CustomerID <= 0 {
		return nil, errors.New("customer ID is required")
	}
	if req.Rating < 1 || req.Rating > 5 {
		return nil, errors.New("rating must be between 1 and 5")
	}

	mir := &entity.MenuItemRating{
		MenuItemID: req.MenuItemID,
		CustomerID: req.CustomerID,
		Rating:     req.Rating,
		CreatedAt:  time.Now(),
	}

	if err := s.repo.Create(ctx, mir); err != nil {
		return nil, err
	}
	return mir, nil
}

// GetByID returns a menu item rating by ID.
func (s *MenuItemRatingService) GetByID(ctx context.Context, id int64) (*entity.MenuItemRating, error) {
	return s.repo.FindByID(ctx, id)
}

// FindByMenuItemID returns ratings for a menu item.
func (s *MenuItemRatingService) FindByMenuItemID(ctx context.Context, menuItemID int64, offset, limit int) ([]*entity.MenuItemRating, error) {
	return s.repo.FindByMenuItemID(ctx, menuItemID, offset, limit)
}

// FindByCustomerID returns ratings for a customer.
func (s *MenuItemRatingService) FindByCustomerID(ctx context.Context, customerID int64, offset, limit int) ([]*entity.MenuItemRating, error) {
	return s.repo.FindByCustomerID(ctx, customerID, offset, limit)
}

// CreateInventoryAlertRequest represents an inventory alert creation request.
type CreateInventoryAlertRequest struct {
	MenuItemID   int64   `json:"menu_item_id" db:"menu_item_id"`
	Threshold    int     `json:"threshold" db:"threshold"`
	CurrentStock int     `json:"current_stock" db:"current_stock"`
	AlertType    string  `json:"alert_type" db:"alert_type"`
}

// CreateDynamicPricingRuleRequest represents a dynamic pricing rule creation request.
type CreateDynamicPricingRuleRequest struct {
	RestaurantID int64   `json:"restaurant_id" validate:"required"`
	RuleName     string  `json:"rule_name" validate:"required,max=100"`
	Multiplier   float64 `json:"multiplier" db:"multiplier" validate:"required,gt=0"`
	StartTime    string  `json:"start_time" db:"start_time"`
	EndTime      string  `json:"end_time" db:"end_time"`
}

// UpdateDynamicPricingRuleRequest represents a dynamic pricing rule update request.
type UpdateDynamicPricingRuleRequest struct {
	RuleName   string  `json:"rule_name,omitempty"`
	Multiplier float64 `json:"multiplier,omitempty" db:"multiplier"`
	StartTime  string  `json:"start_time,omitempty" db:"start_time"`
	EndTime    string  `json:"end_time,omitempty" db:"end_time"`
	Active     bool    `json:"active" db:"active"`
}

// CreateExperimentExposureRequest represents an experiment exposure creation request.
type CreateExperimentExposureRequest struct {
	ExperimentKey string `json:"experiment_key" validate:"required"`
	CustomerID    int64  `json:"customer_id" validate:"required"`
	Variant       string `json:"variant" validate:"required"`
	Bucket        int    `json:"bucket" db:"bucket"`
}

// CreateCampaignUsageRequest represents a campaign usage creation request.
type CreateCampaignUsageRequest struct {
	CampaignID   int64  `json:"campaign_id" validate:"required"`
	CustomerID   int64  `json:"customer_id" validate:"required"`
	OrderID      int64  `json:"order_id,omitempty" db:"order_id"`
}

// CreateMenuItemRatingRequest represents a menu item rating creation request.
type CreateMenuItemRatingRequest struct {
	MenuItemID int64   `json:"menu_item_id" validate:"required"`
	CustomerID int64   `json:"customer_id" validate:"required"`
	Rating     int     `json:"rating" validate:"required,min=1,max=5"`
}

// CreateMenuVersionRequest represents a menu version creation request.
type CreateMenuVersionRequest struct {
	RestaurantID  int64  `json:"restaurant_id" validate:"required"`
	Version       int    `json:"version" validate:"required"`
	Label         string `json:"label,omitempty"`
	SnapshotJSON  string `json:"snapshot_json,omitempty"`
}

// CreatePromotionCampaignRequest represents a promotion campaign creation request.
type CreatePromotionCampaignRequest struct {
	Name                string    `json:"name" validate:"required,max=200"`
	Description           string    `json:"description,omitempty" db:"description"`
	DiscountPercent       float64   `json:"discount_percent" db:"discount_percent"`
	MaxDiscount           float64   `json:"max_discount,omitempty" db:"max_discount"`
	StartsAt              time.Time `json:"starts_at" db:"starts_at"`
	EndsAt                time.Time `json:"ends_at" db:"ends_at"`
	Active                bool      `json:"active" db:"active"`
	CampaignType          string    `json:"campaign_type" db:"campaign_type"`
	DiscountPercent2      float64   `json:"discount_percent2,omitempty" db:"discount_percent2"`
	MinOrderAmount        float64   `json:"min_order_amount,omitempty" db:"min_order_amount"`
	RestaurantID          int64     `json:"restaurant_id,omitempty" db:"restaurant_id"`
	MaxDiscountAmount2    float64   `json:"max_discount_amount,omitempty" db:"max_discount_amount"`
	FlatDiscountAmount    float64   `json:"flat_discount_amount,omitempty" db:"flat_discount_amount"`
	FreeDelivery          bool      `json:"free_delivery" db:"free_delivery"`
	Priority              int       `json:"priority" db:"priority"`
	UsageLimit            int       `json:"usage_limit,omitempty" db:"usage_limit"`
	PerUserLimit          int       `json:"per_user_limit,omitempty" db:"per_user_limit"`
	BuyQuantity           int       `json:"buy_quantity,omitempty" db:"buy_quantity"`
	GetQuantity           int       `json:"get_quantity,omitempty" db:"get_quantity"`
	GetDiscountPercent    float64   `json:"get_discount_percent,omitempty" db:"get_discount_percent"`
	TargetSegment         string    `json:"target_segment" db:"target_segment"`
	ApplicableMenuItemID  int64     `json:"applicable_menu_item_id,omitempty" db:"applicable_menu_item_id"`
}

// UpdatePromotionCampaignRequest represents a promotion campaign update request.
type UpdatePromotionCampaignRequest struct {
	Name                string    `json:"name,omitempty"`
	Description           string    `json:"description,omitempty"`
	DiscountPercent       float64   `json:"discount_percent,omitempty"`
	MaxDiscount           float64   `json:"max_discount,omitempty"`
	StartsAt              time.Time `json:"starts_at,omitempty"`
	EndsAt                time.Time `json:"ends_at,omitempty"`
	CampaignType          string    `json:"campaign_type,omitempty"`
	DiscountPercent2      float64   `json:"discount_percent2,omitempty" db:"discount_percent2"`
	MinOrderAmount        float64   `json:"min_order_amount,omitempty" db:"min_order_amount"`
	RestaurantID          int64     `json:"restaurant_id,omitempty" db:"restaurant_id"`
	MaxDiscountAmount2    float64   `json:"max_discount_amount,omitempty" db:"max_discount_amount"`
	FlatDiscountAmount    float64   `json:"flat_discount_amount,omitempty" db:"flat_discount_amount"`
	FreeDelivery          bool      `json:"free_delivery" db:"free_delivery"`
	Priority              int       `json:"priority" db:"priority"`
	UsageLimit            int       `json:"usage_limit,omitempty" db:"usage_limit"`
	PerUserLimit          int       `json:"per_user_limit,omitempty" db:"per_user_limit"`
	BuyQuantity           int       `json:"buy_quantity,omitempty" db:"buy_quantity"`
	GetQuantity           int       `json:"get_quantity,omitempty" db:"get_quantity"`
	GetDiscountPercent    float64   `json:"get_discount_percent,omitempty" db:"get_discount_percent"`
	TargetSegment         string    `json:"target_segment" db:"target_segment"`
	ApplicableMenuItemID  int64     `json:"applicable_menu_item_id,omitempty" db:"applicable_menu_item_id"`
	Active                bool      `json:"active" db:"active"`
}

// CreateMenuItemRequest represents a menu item creation request.
type CreateMenuItemRequest struct {
	RestaurantID int64   `json:"restaurant_id" validate:"required"`
	Name         string  `json:"name" validate:"required,max=200"`
	Description  string  `json:"description,omitempty" db:"description"`
	Price        float64 `json:"price" db:"price"`
	Category     string  `json:"category,omitempty" db:"category"`
	IsVeg        bool    `json:"is_veg" db:"is_veg"`
	IsSpicy      bool    `json:"is_spicy" db:"is_spicy"`
	ImageURL     string  `json:"image_url,omitempty" db:"image_url"`
}

// UpdateMenuItemRequest represents a menu item update request.
type UpdateMenuItemRequest struct {
	Name        string  `json:"name,omitempty"`
	Description string  `json:"description,omitempty"`
	Price       float64 `json:"price,omitempty"`
	Category    string  `json:"category,omitempty"`
	IsAvailable bool    `json:"is_available,omitempty"`
	IsVeg       bool    `json:"is_veg,omitempty"`
	IsSpicy     bool    `json:"is_spicy,omitempty"`
	ImageURL    string  `json:"image_url,omitempty"`
}

// CreateReviewRequest represents a review creation request.
type CreateReviewRequest struct {
	RestaurantID int64   `json:"restaurant_id" validate:"required"`
	CustomerID   string  `json:"customer_id" validate:"required"`
	Rating       int     `json:"rating" validate:"required,min=1,max=5"`
	Comment      string  `json:"comment,omitempty"`
}

// ModifyReviewRequest represents a review moderation request.
type ModifyReviewRequest struct {
	Status string `json:"status" validate:"required"`
}

// CreateCuisineRequest represents a cuisine creation request.
type CreateCuisineRequest struct {
	Name      string `json:"name" validate:"required,max=100"`
	IsActive  bool   `json:"is_active" db:"is_active"`
}