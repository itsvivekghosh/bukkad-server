package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Restaurant represents a restaurant
type Restaurant struct {
	ID               uuid.UUID        `json:"id" db:"id"`
	Name             string           `json:"name" db:"name"`
	Description      *string          `json:"description,omitempty" db:"description"`
	Address          string           `json:"address" db:"address"`
	City             string           `json:"city" db:"city"`
	State            string           `json:"state" db:"state"`
	Pincode          *string          `json:"pincode,omitempty" db:"pincode"`
	Latitude         *decimal.Decimal `json:"latitude,omitempty" db:"latitude"`
	Longitude        *decimal.Decimal `json:"longitude,omitempty" db:"longitude"`
	Phone            *string          `json:"phone,omitempty" db:"phone"`
	Email            *string          `json:"email,omitempty" db:"email"`
	ImageURL         *string          `json:"image_url,omitempty" db:"image_url"`
	IsActive         bool             `json:"is_active" db:"is_active"`
	IsOpen           bool             `json:"is_open" db:"is_open"`
	Rating           *decimal.Decimal `json:"rating,omitempty" db:"rating"`
	ReviewCount      *int             `json:"review_count,omitempty" db:"review_count"`
	MinOrder         *decimal.Decimal `json:"min_order,omitempty" db:"min_order"`
	DeliveryFee      *decimal.Decimal `json:"delivery_fee,omitempty" db:"delivery_fee"`
	DeliveryTime     *int             `json:"delivery_time,omitempty" db:"delivery_time"`
	Cuisines         []string         `json:"cuisines,omitempty" db:"cuisines"`
	Tags             []string         `json:"tags,omitempty" db:"tags"`
	OpeningHours     *string          `json:"opening_hours,omitempty" db:"opening_hours"`
	OwnerID          *int64           `json:"owner_id,omitempty" db:"owner_id"`
	BusyMode         bool             `json:"busy_mode" db:"busy_mode"`
	BusyUntil        *time.Time       `json:"busy_until,omitempty" db:"busy_until"`
	CommissionRate   *decimal.Decimal `json:"commission_rate,omitempty" db:"commission_rate"`
	OnboardingStatus *string          `json:"onboarding_status,omitempty" db:"onboarding_status"`
	CreatedAt        time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at" db:"updated_at"`
}

