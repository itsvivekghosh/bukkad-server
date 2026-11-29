package entity

import "time"

// PostOrderConversion tracks a social post → order conversion.
type PostOrderConversion struct {
	ID        int64     `json:"id" db:"id"`
	PostID    int64     `json:"post_id" db:"post_id"`
	OrderID   int64     `json:"order_id" db:"order_id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// TrendingDish is a trending dish projection.
type TrendingDish struct {
	ID         int64     `json:"id" db:"id"`
	MenuItemID int64     `json:"menu_item_id" db:"menu_item_id"`
	Name       string    `json:"name" db:"name"`
	OrderCount int       `json:"order_count" db:"order_count"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}