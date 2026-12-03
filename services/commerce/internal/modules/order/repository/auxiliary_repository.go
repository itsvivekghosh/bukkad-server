package repository

import (
	"context"

	"github.com/bhukkad/commerce/internal/modules/order/entity"
	"github.com/bhukkad/commerce/pkg/pagination"
)

// TimelineRepository defines the interface for timeline and delivery proof data access.
type TimelineRepository interface {
	// OrderTimelineEvent operations
	CreateTimelineEvent(ctx context.Context, event *entity.OrderTimelineEvent) (*entity.OrderTimelineEvent, error)
	GetTimelineEventsByOrderID(ctx context.Context, orderID int64) ([]*entity.OrderTimelineEvent, error)

	// OrderDeliveryProof operations
	CreateDeliveryProof(ctx context.Context, proof *entity.OrderDeliveryProof) (*entity.OrderDeliveryProof, error)
	GetDeliveryProofByOrderID(ctx context.Context, orderID int64) (*entity.OrderDeliveryProof, error)
	UpdateDeliveryProof(ctx context.Context, proof *entity.OrderDeliveryProof) error

	// OrderETASnapshot operations
	CreateETASnapshot(ctx context.Context, snapshot *entity.OrderETASnapshot) (*entity.OrderETASnapshot, error)
	GetETASnapshotsByOrderID(ctx context.Context, orderID int64) ([]*entity.OrderETASnapshot, error)
}

// InvoiceRepository defines the interface for invoice data access.
type InvoiceRepository interface {
	CreateInvoice(ctx context.Context, invoice *entity.OrderInvoice) (*entity.OrderInvoice, error)
	GetInvoiceByID(ctx context.Context, id int64) (*entity.OrderInvoice, error)
	GetInvoiceByOrderID(ctx context.Context, orderID int64) (*entity.OrderInvoice, error)
	GetInvoiceByNumber(ctx context.Context, invoiceNumber string) (*entity.OrderInvoice, error)
	UpdateInvoice(ctx context.Context, invoice *entity.OrderInvoice) error
	DeleteInvoice(ctx context.Context, id int64) error
	ListInvoices(ctx context.Context, filter InvoiceFilter) ([]*entity.OrderInvoice, pagination.PageResponse, error)
}

// InvoiceFilter represents filter parameters for invoice queries.
type InvoiceFilter struct {
	OrderID       *int64
	RestaurantID  *int64
	InvoiceNumber *string
	Page          int
	Size          int
}

// DisputeRepository defines the interface for dispute data access.
type DisputeRepository interface {
	CreateDispute(ctx context.Context, dispute *entity.Dispute) (*entity.Dispute, error)
	GetDisputeByID(ctx context.Context, id int64) (*entity.Dispute, error)
	GetDisputesByPaymentID(ctx context.Context, paymentID int64) ([]*entity.Dispute, error)
	GetDisputesByCustomerID(ctx context.Context, customerID int64) ([]*entity.Dispute, error)
	UpdateDispute(ctx context.Context, dispute *entity.Dispute) error
	DeleteDispute(ctx context.Context, id int64) error
	ListDisputes(ctx context.Context, filter DisputeFilter) ([]*entity.Dispute, pagination.PageResponse, error)
}

// DisputeFilter represents filter parameters for dispute queries.
type DisputeFilter struct {
	PaymentID  *int64
	CustomerID *int64
	OrderID    *int64
	Status     *string
	Page       int
	Size       int
}

// SettlementRepository defines the interface for settlement data access.
type SettlementRepository interface {
	CreateSettlement(ctx context.Context, settlement *entity.RestaurantSettlement) (*entity.RestaurantSettlement, error)
	GetSettlementByID(ctx context.Context, id int64) (*entity.RestaurantSettlement, error)
	UpdateSettlement(ctx context.Context, settlement *entity.RestaurantSettlement) error
	DeleteSettlement(ctx context.Context, id int64) error
	ListSettlements(ctx context.Context, filter SettlementFilter) ([]*entity.RestaurantSettlement, pagination.PageResponse, error)
}

// SettlementFilter represents filter parameters for settlement queries.
type SettlementFilter struct {
	RestaurantID *int64
	Status       *string
	PeriodStart  *string
	PeriodEnd    *string
	Page         int
	Size         int
}

// CommissionRepository defines the interface for commission data access.
type CommissionRepository interface {
	CreateCommission(ctx context.Context, commission *entity.RestaurantCommission) (*entity.RestaurantCommission, error)
	GetCommissionByID(ctx context.Context, id int64) (*entity.RestaurantCommission, error)
	GetCommissionsByRestaurantID(ctx context.Context, restaurantID int64) ([]*entity.RestaurantCommission, error)
	GetCommissionsByOrderID(ctx context.Context, orderID int64) ([]*entity.RestaurantCommission, error)
	UpdateCommission(ctx context.Context, commission *entity.RestaurantCommission) error
	DeleteCommission(ctx context.Context, id int64) error
	ListCommissions(ctx context.Context, filter CommissionFilter) ([]*entity.RestaurantCommission, pagination.PageResponse, error)
}

// CommissionFilter represents filter parameters for commission queries.
type CommissionFilter struct {
	RestaurantID *int64
	OrderID      *int64
	Status       *string
	DateFrom     *string
	DateTo       *string
	Page         int
	Size         int
}