// Customer represents a restaurant customer/owner
type Customer struct {
	ID        uuid.UUID `json:"id" db:"id"`
	Email     string    `json:"email" db:"email"`
	FirstName string    `json:"first_name" db:"first_name"`
	LastName  string    `json:"last_name" db:"last_name"`
	Phone     string    `json:"phone,omitempty" db:"phone"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// Cuisine represents a cuisine type
type Cuisine struct {
	ID        uuid.UUID `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	ImageURL  *string   `json:"image_url,omitempty" db:"image_url"`
	IsActive  bool      `json:"is_active" db:"is_active"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// Category represents a menu category
type Category struct {
	ID           uuid.UUID `json:"id" db:"id"`
	RestaurantID uuid.UUID `json:"restaurant_id" db:"restaurant_id"`
	Name         string    `json:"name" db:"name"`
	Description  *string   `json:"description,omitempty" db:"description"`
	ImageURL     *string   `json:"image_url,omitempty" db:"image_url"`
	SortOrder    int       `json:"sort_order" db:"sort_order"`
	IsActive     bool      `json:"is_active" db:"is_active"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// MenuItem represents a menu item
type MenuItem struct {
	ID            uuid.UUID        `json:"id" db:"id"`
	RestaurantID  uuid.UUID        `json:"restaurant_id" db:"restaurant_id"`
	CategoryID    uuid.UUID        `json:"category_id" db:"category_id"`
	Name          string           `json:"name" db:"name"`
	Description   *string          `json:"description,omitempty" db:"description"`
	ImageURL      *string          `json:"image_url,omitempty" db:"image_url"`
	Price         decimal.Decimal  `json:"price" db:"price"`
	OriginalPrice *decimal.Decimal `json:"original_price,omitempty" db:"original_price"`
	IsVeg         bool             `json:"is_veg" db:"is_veg"`
	IsActive      bool             `json:"is_active" db:"is_active"`
	IsAvailable   bool             `json:"is_available" db:"is_available"`
	SortOrder     int              `json:"sort_order" db:"sort_order"`
	Tags          []string         `json:"tags,omitempty" db:"tags"`
	NutritionInfo NutritionInfo    `json:"nutrition_info,omitempty" db:"nutrition_info"`
	CreatedAt     time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at" db:"updated_at"`
}

// NutritionInfo represents nutritional information
type NutritionInfo struct {
	Calories      int     `json:"calories,omitempty"`
	Protein       float64 `json:"protein,omitempty"`
	Carbohydrates float64 `json:"carbohydrates,omitempty"`
	Fat           float64 `json:"fat,omitempty"`
	Fiber         float64 `json:"fiber,omitempty"`
	Sugar         float64 `json:"sugar,omitempty"`
	Sodium        float64 `json:"sodium,omitempty"`
}

// MenuItemVariant represents a variant of a menu item
type MenuItemVariant struct {
	ID         uuid.UUID       `json:"id" db:"id"`
	MenuItemID uuid.UUID       `json:"menu_item_id" db:"menu_item_id"`
	Name       string          `json:"name" db:"name"`
	Price      decimal.Decimal `json:"price" db:"price"`
	IsDefault  bool            `json:"is_default" db:"is_default"`
	IsActive   bool            `json:"is_active" db:"is_active"`
	SortOrder  int             `json:"sort_order" db:"sort_order"`
	CreatedAt  time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at" db:"updated_at"`
}

// Inventory represents inventory for a menu item
type Inventory struct {
	ID                uuid.UUID `json:"id" db:"id"`
	MenuItemID        uuid.UUID `json:"menu_item_id" db:"menu_item_id"`
	Quantity          int       `json:"quantity" db:"quantity"`
	ReservedQty       int       `json:"reserved_qty" db:"reserved_qty"`
	LowStockThreshold int       `json:"low_stock_threshold" db:"low_stock_threshold"`
	IsTracked         bool      `json:"is_tracked" db:"is_tracked"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time `json:"updated_at" db:"updated_at"`
}

// RestaurantSearchFilter represents filters for restaurant search
type RestaurantSearchFilter struct {
	Query           string
	Cuisines        []string
	Tags            []string
	Latitude        decimal.Decimal
	Longitude       decimal.Decimal
	RadiusKm        float64
	MinRating       float64
	MaxDeliveryTime int
	IsOpen          *bool
	MinOrder        decimal.Decimal
	MaxDeliveryFee  decimal.Decimal
	Page            int
	PageSize        int
	SortBy          string // rating, delivery_time, delivery_fee, min_order
	SortOrder       string // asc, desc
}

// MenuItemSearchFilter represents filters for menu item search
type MenuItemSearchFilter struct {
	Query        string
	RestaurantID uuid.UUID
	CategoryID   uuid.UUID
	IsVeg        *bool
	MinPrice     decimal.Decimal
	MaxPrice     decimal.Decimal
	Tags         []string
	IsAvailable  *bool
	Page         int
	PageSize     int
	SortBy       string // price, rating, name
	SortOrder    string // asc, desc
}

// ReviewStatus represents the moderation status of a review.
type ReviewStatus string

const (
	ReviewStatusPending  ReviewStatus = "PENDING"
	ReviewStatusApproved ReviewStatus = "APPROVED"
	ReviewStatusRejected ReviewStatus = "REJECTED"
)

// Review represents a customer review for a restaurant (extends Rating with
// food/delivery ratings, images, and owner response).
type Review struct {
	ID             uuid.UUID    `json:"id" db:"id"`
	RestaurantID   uuid.UUID    `json:"restaurant_id" db:"restaurant_id"`
	CustomerID     uuid.UUID    `json:"customer_id" db:"customer_id"`
	MenuItemID     *uuid.UUID   `json:"menu_item_id,omitempty" db:"menu_item_id"`
	OrderID        *uuid.UUID   `json:"order_id,omitempty" db:"order_id"`
	Rating         int          `json:"rating" db:"rating"`             // 1-5 overall
	Comment        string       `json:"comment,omitempty" db:"comment"` // text body
	FoodRating     *int         `json:"food_rating,omitempty" db:"food_rating"`
	DeliveryRating *int         `json:"delivery_rating,omitempty" db:"delivery_rating"`
	Images         []string     `json:"images,omitempty" db:"images"`
	Status         ReviewStatus `json:"status" db:"status"`
	OwnerResponse  string       `json:"owner_response,omitempty" db:"owner_response"`
	CreatedAt      time.Time    `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at" db:"updated_at"`
}

// ReviewFilter represents filters for listing reviews.
type ReviewFilter struct {
	RestaurantID uuid.UUID
	CustomerID   *uuid.UUID
	Status       *ReviewStatus
	Page         int
	PageSize     int
	SortBy       string // created_at, rating
	SortOrder    string // asc, desc
}

// Rating represents a rating/review for a restaurant or menu item
type Rating struct {
	ID           uuid.UUID       `json:"id" db:"id"`
	UserID       uuid.UUID       `json:"user_id" db:"user_id"`
	EntityType   string          `json:"entity_type" db:"entity_type"` // restaurant, menu_item
	EntityID     uuid.UUID       `json:"entity_id" db:"entity_id"`
	Rating       decimal.Decimal `json:"rating" db:"rating"`
	Title        string          `json:"title,omitempty" db:"title"`
	Content      string          `json:"content,omitempty" db:"content"`
	Photos       []string        `json:"photos,omitempty" db:"photos"`
	IsVerified   bool            `json:"is_verified" db:"is_verified"`
	IsAnonymous  bool            `json:"is_anonymous" db:"is_anonymous"`
	HelpfulCount int             `json:"helpful_count" db:"helpful_count"`
	Status       string          `json:"status" db:"status"` // pending, approved, rejected
	CreatedAt    time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at" db:"updated_at"`
}

// Image represents an image for a restaurant or menu item
type Image struct {
	ID         uuid.UUID `json:"id" db:"id"`
	EntityType string    `json:"entity_type" db:"entity_type"` // restaurant, menu_item
	EntityID   uuid.UUID `json:"entity_id" db:"entity_id"`
	URL        string    `json:"url" db:"url"`
	AltText    string    `json:"alt_text,omitempty" db:"alt_text"`
	SortOrder  int       `json:"sort_order" db:"sort_order"`
	IsPrimary  bool      `json:"is_primary" db:"is_primary"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

// SearchFilter represents a generic search filter
type SearchFilter struct {
	Query       string
	EntityTypes []string
	UserID      *uuid.UUID
	Status      *string
	Rating      *int
	DateFrom    *time.Time
	DateTo      *time.Time
	Tags        []string
	Page        int
	PageSize    int
	SortBy      string
	SortOrder   string
	Latitude    *decimal.Decimal
	Longitude   *decimal.Decimal
	RadiusKm    *float64
}

// MenuCategory represents a menu grouping inside a restaurant. It is a
// first-class catalog entity (menu_categories) distinct from the legacy
// Category that backs the categories table.
type MenuCategory struct {
	ID           uuid.UUID `json:"id" db:"id"`
	RestaurantID uuid.UUID `json:"restaurant_id" db:"restaurant_id"`
	Name         string    `json:"name" db:"name"`
	Description  string    `json:"description,omitempty" db:"description"`
	DisplayOrder int       `json:"display_order" db:"display_order"`
	IsActive     bool      `json:"is_active" db:"is_active"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// MenuCategoryFilter represents filters for listing menu categories.
type MenuCategoryFilter struct {
	RestaurantID uuid.UUID
	IsActive     *bool
	Page         int
	PageSize     int
	SortBy       string // display_order, name
	SortOrder    string // asc, desc
}

// InventoryReservation represents a held stock reservation against a menu
// item's inventory. A reservation moves inventory from available to reserved
// until it is released (checkout confirmed/cancelled) or expires.
type InventoryReservation struct {
	ID         uuid.UUID  `json:"id" db:"id"`
	MenuItemID uuid.UUID  `json:"menu_item_id" db:"menu_item_id"`
	Quantity   int        `json:"quantity" db:"quantity"`
	Status     string     `json:"status" db:"status"` // active, released, expired
	ExpiresAt  *time.Time `json:"expires_at,omitempty" db:"expires_at"`
	CreatedAt  time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at" db:"updated_at"`
}

// RestaurantPromotion represents a promotion campaign that can be evaluated
// against a cart to produce a discount. It is the Go port of the Java
// PromotionCampaign entity.
type RestaurantPromotion struct {
	ID                   uuid.UUID       `json:"id" db:"id"`
	RestaurantID         *uuid.UUID      `json:"restaurant_id,omitempty" db:"restaurant_id"` // nil = all restaurants
	Name                 string          `json:"name" db:"name"`
	Description          string          `json:"description,omitempty" db:"description"`
	CampaignType         string          `json:"campaign_type" db:"campaign_type"` // PERCENTAGE, FLAT, FREE_DELIVERY, BUY_X_GET_Y
	DiscountPercent      decimal.Decimal `json:"discount_percent" db:"discount_percent"`
	FlatDiscountAmount   decimal.Decimal `json:"flat_discount_amount" db:"flat_discount_amount"`
	MaxDiscountAmount    decimal.Decimal `json:"max_discount_amount" db:"max_discount_amount"`
	MinOrderAmount       decimal.Decimal `json:"min_order_amount" db:"min_order_amount"`
	FreeDelivery         bool            `json:"free_delivery" db:"free_delivery"`
	Priority             int             `json:"priority" db:"priority"`
	UsageLimit           *int            `json:"usage_limit,omitempty" db:"usage_limit"`
	PerUserLimit         int             `json:"per_user_limit" db:"per_user_limit"`
	BuyQuantity          *int            `json:"buy_quantity,omitempty" db:"buy_quantity"`
	GetQuantity          *int            `json:"get_quantity,omitempty" db:"get_quantity"`
	GetDiscountPercent   decimal.Decimal `json:"get_discount_percent" db:"get_discount_percent"`
	ApplicableMenuItemID *uuid.UUID      `json:"applicable_menu_item_id,omitempty" db:"applicable_menu_item_id"`
	StartsAt             time.Time       `json:"starts_at" db:"starts_at"`
	EndsAt               time.Time       `json:"ends_at" db:"ends_at"`
	IsActive             bool            `json:"is_active" db:"is_active"`
	CreatedAt            time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt            time.Time       `json:"updated_at" db:"updated_at"`
}

// RestaurantExperiment represents a user's exposure to an experiment variant
// (the Go port of the Java ExperimentExposure entity). The unique key is
// (experiment_key, user_id).
type RestaurantExperiment struct {
	ID            uuid.UUID `json:"id" db:"id"`
	ExperimentKey string    `json:"experiment_key" db:"experiment_key"`
	UserID        uuid.UUID `json:"user_id" db:"user_id"`
	Variant       string    `json:"variant" db:"variant"`
	Bucket        int       `json:"bucket" db:"bucket"`
	ExposedAt     time.Time `json:"exposed_at" db:"exposed_at"`
}

// MenuVersion is a versioned snapshot of a restaurant's menu, used for
// audit/rollback (the Go port of the Java MenuVersion entity).
type MenuVersion struct {
	ID           uuid.UUID  `json:"id" db:"id"`
	RestaurantID uuid.UUID  `json:"restaurant_id" db:"restaurant_id"`
	Version      int        `json:"version" db:"version"`
	Label        string     `json:"label,omitempty" db:"label"`
	SnapshotJSON string     `json:"snapshot_json" db:"snapshot_json"`
	Status       string     `json:"status" db:"status"` // DRAFT, PUBLISHED
	PublishedAt  *time.Time `json:"published_at,omitempty" db:"published_at"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
}

// MenuVersion status constants.
const (
	MenuVersionStatusDraft     = "DRAFT"
	MenuVersionStatusPublished = "PUBLISHED"
)

// Reservation status constants.
const (
	ReservationStatusActive   = "active"
	ReservationStatusReleased = "released"
	ReservationStatusExpired  = "expired"
)

// AutocompleteSuggestion is a ranked menu-name suggestion returned to the
// client by the autocomplete endpoint.
type AutocompleteSuggestion struct {
	Text  string  `json:"text"`
	Score float64 `json:"score"`
}

// FeedItem is a public restaurant projection used by the home/mobile feed.
type FeedItem struct {
	ID          uuid.UUID        `json:"id" db:"id"`
	Name        string           `json:"name" db:"name"`
	Address     string           `json:"address" db:"address"`
	ImageURL    *string          `json:"image_url,omitempty" db:"image_url"`
	Rating      *decimal.Decimal `json:"rating,omitempty" db:"rating"`
	ReviewCount *int             `json:"review_count,omitempty" db:"review_count"`
	IsOpen      bool             `json:"is_open" db:"is_open"`
	Score       float64          `json:"score"`
}

// CartItem is a single line of a cart used during promotion evaluation.
type CartItem struct {
	MenuItemID uuid.UUID       `json:"menu_item_id" binding:"required"`
	Name       string          `json:"name,omitempty"`
	Price      decimal.Decimal `json:"price"`
	Quantity   int             `json:"quantity"`
}

// PromotionEvaluateRequest is the request body for evaluating the best
// promotion for a cart.
type PromotionEvaluateRequest struct {
	RestaurantID uuid.UUID       `json:"restaurant_id" binding:"required"`
	Subtotal     decimal.Decimal `json:"subtotal"`
	CustomerID   *uuid.UUID      `json:"customer_id,omitempty"`
	CartItems    []CartItem      `json:"cart_items"`
}

// PromotionDiscountResult is the best discount that applies to a cart.
type PromotionDiscountResult struct {
	CampaignID     *uuid.UUID      `json:"campaign_id,omitempty"`
	DiscountAmount decimal.Decimal `json:"discount_amount"`
	FreeDelivery   bool            `json:"free_delivery"`
}

// StockReservationItem is a single line in a stock reservation request.
type StockReservationItem struct {
	MenuItemID uuid.UUID `json:"menu_item_id" binding:"required"`
	Name       string    `json:"name,omitempty"`
	Quantity   int       `json:"quantity" binding:"required,min=1"`
}

// StockReservationRequest is the request body for reserve/release operations.
type StockReservationRequest struct {
	Items []StockReservationItem `json:"items" binding:"required,min=1,dive"`
}

// PromoBanner represents a promotional banner displayed on the home feed.
type PromoBanner struct {
	ID         uuid.UUID  `json:"id" db:"id"`
	Title      string     `json:"title" db:"title"`
	ImageURL   *string    `json:"image_url,omitempty" db:"image_url"`
	CampaignID *uuid.UUID `json:"campaign_id,omitempty" db:"campaign_id"`
	IsActive   bool       `json:"is_active" db:"is_active"`
	CreatedAt  time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at" db:"updated_at"`
}

// SearchSuggestion represents a unified autocomplete suggestion with type.
type SearchSuggestion struct {
	Text string `json:"text"`
	Type string `json:"type"` // RESTAURANT, MENU_ITEM
}

// UnifiedSearchResponse represents search results across restaurants and menu items.
type UnifiedSearchResponse struct {
	Restaurants     []*RestaurantSearchResult `json:"restaurants"`
	MenuItems       []*MenuItemSearchResult   `json:"menu_items"`
	RestaurantCount int                       `json:"restaurant_count"`
	MenuItemCount   int                       `json:"menu_item_count"`
}

// RestaurantSearchResult represents a restaurant in search results.
type RestaurantSearchResult struct {
	ID             uuid.UUID        `json:"id"`
	Name           string           `json:"name"`
	Description    string           `json:"description,omitempty"`
	ImageURL       *string          `json:"image_url,omitempty"`
	IsOpen         bool             `json:"is_open"`
	IsActive       bool             `json:"is_active"`
	AverageRating  *decimal.Decimal `json:"average_rating,omitempty"`
	TotalReviews   *int             `json:"total_reviews,omitempty"`
	CuisineSummary string           `json:"cuisine_summary,omitempty"`
	DistanceKm     *float64         `json:"distance_km,omitempty"`
}

// MenuItemSearchResult represents a menu item in search results.
type MenuItemSearchResult struct {
	ID                   uuid.UUID        `json:"id"`
	Name                 string           `json:"name"`
	Description          *string          `json:"description,omitempty"`
	CategoryName         string           `json:"category_name,omitempty"`
	Price                decimal.Decimal  `json:"price"`
	OriginalPrice        *decimal.Decimal `json:"original_price,omitempty"`
	DiscountPercentage   *decimal.Decimal `json:"discount_percentage,omitempty"`
	Available            bool             `json:"available"`
	FoodType             string           `json:"food_type,omitempty"` // VEG, NON_VEG
	IsVeg                bool             `json:"is_veg"`
	ImageURL             *string          `json:"image_url,omitempty"`
	PreparationTime      int              `json:"preparation_time,omitempty"`
	Bestseller           bool             `json:"bestseller"`
	RestaurantName       string           `json:"restaurant_name,omitempty"`
	RestaurantDistanceKm *float64         `json:"restaurant_distance_km,omitempty"`
}

// ============================================================================
// Dynamic Pricing / Inventory Alert / Tenant / Bulk Models
// ============================================================================

type DynamicPricingRule struct {
	ID           uuid.UUID       `json:"id" db:"id"`
	RestaurantID uuid.UUID       `json:"restaurant_id" db:"restaurant_id"`
	Name         string          `json:"name" db:"name"`
	Multiplier   decimal.Decimal `json:"multiplier" db:"multiplier"`
	IsActive     bool            `json:"is_active" db:"is_active"`
	CreatedAt    time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at" db:"updated_at"`
}

type InventoryAlert struct {
	ID           uuid.UUID `json:"id" db:"id"`
	MenuItemID   uuid.UUID `json:"menu_item_id" db:"menu_item_id"`
	CurrentStock int       `json:"current_stock" db:"current_stock"`
	Threshold    int       `json:"threshold" db:"threshold"`
	Acknowledged bool      `json:"acknowledged" db:"acknowledged"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

type Tenant struct {
	ID        uuid.UUID `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Slug      string    `json:"slug" db:"slug"`
	IsActive  bool      `json:"is_active" db:"is_active"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type BulkMenuItem struct {
	ID        int64           `json:"id"`
	Name      string          `json:"name"`
	Price     decimal.Decimal `json:"price"`
	Available bool            `json:"available"`
}

// CommissionTier represents a commission tier
type CommissionTier struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Rate      float64 `json:"rate"`
	MinOrders int     `json:"min_orders"`
	MaxOrders int     `json:"max_orders"`
}

// RestaurantCommission represents commission details for a restaurant
type RestaurantCommission struct {
	RestaurantID   uuid.UUID `json:"restaurant_id"`
	CommissionRate float64   `json:"commission_rate"`
	Tier           string    `json:"tier"`
	TotalEarnings  float64   `json:"total_earnings"`
	PendingPayout  float64   `json:"pending_payout"`
}

// ============================================================================
// Missing Entities for Search, Customizations, Experiments
// ============================================================================

// MenuItemSearchEntity represents a menu item in search index
type MenuItemSearchEntity struct {
	ID              uuid.UUID        `json:"id" db:"id"`
	RestaurantID    uuid.UUID        `json:"restaurant_id" db:"restaurant_id"`
	Name            string           `json:"name" db:"name"`
	Description     *string          `json:"description,omitempty" db:"description"`
	CategoryID      uuid.UUID        `json:"category_id" db:"category_id"`
	CategoryName    string           `json:"category_name" db:"category_name"`
	Price           decimal.Decimal  `json:"price" db:"price"`
	OriginalPrice   *decimal.Decimal `json:"original_price,omitempty" db:"original_price"`
	IsVeg           bool             `json:"is_veg" db:"is_veg"`
	IsAvailable     bool             `json:"is_available" db:"is_available"`
	ImageURL        *string          `json:"image_url,omitempty" db:"image_url"`
	Rating          *decimal.Decimal `json:"rating,omitempty" db:"rating"`
	ReviewCount     int              `json:"review_count" db:"review_count"`
	PreparationTime int              `json:"preparation_time" db:"preparation_time"`
	Tags            []string         `json:"tags,omitempty" db:"tags"`
	CreatedAt       time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at" db:"updated_at"`
}

// RestaurantSearchEntity represents a restaurant in search index
type RestaurantSearchEntity struct {
	ID           uuid.UUID        `json:"id" db:"id"`
	Name         string           `json:"name" db:"name"`
	Description  *string          `json:"description,omitempty" db:"description"`
	Address      string           `json:"address" db:"address"`
	City         string           `json:"city" db:"city"`
	State        string           `json:"state" db:"state"`
	Pincode      *string          `json:"pincode,omitempty" db:"pincode"`
	Latitude     *decimal.Decimal `json:"latitude,omitempty" db:"latitude"`
	Longitude    *decimal.Decimal `json:"longitude,omitempty" db:"longitude"`
	Phone        *string          `json:"phone,omitempty" db:"phone"`
	Email        *string          `json:"email,omitempty" db:"email"`
	ImageURL     *string          `json:"image_url,omitempty" db:"image_url"`
	IsActive     bool             `json:"is_active" db:"is_active"`
	IsOpen       bool             `json:"is_open" db:"is_open"`
	Rating       *decimal.Decimal `json:"rating,omitempty" db:"rating"`
	ReviewCount  *int             `json:"review_count,omitempty" db:"review_count"`
	MinOrder     *decimal.Decimal `json:"min_order,omitempty" db:"min_order"`
	DeliveryFee  *decimal.Decimal `json:"delivery_fee,omitempty" db:"delivery_fee"`
	DeliveryTime *int             `json:"delivery_time,omitempty" db:"delivery_time"`
	Cuisines     []string         `json:"cuisines,omitempty" db:"cuisines"`
	Tags         []string         `json:"tags,omitempty" db:"tags"`
	OpeningHours *string          `json:"opening_hours,omitempty" db:"opening_hours"`
	CreatedAt    time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time        `json:"updated_at" db:"updated_at"`
}

// RestaurantDocument represents a restaurant document for search (e.g., Elasticsearch)
type RestaurantDocument struct {
	ID           uuid.UUID   `json:"id"`
	Name         string      `json:"name"`
	Description  string      `json:"description,omitempty"`
	Address      string      `json:"address"`
	City         string      `json:"city"`
	State        string      `json:"state"`
	Pincode      string      `json:"pincode,omitempty"`
	Latitude     float64     `json:"latitude,omitempty"`
	Longitude    float64     `json:"longitude,omitempty"`
	Phone        string      `json:"phone,omitempty"`
	Email        string      `json:"email,omitempty"`
	ImageURL     string      `json:"image_url,omitempty"`
	IsActive     bool        `json:"is_active"`
	IsOpen       bool        `json:"is_open"`
	Rating       float64     `json:"rating,omitempty"`
	ReviewCount  int         `json:"review_count,omitempty"`
	MinOrder     float64     `json:"min_order,omitempty"`
	DeliveryFee  float64     `json:"delivery_fee,omitempty"`
	DeliveryTime int         `json:"delivery_time,omitempty"`
	Cuisines     []string    `json:"cuisines,omitempty"`
	Tags         []string    `json:"tags,omitempty"`
	OpeningHours string      `json:"opening_hours,omitempty"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
	Location     GeoLocation `json:"location,omitempty"`
}

// GeoLocation represents a geographic location
type GeoLocation struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

// CustomizationChoice represents a customization choice for a menu item
type CustomizationChoice struct {
	ID           uuid.UUID `json:"id" db:"id"`
	MenuItemID   uuid.UUID `json:"menu_item_id" db:"menu_item_id"`
	Name         string    `json:"name" db:"name"`
	IsRequired   bool      `json:"is_required" db:"is_required"`
	MinChoices   int       `json:"min_choices" db:"min_choices"`
	MaxChoices   int       `json:"max_choices" db:"max_choices"`
	DisplayOrder int       `json:"display_order" db:"display_order"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// CustomizationOption represents a customization option within a choice
type CustomizationOption struct {
	ID           uuid.UUID       `json:"id" db:"id"`
	ChoiceID     uuid.UUID       `json:"choice_id" db:"choice_id"`
	Label        string          `json:"label" db:"label"`
	PriceDelta   decimal.Decimal `json:"price_delta" db:"price_delta"`
	IsDefault    bool            `json:"is_default" db:"is_default"`
	DisplayOrder int             `json:"display_order" db:"display_order"`
	CreatedAt    time.Time       `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at" db:"updated_at"`
}

// Experiment represents an A/B experiment configuration
type Experiment struct {
	ID           uuid.UUID  `json:"id" db:"id"`
	Key          string     `json:"key" db:"experiment_key"`
	Name         string     `json:"name" db:"name"`
	Description  string     `json:"description,omitempty" db:"description"`
	Variants     []string   `json:"variants" db:"variants"`
	TrafficSplit []int      `json:"traffic_split" db:"traffic_split"`
	IsActive     bool       `json:"is_active" db:"is_active"`
	StartDate    *time.Time `json:"start_date,omitempty" db:"start_date"`
	EndDate      *time.Time `json:"end_date,omitempty" db:"end_date"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`
}

// ExperimentAssignment represents a user's assignment to an experiment variant
type ExperimentAssignment struct {
	ID            uuid.UUID `json:"id" db:"id"`
	ExperimentKey string    `json:"experiment_key" db:"experiment_key"`
	UserID        uuid.UUID `json:"user_id" db:"user_id"`
	Variant       string    `json:"variant" db:"variant"`
	Bucket        int       `json:"bucket" db:"bucket"`
	AssignedAt    time.Time `json:"assigned_at" db:"assigned_at"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
}

// StockReservation represents a stock reservation with Redis mirror
type StockReservation struct {
	ID         uuid.UUID  `json:"id" db:"id"`
	MenuItemID uuid.UUID  `json:"menu_item_id" db:"menu_item_id"`
	Quantity   int        `json:"quantity" db:"quantity"`
	OrderID    *uuid.UUID `json:"order_id,omitempty" db:"order_id"`
	Status     string     `json:"status" db:"status"` // pending, confirmed, released, expired
	ExpiresAt  *time.Time `json:"expires_at,omitempty" db:"expires_at"`
	CreatedAt  time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at" db:"updated_at"`
}

// OwnerAnalytics represents analytics data for a restaurant owner
type OwnerAnalytics struct {
	RestaurantID  uuid.UUID   `json:"restaurant_id" db:"restaurant_id"`
	TotalOrders   int64       `json:"total_orders"`
	TotalRevenue  float64     `json:"total_revenue"`
	AverageRating float64     `json:"average_rating"`
	TotalReviews  int64       `json:"total_reviews"`
	PopularItems  []*MenuItem `json:"popular_items"`
	PeakHours     []string    `json:"peak_hours"`
}

// Settlement represents a payout settlement for a restaurant
type Settlement struct {
	ID           uuid.UUID  `json:"id" db:"id"`
	RestaurantID uuid.UUID  `json:"restaurant_id" db:"restaurant_id"`
	Amount       float64    `json:"amount" db:"amount"`
	Status       string     `json:"status" db:"status"` // pending, paid, failed
	PeriodStart  time.Time  `json:"period_start" db:"period_start"`
	PeriodEnd    time.Time  `json:"period_end" db:"period_end"`
	PaidAt       *time.Time `json:"paid_at,omitempty" db:"paid_at"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`
}

// OwnerDashboard represents a restaurant owner's dashboard data
type OwnerDashboard struct {
	RestaurantID  uuid.UUID `json:"restaurant_id" db:"restaurant_id"`
	TodayOrders   int64     `json:"today_orders" db:"today_orders"`
	TodayRevenue  float64   `json:"today_revenue" db:"today_revenue"`
	PendingOrders int64     `json:"pending_orders" db:"pending_orders"`
	AverageRating float64   `json:"average_rating" db:"average_rating"`
	ActiveItems   int64     `json:"active_items" db:"active_items"`
	LowStockItems int64     `json:"low_stock_items" db:"low_stock_items"`
	TotalOrders   int64     `json:"total_orders" db:"total_orders"`
	TotalRevenue  float64   `json:"total_revenue" db:"total_revenue"`
	TotalReviews  int64     `json:"total_reviews" db:"total_reviews"`
}

// UpdateTenantRequest represents a request to update a tenant
type UpdateTenantRequest struct {
	Name        *string `json:"name,omitempty"`
	Domain      *string `json:"domain,omitempty"`
	Description *string `json:"description,omitempty"`
	Enabled     *bool   `json:"enabled,omitempty"`
}

// MenuItemStats represents statistics for a menu item
type MenuItemStats struct {
	MenuItemID    uuid.UUID       `json:"menu_item_id" db:"menu_item_id"`
	TotalOrders   int64           `json:"total_orders" db:"total_orders"`
	TotalRevenue  float64         `json:"total_revenue" db:"total_revenue"`
	AverageRating decimal.Decimal `json:"average_rating" db:"average_rating"`
	TotalReviews  int64           `json:"total_reviews" db:"total_reviews"`
}

// MenuItemPriceHistory represents price history for a menu item
type MenuItemPriceHistory struct {
	ID         uuid.UUID       `json:"id" db:"id"`
	MenuItemID uuid.UUID       `json:"menu_item_id" db:"menu_item_id"`
	Price      decimal.Decimal `json:"price" db:"price"`
	CreatedAt  time.Time       `json:"created_at" db:"created_at"`
}

// MenuVersionPreview represents a preview of a menu version
type MenuVersionPreview struct {
	VersionID uuid.UUID `json:"version_id" db:"version_id"`
	Preview   string    `json:"preview" db:"preview"`
}

// ProductRecommendation represents a product recommendation
type ProductRecommendation struct {
	ID           uuid.UUID       `json:"id" db:"id"`
	RestaurantID uuid.UUID       `json:"restaurant_id" db:"restaurant_id"`
	MenuItemID   uuid.UUID       `json:"menu_item_id" db:"menu_item_id"`
	Score        decimal.Decimal `json:"score" db:"score"`
	Reason       string          `json:"reason" db:"reason"`
	CreatedAt    time.Time       `json:"created_at" db:"created_at"`
}

// OwnerSettlement is a restaurant settlement row (commerce-owned table,
// shared database).
type OwnerSettlement struct {
	ID              int64     `json:"id"`
	SettlementRunID int64     `json:"settlement_run_id"`
	RestaurantID    int64     `json:"restaurant_id"`
	RestaurantUUID  *string   `json:"restaurant_uuid,omitempty"`
	OrderCount      int       `json:"order_count"`
	GrossAmount     float64   `json:"gross_amount"`
	Commission      float64   `json:"commission"`
	NetAmount       float64   `json:"net_amount"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
}
