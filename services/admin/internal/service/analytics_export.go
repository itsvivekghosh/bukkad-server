package service

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"strings"
	"time"

	"github.com/bhukkad/admin/internal/entity"
	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/repository"
	"github.com/bhukkad/platform/database"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

type AnalyticsExportService struct {
	db               *database.Pool
	analyticsRepo    *repository.AnalyticsRepository
	exportRepo       *repository.AnalyticsExportRepository
	logger           *zap.Logger
}

func NewAnalyticsExportService(
	db *database.Pool,
	analyticsRepo *repository.AnalyticsRepository,
	exportRepo *repository.AnalyticsExportRepository,
	logger *zap.Logger,
) *AnalyticsExportService {
	return &AnalyticsExportService{
		db:            db,
		analyticsRepo: analyticsRepo,
		exportRepo:    exportRepo,
		logger:        logger,
	}
}

func (s *AnalyticsExportService) ExportPayments(ctx context.Context, filter model.PaymentExportFilter) ([]byte, error) {
	task := &entity.AnalyticsExportTask{
		ID:        uuid.New(),
		Type:      "payments",
		Status:    "processing",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.exportRepo.CreateExportTask(ctx, task); err != nil {
		return nil, err
	}

	now := time.Now()
	task.StartedAt = &now
	task.UpdatedAt = now
	s.exportRepo.UpdateExportTask(ctx, task)

	data, err := s.streamPaymentsCSV(ctx, filter)
	if err != nil {
		task.Status = "failed"
		task.ErrorMsg = err.Error()
		task.UpdatedAt = time.Now()
		s.exportRepo.UpdateExportTask(ctx, task)
		return nil, err
	}

	completedAt := time.Now()
	task.Status = "completed"
	task.CompletedAt = &completedAt
	task.FileSize = int64(len(data))
	task.UpdatedAt = completedAt
	s.exportRepo.UpdateExportTask(ctx, task)

	return data, nil
}

func (s *AnalyticsExportService) ExportRestaurants(ctx context.Context, filter model.RestaurantExportFilter) ([]byte, error) {
	task := &entity.AnalyticsExportTask{
		ID:        uuid.New(),
		Type:      "restaurants",
		Status:    "processing",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.exportRepo.CreateExportTask(ctx, task); err != nil {
		return nil, err
	}

	now := time.Now()
	task.StartedAt = &now
	task.UpdatedAt = now
	s.exportRepo.UpdateExportTask(ctx, task)

	data, err := s.streamRestaurantsCSV(ctx, filter)
	if err != nil {
		task.Status = "failed"
		task.ErrorMsg = err.Error()
		task.UpdatedAt = time.Now()
		s.exportRepo.UpdateExportTask(ctx, task)
		return nil, err
	}

	completedAt := time.Now()
	task.Status = "completed"
	task.CompletedAt = &completedAt
	task.FileSize = int64(len(data))
	task.UpdatedAt = completedAt
	s.exportRepo.UpdateExportTask(ctx, task)

	return data, nil
}

func (s *AnalyticsExportService) ExportRiders(ctx context.Context, filter model.RiderExportFilter) ([]byte, error) {
	task := &entity.AnalyticsExportTask{
		ID:        uuid.New(),
		Type:      "riders",
		Status:    "processing",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.exportRepo.CreateExportTask(ctx, task); err != nil {
		return nil, err
	}

	now := time.Now()
	task.StartedAt = &now
	task.UpdatedAt = now
	s.exportRepo.UpdateExportTask(ctx, task)

	data, err := s.streamRidersCSV(ctx, filter)
	if err != nil {
		task.Status = "failed"
		task.ErrorMsg = err.Error()
		task.UpdatedAt = time.Now()
		s.exportRepo.UpdateExportTask(ctx, task)
		return nil, err
	}

	completedAt := time.Now()
	task.Status = "completed"
	task.CompletedAt = &completedAt
	task.FileSize = int64(len(data))
	task.UpdatedAt = completedAt
	s.exportRepo.UpdateExportTask(ctx, task)

	return data, nil
}

func (s *AnalyticsExportService) ExportOrders(ctx context.Context, filter model.ExportRequest) ([]byte, error) {
	task := &entity.AnalyticsExportTask{
		ID:        uuid.New(),
		Type:      "orders",
		Status:    "processing",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.exportRepo.CreateExportTask(ctx, task); err != nil {
		return nil, err
	}

	now := time.Now()
	task.StartedAt = &now
	task.UpdatedAt = now
	s.exportRepo.UpdateExportTask(ctx, task)

	data, err := s.streamOrdersCSV(ctx, filter)
	if err != nil {
		task.Status = "failed"
		task.ErrorMsg = err.Error()
		task.UpdatedAt = time.Now()
		s.exportRepo.UpdateExportTask(ctx, task)
		return nil, err
	}

	completedAt := time.Now()
	task.Status = "completed"
	task.CompletedAt = &completedAt
	task.FileSize = int64(len(data))
	task.UpdatedAt = completedAt
	s.exportRepo.UpdateExportTask(ctx, task)

	return data, nil
}

func (s *AnalyticsExportService) streamPaymentsCSV(ctx context.Context, filter model.PaymentExportFilter) ([]byte, error) {
	query := `
		SELECT p.id, p.order_id, p.customer_id, p.amount, p.currency, p.status, p.method,
		       p.gateway_transaction_id, p.gateway_response, p.refunded_amount, p.created_at, p.updated_at
		FROM payments p
		WHERE 1=1
	`
	args := []interface{}{}
	argCount := 0

	if filter.DateFrom != nil {
		argCount++
		query += fmt.Sprintf(" AND p.created_at >= $%d", argCount)
		args = append(args, *filter.DateFrom)
	}
	if filter.DateTo != nil {
		argCount++
		query += fmt.Sprintf(" AND p.created_at <= $%d", argCount)
		args = append(args, *filter.DateTo)
	}

	query += " ORDER BY p.created_at DESC"

	if filter.Size > 0 {
		argCount++
		query += fmt.Sprintf(" LIMIT $%d", argCount)
		args = append(args, filter.Size)
	}
	if filter.Page > 1 {
		argCount++
		query += fmt.Sprintf(" OFFSET $%d", argCount)
		args = append(args, (filter.Page-1)*filter.Size)
	}

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return s.writeCSVFromRows(rows, []string{
		"ID", "Order ID", "Customer ID", "Amount", "Currency", "Status", "Method",
		"Gateway Transaction ID", "Gateway Response", "Refunded Amount", "Created At", "Updated At",
	})
}

func (s *AnalyticsExportService) streamRestaurantsCSV(ctx context.Context, filter model.RestaurantExportFilter) ([]byte, error) {
	query := `
		SELECT r.id, r.name, r.description, r.cuisine_type, r.address, r.city, r.postal_code,
		       r.phone, r.email, r.is_active, r.is_open, r.rating, r.total_reviews,
		       r.min_order_amount, r.delivery_fee, r.avg_prep_time, r.created_at, r.updated_at
		FROM restaurants r
		WHERE 1=1
	`
	args := []interface{}{}
	argCount := 0

	if filter.DateFrom != nil {
		argCount++
		query += fmt.Sprintf(" AND r.created_at >= $%d", argCount)
		args = append(args, *filter.DateFrom)
	}
	if filter.DateTo != nil {
		argCount++
		query += fmt.Sprintf(" AND r.created_at <= $%d", argCount)
		args = append(args, *filter.DateTo)
	}

	query += " ORDER BY r.created_at DESC"

	if filter.Size > 0 {
		argCount++
		query += fmt.Sprintf(" LIMIT $%d", argCount)
		args = append(args, filter.Size)
	}
	if filter.Page > 1 {
		argCount++
		query += fmt.Sprintf(" OFFSET $%d", argCount)
		args = append(args, (filter.Page-1)*filter.Size)
	}

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return s.writeCSVFromRows(rows, []string{
		"ID", "Name", "Description", "Cuisine Type", "Address", "City", "Postal Code",
		"Phone", "Email", "Is Active", "Is Open", "Rating", "Total Reviews",
		"Min Order Amount", "Delivery Fee", "Avg Prep Time", "Created At", "Updated At",
	})
}

func (s *AnalyticsExportService) streamRidersCSV(ctx context.Context, filter model.RiderExportFilter) ([]byte, error) {
	query := `
		SELECT r.id, r.first_name, r.last_name, r.email, r.phone, r.vehicle_type,
		       r.license_number, r.status, r.current_lat, r.current_lng, r.rating,
		       r.total_deliveries, r.is_online, r.created_at, r.updated_at
		FROM riders r
		WHERE 1=1
	`
	args := []interface{}{}
	argCount := 0

	if filter.DateFrom != nil {
		argCount++
		query += fmt.Sprintf(" AND r.created_at >= $%d", argCount)
		args = append(args, *filter.DateFrom)
	}
	if filter.DateTo != nil {
		argCount++
		query += fmt.Sprintf(" AND r.created_at <= $%d", argCount)
		args = append(args, *filter.DateTo)
	}

	query += " ORDER BY r.created_at DESC"

	if filter.Size > 0 {
		argCount++
		query += fmt.Sprintf(" LIMIT $%d", argCount)
		args = append(args, filter.Size)
	}
	if filter.Page > 1 {
		argCount++
		query += fmt.Sprintf(" OFFSET $%d", argCount)
		args = append(args, (filter.Page-1)*filter.Size)
	}

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return s.writeCSVFromRows(rows, []string{
		"ID", "First Name", "Last Name", "Email", "Phone", "Vehicle Type",
		"License Number", "Status", "Current Lat", "Current Lng", "Rating",
		"Total Deliveries", "Is Online", "Created At", "Updated At",
	})
}

func (s *AnalyticsExportService) streamOrdersCSV(ctx context.Context, filter model.ExportRequest) ([]byte, error) {
	query := `
		SELECT o.id, o.customer_id, o.restaurant_id, o.rider_id, o.status, o.total_amount,
		       o.currency, o.subtotal, o.tax, o.delivery_fee, o.tip, o.discount,
		       o.payment_method, o.payment_status, o.delivery_address, o.delivery_lat,
		       o.delivery_lng, o.estimated_delivery_at, o.actual_delivery_at, o.created_at, o.updated_at
		FROM orders o
		WHERE 1=1
	`
	args := []interface{}{}
	argCount := 0

	if filter.DateFrom != nil {
		argCount++
		query += fmt.Sprintf(" AND o.created_at >= $%d", argCount)
		args = append(args, *filter.DateFrom)
	}
	if filter.DateTo != nil {
		argCount++
		query += fmt.Sprintf(" AND o.created_at <= $%d", argCount)
		args = append(args, *filter.DateTo)
	}

	query += " ORDER BY o.created_at DESC"

	if filter.PageSize > 0 {
		argCount++
		query += fmt.Sprintf(" LIMIT $%d", argCount)
		args = append(args, filter.PageSize)
	}
	if filter.Page > 1 {
		argCount++
		query += fmt.Sprintf(" OFFSET $%d", argCount)
		args = append(args, (filter.Page-1)*filter.PageSize)
	}

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return s.writeCSVFromRows(rows, []string{
		"ID", "Customer ID", "Restaurant ID", "Rider ID", "Status", "Total Amount",
		"Currency", "Subtotal", "Tax", "Delivery Fee", "Tip", "Discount",
		"Payment Method", "Payment Status", "Delivery Address", "Delivery Lat",
		"Delivery Lng", "Estimated Delivery At", "Actual Delivery At", "Created At", "Updated At",
	})
}

func (s *AnalyticsExportService) writeCSVFromRows(rows pgx.Rows, headers []string) ([]byte, error) {
	buf := &bytes.Buffer{}
	writer := csv.NewWriter(buf)

	if err := writer.Write(headers); err != nil {
		return nil, err
	}

	fieldDescs := rows.FieldDescriptions()
	cols := make([]string, len(fieldDescs))
	for i, fd := range fieldDescs {
		cols[i] = string(fd.Name)
	}

	vals := make([]interface{}, len(cols))
	valPtrs := make([]interface{}, len(cols))
	for i := range vals {
		valPtrs[i] = &vals[i]
	}

	recordCount := 0
	for rows.Next() {
		if err := rows.Scan(valPtrs...); err != nil {
			return nil, err
		}

		record := make([]string, len(cols))
		for i, v := range vals {
			if v == nil {
				record[i] = ""
			} else {
				record[i] = sanitizeCSVField(fmt.Sprintf("%v", v))
			}
		}

		if err := writer.Write(record); err != nil {
			return nil, err
		}
		recordCount++
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, err
	}

	s.logger.Info("CSV export completed", zap.Int("record_count", recordCount))
	return buf.Bytes(), nil
}

// sanitizeCSVField prevents formula injection by prepending a single quote
// to fields that start with =, +, -, @, or tab/carriage return.
func sanitizeCSVField(field string) string {
	trimmed := strings.TrimSpace(field)
	if len(trimmed) == 0 {
		return field
	}

	firstChar := trimmed[0]
	if firstChar == '=' || firstChar == '+' || firstChar == '-' || firstChar == '@' || firstChar == '\t' || firstChar == '\r' {
		return "'" + field
	}

	return field
}
