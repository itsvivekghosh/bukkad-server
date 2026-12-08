package repository

import (
	"context"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/catalog/internal/infrastructure/database"
	"github.com/google/uuid"
)

// CustomizationChoiceRepository handles customization choice operations
type CustomizationChoiceRepository interface {
	CreateCustomizationChoice(ctx context.Context, choice *model.CustomizationChoice) error
	GetCustomizationChoiceByID(ctx context.Context, id uuid.UUID) (*model.CustomizationChoice, error)
	ListCustomizationChoicesByMenuItem(ctx context.Context, menuItemID uuid.UUID) ([]*model.CustomizationChoice, error)
	UpdateCustomizationChoice(ctx context.Context, choice *model.CustomizationChoice) error
	DeleteCustomizationChoice(ctx context.Context, id uuid.UUID) error
}

type customizationChoiceRepository struct {
	db *database.Pool
}

// NewCustomizationChoiceRepository constructs a CustomizationChoiceRepository backed by pgx.
func NewCustomizationChoiceRepository(db *database.Pool) CustomizationChoiceRepository {
	return &customizationChoiceRepository{db: db}
}

const customizationChoiceColumns = `id, menu_item_id, name, is_required, min_choices, max_choices, display_order, created_at, updated_at`

func scanCustomizationChoice(row interface{ Scan(...interface{}) error }) (*model.CustomizationChoice, error) {
	var c model.CustomizationChoice
	err := row.Scan(&c.ID, &c.MenuItemID, &c.Name, &c.IsRequired, &c.MinChoices, &c.MaxChoices, &c.DisplayOrder, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *customizationChoiceRepository) CreateCustomizationChoice(ctx context.Context, choice *model.CustomizationChoice) error {
	query := `INSERT INTO customization_choices (id, menu_item_id, name, is_required, min_choices, max_choices, display_order, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err := r.db.GetPool().Exec(ctx, query, choice.ID, choice.MenuItemID, choice.Name, choice.IsRequired, choice.MinChoices, choice.MaxChoices, choice.DisplayOrder, choice.CreatedAt, choice.UpdatedAt)
	return err
}

func (r *customizationChoiceRepository) GetCustomizationChoiceByID(ctx context.Context, id uuid.UUID) (*model.CustomizationChoice, error) {
	query := `SELECT ` + customizationChoiceColumns + ` FROM customization_choices WHERE id = $1`
	return scanCustomizationChoice(r.db.GetPool().QueryRow(ctx, query, id))
}

func (r *customizationChoiceRepository) ListCustomizationChoicesByMenuItem(ctx context.Context, menuItemID uuid.UUID) ([]*model.CustomizationChoice, error) {
	query := `SELECT ` + customizationChoiceColumns + ` FROM customization_choices WHERE menu_item_id = $1 ORDER BY display_order`
	rows, err := r.db.GetPool().Query(ctx, query, menuItemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var choices []*model.CustomizationChoice
	for rows.Next() {
		c, err := scanCustomizationChoice(rows)
		if err != nil {
			return nil, err
		}
		choices = append(choices, c)
	}
	return choices, rows.Err()
}

func (r *customizationChoiceRepository) UpdateCustomizationChoice(ctx context.Context, choice *model.CustomizationChoice) error {
	query := `UPDATE customization_choices SET name = $2, is_required = $3, min_choices = $4, max_choices = $5, display_order = $6, updated_at = $7 WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, choice.ID, choice.Name, choice.IsRequired, choice.MinChoices, choice.MaxChoices, choice.DisplayOrder, choice.UpdatedAt)
	return err
}

func (r *customizationChoiceRepository) DeleteCustomizationChoice(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.GetPool().Exec(ctx, `DELETE FROM customization_choices WHERE id = $1`, id)
	return err
}

// CustomizationOptionRepository handles customization option operations
type CustomizationOptionRepository interface {
	CreateCustomizationOption(ctx context.Context, option *model.CustomizationOption) error
	GetCustomizationOptionByID(ctx context.Context, id uuid.UUID) (*model.CustomizationOption, error)
	ListCustomizationOptionsByChoice(ctx context.Context, choiceID uuid.UUID) ([]*model.CustomizationOption, error)
	UpdateCustomizationOption(ctx context.Context, option *model.CustomizationOption) error
	DeleteCustomizationOption(ctx context.Context, id uuid.UUID) error
}

type customizationOptionRepository struct {
	db *database.Pool
}

// NewCustomizationOptionRepository constructs a CustomizationOptionRepository backed by pgx.
func NewCustomizationOptionRepository(db *database.Pool) CustomizationOptionRepository {
	return &customizationOptionRepository{db: db}
}

const customizationOptionColumns = `id, choice_id, label, price_delta, is_default, display_order, created_at, updated_at`

