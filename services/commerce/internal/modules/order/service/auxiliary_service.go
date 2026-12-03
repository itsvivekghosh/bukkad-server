package service

import (
	"context"

	"github.com/bhukkad/commerce/internal/modules/order/dto"
	"github.com/bhukkad/commerce/pkg/pagination"
)

// InvoiceService defines the interface for invoice business logic.
type InvoiceService interface {
	CreateInvoice(ctx context.Context, req *dto.InvoiceCreateRequest) (*dto.InvoiceResponse, error)
	GetInvoice(ctx context.Context, id int64) (*dto.InvoiceResponse, error)
	GetInvoiceByOrderID(ctx context.Context, orderID int64) (*dto.InvoiceResponse, error)
	GetInvoiceByNumber(ctx context.Context, invoiceNumber string) (*dto.InvoiceResponse, error)
	UpdateInvoice(ctx context.Context, id int64, req *dto.InvoiceUpdateRequest) (*dto.InvoiceResponse, error)
	DeleteInvoice(ctx context.Context, id int64) error
	ListInvoices(ctx context.Context, filter dto.InvoiceFilter) ([]*dto.InvoiceResponse, *pagination.PageResponse, error)
	GenerateInvoicePDF(ctx context.Context, invoiceID int64) (string, error)
	EmailInvoice(ctx context.Context, invoiceID int64, email string) error
}

// DisputeService defines the interface for dispute business logic.
type DisputeService interface {
	CreateDispute(ctx context.Context, req *dto.DisputeCreateRequest) (*dto.DisputeResponse, error)
	GetDispute(ctx context.Context, id int64) (*dto.DisputeResponse, error)
	GetDisputesByPaymentID(ctx context.Context, paymentID int64) ([]*dto.DisputeResponse, error)
	GetDisputesByCustomerID(ctx context.Context, customerID int64) ([]*dto.DisputeResponse, error)
	UpdateDispute(ctx context.Context, id int64, req *dto.DisputeUpdateRequest) (*dto.DisputeResponse, error)
	DeleteDispute(ctx context.Context, id int64) error
	ListDisputes(ctx context.Context, filter dto.DisputeFilter) ([]*dto.DisputeResponse, *pagination.PageResponse, error)
}

// SettlementService defines the interface for settlement business logic.
type SettlementService interface {
	CreateSettlement(ctx context.Context, req *dto.SettlementCreateRequest) (*dto.SettlementResponse, error)
	GetSettlement(ctx context.Context, id int64) (*dto.SettlementResponse, error)
	UpdateSettlement(ctx context.Context, id int64, req *dto.SettlementUpdateRequest) (*dto.SettlementResponse, error)
	DeleteSettlement(ctx context.Context, id int64) error
	ListSettlements(ctx context.Context, filter dto.SettlementFilter) ([]*dto.SettlementResponse, *pagination.PageResponse, error)
	ProcessSettlement(ctx context.Context, id int64) error
	MarkSettlementPaid(ctx context.Context, id int64) error
}

// CommissionService defines the interface for commission business logic.
type CommissionService interface {
	CreateCommission(ctx context.Context, req *dto.CommissionCreateRequest) (*dto.CommissionResponse, error)
	GetCommission(ctx context.Context, id int64) (*dto.CommissionResponse, error)
	GetCommissionsByRestaurantID(ctx context.Context, restaurantID int64) ([]*dto.CommissionResponse, error)
	GetCommissionsByOrderID(ctx context.Context, orderID int64) ([]*dto.CommissionResponse, error)
	UpdateCommission(ctx context.Context, id int64, req *dto.CommissionUpdateRequest) (*dto.CommissionResponse, error)
	DeleteCommission(ctx context.Context, id int64) error
	ListCommissions(ctx context.Context, filter dto.CommissionFilter) ([]*dto.CommissionResponse, *pagination.PageResponse, error)
}