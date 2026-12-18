package repository

import (
	"context"
	"errors"
	"time"

	"github.com/bhukkad/gateway/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

// GatewayRepositoryInterface defines the interface for GatewayRepository
type GatewayRepositoryInterface interface {
	CreateService(ctx context.Context, service *models.Service) error
	GetServiceByName(ctx context.Context, name string) (*models.Service, error)
	ListServices(ctx context.Context) ([]*models.Service, error)
	UpdateService(ctx context.Context, service *models.Service) error
	DeleteService(ctx context.Context, name string) error
	CreateRoute(ctx context.Context, route *models.Route) error
	ListRoutes(ctx context.Context) ([]*models.Route, error)
	GetRoute(ctx context.Context, id string) (*models.Route, error)
	UpdateRoute(ctx context.Context, route *models.Route) error
	DeleteRoute(ctx context.Context, id string) error
	GetOutboxDLQ(ctx context.Context, filter models.DLQFilter) ([]*models.DLQEntry, int64, error)
	GetPendingDLQCount(ctx context.Context) (int64, error)
	ReprocessDLQ(ctx context.Context, req *models.DLQReprocessRequest) error
	BatchReprocessDLQ(ctx context.Context, req *models.BatchReprocessRequest) error
	SkipDLQ(ctx context.Context, req *models.DLQSkipRequest) error
	GetDLQCount(ctx context.Context) (int64, error)
}

type GatewayRepository struct {
	db *pgxpool.Pool
}

func NewGatewayRepository(db *pgxpool.Pool) *GatewayRepository {
	return &GatewayRepository{db: db}
}

// Ensure GatewayRepository implements GatewayRepositoryInterface
var _ GatewayRepositoryInterface = (*GatewayRepository)(nil)

func (r *GatewayRepository) CreateService(ctx context.Context, service *models.Service) error {
	query := `INSERT INTO services (id, name, url, health_path, metadata, status, registered_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.db.Exec(ctx, query, service.ID, service.Name, service.URL, service.HealthPath, service.Metadata, service.Status, service.RegisteredAt, service.UpdatedAt)
	return err
}

func (r *GatewayRepository) GetServiceByName(ctx context.Context, name string) (*models.Service, error) {
	query := `SELECT id, name, url, health_path, metadata, status, registered_at, updated_at FROM services WHERE name = $1`
	var s models.Service
	err := r.db.QueryRow(ctx, query, name).Scan(&s.ID, &s.Name, &s.URL, &s.HealthPath, &s.Metadata, &s.Status, &s.RegisteredAt, &s.UpdatedAt)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &s, nil
}

func (r *GatewayRepository) ListServices(ctx context.Context) ([]*models.Service, error) {
	query := `SELECT id, name, url, health_path, metadata, status, registered_at, updated_at FROM services ORDER BY name`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var services []*models.Service
	for rows.Next() {
		var s models.Service
		err := rows.Scan(&s.ID, &s.Name, &s.URL, &s.HealthPath, &s.Metadata, &s.Status, &s.RegisteredAt, &s.UpdatedAt)
		if err != nil {
			return nil, err
		}
		services = append(services, &s)
	}
	return services, nil
}

func (r *GatewayRepository) UpdateService(ctx context.Context, service *models.Service) error {
	query := `UPDATE services SET url = $1, health_path = $2, metadata = $3, status = $4, updated_at = $5 WHERE id = $6`
	_, err := r.db.Exec(ctx, query, service.URL, service.HealthPath, service.Metadata, service.Status, time.Now(), service.ID)
	return err
}

func (r *GatewayRepository) DeleteService(ctx context.Context, name string) error {
	query := `DELETE FROM services WHERE name = $1`
	_, err := r.db.Exec(ctx, query, name)
	return err
}

func (r *GatewayRepository) CreateRoute(ctx context.Context, route *models.Route) error {
	query := `INSERT INTO routes (id, service_id, path, method, target_url, timeout, retries, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err := r.db.Exec(ctx, query, route.ID, route.ServiceID, route.Path, route.Method, route.TargetURL, route.Timeout, route.Retries, route.CreatedAt, route.UpdatedAt)
	return err
}

func (r *GatewayRepository) ListRoutes(ctx context.Context) ([]*models.Route, error) {
	query := `SELECT id, service_id, path, method, target_url, timeout, retries, created_at, updated_at FROM routes ORDER BY created_at`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var routes []*models.Route
	for rows.Next() {
		var route models.Route
		err := rows.Scan(&route.ID, &route.ServiceID, &route.Path, &route.Method, &route.TargetURL, &route.Timeout, &route.Retries, &route.CreatedAt, &route.UpdatedAt)
		if err != nil {
			return nil, err
		}
		routes = append(routes, &route)
	}
	return routes, nil
}

func (r *GatewayRepository) GetRoute(ctx context.Context, id string) (*models.Route, error) {
	query := `SELECT id, service_id, path, method, target_url, timeout, retries, created_at, updated_at FROM routes WHERE id = $1`
	var route models.Route
	err := r.db.QueryRow(ctx, query, id).Scan(&route.ID, &route.ServiceID, &route.Path, &route.Method, &route.TargetURL, &route.Timeout, &route.Retries, &route.CreatedAt, &route.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &route, nil
}

func (r *GatewayRepository) UpdateRoute(ctx context.Context, route *models.Route) error {
	query := `UPDATE routes SET path = $1, method = $2, target_url = $3, timeout = $4, retries = $5, updated_at = $6 WHERE id = $7`
	_, err := r.db.Exec(ctx, query, route.Path, route.Method, route.TargetURL, route.Timeout, route.Retries, time.Now(), route.ID)
	return err
}

func (r *GatewayRepository) DeleteRoute(ctx context.Context, id string) error {
	query := `DELETE FROM routes WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *GatewayRepository) GetOutboxDLQ(ctx context.Context, filter models.DLQFilter) ([]*models.DLQEntry, int64, error) {
	return []*models.DLQEntry{}, 0, nil
}

func (r *GatewayRepository) GetPendingDLQCount(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM dlq_entries WHERE status = 'pending'`).Scan(&count)
	return count, err
}

func (r *GatewayRepository) ReprocessDLQ(ctx context.Context, req *models.DLQReprocessRequest) error {
	return nil
}

func (r *GatewayRepository) BatchReprocessDLQ(ctx context.Context, req *models.BatchReprocessRequest) error {
	return nil
}

func (r *GatewayRepository) SkipDLQ(ctx context.Context, req *models.DLQSkipRequest) error {
	return nil
}

func (r *GatewayRepository) GetDLQCount(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM dlq_entries`).Scan(&count)
	return count, err
}

var ErrNotFound = errors.New("not found")