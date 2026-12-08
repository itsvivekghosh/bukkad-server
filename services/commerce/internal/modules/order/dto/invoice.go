package dto

import (
	"time"

	"github.com/shopspring/decimal"
)

// InvoiceCreateRequest represents the request to create an invoice.
type InvoiceCreateRequest struct {
	OrderID         int64           `json:"order_id" validate:"required"`
	InvoiceNumber   string          `json:"invoice_number" validate:"required,max=50"`
	Subtotal        decimal.Decimal `json:"subtotal" validate:"required"`
	DeliveryFee     decimal.Decimal `json:"delivery_fee" validate:"required"`
	TaxAmount       decimal.Decimal `json:"tax_amount" validate:"required"`
	CGSTAmount      decimal.Decimal `json:"cgst_amount" validate:"required"`
	SGSTAmount      decimal.Decimal `json:"sgst_amount" validate:"required"`
	DiscountAmount  decimal.Decimal `json:"discount_amount" validate:"required"`
	TotalAmount     decimal.Decimal `json:"total_amount" validate:"required"`
	RestaurantGSTIN string          `json:"restaurant_gstin" validate:"required,max=20"`
	IssuedAt        time.Time       `json:"issued_at" validate:"required"`
}

// InvoiceUpdateRequest represents the request to update an invoice.
type InvoiceUpdateRequest struct {
	InvoiceNumber   *string          `json:"invoice_number,omitempty" validate:"omitempty,max=50"`
	Subtotal        *decimal.Decimal `json:"subtotal,omitempty"`
	DeliveryFee     *decimal.Decimal `json:"delivery_fee,omitempty"`
	TaxAmount       *decimal.Decimal `json:"tax_amount,omitempty"`
	CGSTAmount      *decimal.Decimal `json:"cgst_amount,omitempty"`
	SGSTAmount      *decimal.Decimal `json:"sgst_amount,omitempty"`
	DiscountAmount  *decimal.Decimal `json:"discount_amount,omitempty"`
	TotalAmount     *decimal.Decimal `json:"total_amount,omitempty"`
	RestaurantGSTIN *string          `json:"restaurant_gstin,omitempty" validate:"omitempty,max=20"`
	PDFStorageKey   *string          `json:"pdf_storage_key,omitempty"`
	PDFGeneratedAt  *time.Time       `json:"pdf_generated_at,omitempty"`
	EmailedAt       *time.Time       `json:"emailed_at,omitempty"`
	EmailRecipient  *string          `json:"email_recipient,omitempty" validate:"omitempty,email"`
	EmailAttempts   *int             `json:"email_attempts,omitempty"`
}

// InvoiceResponse represents an invoice response.
type InvoiceResponse struct {
	ID              int64           `json:"id"`
	OrderID         int64           `json:"order_id"`
	InvoiceNumber   string          `json:"invoice_number"`
	GSTAmount       decimal.Decimal `json:"gst_amount"`
	Total           decimal.Decimal `json:"total"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
	Subtotal        decimal.Decimal `json:"subtotal"`
	DeliveryFee     decimal.Decimal `json:"delivery_fee"`
	TaxAmount       decimal.Decimal `json:"tax_amount"`
	CGSTAmount      decimal.Decimal `json:"cgst_amount"`
	SGSTAmount      decimal.Decimal `json:"sgst_amount"`
	DiscountAmount  decimal.Decimal `json:"discount_amount"`
	TotalAmount     decimal.Decimal `json:"total_amount"`
	RestaurantGSTIN string          `json:"restaurant_gstin,omitempty"`
	IssuedAt        time.Time       `json:"issued_at"`
	PDFStorageKey   string          `json:"pdf_storage_key,omitempty"`
	PDFGeneratedAt  *time.Time      `json:"pdf_generated_at,omitempty"`
	EmailedAt       *time.Time      `json:"emailed_at,omitempty"`
	EmailRecipient  string          `json:"email_recipient,omitempty"`
	EmailAttempts   int             `json:"email_attempts"`
}

// InvoiceFilter represents filter parameters for invoice queries.
type InvoiceFilter struct {
	OrderID       *int64
	RestaurantID  *int64
	InvoiceNumber *string
	Page          int `query:"page" validate:"omitempty,min=1"`
	Size          int `query:"size" validate:"omitempty,min=1,max=100"`
}

// DisputeCreateRequest represents the request to create a dispute.
type DisputeCreateRequest struct {
	PaymentID  int64           `json:"payment_id" validate:"required"`
	CustomerID int64           `json:"customer_id" validate:"required"`
	OrderID    int64           `json:"order_id" validate:"required"`
	Reason     string          `json:"reason" validate:"required"`
	Amount     decimal.Decimal `json:"amount" validate:"required"`
}

// DisputeUpdateRequest represents the request to update a dispute.
type DisputeUpdateRequest struct {
	Status     *string          `json:"status,omitempty" validate:"omitempty,oneof=OPEN UNDER_REVIEW RESOLVED REJECTED"`
	Resolution *string          `json:"resolution,omitempty"`
	Amount     *decimal.Decimal `json:"amount,omitempty"`
}

// DisputeResponse represents a dispute response.
type DisputeResponse struct {
	ID          int64           `json:"id"`
	PaymentID   int64           `json:"payment_id"`
	CustomerID  int64           `json:"customer_id"`
	OrderID     int64           `json:"order_id"`
	Reason      string          `json:"reason"`
	Status      string          `json:"status"`
	Amount      decimal.Decimal `json:"amount"`
	Resolution  string          `json:"resolution,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

// DisputeFilter represents filter parameters for dispute queries.
type DisputeFilter struct {
	PaymentID  *int64
	CustomerID *int64
	OrderID    *int64
	Status     *string
	Page       int `query:"page" validate:"omitempty,min=1"`
	Size       int `query:"size" validate:"omitempty,min=1,max=100"`
}