package repository

import (
	"context"
	"encoding/json"

	"github.com/bhukkad/admin-go/internal/model"
	"github.com/bhukkad/platform-go/v2/database"
)

// RoleRepository provides persistence for admin roles and permissions.
type RoleRepository struct {
	db *database.Pool
}

func NewRoleRepository(db *database.Pool) *RoleRepository {
	return &RoleRepository{db: db}
}

func (r *RoleRepository) CreateRole(ctx context.Context, role *model.AdminRole) error {
	permissions, err := json.Marshal(role.Permissions)
	if err != nil {
		return err
	}
	query := `INSERT INTO admin_roles (id, name, description, permissions, is_active, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7)`
	_, err = r.db.Exec(ctx, query, role.ID, role.Name, role.Description, permissions, role.IsActive, role.CreatedAt, role.UpdatedAt)
	return err
}

func (r *RoleRepository) GetRoleByName(ctx context.Context, name string) (*model.AdminRole, error) {
	query := `SELECT id, name, description, permissions, is_active, created_at, updated_at FROM admin_roles WHERE name = $1`
	var role model.AdminRole
	var permissions []byte
	err := r.db.QueryRow(ctx, query, name).Scan(&role.ID, &role.Name, &role.Description, &permissions, &role.IsActive, &role.CreatedAt, &role.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if len(permissions) > 0 {
		if err := json.Unmarshal(permissions, &role.Permissions); err != nil {
			return nil, err
		}
	}
	return &role, nil
}

func (r *RoleRepository) ListRoles(ctx context.Context) ([]*model.AdminRole, error) {
	query := `SELECT id, name, description, permissions, is_active, created_at, updated_at FROM admin_roles ORDER BY name ASC`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []*model.AdminRole
	for rows.Next() {
		var role model.AdminRole
		var permissions []byte
		if err := rows.Scan(&role.ID, &role.Name, &role.Description, &permissions, &role.IsActive, &role.CreatedAt, &role.UpdatedAt); err != nil {
			return nil, err
		}
		if len(permissions) > 0 {
			if err := json.Unmarshal(permissions, &role.Permissions); err != nil {
				return nil, err
			}
		}
		roles = append(roles, &role)
	}
	return roles, rows.Err()
}

func (r *RoleRepository) CreatePermission(ctx context.Context, p *model.Permission) error {
	query := `INSERT INTO permissions (id, name, resource, action, description, created_at) VALUES ($1,$2,$3,$4,$5,$6)`
	_, err := r.db.Exec(ctx, query, p.ID, p.Name, p.Resource, p.Action, p.Description, p.CreatedAt)
	return err
}

func (r *RoleRepository) ListPermissions(ctx context.Context) ([]*model.Permission, error) {
	query := `SELECT id, name, resource, action, description, created_at FROM permissions ORDER BY name ASC`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var permissions []*model.Permission
	for rows.Next() {
		var p model.Permission
		if err := rows.Scan(&p.ID, &p.Name, &p.Resource, &p.Action, &p.Description, &p.CreatedAt); err != nil {
			return nil, err
		}
		permissions = append(permissions, &p)
	}
	return permissions, rows.Err()
}
