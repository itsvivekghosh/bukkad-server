package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/bhukkad/commerce/internal/entity"
)

func nullStr(s string) sql.NullString { return sql.NullString{String: s, Valid: s != ""} }
func nullInt64(p *int64) sql.NullInt64 {
	if p == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *p, Valid: true}
}
func nullTime(t *time.Time) sql.NullTime {
	if t == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: *t, Valid: true}
}
func nullStrPtr(p *string) sql.NullString {
	if p == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *p, Valid: true}
}
func notFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

// ---- Cart ----

type SQLCartRepository struct{ db *sql.DB }

func NewSQLCartRepository(db *sql.DB) *SQLCartRepository { return &SQLCartRepository{db: db} }

func (r *SQLCartRepository) Create(ctx context.Context, c *entity.Cart) error {
	now := time.Now().UTC()
	if c.CreatedAt.IsZero() {
		c.CreatedAt = now
	}
	c.UpdatedAt = now
	return r.db.QueryRowContext(ctx, `INSERT INTO carts (id, customer_id, created_at, updated_at) VALUES ($1,$2,$3,$4) RETURNING id, created_at, updated_at`,
		c.ID, c.CustomerID, c.CreatedAt, c.UpdatedAt).Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
}

func (r *SQLCartRepository) FindByCustomerID(ctx context.Context, customerID string) (*entity.Cart, error) {
	var c entity.Cart
	err := r.db.QueryRowContext(ctx, `SELECT id, customer_id, created_at, updated_at FROM carts WHERE customer_id=$1`, customerID).
		Scan(&c.ID, &c.CustomerID, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, notFound(err)
	}
	return &c, nil
}

func (r *SQLCartRepository) Update(ctx context.Context, c *entity.Cart) error {
	_, err := r.db.ExecContext(ctx, `UPDATE carts SET updated_at=$2 WHERE customer_id=$1`, c.CustomerID, time.Now().UTC())
	return err
}

// ---- CartItem ----

type SQLCartItemRepository struct{ db *sql.DB }

func NewSQLCartItemRepository(db *sql.DB) *SQLCartItemRepository { return &SQLCartItemRepository{db: db} }

