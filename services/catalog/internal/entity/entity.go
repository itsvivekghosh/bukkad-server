package entity

import (
	"time"
)

// Restaurant represents a restaurant entity.
type Restaurant struct {
	ID              int64     `json:"id" db:"id"`
	Name            string    `json:"name" db:"name"`
	Description     string    `json:"description,omitempty" db:"description"`
	CuisineID       int64     `json:"cuisine_id" db:"cuisine_id"`
	Address         string    `json:"address" db:"address"`
	Phone           string    `json:"phone" db:"phone"`
	ImageURL        string    `json:"image_url,omitempty" db:"image_url"`
	OpeningTime     string    `json:"opening_time,omitempty" db:"opening_time"`
	ClosingTime     string    `json:"closing_time,omitempty" db:"closing_time"`
	IsActive        bool      `json:"is_active" db:"is_active"`
	IsOpen          bool      `json:"is_open" db:"is_open"`
	IsPureVeg       bool      `json:"is_pure_veg" db:"is_pure_veg"`
	AvgRating       float64   `json:"avg_rating" db:"avg_rating"`
	TotalReviews    int       `json:"total_reviews" db:"total_reviews"`
	AverageDeliveryTime int    `json:"average_delivery_time,omitempty" db:"average_delivery_time"`
	MinimumOrderAmount float64 `json:"minimum_order_amount,omitempty" db:"minimum_order_amount"`
	DeliveryFee     float64   `json:"delivery_fee,omitempty" db:"delivery_fee"`
	FreeDeliveryAvailable bool  `json:"free_delivery_available" db:"free_delivery_available"`
	FreeDeliveryAbove float64 `json:"free_delivery_above,omitempty" db:"free_delivery_above"`
	CommissionPercent float64 `json:"commission_percent,omitempty" db:"commission_percent"`
	Latitude        float64   `json:"latitude,omitempty" db:"latitude"`
	Longitude       float64   `json:"longitude,omitempty" db:"longitude"`
	DeliveryRadiusKm int      `json:"delivery_radius_km,omitempty" db:"delivery_radius_km"`
	OwnerID         int64     `json:"owner_id,omitempty" db:"owner_id"`
	LicenseNumber   string    `json:"license_number,omitempty" db:"license_number"`
	FssaiNumber     string    `json:"fssai_number,omitempty" db:"fssai_number"`
	BusyMode        bool      `json:"busy_mode,omitempty" db:"busy_mode"`
	BusyUntil       string    `json:"busy_until,omitempty" db:"busy_until"`
	ExtraPrepMinutes int      `json:"extra_prep_minutes,omitempty" db:"extra_prep_minutes"`
	OnboardingStatus string   `json:"onboarding_status,omitempty" db:"onboarding_status"`
	OnboardingRejectionReason string `json:"onboarding_rejection_reason,omitempty" db:"onboarding_rejection_reason"`
	TenantID        int64     `json:"tenant_id,omitempty" db:"tenant_id"`
	Features        []string  `json:"features,omitempty" db:"features"`
	VirtualBrandName string   `json:"virtual_brand_name,omitempty" db:"virtual_brand_name"`
	GalleryImages   []string  `json:"gallery_images,omitempty" db:"gallery_images"`
	FoodTypes       []string  `json:"food_types,omitempty" db:"food_types"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

// MenuItem represents a menu item entity.
type MenuItem struct {
	ID          int64     `json:"id" db:"id"`
	RestaurantID int64    `json:"restaurant_id" db:"restaurant_id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description,omitempty" db:"description"`
	Price       float64   `json:"price" db:"price"`
	Category    string    `json:"category,omitempty" db:"category"`
	IsAvailable bool      `json:"is_available" db:"is_available"`
	IsVeg       bool      `json:"is_veg" db:"is_veg"`
	IsSpicy     bool      `json:"is_spicy" db:"is_spicy"`
	ImageURL    string    `json:"image_url,omitempty" db:"image_url"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// Cuisine represents a cuisine type.
type Cuisine struct {
	ID        int64     `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	IsActive  bool      `json:"is_active" db:"is_active"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// Category represents a menu category.
type Category struct {
	ID          int64     `json:"id" db:"id"`
	RestaurantID int64    `json:"restaurant_id" db:"restaurant_id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description,omitempty" db:"description"`
	IsActive    bool      `json:"is_active" db:"is_active"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// MenuCategory represents a menu category with display ordering.
type MenuCategory struct {
	ID           int64     `json:"id" db:"id"`
	RestaurantID int64     `json:"restaurant_id" db:"restaurant_id"`
	Name         string    `json:"name" db:"name"`
	Description  string    `json:"description,omitempty" db:"description"`
	DisplayOrder int       `json:"display_order" db:"display_order"`
	Active       bool      `json:"active" db:"active"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// Review represents a restaurant review.
type Review struct {
	ID          int64     `json:"id" db:"id"`
	RestaurantID int64    `json:"restaurant_id" db:"restaurant_id"`
	MenuItemID  int64     `json:"menu_item_id,omitempty" db:"menu_item_id"`
	CustomerID  string    `json:"customer_id" db:"customer_id"`
	Rating      int       `json:"rating" db:"rating"`
	Comment     string    `json:"comment,omitempty" db:"comment"`
	Status      string    `json:"status" db:"status"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// CustomizationChoice represents a customization choice for a menu item.
type CustomizationChoice struct {
	ID          int64     `json:"id" db:"id"`
	MenuItemID  int64     `json:"menu_item_id" db:"menu_item_id"`
	Name        string    `json:"name" db:"name"`
	IsRequired  bool      `json:"is_required" db:"is_required"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// CustomizationOption represents a customization option within a choice.
type CustomizationOption struct {
	ID          int64     `json:"id" db:"id"`
	ChoiceID    int64     `json:"choice_id" db:"choice_id"`
	Label       string    `json:"label" db:"label"`
	PriceDelta  float64   `json:"price_delta" db:"price_delta"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// DynamicPricingRule represents a dynamic pricing rule for a restaurant.
type DynamicPricingRule struct {
	ID          int64     `json:"id" db:"id"`
	RestaurantID int64    `json:"restaurant_id" db:"restaurant_id"`
	RuleName    string    `json:"rule_name" db:"rule_name"`
	Multiplier  float64   `json:"multiplier" db:"multiplier"`
	StartTime   string    `json:"start_time,omitempty" db:"start_time"`
	EndTime     string    `json:"end_time,omitempty" db:"end_time"`
	Active      bool      `json:"active" db:"active"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// ExperimentExposure represents an experiment exposure event.
type ExperimentExposure struct {
	ID            int64     `json:"id" db:"id"`
	ExperimentKey string    `json:"experiment_key" db:"experiment_key"`
	UserID        int64     `json:"user_id" db:"user_id"`
	Variant       string    `json:"variant" db:"variant"`
	Bucket        int       `json:"bucket" db:"bucket"`
	ExposedAt     time.Time `json:"exposed_at" db:"exposed_at"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
}

// InventoryAlert represents an inventory alert for a menu item.
type InventoryAlert struct {
	ID          int64     `json:"id" db:"id"`
	MenuItemID  int64     `json:"menu_item_id" db:"menu_item_id"`
	Threshold   int       `json:"threshold" db:"threshold"`
	CurrentStock int      `json:"current_stock" db:"current_stock"`
	AlertType   string    `json:"alert_type" db:"alert_type"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// MenuVersion represents a menu version snapshot.
type MenuVersion struct {
	ID          int64     `json:"id" db:"id"`
	RestaurantID int64    `json:"restaurant_id" db:"restaurant_id"`
	Version     int       `json:"version" db:"version"`
	Label       string    `json:"label,omitempty" db:"label"`
	SnapshotJSON string   `json:"snapshot_json,omitempty" db:"snapshot_json"`
	Status      string    `json:"status" db:"status"`
	PublishedAt  time.Time `json:"published_at,omitempty" db:"published_at"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// MenuVersionStatus represents menu version status.
type MenuVersionStatus string

const (
	MenuVersionStatusDraft    MenuVersionStatus = "DRAFT"
	MenuVersionStatusPublished MenuVersionStatus = "PUBLISHED"
)

// PromoBanner represents a promotional banner.
type PromoBanner struct {
	ID          int64     `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	ImageURL    string    `json:"image_url,omitempty" db:"image_url"`
	CampaignID  int64     `json:"campaign_id,omitempty" db:"campaign_id"`
	Active      bool      `json:"active" db:"active"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

// PromotionCampaign represents a promotion campaign.
type PromotionCampaign struct {
	ID                  int64     `json:"id" db:"id"`
	Name                string    `json:"name" db:"name"`
	Description         string    `json:"description,omitempty" db:"description"`
	DiscountPercent     float64   `json:"discount_percent" db:"discount_percent"`
	MaxDiscount         float64   `json:"max_discount,omitempty" db:"max_discount"`
	StartsAt            time.Time `json:"starts_at" db:"starts_at"`
	EndsAt              time.Time `json:"ends_at" db:"ends_at"`
	Active              bool      `json:"active" db:"active"`
	CampaignType        string    `json:"campaign_type" db:"campaign_type"`
	DiscountPercent2    float64   `json:"discount_percent2,omitempty" db:"discount_percent2"`
	MinOrderAmount      float64   `json:"min_order_amount,omitempty" db:"min_order_amount"`
	RestaurantID        int64     `json:"restaurant_id,omitempty" db:"restaurant_id"`
	MaxDiscountAmount2  float64   `json:"max_discount_amount,omitempty" db:"max_discount_amount"`
	FlatDiscountAmount  float64   `json:"flat_discount_amount,omitempty" db:"flat_discount_amount"`
	FreeDelivery        bool      `json:"free_delivery" db:"free_delivery"`
	Priority            int       `json:"priority" db:"priority"`
	UsageLimit          int       `json:"usage_limit,omitempty" db:"usage_limit"`
	PerUserLimit        int       `json:"per_user_limit,omitempty" db:"per_user_limit"`
	BuyQuantity         int       `json:"buy_quantity,omitempty" db:"buy_quantity"`
	GetQuantity         int       `json:"get_quantity,omitempty" db:"get_quantity"`
	GetDiscountPercent  float64   `json:"get_discount_percent,omitempty" db:"get_discount_percent"`
	TargetSegment       string    `json:"target_segment" db:"target_segment"`
	ApplicableMenuItemID int64    `json:"applicable_menu_item_id,omitempty" db:"applicable_menu_item_id"`
	CreatedAt           time.Time `json:"created_at" db:"created_at"`
}

// CampaignSegment represents a campaign target segment.
type CampaignSegment string

const (
	CampaignSegmentALL      CampaignSegment = "ALL"
	CampaignSegmentNewUser  CampaignSegment = "NEW_USER"
	CampaignSegmentVIP      CampaignSegment = "VIP"
)

// RestaurantOrderStat represents per-restaurant order statistics.
type RestaurantOrderStat struct {
	ID             int64     `json:"id" db:"id"`
	RestaurantID   int64     `json:"restaurant_id" db:"restaurant_id"`
	OrderCount     int       `json:"order_count" db:"order_count"`
	TotalAmount    float64   `json:"total_amount" db:"total_amount"`
	Currency       string    `json:"currency,omitempty" db:"currency"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
}

// CampaignUsage represents a campaign usage record.
type CampaignUsage struct {
	ID          int64     `json:"id" db:"id"`
	CampaignID  int64     `json:"campaign_id" db:"campaign_id"`
	CustomerID  int64     `json:"customer_id" db:"customer_id"`
	OrderID     int64     `json:"order_id,omitempty" db:"order_id"`
	UsedAt      time.Time `json:"used_at" db:"used_at"`
}

// MenuItemRating represents a menu item rating.
type MenuItemRating struct {
	ID          int64     `json:"id" db:"id"`
	MenuItemID  int64     `json:"menu_item_id" db:"menu_item_id"`
	CustomerID  int64     `json:"customer_id" db:"customer_id"`
	Rating      int       `json:"rating" db:"rating"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

const (
	// ReviewStatusPending is the status for a review awaiting moderation.
	ReviewStatusPending = "pending"
	// ReviewStatusApproved is the status for an approved review.
	ReviewStatusApproved = "approved"
	// ReviewStatusRejected is the status for a rejected review.
	ReviewStatusRejected = "rejected"
)

// OnboardingStatus represents the onboarding status of a restaurant.
type OnboardingStatus string

const (
	OnboardingStatusPendingVerification OnboardingStatus = "PENDING_VERIFICATION"
	OnboardingStatusApproved            OnboardingStatus = "APPROVED"
	OnboardingStatusRejected            OnboardingStatus = "REJECTED"
	OnboardingStatusSuspended           OnboardingStatus = "SUSPENDED"
)

// NewUUID generates a new UUID string.
func NewUUID() string {
	return "uuid-" + time.Now().Format("20060102150405")
}