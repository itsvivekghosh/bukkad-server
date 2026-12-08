package service

import (
	"context"
	"fmt"
	"time"

	"github.com/bhukkad/admin/internal/entity"
	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/repository"
	"github.com/bhukkad/platform/database"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type DataExportService struct {
	db             *database.Pool
	exportRepo     *repository.DataExportRepository
	analyticsSvc   *AnalyticsExportService
	logger         *zap.Logger
}

func NewDataExportService(
	db *database.Pool,
	exportRepo *repository.DataExportRepository,
	analyticsSvc *AnalyticsExportService,
	logger *zap.Logger,
) *DataExportService {
	return &DataExportService{
		db:           db,
		exportRepo:   exportRepo,
		analyticsSvc: analyticsSvc,
		logger:       logger,
	}
}

func (s *DataExportService) CreateExportRequest(ctx context.Context, userID uuid.UUID, exportType, format string, filterJSON string) (*entity.DataExportRequest, error) {
	der := &entity.DataExportRequest{
		ID:         uuid.New(),
		UserID:     userID,
		Type:       exportType,
		Status:     "pending",
		Format:     format,
		FilterJSON: filterJSON,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := s.exportRepo.CreateExportRequest(ctx, der); err != nil {
		return nil, err
	}
	return der, nil
}

func (s *DataExportService) GetExportRequest(ctx context.Context, id uuid.UUID) (*entity.DataExportRequest, error) {
	return s.exportRepo.GetExportRequest(ctx, id)
}

func (s *DataExportService) GetUserExportRequests(ctx context.Context, userID uuid.UUID) ([]*entity.DataExportRequest, error) {
	return s.exportRepo.GetExportRequestsByUser(ctx, userID)
}

func (s *DataExportService) ProcessExportRequest(ctx context.Context, id uuid.UUID) error {
	der, err := s.exportRepo.GetExportRequest(ctx, id)
	if err != nil {
		return err
	}
	if der == nil {
		return fmt.Errorf("export request not found")
	}

	der.Status = "processing"
	der.UpdatedAt = time.Now()
	now := time.Now()
	der.StartedAt = &now
	if err := s.exportRepo.UpdateExportRequest(ctx, der); err != nil {
		return err
	}

	var data []byte
	var recordCount int
	var exportErr error

	switch der.Type {
	case "payments":
		var filter model.PaymentExportFilter
		data, exportErr = s.analyticsSvc.ExportPayments(ctx, filter)
	case "restaurants":
		var filter model.RestaurantExportFilter
		data, exportErr = s.analyticsSvc.ExportRestaurants(ctx, filter)
	case "riders":
		var filter model.RiderExportFilter
		data, exportErr = s.analyticsSvc.ExportRiders(ctx, filter)
	case "orders":
		var filter model.ExportRequest
		data, exportErr = s.analyticsSvc.ExportOrders(ctx, filter)
	default:
		exportErr = fmt.Errorf("unknown export type: %s", der.Type)
	}

	if exportErr != nil {
		der.Status = "failed"
		der.ErrorMsg = exportErr.Error()
		der.UpdatedAt = time.Now()
		completedAt := time.Now()
		der.CompletedAt = &completedAt
		s.exportRepo.UpdateExportRequest(ctx, der)
		return exportErr
	}

	recordCount = len(data) // Approximate
	filePath := fmt.Sprintf("/tmp/exports/%s_%s.%s", der.Type, der.ID.String(), der.Format)

	der.Status = "completed"
	der.FilePath = filePath
	der.FileSize = int64(len(data))
	der.RecordCount = recordCount
	der.UpdatedAt = time.Now()
	completedAt := time.Now()
	der.CompletedAt = &completedAt

	return s.exportRepo.UpdateExportRequest(ctx, der)
}

func (s *DataExportService) ListExportRequests(ctx context.Context, exportType, status string, page, pageSize int) ([]*entity.DataExportRequest, int64, error) {
	return s.exportRepo.ListExportRequests(ctx, exportType, status, page, pageSize)
}
