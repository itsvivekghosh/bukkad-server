package entity

import (
	"time"

	"github.com/shopspring/decimal"
)

// OrderInvoice represents an order invoice entity.
type OrderInvoice struct {
	ID              int64           `gorm:"primaryKey" json:"id"`
	OrderID         int64           `gorm:"index;not null" json:"order_id"`
	InvoiceNumber   string          `gorm:"uniqueIndex;size:50;not null" json:"invoice_number"`
	GSTAmount       decimal.Decimal `gorm:"type:decimal(12,2);not null" json:"gst_amount"`
	Total           decimal.Decimal `gorm:"type:decimal(12,2);not null" json:"total"`
	CreatedAt       time.Time       `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time       `gorm:"autoUpdateTime" json:"updated_at"`
	Subtotal        decimal.Decimal `gorm:"type:decimal(12,2);not null" json:"subtotal"`
	DeliveryFee     decimal.Decimal `gorm:"type:decimal(12,2);not null" json:"delivery_fee"`
	TaxAmount       decimal.Decimal `gorm:"type:decimal(12,2);not null" json:"tax_amount"`
	CGSTAmount      decimal.Decimal `gorm:"type:decimal(12,2);not null" json:"cgst_amount"`
	SGSTAmount      decimal.Decimal `gorm:"type:decimal(12,2);not null" json:"sgst_amount"`
	DiscountAmount  decimal.Decimal `gorm:"type:decimal(12,2);not null" json:"discount_amount"`
	TotalAmount     decimal.Decimal `gorm:"type:decimal(12,2);not null" json:"total_amount"`
	RestaurantGSTIN string          `gorm:"size:20" json:"restaurant_gstin"`
	IssuedAt        time.Time       `gorm:"not null" json:"issued_at"`
	PDFStorageKey   string          `gorm:"size:500" json:"pdf_storage_key"`
	PDFGeneratedAt  *time.Time      `json:"pdf_generated_at,omitempty"`
	EmailedAt       *time.Time      `json:"emailed_at,omitempty"`
	EmailRecipient  string          `gorm:"size:100" json:"email_recipient"`
	EmailAttempts   int             `gorm:"default:0" json:"email_attempts"`
}

// TableName returns the table name for OrderInvoice.
func (OrderInvoice) TableName() string {
	return "order_invoices"
}

// Dispute represents a dispute entity.
type Dispute struct {
	ID          int64           `gorm:"primaryKey" json:"id"`
	PaymentID   int64           `gorm:"index;not null" json:"payment_id"`
	CustomerID  int64           `gorm:"index;not null" json:"customer_id"`
	OrderID     int64           `gorm:"index;not null" json:"order_id"`
	Reason      string          `gorm:"type:text;not null" json:"reason"`
	Status      string          `gorm:"size:20;not null;default:'OPEN'" json:"status"`
	Amount      decimal.Decimal `gorm:"type:decimal(12,2);not null" json:"amount"`
	Resolution  string          `gorm:"type:text" json:"resolution"`
	CreatedAt   time.Time       `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time       `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName returns the table name for Dispute.
func (Dispute) TableName() string {
	return "disputes"
}