func (r *SQLCartItemRepository) Create(ctx context.Context, it *entity.CartItem) error {
	if it.CreatedAt.IsZero() {
		it.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO cart_items (id, cart_id, menu_item_id, item_name, quantity, unit_price, total_price, created_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id, created_at`,
		it.ID, it.CartID, it.MenuItemID, it.ItemName, it.Quantity, it.UnitPrice, it.TotalPrice, it.CreatedAt).Scan(&it.ID, &it.CreatedAt)
}

func (r *SQLCartItemRepository) FindByCartID(ctx context.Context, cartID int64) ([]*entity.CartItem, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, cart_id, menu_item_id, item_name, quantity, unit_price, total_price, created_at FROM cart_items WHERE cart_id=$1 ORDER BY id`, cartID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.CartItem
	for rows.Next() {
		var it entity.CartItem
		if err := rows.Scan(&it.ID, &it.CartID, &it.MenuItemID, &it.ItemName, &it.Quantity, &it.UnitPrice, &it.TotalPrice, &it.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &it)
	}
	return out, rows.Err()
}

func (r *SQLCartItemRepository) DeleteByCartID(ctx context.Context, cartID int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM cart_items WHERE cart_id=$1`, cartID)
	return err
}

func (r *SQLCartItemRepository) DeleteItem(ctx context.Context, cartID, menuItemID int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM cart_items WHERE cart_id=$1 AND menu_item_id=$2`, cartID, menuItemID)
	return err
}

func (r *SQLCartItemRepository) UpdateQuantity(ctx context.Context, cartID, menuItemID int64, quantity int) error {
	_, err := r.db.ExecContext(ctx, `UPDATE cart_items SET quantity=$3, total_price=unit_price*$3 WHERE cart_id=$1 AND menu_item_id=$2`, cartID, menuItemID, quantity)
	return err
}

// ---- GiftCard ----

type SQLGiftCardRepository struct{ db *sql.DB }

func NewSQLGiftCardRepository(db *sql.DB) *SQLGiftCardRepository { return &SQLGiftCardRepository{db: db} }

func (r *SQLGiftCardRepository) Create(ctx context.Context, g *entity.GiftCard) error {
	if g.CreatedAt.IsZero() {
		g.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO gift_cards (id, code, amount, balance, status, purchased_by, recipient_email, recipient_name, message, redeemed_by, redeemed_at, created_at, expires_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) RETURNING id, created_at`,
		g.ID, g.Code, g.Amount, g.Balance, g.Status, nullInt64(g.PurchasedBy), nullStr(g.RecipientEmail), nullStr(g.RecipientName), nullStr(g.Message), nullInt64(g.RedeemedBy), nullTime(g.RedeemedAt), g.CreatedAt, nullTime(g.ExpiresAt)).Scan(&g.ID, &g.CreatedAt)
}

func (r *SQLGiftCardRepository) FindByCode(ctx context.Context, code string) (*entity.GiftCard, error) {
	var g entity.GiftCard
	var purchasedBy, redeemedBy sql.NullInt64
	var redeemedAt, expiresAt sql.NullTime
	var email, name, msg sql.NullString
	err := r.db.QueryRowContext(ctx, `SELECT id, code, amount, balance, status, purchased_by, recipient_email, recipient_name, message, redeemed_by, redeemed_at, created_at, expires_at FROM gift_cards WHERE code=$1`, code).
		Scan(&g.ID, &g.Code, &g.Amount, &g.Balance, &g.Status, &purchasedBy, &email, &name, &msg, &redeemedBy, &redeemedAt, &g.CreatedAt, &expiresAt)
	if err != nil {
		return nil, notFound(err)
	}
	if purchasedBy.Valid {
		g.PurchasedBy = &purchasedBy.Int64
	}
	if redeemedBy.Valid {
		g.RedeemedBy = &redeemedBy.Int64
	}
	if redeemedAt.Valid {
		g.RedeemedAt = &redeemedAt.Time
	}
	if expiresAt.Valid {
		g.ExpiresAt = &expiresAt.Time
	}
	g.RecipientEmail, g.RecipientName, g.Message = email.String, name.String, msg.String
	return &g, nil
}

func (r *SQLGiftCardRepository) Update(ctx context.Context, g *entity.GiftCard) error {
	_, err := r.db.ExecContext(ctx, `UPDATE gift_cards SET balance=$2, status=$3, redeemed_by=$4, redeemed_at=$5 WHERE id=$1`,
		g.ID, g.Balance, g.Status, nullInt64(g.RedeemedBy), nullTime(g.RedeemedAt))
	return err
}

func (r *SQLGiftCardRepository) FindByID(ctx context.Context, id int64) (*entity.GiftCard, error) {
	var g entity.GiftCard
	var redeemedBy sql.NullInt64
	var redeemedAt sql.NullTime
	err := r.db.QueryRowContext(ctx, `SELECT id, code, amount, balance, status, purchased_by, redeemed_by, redeemed_at, recipient_email, recipient_name, message, expires_at, created_at FROM gift_cards WHERE id=$1`, id).
		Scan(&g.ID, &g.Code, &g.Amount, &g.Balance, &g.Status, &g.PurchasedBy, &redeemedBy, &redeemedAt, &g.RecipientEmail, &g.RecipientName, &g.Message, &g.ExpiresAt, &g.CreatedAt)
	if err != nil {
		return nil, notFound(err)
	}
	if redeemedBy.Valid {
		v := redeemedBy.Int64
		g.RedeemedBy = &v
	}
	if redeemedAt.Valid {
		t := redeemedAt.Time
		g.RedeemedAt = &t
	}
	return &g, nil
}

func (r *SQLGiftCardRepository) FindByPurchasedBy(ctx context.Context, purchasedBy int64, offset, limit int) ([]*entity.GiftCard, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, code, amount, balance, status, purchased_by, redeemed_by, redeemed_at, recipient_email, recipient_name, message, expires_at, created_at FROM gift_cards WHERE purchased_by=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, purchasedBy, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.GiftCard
	for rows.Next() {
		var g entity.GiftCard
		var redeemedBy sql.NullInt64
		var redeemedAt sql.NullTime
		if err := rows.Scan(&g.ID, &g.Code, &g.Amount, &g.Balance, &g.Status, &g.PurchasedBy, &redeemedBy, &redeemedAt, &g.RecipientEmail, &g.RecipientName, &g.Message, &g.ExpiresAt, &g.CreatedAt); err != nil {
			return nil, err
		}
		if redeemedBy.Valid {
			v := redeemedBy.Int64
			g.RedeemedBy = &v
		}
		if redeemedAt.Valid {
			t := redeemedAt.Time
			g.RedeemedAt = &t
		}
		out = append(out, &g)
	}
	return out, rows.Err()
}

// ---- GroupOrder ----

type SQLGroupOrderRepository struct{ db *sql.DB }

func NewSQLGroupOrderRepository(db *sql.DB) *SQLGroupOrderRepository { return &SQLGroupOrderRepository{db: db} }

func (r *SQLGroupOrderRepository) Create(ctx context.Context, o *entity.GroupOrder) error {
	now := time.Now().UTC()
	if o.CreatedAt.IsZero() {
		o.CreatedAt = now
	}
	o.UpdatedAt = now
	return r.db.QueryRowContext(ctx, `INSERT INTO group_orders (id, host_user_id, title, status, restaurant_id, placed_at, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id, created_at, updated_at`,
		o.ID, o.HostUserID, nullStr(o.Title), o.Status, o.RestaurantID, nullTime(o.PlacedAt), o.CreatedAt, o.UpdatedAt).Scan(&o.ID, &o.CreatedAt, &o.UpdatedAt)
}

func (r *SQLGroupOrderRepository) FindByID(ctx context.Context, id int64) (*entity.GroupOrder, error) {
	var o entity.GroupOrder
	var title sql.NullString
	var placedAt sql.NullTime
	err := r.db.QueryRowContext(ctx, `SELECT id, host_user_id, title, status, restaurant_id, placed_at, created_at, updated_at FROM group_orders WHERE id=$1`, id).
		Scan(&o.ID, &o.HostUserID, &title, &o.Status, &o.RestaurantID, &placedAt, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		return nil, notFound(err)
	}
	o.Title = title.String
	if placedAt.Valid {
		o.PlacedAt = &placedAt.Time
	}
	return &o, nil
}

func (r *SQLGroupOrderRepository) Update(ctx context.Context, o *entity.GroupOrder) error {
	_, err := r.db.ExecContext(ctx, `UPDATE group_orders SET title=$2, status=$3, placed_at=$4, updated_at=$5 WHERE id=$1`,
		o.ID, nullStr(o.Title), o.Status, nullTime(o.PlacedAt), time.Now().UTC())
	return err
}

// ---- DunningRun ----

type SQLDunningRunRepository struct{ db *sql.DB }

func NewSQLDunningRunRepository(db *sql.DB) *SQLDunningRunRepository { return &SQLDunningRunRepository{db: db} }

func (r *SQLDunningRunRepository) Create(ctx context.Context, run *entity.DunningRun) error {
	if run.CreatedAt.IsZero() {
		run.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO dunning_runs (id, payment_id, attempt, status, scheduled_at, created_at) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id, created_at`,
		run.ID, run.PaymentID, run.Attempt, run.Status, run.ScheduledAt, run.CreatedAt).Scan(&run.ID, &run.CreatedAt)
}

func (r *SQLDunningRunRepository) FindByStatus(ctx context.Context, status string) ([]*entity.DunningRun, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, payment_id, attempt, status, scheduled_at, created_at FROM dunning_runs WHERE status=$1 ORDER BY scheduled_at LIMIT 100`, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.DunningRun
	for rows.Next() {
		var run entity.DunningRun
		if err := rows.Scan(&run.ID, &run.PaymentID, &run.Attempt, &run.Status, &run.ScheduledAt, &run.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &run)
	}
	return out, rows.Err()
}

func (r *SQLDunningRunRepository) FindByID(ctx context.Context, id int64) (*entity.DunningRun, error) {
	var run entity.DunningRun
	err := r.db.QueryRowContext(ctx, `SELECT id, payment_id, attempt, status, scheduled_at, created_at FROM dunning_runs WHERE id=$1`, id).
		Scan(&run.ID, &run.PaymentID, &run.Attempt, &run.Status, &run.ScheduledAt, &run.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("dunning run not found")
		}
		return nil, err
	}
	return &run, nil
}

func (r *SQLDunningRunRepository) FindByPaymentID(ctx context.Context, paymentID int64) ([]*entity.DunningRun, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, payment_id, attempt, status, scheduled_at, created_at FROM dunning_runs WHERE payment_id=$1 ORDER BY created_at DESC LIMIT 100`, paymentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.DunningRun
	for rows.Next() {
		var run entity.DunningRun
		if err := rows.Scan(&run.ID, &run.PaymentID, &run.Attempt, &run.Status, &run.ScheduledAt, &run.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &run)
	}
	return out, rows.Err()
}

func (r *SQLDunningRunRepository) Update(ctx context.Context, run *entity.DunningRun) error {
	_, err := r.db.ExecContext(ctx, `UPDATE dunning_runs SET status=$2, attempt=$3, scheduled_at=$4, updated_at=$5 WHERE id=$1`,
		run.ID, run.Status, run.Attempt, run.ScheduledAt, time.Now().UTC())
	return err
}

func (r *SQLDunningRunRepository) FindByStatusAndScheduledBefore(ctx context.Context, status string, before time.Time) ([]*entity.DunningRun, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, payment_id, attempt, status, scheduled_at, created_at FROM dunning_runs WHERE status=$1 AND scheduled_at < $2 ORDER BY scheduled_at LIMIT 100`, status, before)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.DunningRun
	for rows.Next() {
		var run entity.DunningRun
		if err := rows.Scan(&run.ID, &run.PaymentID, &run.Attempt, &run.Status, &run.ScheduledAt, &run.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &run)
	}
	return out, rows.Err()
}

// ---- SettlementRun ----

type SQLSettlementRunRepository struct{ db *sql.DB }

func NewSQLSettlementRunRepository(db *sql.DB) *SQLSettlementRunRepository {
	return &SQLSettlementRunRepository{db: db}
}

func (r *SQLSettlementRunRepository) Create(ctx context.Context, run *entity.SettlementRun) error {
	now := time.Now().UTC()
	if run.CreatedAt.IsZero() {
		run.CreatedAt = now
	}
	run.UpdatedAt = now
	return r.db.QueryRowContext(ctx, `INSERT INTO settlement_runs (id, run_date, status, total_amount, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6) RETURNING id, created_at, updated_at`,
		run.ID, run.RunDate, run.Status, run.TotalAmount, run.CreatedAt, run.UpdatedAt).Scan(&run.ID, &run.CreatedAt, &run.UpdatedAt)
}

func (r *SQLSettlementRunRepository) Update(ctx context.Context, run *entity.SettlementRun) error {
	_, err := r.db.ExecContext(ctx, `UPDATE settlement_runs SET status=$2, total_amount=$3, updated_at=$4 WHERE id=$1`,
		run.ID, run.Status, run.TotalAmount, time.Now().UTC())
	return err
}

func (r *SQLSettlementRunRepository) FindByID(ctx context.Context, id int64) (*entity.SettlementRun, error) {
	var run entity.SettlementRun
	err := r.db.QueryRowContext(ctx, `SELECT id, run_date, status, total_amount, created_at, updated_at FROM settlement_runs WHERE id=$1`, id).
		Scan(&run.ID, &run.RunDate, &run.Status, &run.TotalAmount, &run.CreatedAt, &run.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("settlement run not found")
		}
		return nil, err
	}
	return &run, nil
}

func (r *SQLSettlementRunRepository) FindByDateRange(ctx context.Context, from, to string) ([]*entity.SettlementRun, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, run_date, status, total_amount, created_at, updated_at FROM settlement_runs WHERE run_date BETWEEN $1 AND $2 ORDER BY run_date LIMIT 100`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.SettlementRun
	for rows.Next() {
		var run entity.SettlementRun
		if err := rows.Scan(&run.ID, &run.RunDate, &run.Status, &run.TotalAmount, &run.CreatedAt, &run.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, &run)
	}
	return out, rows.Err()
}

func (r *SQLSettlementRunRepository) FindByStatus(ctx context.Context, status string) ([]*entity.SettlementRun, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, run_date, status, total_amount, created_at, updated_at FROM settlement_runs WHERE status=$1 ORDER BY run_date LIMIT 100`, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.SettlementRun
	for rows.Next() {
		var run entity.SettlementRun
		if err := rows.Scan(&run.ID, &run.RunDate, &run.Status, &run.TotalAmount, &run.CreatedAt, &run.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, &run)
	}
	return out, rows.Err()
}

// ---- RestaurantSettlement ----

type SQLRestaurantSettlementRepository struct{ db *sql.DB }

func NewSQLRestaurantSettlementRepository(db *sql.DB) *SQLRestaurantSettlementRepository {
	return &SQLRestaurantSettlementRepository{db: db}
}

func (r *SQLRestaurantSettlementRepository) Create(ctx context.Context, s *entity.RestaurantSettlement) error {
	return r.db.QueryRowContext(ctx, `INSERT INTO restaurant_settlements (id, settlement_run_id, restaurant_id, order_count, gross_amount, commission, net_amount, status) VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id`,
		s.ID, s.SettlementRunID, s.RestaurantID, s.OrderCount, s.GrossAmount, s.Commission, s.NetAmount, s.Status).Scan(&s.ID)
}

func (r *SQLRestaurantSettlementRepository) FindByID(ctx context.Context, id int64) (*entity.RestaurantSettlement, error) {
	var s entity.RestaurantSettlement
	err := r.db.QueryRowContext(ctx, `SELECT id, settlement_run_id, restaurant_id, order_count, gross_amount, commission, net_amount, status FROM restaurant_settlements WHERE id=$1`, id).
		Scan(&s.ID, &s.SettlementRunID, &s.RestaurantID, &s.OrderCount, &s.GrossAmount, &s.Commission, &s.NetAmount, &s.Status)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("restaurant settlement not found")
		}
		return nil, err
	}
	return &s, nil
}

func (r *SQLRestaurantSettlementRepository) FindByRunID(ctx context.Context, runID int64) ([]*entity.RestaurantSettlement, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, settlement_run_id, restaurant_id, order_count, gross_amount, commission, net_amount, status FROM restaurant_settlements WHERE settlement_run_id=$1 LIMIT 100`, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.RestaurantSettlement
	for rows.Next() {
		var s entity.RestaurantSettlement
		if err := rows.Scan(&s.ID, &s.SettlementRunID, &s.RestaurantID, &s.OrderCount, &s.GrossAmount, &s.Commission, &s.NetAmount, &s.Status); err != nil {
			return nil, err
		}
		out = append(out, &s)
	}
	return out, rows.Err()
}

func (r *SQLRestaurantSettlementRepository) FindByRestaurantID(ctx context.Context, restaurantID int64, offset, limit int) ([]*entity.RestaurantSettlement, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, settlement_run_id, restaurant_id, order_count, gross_amount, commission, net_amount, status FROM restaurant_settlements WHERE restaurant_id=$1 ORDER BY id DESC LIMIT $2 OFFSET $3`, restaurantID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.RestaurantSettlement
	for rows.Next() {
		var s entity.RestaurantSettlement
		if err := rows.Scan(&s.ID, &s.SettlementRunID, &s.RestaurantID, &s.OrderCount, &s.GrossAmount, &s.Commission, &s.NetAmount, &s.Status); err != nil {
			return nil, err
		}
		out = append(out, &s)
	}
	return out, rows.Err()
}

func (r *SQLRestaurantSettlementRepository) FindByDateRange(ctx context.Context, from, to string) ([]*entity.RestaurantSettlement, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT rs.id, rs.settlement_run_id, rs.restaurant_id, rs.order_count, rs.gross_amount, rs.commission, rs.net_amount, rs.status FROM restaurant_settlements rs JOIN settlement_runs sr ON rs.settlement_run_id = sr.id WHERE sr.run_date BETWEEN $1 AND $2 LIMIT 100`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.RestaurantSettlement
	for rows.Next() {
		var s entity.RestaurantSettlement
		if err := rows.Scan(&s.ID, &s.SettlementRunID, &s.RestaurantID, &s.OrderCount, &s.GrossAmount, &s.Commission, &s.NetAmount, &s.Status); err != nil {
			return nil, err
		}
		out = append(out, &s)
	}
	return out, rows.Err()
}

func (r *SQLRestaurantSettlementRepository) Update(ctx context.Context, s *entity.RestaurantSettlement) error {
	_, err := r.db.ExecContext(ctx, `UPDATE restaurant_settlements SET order_count=$2, gross_amount=$3, commission=$4, net_amount=$5, status=$6 WHERE id=$1`,
		s.ID, s.OrderCount, s.GrossAmount, s.Commission, s.NetAmount, s.Status)
	return err
}