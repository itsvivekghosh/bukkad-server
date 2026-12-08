package order

import (
	"context"
	"fmt"

	"github.com/bhukkad/commerce/internal/domain/order"
)

// GroupOrderRepositoryInterface defines group order repository operations.
type GroupOrderRepositoryInterface interface {
	CreateGroupOrder(ctx context.Context, g *order.GroupOrder) (*order.GroupOrder, error)
	GetGroupOrder(ctx context.Context, id int64) (*order.GroupOrder, error)
	UpdateGroupOrder(ctx context.Context, g *order.GroupOrder) error
	CreateGroupOrderMember(ctx context.Context, m *order.GroupOrderMember) (*order.GroupOrderMember, error)
	GetGroupOrderMembers(ctx context.Context, groupOrderID int64) ([]*order.GroupOrderMember, error)
	UpdateGroupOrderMember(ctx context.Context, m *order.GroupOrderMember) error
	GetGroupOrderMember(ctx context.Context, id int64) (*order.GroupOrderMember, error)
	PlaceGroupOrder(ctx context.Context, groupOrderID int64) error
}

func (r *Repository) CreateGroupOrder(ctx context.Context, g *order.GroupOrder) (*order.GroupOrder, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		INSERT INTO group_orders (restaurant_id, host_user_id, status, title, created_at, updated_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query,
		g.RestaurantID, g.HostUserID, g.Status, g.Title,
	).Scan(&g.ID, &g.CreatedAt, &g.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create group order: %w", err)
	}
	return g, nil
}

func (r *Repository) GetGroupOrder(ctx context.Context, id int64) (*order.GroupOrder, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, restaurant_id, host_user_id, status, created_at, updated_at, title, placed_at FROM group_orders WHERE id = $1`
	var g order.GroupOrder
	err := r.db.QueryRow(ctx, query, id).Scan(
		&g.ID, &g.RestaurantID, &g.HostUserID, &g.Status, &g.CreatedAt, &g.UpdatedAt, &g.Title, &g.PlacedAt,
	)
	if err != nil {
		return nil, err
	}
	return &g, nil
}

func (r *Repository) UpdateGroupOrder(ctx context.Context, g *order.GroupOrder) error {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		UPDATE group_orders SET
			status = $2,
			updated_at = NOW()
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, g.ID, g.Status)
	return err
}

func (r *Repository) CreateGroupOrderMember(ctx context.Context, m *order.GroupOrderMember) (*order.GroupOrderMember, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		INSERT INTO group_order_members (group_order_id, customer_id, status, invite_phone, amount_contribution, paid, joined_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
		RETURNING id, created_at
	`
	err := r.db.QueryRow(ctx, query,
		m.GroupOrderID, m.CustomerID, m.Status, m.InvitePhone, m.AmountContribution, m.Paid, m.JoinedAt,
	).Scan(&m.ID, &m.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create group order member: %w", err)
	}
	return m, nil
}

func (r *Repository) GetGroupOrderMembers(ctx context.Context, groupOrderID int64) ([]*order.GroupOrderMember, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, group_order_id, customer_id, status, invite_phone, amount_contribution, paid, joined_at, created_at FROM group_order_members WHERE group_order_id = $1`
	rows, err := r.db.Query(ctx, query, groupOrderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []*order.GroupOrderMember
	for rows.Next() {
		var m order.GroupOrderMember
		err := rows.Scan(
			&m.ID, &m.GroupOrderID, &m.CustomerID, &m.Status, &m.InvitePhone,
			&m.AmountContribution, &m.Paid, &m.JoinedAt, &m.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		members = append(members, &m)
	}
	return members, rows.Err()
}

func (r *Repository) UpdateGroupOrderMember(ctx context.Context, m *order.GroupOrderMember) error {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		UPDATE group_order_members SET
			status = $2,
			amount_contribution = $3,
			paid = $4,
			joined_at = $5
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, m.ID, m.Status, m.AmountContribution, m.Paid, m.JoinedAt)
	return err
}

func (r *Repository) GetGroupOrderMember(ctx context.Context, id int64) (*order.GroupOrderMember, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, group_order_id, customer_id, status, invite_phone, amount_contribution, paid, joined_at, created_at FROM group_order_members WHERE id = $1`
	var m order.GroupOrderMember
	err := r.db.QueryRow(ctx, query, id).Scan(
		&m.ID, &m.GroupOrderID, &m.CustomerID, &m.Status, &m.InvitePhone,
		&m.AmountContribution, &m.Paid, &m.JoinedAt, &m.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *Repository) PlaceGroupOrder(ctx context.Context, groupOrderID int64) error {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `UPDATE group_orders SET status = 'PLACED', updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, groupOrderID)
	return err
}