func scanCustomizationOption(row interface{ Scan(...interface{}) error }) (*model.CustomizationOption, error) {
	var o model.CustomizationOption
	err := row.Scan(&o.ID, &o.ChoiceID, &o.Label, &o.PriceDelta, &o.IsDefault, &o.DisplayOrder, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *customizationOptionRepository) CreateCustomizationOption(ctx context.Context, option *model.CustomizationOption) error {
	query := `INSERT INTO customization_options (id, choice_id, label, price_delta, is_default, display_order, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.db.GetPool().Exec(ctx, query, option.ID, option.ChoiceID, option.Label, option.PriceDelta, option.IsDefault, option.DisplayOrder, option.CreatedAt, option.UpdatedAt)
	return err
}

func (r *customizationOptionRepository) GetCustomizationOptionByID(ctx context.Context, id uuid.UUID) (*model.CustomizationOption, error) {
	query := `SELECT ` + customizationOptionColumns + ` FROM customization_options WHERE id = $1`
	return scanCustomizationOption(r.db.GetPool().QueryRow(ctx, query, id))
}

func (r *customizationOptionRepository) ListCustomizationOptionsByChoice(ctx context.Context, choiceID uuid.UUID) ([]*model.CustomizationOption, error) {
	query := `SELECT ` + customizationOptionColumns + ` FROM customization_options WHERE choice_id = $1 ORDER BY display_order`
	rows, err := r.db.GetPool().Query(ctx, query, choiceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var options []*model.CustomizationOption
	for rows.Next() {
		o, err := scanCustomizationOption(rows)
		if err != nil {
			return nil, err
		}
		options = append(options, o)
	}
	return options, rows.Err()
}

func (r *customizationOptionRepository) UpdateCustomizationOption(ctx context.Context, option *model.CustomizationOption) error {
	query := `UPDATE customization_options SET label = $2, price_delta = $3, is_default = $4, display_order = $5, updated_at = $6 WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, option.ID, option.Label, option.PriceDelta, option.IsDefault, option.DisplayOrder, option.UpdatedAt)
	return err
}

func (r *customizationOptionRepository) DeleteCustomizationOption(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.GetPool().Exec(ctx, `DELETE FROM customization_options WHERE id = $1`, id)
	return err
}

// TenantRepository handles tenant operations
type TenantRepository interface {
	CreateTenant(ctx context.Context, tenant *model.Tenant) error
	GetTenantByID(ctx context.Context, id uuid.UUID) (*model.Tenant, error)
	GetTenantBySlug(ctx context.Context, slug string) (*model.Tenant, error)
	ListTenants(ctx context.Context) ([]*model.Tenant, error)
	UpdateTenant(ctx context.Context, tenant *model.Tenant) error
	DeleteTenant(ctx context.Context, id uuid.UUID) error
}

type tenantRepository struct {
	db *database.Pool
}

// NewTenantRepository constructs a TenantRepository backed by pgx.
func NewTenantRepository(db *database.Pool) TenantRepository {
	return &tenantRepository{db: db}
}

const tenantColumns = `id, name, slug, is_active, created_at, updated_at`

func scanTenant(row interface{ Scan(...interface{}) error }) (*model.Tenant, error) {
	var t model.Tenant
	err := row.Scan(&t.ID, &t.Name, &t.Slug, &t.IsActive, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *tenantRepository) CreateTenant(ctx context.Context, tenant *model.Tenant) error {
	query := `INSERT INTO tenants (id, name, slug, is_active, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := r.db.GetPool().Exec(ctx, query, tenant.ID, tenant.Name, tenant.Slug, tenant.IsActive, tenant.CreatedAt, tenant.UpdatedAt)
	return err
}

func (r *tenantRepository) GetTenantByID(ctx context.Context, id uuid.UUID) (*model.Tenant, error) {
	query := `SELECT ` + tenantColumns + ` FROM tenants WHERE id = $1`
	return scanTenant(r.db.GetPool().QueryRow(ctx, query, id))
}

func (r *tenantRepository) GetTenantBySlug(ctx context.Context, slug string) (*model.Tenant, error) {
	query := `SELECT ` + tenantColumns + ` FROM tenants WHERE slug = $1`
	return scanTenant(r.db.GetPool().QueryRow(ctx, query, slug))
}

func (r *tenantRepository) ListTenants(ctx context.Context) ([]*model.Tenant, error) {
	query := `SELECT ` + tenantColumns + ` FROM tenants ORDER BY created_at DESC`
	rows, err := r.db.GetPool().Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tenants []*model.Tenant
	for rows.Next() {
		t, err := scanTenant(rows)
		if err != nil {
			return nil, err
		}
		tenants = append(tenants, t)
	}
	return tenants, rows.Err()
}

func (r *tenantRepository) UpdateTenant(ctx context.Context, tenant *model.Tenant) error {
	query := `UPDATE tenants SET name = $2, slug = $3, is_active = $4, updated_at = $5 WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, tenant.ID, tenant.Name, tenant.Slug, tenant.IsActive, tenant.UpdatedAt)
	return err
}

func (r *tenantRepository) DeleteTenant(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.GetPool().Exec(ctx, `DELETE FROM tenants WHERE id = $1`, id)
	return err
}