package entity

import "time"

// Coupon represents a discount coupon.
type Coupon struct {
	ID        int64     `json:"id" db:"id"`
	Code      string    `json:"code" db:"code"`
	Type      string    `json:"type" db:"type"`
	Value     float64   `json:"value" db:"value"`
	MinOrder  float64   `json:"min_order" db:"min_order"`
	MaxUses   int       `json:"max_uses" db:"max_uses"`
	UsedCount int       `json:"used_count" db:"used_count"`
	ExpiresAt *time.Time `json:"expires_at,omitempty" db:"expires_at"`
	IsActive  bool      `json:"is_active" db:"is_active"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// CouponUsage represents a coupon redemption.
type CouponUsage struct {
	ID       int64     `json:"id" db:"id"`
	CouponID int64     `json:"coupon_id" db:"coupon_id"`
	OrderID  int64     `json:"order_id" db:"order_id"`
	UsedAt   time.Time `json:"used_at" db:"used_at"`
}

// GiftOrder represents a gift card purchase.
type GiftOrder struct {
	ID         int64     `json:"id" db:"id"`
	GiftCardID int64     `json:"gift_card_id" db:"gift_card_id"`
	BuyerID    int64     `json:"buyer_id" db:"buyer_id"`
	Recipient  string    `json:"recipient" db:"recipient"`
	Amount     float64   `json:"amount" db:"amount"`
	Status     string    `json:"status" db:"status"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// GroupOrderMember represents a member of a group order.
type GroupOrderMember struct {
	ID        int64     `json:"id" db:"id"`
	GroupID   int64     `json:"group_id" db:"group_id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	JoinedAt  time.Time `json:"joined_at" db:"joined_at"`
}

// OrderDeliveryProof is proof of delivery.
type OrderDeliveryProof struct {
	ID        int64     `json:"id" db:"id"`
	OrderID   int64     `json:"order_id" db:"order_id"`
	ImageURL  string    `json:"image_url" db:"image_url"`
	Otp       string    `json:"otp" db:"otp"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// OrderEtaSnapshot is an ETA snapshot.
type OrderEtaSnapshot struct {
	ID        int64     `json:"id" db:"id"`
	OrderID   int64     `json:"order_id" db:"order_id"`
	EtaMinutes int      `json:"eta_minutes" db:"eta_minutes"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// OrderInvoice is an order invoice.
type OrderInvoice struct {
	ID        int64     `json:"id" db:"id"`
	OrderID   int64     `json:"order_id" db:"order_id"`
	Number    string    `json:"number" db:"number"`
	Amount    float64   `json:"amount" db:"amount"`
	IssuedAt  time.Time `json:"issued_at" db:"issued_at"`
}

// AgentCodWallet is a delivery agent COD wallet.
type AgentCodWallet struct {
	ID        int64     `json:"id" db:"id"`
	AgentID   int64     `json:"agent_id" db:"agent_id"`
	Balance   float64   `json:"balance" db:"balance"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// CodWalletLedger is a COD wallet ledger entry.
type CodWalletLedger struct {
	ID        int64     `json:"id" db:"id"`
	WalletID  int64     `json:"wallet_id" db:"wallet_id"`
	Amount    float64   `json:"amount" db:"amount"`
	Type      string    `json:"type" db:"type"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// CommissionTier is a commission tier.
type CommissionTier struct {
	ID         int64     `json:"id" db:"id"`
	Name       string    `json:"name" db:"name"`
	Percentage float64   `json:"percentage" db:"percentage"`
}

// RiderEarning is a rider earning record.
type RiderEarning struct {
	ID        int64     `json:"id" db:"id"`
	RiderID   int64     `json:"rider_id" db:"rider_id"`
	OrderID   int64     `json:"order_id" db:"order_id"`
	Amount    float64   `json:"amount" db:"amount"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// AgentActiveLoad is an agent's active load.
type AgentActiveLoad struct {
	AgentID    int64 `json:"agent_id" db:"agent_id"`
	ActiveLoad int   `json:"active_load" db:"active_load"`
}

// AgentShift is an agent shift.
type AgentShift struct {
	ID        int64     `json:"id" db:"id"`
	AgentID   int64     `json:"agent_id" db:"agent_id"`
	StartAt   time.Time `json:"start_at" db:"start_at"`
	EndAt     time.Time `json:"end_at" db:"end_at"`
}

// CityConfig is a city configuration.
type CityConfig struct {
	ID        int64   `json:"id" db:"id"`
	Name      string  `json:"name" db:"name"`
	IsActive  bool    `json:"is_active" db:"is_active"`
}

// DeliveryZone is a delivery zone.
type DeliveryZone struct {
	ID        int64   `json:"id" db:"id"`
	Name      string  `json:"name" db:"name"`
	CityID    int64   `json:"city_id" db:"city_id"`
	IsActive  bool    `json:"is_active" db:"is_active"`
}

// RiderDeliveryBatch is a batch of deliveries for a rider.
type RiderDeliveryBatch struct {
	ID        int64     `json:"id" db:"id"`
	RiderID   int64     `json:"rider_id" db:"rider_id"`
	Status    string    `json:"status" db:"status"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// RiderDeliveryBatchOrder links a batch to an order.
type RiderDeliveryBatchOrder struct {
	ID        int64 `json:"id" db:"id"`
	BatchID   int64 `json:"batch_id" db:"batch_id"`
	OrderID   int64 `json:"order_id" db:"order_id"`
}

// RiderLocationUpdate is a rider location ping.
type RiderLocationUpdate struct {
	ID        int64     `json:"id" db:"id"`
	RiderID   int64     `json:"rider_id" db:"rider_id"`
	Lat       float64   `json:"lat" db:"lat"`
	Lng       float64   `json:"lng" db:"lng"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// ZoneSurgeRule is a surge pricing rule for a zone.
type ZoneSurgeRule struct {
	ID        int64   `json:"id" db:"id"`
	ZoneID    int64   `json:"zone_id" db:"zone_id"`
	Multiplier float64 `json:"multiplier" db:"multiplier"`
	IsActive  bool    `json:"is_active" db:"is_active"`
}