package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/bhukkad/commerce/internal/entity"
)

// ---- Coupon ----

type CouponRepository interface {
	Create(ctx context.Context, coupon *entity.Coupon) error
	FindByCode(ctx context.Context, code string) (*entity.Coupon, error)
	FindByID(ctx context.Context, id int64) (*entity.Coupon, error)
	Update(ctx context.Context, coupon *entity.Coupon) error
	FindActive(ctx context.Context, offset, limit int) ([]*entity.Coupon, error)
	IncrementUsage(ctx context.Context, couponID int64) error
}

type SQLCouponRepository struct{ db *sql.DB }

func NewSQLCouponRepository(db *sql.DB) *SQLCouponRepository { return &SQLCouponRepository{db: db} }

func (r *SQLCouponRepository) Create(ctx context.Context, c *entity.Coupon) error {
	if c.CreatedAt.IsZero() {
		c.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `
		INSERT INTO coupons (id, code, type, value, min_order, max_uses, used_count, expires_at, is_active, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING id, created_at
	`, c.ID, c.Code, c.Type, c.Value, c.MinOrder, c.MaxUses, c.UsedCount, c.ExpiresAt, c.IsActive, c.CreatedAt).
		Scan(&c.ID, &c.CreatedAt)
}

func (r *SQLCouponRepository) FindByCode(ctx context.Context, code string) (*entity.Coupon, error) {
	var c entity.Coupon
	var expiresAt sql.NullTime
	err := r.db.QueryRowContext(ctx, `
		SELECT id, code, type, value, min_order, max_uses, used_count, expires_at, is_active, created_at
		FROM coupons WHERE code = $1
	`, code).Scan(&c.ID, &c.Code, &c.Type, &c.Value, &c.MinOrder, &c.MaxUses, &c.UsedCount, &expiresAt, &c.IsActive, &c.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("coupon not found")
		}
		return nil, err
	}
	if expiresAt.Valid {
		c.ExpiresAt = &expiresAt.Time
	}
	return &c, nil
}

func (r *SQLCouponRepository) FindByID(ctx context.Context, id int64) (*entity.Coupon, error) {
	var c entity.Coupon
	var expiresAt sql.NullTime
	err := r.db.QueryRowContext(ctx, `
		SELECT id, code, type, value, min_order, max_uses, used_count, expires_at, is_active, created_at
		FROM coupons WHERE id = $1
	`, id).Scan(&c.ID, &c.Code, &c.Type, &c.Value, &c.MinOrder, &c.MaxUses, &c.UsedCount, &expiresAt, &c.IsActive, &c.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("coupon not found")
		}
		return nil, err
	}
	if expiresAt.Valid {
		c.ExpiresAt = &expiresAt.Time
	}
	return &c, nil
}

func (r *SQLCouponRepository) Update(ctx context.Context, c *entity.Coupon) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE coupons SET type=$2, value=$3, min_order=$4, max_uses=$5, used_count=$6, expires_at=$7, is_active=$8 WHERE id=$1
	`, c.ID, c.Type, c.Value, c.MinOrder, c.MaxUses, c.UsedCount, c.ExpiresAt, c.IsActive)
	return err
}

func (r *SQLCouponRepository) FindActive(ctx context.Context, offset, limit int) ([]*entity.Coupon, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, code, type, value, min_order, max_uses, used_count, expires_at, is_active, created_at
		FROM coupons WHERE is_active = true AND (expires_at IS NULL OR expires_at > now())
		ORDER BY created_at DESC LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.Coupon
	for rows.Next() {
		var c entity.Coupon
		var expiresAt sql.NullTime
		if err := rows.Scan(&c.ID, &c.Code, &c.Type, &c.Value, &c.MinOrder, &c.MaxUses, &c.UsedCount, &expiresAt, &c.IsActive, &c.CreatedAt); err != nil {
			return nil, err
		}
		if expiresAt.Valid {
			c.ExpiresAt = &expiresAt.Time
		}
		out = append(out, &c)
	}
	return out, rows.Err()
}

func (r *SQLCouponRepository) IncrementUsage(ctx context.Context, couponID int64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE coupons SET used_count = used_count + 1 WHERE id = $1`, couponID)
	return err
}

// CouponUsageRepository tracks coupon redemptions.
type CouponUsageRepository interface {
	Create(ctx context.Context, usage *entity.CouponUsage) error
	FindByCouponID(ctx context.Context, couponID int64) ([]*entity.CouponUsage, error)
}

type SQLCouponUsageRepository struct{ db *sql.DB }

func NewSQLCouponUsageRepository(db *sql.DB) *SQLCouponUsageRepository { return &SQLCouponUsageRepository{db: db} }

func (r *SQLCouponUsageRepository) Create(ctx context.Context, u *entity.CouponUsage) error {
	if u.UsedAt.IsZero() {
		u.UsedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `
		INSERT INTO coupon_usages (id, coupon_id, order_id, used_at)
		VALUES ($1,$2,$3,$4)
		RETURNING id
	`, u.ID, u.CouponID, u.OrderID, u.UsedAt).Scan(&u.ID)
}

func (r *SQLCouponUsageRepository) FindByCouponID(ctx context.Context, couponID int64) ([]*entity.CouponUsage, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, coupon_id, order_id, used_at FROM coupon_usages WHERE coupon_id = $1 ORDER BY used_at DESC
	`, couponID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.CouponUsage
	for rows.Next() {
		var u entity.CouponUsage
		if err := rows.Scan(&u.ID, &u.CouponID, &u.OrderID, &u.UsedAt); err != nil {
			return nil, err
		}
		out = append(out, &u)
	}
	return out, rows.Err()
}

// ---- GiftOrder ----

type GiftOrderRepository interface {
	Create(ctx context.Context, go_ *entity.GiftOrder) error
	FindByID(ctx context.Context, id int64) (*entity.GiftOrder, error)
	FindByGiftCardID(ctx context.Context, giftCardID int64) ([]*entity.GiftOrder, error)
	Update(ctx context.Context, go_ *entity.GiftOrder) error
}

type SQLGiftOrderRepository struct{ db *sql.DB }

func NewSQLGiftOrderRepository(db *sql.DB) *SQLGiftOrderRepository { return &SQLGiftOrderRepository{db: db} }

func (r *SQLGiftOrderRepository) Create(ctx context.Context, g *entity.GiftOrder) error {
	if g.CreatedAt.IsZero() {
		g.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `
		INSERT INTO gift_orders (id, gift_card_id, buyer_id, recipient, amount, status, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		RETURNING id, created_at
	`, g.ID, g.GiftCardID, g.BuyerID, g.Recipient, g.Amount, g.Status, g.CreatedAt).Scan(&g.ID, &g.CreatedAt)
}

func (r *SQLGiftOrderRepository) FindByID(ctx context.Context, id int64) (*entity.GiftOrder, error) {
	var g entity.GiftOrder
	err := r.db.QueryRowContext(ctx, `
		SELECT id, gift_card_id, buyer_id, recipient, amount, status, created_at
		FROM gift_orders WHERE id = $1
	`, id).Scan(&g.ID, &g.GiftCardID, &g.BuyerID, &g.Recipient, &g.Amount, &g.Status, &g.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("gift order not found")
		}
		return nil, err
	}
	return &g, nil
}

func (r *SQLGiftOrderRepository) FindByGiftCardID(ctx context.Context, giftCardID int64) ([]*entity.GiftOrder, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, gift_card_id, buyer_id, recipient, amount, status, created_at FROM gift_orders WHERE gift_card_id = $1 ORDER BY created_at DESC LIMIT 100`, giftCardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.GiftOrder
	for rows.Next() {
		var g entity.GiftOrder
		if err := rows.Scan(&g.ID, &g.GiftCardID, &g.BuyerID, &g.Recipient, &g.Amount, &g.Status, &g.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &g)
	}
	return out, rows.Err()
}

func (r *SQLGiftOrderRepository) Update(ctx context.Context, g *entity.GiftOrder) error {
	_, err := r.db.ExecContext(ctx, `UPDATE gift_orders SET status=$2 WHERE id=$1`, g.ID, g.Status)
	return err
}

// ---- GroupOrderMember ----

type GroupOrderMemberRepository interface {
	Create(ctx context.Context, member *entity.GroupOrderMember) error
	FindByGroupID(ctx context.Context, groupID int64) ([]*entity.GroupOrderMember, error)
	FindByUserID(ctx context.Context, userID int64) ([]*entity.GroupOrderMember, error)
	Delete(ctx context.Context, groupID, userID int64) error
}

type SQLGroupOrderMemberRepository struct{ db *sql.DB }

func NewSQLGroupOrderMemberRepository(db *sql.DB) *SQLGroupOrderMemberRepository { return &SQLGroupOrderMemberRepository{db: db} }

func (r *SQLGroupOrderMemberRepository) Create(ctx context.Context, m *entity.GroupOrderMember) error {
	if m.JoinedAt.IsZero() {
		m.JoinedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `
		INSERT INTO group_order_members (id, group_id, user_id, joined_at)
		VALUES ($1,$2,$3,$4)
		RETURNING id
	`, m.ID, m.GroupID, m.UserID, m.JoinedAt).Scan(&m.ID)
}

func (r *SQLGroupOrderMemberRepository) FindByGroupID(ctx context.Context, groupID int64) ([]*entity.GroupOrderMember, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, group_id, user_id, joined_at FROM group_order_members WHERE group_id = $1 ORDER BY joined_at LIMIT 100`, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.GroupOrderMember
	for rows.Next() {
		var m entity.GroupOrderMember
		if err := rows.Scan(&m.ID, &m.GroupID, &m.UserID, &m.JoinedAt); err != nil {
			return nil, err
		}
		out = append(out, &m)
	}
	return out, rows.Err()
}

func (r *SQLGroupOrderMemberRepository) FindByUserID(ctx context.Context, userID int64) ([]*entity.GroupOrderMember, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, group_id, user_id, joined_at FROM group_order_members WHERE user_id = $1 ORDER BY joined_at DESC LIMIT 100`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.GroupOrderMember
	for rows.Next() {
		var m entity.GroupOrderMember
		if err := rows.Scan(&m.ID, &m.GroupID, &m.UserID, &m.JoinedAt); err != nil {
			return nil, err
		}
		out = append(out, &m)
	}
	return out, rows.Err()
}

func (r *SQLGroupOrderMemberRepository) Delete(ctx context.Context, groupID, userID int64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM group_order_members WHERE group_id = $1 AND user_id = $2`, groupID, userID)
	return err
}

// ---- OrderDeliveryProof ----

type OrderDeliveryProofRepository interface {
	Create(ctx context.Context, proof *entity.OrderDeliveryProof) error
	FindByOrderID(ctx context.Context, orderID int64) (*entity.OrderDeliveryProof, error)
	Update(ctx context.Context, proof *entity.OrderDeliveryProof) error
}

type SQLOrderDeliveryProofRepository struct{ db *sql.DB }

func NewSQLOrderDeliveryProofRepository(db *sql.DB) *SQLOrderDeliveryProofRepository { return &SQLOrderDeliveryProofRepository{db: db} }

func (r *SQLOrderDeliveryProofRepository) Create(ctx context.Context, p *entity.OrderDeliveryProof) error {
	if p.CreatedAt.IsZero() {
		p.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `
		INSERT INTO order_delivery_proofs (id, order_id, image_url, otp, created_at)
		VALUES ($1,$2,$3,$4,$5)
		RETURNING id, created_at
	`, p.ID, p.OrderID, p.ImageURL, p.Otp, p.CreatedAt).Scan(&p.ID, &p.CreatedAt)
}

func (r *SQLOrderDeliveryProofRepository) FindByOrderID(ctx context.Context, orderID int64) (*entity.OrderDeliveryProof, error) {
	var p entity.OrderDeliveryProof
	err := r.db.QueryRowContext(ctx, `SELECT id, order_id, image_url, otp, created_at FROM order_delivery_proofs WHERE order_id = $1`, orderID).
		Scan(&p.ID, &p.OrderID, &p.ImageURL, &p.Otp, &p.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("delivery proof not found")
		}
		return nil, err
	}
	return &p, nil
}

func (r *SQLOrderDeliveryProofRepository) Update(ctx context.Context, p *entity.OrderDeliveryProof) error {
	_, err := r.db.ExecContext(ctx, `UPDATE order_delivery_proofs SET image_url=$2, otp=$3 WHERE id=$1`, p.ID, p.ImageURL, p.Otp)
	return err
}

// ---- OrderEtaSnapshot ----

type OrderEtaSnapshotRepository interface {
	Create(ctx context.Context, snapshot *entity.OrderEtaSnapshot) error
	FindByOrderID(ctx context.Context, orderID int64) ([]*entity.OrderEtaSnapshot, error)
}

type SQLOrderEtaSnapshotRepository struct{ db *sql.DB }

func NewSQLOrderEtaSnapshotRepository(db *sql.DB) *SQLOrderEtaSnapshotRepository { return &SQLOrderEtaSnapshotRepository{db: db} }

func (r *SQLOrderEtaSnapshotRepository) Create(ctx context.Context, s *entity.OrderEtaSnapshot) error {
	if s.CreatedAt.IsZero() {
		s.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `
		INSERT INTO order_eta_snapshots (id, order_id, eta_minutes, created_at)
		VALUES ($1,$2,$3,$4)
		RETURNING id
	`, s.ID, s.OrderID, s.EtaMinutes, s.CreatedAt).Scan(&s.ID)
}

func (r *SQLOrderEtaSnapshotRepository) FindByOrderID(ctx context.Context, orderID int64) ([]*entity.OrderEtaSnapshot, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, order_id, eta_minutes, created_at FROM order_eta_snapshots WHERE order_id = $1 ORDER BY created_at DESC LIMIT 100`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.OrderEtaSnapshot
	for rows.Next() {
		var s entity.OrderEtaSnapshot
		if err := rows.Scan(&s.ID, &s.OrderID, &s.EtaMinutes, &s.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &s)
	}
	return out, rows.Err()
}

// ---- OrderInvoice ----

type OrderInvoiceRepository interface {
	Create(ctx context.Context, inv *entity.OrderInvoice) error
	FindByOrderID(ctx context.Context, orderID int64) (*entity.OrderInvoice, error)
	FindByNumber(ctx context.Context, number string) (*entity.OrderInvoice, error)
}

type SQLOrderInvoiceRepository struct{ db *sql.DB }

func NewSQLOrderInvoiceRepository(db *sql.DB) *SQLOrderInvoiceRepository { return &SQLOrderInvoiceRepository{db: db} }

func (r *SQLOrderInvoiceRepository) Create(ctx context.Context, i *entity.OrderInvoice) error {
	if i.IssuedAt.IsZero() {
		i.IssuedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `
		INSERT INTO order_invoices (id, order_id, number, amount, issued_at)
		VALUES ($1,$2,$3,$4,$5)
		RETURNING id
	`, i.ID, i.OrderID, i.Number, i.Amount, i.IssuedAt).Scan(&i.ID)
}

func (r *SQLOrderInvoiceRepository) FindByOrderID(ctx context.Context, orderID int64) (*entity.OrderInvoice, error) {
	var i entity.OrderInvoice
	err := r.db.QueryRowContext(ctx, `SELECT id, order_id, number, amount, issued_at FROM order_invoices WHERE order_id = $1`, orderID).
		Scan(&i.ID, &i.OrderID, &i.Number, &i.Amount, &i.IssuedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("invoice not found")
		}
		return nil, err
	}
	return &i, nil
}

func (r *SQLOrderInvoiceRepository) FindByNumber(ctx context.Context, number string) (*entity.OrderInvoice, error) {
	var i entity.OrderInvoice
	err := r.db.QueryRowContext(ctx, `SELECT id, order_id, number, amount, issued_at FROM order_invoices WHERE number = $1`, number).
		Scan(&i.ID, &i.OrderID, &i.Number, &i.Amount, &i.IssuedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("invoice not found")
		}
		return nil, err
	}
	return &i, nil
}

// ---- AgentCodWallet ----

type AgentCodWalletRepository interface {
	Create(ctx context.Context, w *entity.AgentCodWallet) error
	FindByAgentID(ctx context.Context, agentID int64) (*entity.AgentCodWallet, error)
	Update(ctx context.Context, w *entity.AgentCodWallet) error
}

type SQLAgentCodWalletRepository struct{ db *sql.DB }

func NewSQLAgentCodWalletRepository(db *sql.DB) *SQLAgentCodWalletRepository { return &SQLAgentCodWalletRepository{db: db} }

func (r *SQLAgentCodWalletRepository) Create(ctx context.Context, w *entity.AgentCodWallet) error {
	if w.UpdatedAt.IsZero() {
		w.UpdatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO agent_cod_wallets (id, agent_id, balance, updated_at) VALUES ($1,$2,$3,$4) RETURNING id`,
		w.ID, w.AgentID, w.Balance, w.UpdatedAt).Scan(&w.ID)
}

func (r *SQLAgentCodWalletRepository) FindByAgentID(ctx context.Context, agentID int64) (*entity.AgentCodWallet, error) {
	var w entity.AgentCodWallet
	err := r.db.QueryRowContext(ctx, `SELECT id, agent_id, balance, updated_at FROM agent_cod_wallets WHERE agent_id = $1`, agentID).
		Scan(&w.ID, &w.AgentID, &w.Balance, &w.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("cod wallet not found")
		}
		return nil, err
	}
	return &w, nil
}

func (r *SQLAgentCodWalletRepository) Update(ctx context.Context, w *entity.AgentCodWallet) error {
	_, err := r.db.ExecContext(ctx, `UPDATE agent_cod_wallets SET balance=$2, updated_at=$3 WHERE id=$1`, w.ID, w.Balance, time.Now().UTC())
	return err
}

// ---- CodWalletLedger ----

type CodWalletLedgerRepository interface {
	Create(ctx context.Context, l *entity.CodWalletLedger) error
	FindByWalletID(ctx context.Context, walletID int64, offset, limit int) ([]*entity.CodWalletLedger, error)
}

type SQLCodWalletLedgerRepository struct{ db *sql.DB }

func NewSQLCodWalletLedgerRepository(db *sql.DB) *SQLCodWalletLedgerRepository { return &SQLCodWalletLedgerRepository{db: db} }

func (r *SQLCodWalletLedgerRepository) Create(ctx context.Context, l *entity.CodWalletLedger) error {
	if l.CreatedAt.IsZero() {
		l.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO cod_wallet_ledgers (id, wallet_id, amount, type, created_at) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
		l.ID, l.WalletID, l.Amount, l.Type, l.CreatedAt).Scan(&l.ID)
}

func (r *SQLCodWalletLedgerRepository) FindByWalletID(ctx context.Context, walletID int64, offset, limit int) ([]*entity.CodWalletLedger, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, wallet_id, amount, type, created_at FROM cod_wallet_ledgers WHERE wallet_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, walletID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.CodWalletLedger
	for rows.Next() {
		var l entity.CodWalletLedger
		if err := rows.Scan(&l.ID, &l.WalletID, &l.Amount, &l.Type, &l.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &l)
	}
	return out, rows.Err()
}

// ---- CommissionTier ----

type CommissionTierRepository interface {
	Create(ctx context.Context, t *entity.CommissionTier) error
	FindByID(ctx context.Context, id int64) (*entity.CommissionTier, error)
	FindActive(ctx context.Context) ([]*entity.CommissionTier, error)
}

type SQLCommissionTierRepository struct{ db *sql.DB }

func NewSQLCommissionTierRepository(db *sql.DB) *SQLCommissionTierRepository { return &SQLCommissionTierRepository{db: db} }

func (r *SQLCommissionTierRepository) Create(ctx context.Context, t *entity.CommissionTier) error {
	return r.db.QueryRowContext(ctx, `INSERT INTO commission_tiers (id, name, percentage) VALUES ($1,$2,$3) RETURNING id`, t.ID, t.Name, t.Percentage).Scan(&t.ID)
}

func (r *SQLCommissionTierRepository) FindByID(ctx context.Context, id int64) (*entity.CommissionTier, error) {
	var t entity.CommissionTier
	err := r.db.QueryRowContext(ctx, `SELECT id, name, percentage FROM commission_tiers WHERE id = $1`, id).
		Scan(&t.ID, &t.Name, &t.Percentage)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("commission tier not found")
		}
		return nil, err
	}
	return &t, nil
}

func (r *SQLCommissionTierRepository) FindActive(ctx context.Context) ([]*entity.CommissionTier, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, percentage FROM commission_tiers ORDER BY percentage ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.CommissionTier
	for rows.Next() {
		var t entity.CommissionTier
		if err := rows.Scan(&t.ID, &t.Name, &t.Percentage); err != nil {
			return nil, err
		}
		out = append(out, &t)
	}
	return out, rows.Err()
}

// ---- RiderEarning ----

type RiderEarningRepository interface {
	Create(ctx context.Context, e *entity.RiderEarning) error
	FindByRiderID(ctx context.Context, riderID int64, offset, limit int) ([]*entity.RiderEarning, error)
	FindByOrderID(ctx context.Context, orderID int64) (*entity.RiderEarning, error)
}

type SQLRiderEarningRepository struct{ db *sql.DB }

func NewSQLRiderEarningRepository(db *sql.DB) *SQLRiderEarningRepository { return &SQLRiderEarningRepository{db: db} }

func (r *SQLRiderEarningRepository) Create(ctx context.Context, e *entity.RiderEarning) error {
	if e.CreatedAt.IsZero() {
		e.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO rider_earnings (id, rider_id, order_id, amount, created_at) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
		e.ID, e.RiderID, e.OrderID, e.Amount, e.CreatedAt).Scan(&e.ID)
}

func (r *SQLRiderEarningRepository) FindByRiderID(ctx context.Context, riderID int64, offset, limit int) ([]*entity.RiderEarning, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, rider_id, order_id, amount, created_at FROM rider_earnings WHERE rider_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, riderID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.RiderEarning
	for rows.Next() {
		var e entity.RiderEarning
		if err := rows.Scan(&e.ID, &e.RiderID, &e.OrderID, &e.Amount, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &e)
	}
	return out, rows.Err()
}

func (r *SQLRiderEarningRepository) FindByOrderID(ctx context.Context, orderID int64) (*entity.RiderEarning, error) {
	var e entity.RiderEarning
	err := r.db.QueryRowContext(ctx, `SELECT id, rider_id, order_id, amount, created_at FROM rider_earnings WHERE order_id = $1`, orderID).
		Scan(&e.ID, &e.RiderID, &e.OrderID, &e.Amount, &e.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("rider earning not found")
		}
		return nil, err
	}
	return &e, nil
}

// ---- AgentActiveLoad ----

type AgentActiveLoadRepository interface {
	Create(ctx context.Context, l *entity.AgentActiveLoad) error
	FindByAgentID(ctx context.Context, agentID int64) (*entity.AgentActiveLoad, error)
	Update(ctx context.Context, l *entity.AgentActiveLoad) error
}

type SQLAgentActiveLoadRepository struct{ db *sql.DB }

func NewSQLAgentActiveLoadRepository(db *sql.DB) *SQLAgentActiveLoadRepository { return &SQLAgentActiveLoadRepository{db: db} }

func (r *SQLAgentActiveLoadRepository) Create(ctx context.Context, l *entity.AgentActiveLoad) error {
	return r.db.QueryRowContext(ctx, `INSERT INTO agent_active_loads (agent_id, active_load) VALUES ($1,$2) RETURNING agent_id`, l.AgentID, l.ActiveLoad).Scan(&l.AgentID)
}

func (r *SQLAgentActiveLoadRepository) FindByAgentID(ctx context.Context, agentID int64) (*entity.AgentActiveLoad, error) {
	var l entity.AgentActiveLoad
	err := r.db.QueryRowContext(ctx, `SELECT agent_id, active_load FROM agent_active_loads WHERE agent_id = $1`, agentID).
		Scan(&l.AgentID, &l.ActiveLoad)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("agent active load not found")
		}
		return nil, err
	}
	return &l, nil
}

func (r *SQLAgentActiveLoadRepository) Update(ctx context.Context, l *entity.AgentActiveLoad) error {
	_, err := r.db.ExecContext(ctx, `UPDATE agent_active_loads SET active_load=$2 WHERE agent_id=$1`, l.AgentID, l.ActiveLoad)
	return err
}

// ---- AgentShift ----

type AgentShiftRepository interface {
	Create(ctx context.Context, s *entity.AgentShift) error
	FindByAgentID(ctx context.Context, agentID int64, offset, limit int) ([]*entity.AgentShift, error)
	Update(ctx context.Context, s *entity.AgentShift) error
}

type SQLAgentShiftRepository struct{ db *sql.DB }

func NewSQLAgentShiftRepository(db *sql.DB) *SQLAgentShiftRepository { return &SQLAgentShiftRepository{db: db} }

func (r *SQLAgentShiftRepository) Create(ctx context.Context, s *entity.AgentShift) error {
	if s.StartAt.IsZero() {
		s.StartAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO agent_shifts (id, agent_id, start_at, end_at) VALUES ($1,$2,$3,$4) RETURNING id`,
		s.ID, s.AgentID, s.StartAt, s.EndAt).Scan(&s.ID)
}

func (r *SQLAgentShiftRepository) FindByAgentID(ctx context.Context, agentID int64, offset, limit int) ([]*entity.AgentShift, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, agent_id, start_at, end_at FROM agent_shifts WHERE agent_id = $1 ORDER BY start_at DESC LIMIT $2 OFFSET $3`, agentID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.AgentShift
	for rows.Next() {
		var s entity.AgentShift
		if err := rows.Scan(&s.ID, &s.AgentID, &s.StartAt, &s.EndAt); err != nil {
			return nil, err
		}
		out = append(out, &s)
	}
	return out, rows.Err()
}

func (r *SQLAgentShiftRepository) Update(ctx context.Context, s *entity.AgentShift) error {
	_, err := r.db.ExecContext(ctx, `UPDATE agent_shifts SET end_at=$3 WHERE id=$1`, s.ID, s.EndAt)
	return err
}

// ---- CityConfig ----

type CityConfigRepository interface {
	Create(ctx context.Context, c *entity.CityConfig) error
	FindByID(ctx context.Context, id int64) (*entity.CityConfig, error)
	FindByName(ctx context.Context, name string) (*entity.CityConfig, error)
	FindActive(ctx context.Context) ([]*entity.CityConfig, error)
	Update(ctx context.Context, c *entity.CityConfig) error
}

type SQLCityConfigRepository struct{ db *sql.DB }

func NewSQLCityConfigRepository(db *sql.DB) *SQLCityConfigRepository { return &SQLCityConfigRepository{db: db} }

func (r *SQLCityConfigRepository) Create(ctx context.Context, c *entity.CityConfig) error {
	return r.db.QueryRowContext(ctx, `INSERT INTO city_configs (id, name, is_active) VALUES ($1,$2,$3) RETURNING id`, c.ID, c.Name, c.IsActive).Scan(&c.ID)
}

func (r *SQLCityConfigRepository) FindByID(ctx context.Context, id int64) (*entity.CityConfig, error) {
	var c entity.CityConfig
	err := r.db.QueryRowContext(ctx, `SELECT id, name, is_active FROM city_configs WHERE id = $1`, id).
		Scan(&c.ID, &c.Name, &c.IsActive)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("city config not found")
		}
		return nil, err
	}
	return &c, nil
}

func (r *SQLCityConfigRepository) FindByName(ctx context.Context, name string) (*entity.CityConfig, error) {
	var c entity.CityConfig
	err := r.db.QueryRowContext(ctx, `SELECT id, name, is_active FROM city_configs WHERE name = $1`, name).
		Scan(&c.ID, &c.Name, &c.IsActive)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("city config not found")
		}
		return nil, err
	}
	return &c, nil
}

func (r *SQLCityConfigRepository) FindActive(ctx context.Context) ([]*entity.CityConfig, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, is_active FROM city_configs WHERE is_active = true ORDER BY name LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.CityConfig
	for rows.Next() {
		var c entity.CityConfig
		if err := rows.Scan(&c.ID, &c.Name, &c.IsActive); err != nil {
			return nil, err
		}
		out = append(out, &c)
	}
	return out, rows.Err()
}

func (r *SQLCityConfigRepository) Update(ctx context.Context, c *entity.CityConfig) error {
	_, err := r.db.ExecContext(ctx, `UPDATE city_configs SET name=$2, is_active=$3 WHERE id=$1`, c.ID, c.Name, c.IsActive)
	return err
}

// ---- DeliveryZone ----

type DeliveryZoneRepository interface {
	Create(ctx context.Context, z *entity.DeliveryZone) error
	FindByID(ctx context.Context, id int64) (*entity.DeliveryZone, error)
	FindByCityID(ctx context.Context, cityID int64) ([]*entity.DeliveryZone, error)
	FindActive(ctx context.Context) ([]*entity.DeliveryZone, error)
	Update(ctx context.Context, z *entity.DeliveryZone) error
}

type SQLDeliveryZoneRepository struct{ db *sql.DB }

func NewSQLDeliveryZoneRepository(db *sql.DB) *SQLDeliveryZoneRepository { return &SQLDeliveryZoneRepository{db: db} }

func (r *SQLDeliveryZoneRepository) Create(ctx context.Context, z *entity.DeliveryZone) error {
	return r.db.QueryRowContext(ctx, `INSERT INTO delivery_zones (id, name, city_id, is_active) VALUES ($1,$2,$3,$4) RETURNING id`, z.ID, z.Name, z.CityID, z.IsActive).Scan(&z.ID)
}

func (r *SQLDeliveryZoneRepository) FindByID(ctx context.Context, id int64) (*entity.DeliveryZone, error) {
	var z entity.DeliveryZone
	err := r.db.QueryRowContext(ctx, `SELECT id, name, city_id, is_active FROM delivery_zones WHERE id = $1`, id).
		Scan(&z.ID, &z.Name, &z.CityID, &z.IsActive)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("delivery zone not found")
		}
		return nil, err
	}
	return &z, nil
}

func (r *SQLDeliveryZoneRepository) FindByCityID(ctx context.Context, cityID int64) ([]*entity.DeliveryZone, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, city_id, is_active FROM delivery_zones WHERE city_id = $1 AND is_active = true LIMIT 100`, cityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.DeliveryZone
	for rows.Next() {
		var z entity.DeliveryZone
		if err := rows.Scan(&z.ID, &z.Name, &z.CityID, &z.IsActive); err != nil {
			return nil, err
		}
		out = append(out, &z)
	}
	return out, rows.Err()
}

func (r *SQLDeliveryZoneRepository) FindActive(ctx context.Context) ([]*entity.DeliveryZone, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, city_id, is_active FROM delivery_zones WHERE is_active = true ORDER BY name LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.DeliveryZone
	for rows.Next() {
		var z entity.DeliveryZone
		if err := rows.Scan(&z.ID, &z.Name, &z.CityID, &z.IsActive); err != nil {
			return nil, err
		}
		out = append(out, &z)
	}
	return out, rows.Err()
}

func (r *SQLDeliveryZoneRepository) Update(ctx context.Context, z *entity.DeliveryZone) error {
	_, err := r.db.ExecContext(ctx, `UPDATE delivery_zones SET name=$2, city_id=$3, is_active=$4 WHERE id=$1`, z.ID, z.Name, z.CityID, z.IsActive)
	return err
}

// ---- RiderDeliveryBatch ----

type RiderDeliveryBatchRepository interface {
	Create(ctx context.Context, b *entity.RiderDeliveryBatch) error
	FindByID(ctx context.Context, id int64) (*entity.RiderDeliveryBatch, error)
	FindByRiderID(ctx context.Context, riderID int64, offset, limit int) ([]*entity.RiderDeliveryBatch, error)
	Update(ctx context.Context, b *entity.RiderDeliveryBatch) error
}

type SQLRiderDeliveryBatchRepository struct{ db *sql.DB }

func NewSQLRiderDeliveryBatchRepository(db *sql.DB) *SQLRiderDeliveryBatchRepository { return &SQLRiderDeliveryBatchRepository{db: db} }

func (r *SQLRiderDeliveryBatchRepository) Create(ctx context.Context, b *entity.RiderDeliveryBatch) error {
	if b.CreatedAt.IsZero() {
		b.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO rider_delivery_batches (id, rider_id, status, created_at) VALUES ($1,$2,$3,$4) RETURNING id`,
		b.ID, b.RiderID, b.Status, b.CreatedAt).Scan(&b.ID)
}

func (r *SQLRiderDeliveryBatchRepository) FindByID(ctx context.Context, id int64) (*entity.RiderDeliveryBatch, error) {
	var b entity.RiderDeliveryBatch
	err := r.db.QueryRowContext(ctx, `SELECT id, rider_id, status, created_at FROM rider_delivery_batches WHERE id = $1`, id).
		Scan(&b.ID, &b.RiderID, &b.Status, &b.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("delivery batch not found")
		}
		return nil, err
	}
	return &b, nil
}

func (r *SQLRiderDeliveryBatchRepository) FindByRiderID(ctx context.Context, riderID int64, offset, limit int) ([]*entity.RiderDeliveryBatch, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, rider_id, status, created_at FROM rider_delivery_batches WHERE rider_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, riderID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.RiderDeliveryBatch
	for rows.Next() {
		var b entity.RiderDeliveryBatch
		if err := rows.Scan(&b.ID, &b.RiderID, &b.Status, &b.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &b)
	}
	return out, rows.Err()
}

func (r *SQLRiderDeliveryBatchRepository) Update(ctx context.Context, b *entity.RiderDeliveryBatch) error {
	_, err := r.db.ExecContext(ctx, `UPDATE rider_delivery_batches SET status=$2 WHERE id=$1`, b.ID, b.Status)
	return err
}

// ---- RiderDeliveryBatchOrder ----

type RiderDeliveryBatchOrderRepository interface {
	Create(ctx context.Context, bo *entity.RiderDeliveryBatchOrder) error
	FindByBatchID(ctx context.Context, batchID int64) ([]*entity.RiderDeliveryBatchOrder, error)
	FindByOrderID(ctx context.Context, orderID int64) ([]*entity.RiderDeliveryBatchOrder, error)
}

type SQLRiderDeliveryBatchOrderRepository struct{ db *sql.DB }

func NewSQLRiderDeliveryBatchOrderRepository(db *sql.DB) *SQLRiderDeliveryBatchOrderRepository { return &SQLRiderDeliveryBatchOrderRepository{db: db} }

func (r *SQLRiderDeliveryBatchOrderRepository) Create(ctx context.Context, bo *entity.RiderDeliveryBatchOrder) error {
	return r.db.QueryRowContext(ctx, `INSERT INTO rider_delivery_batch_orders (id, batch_id, order_id) VALUES ($1,$2,$3) RETURNING id`, bo.ID, bo.BatchID, bo.OrderID).Scan(&bo.ID)
}

func (r *SQLRiderDeliveryBatchOrderRepository) FindByBatchID(ctx context.Context, batchID int64) ([]*entity.RiderDeliveryBatchOrder, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, batch_id, order_id FROM rider_delivery_batch_orders WHERE batch_id = $1 LIMIT 100`, batchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.RiderDeliveryBatchOrder
	for rows.Next() {
		var bo entity.RiderDeliveryBatchOrder
		if err := rows.Scan(&bo.ID, &bo.BatchID, &bo.OrderID); err != nil {
			return nil, err
		}
		out = append(out, &bo)
	}
	return out, rows.Err()
}

func (r *SQLRiderDeliveryBatchOrderRepository) FindByOrderID(ctx context.Context, orderID int64) ([]*entity.RiderDeliveryBatchOrder, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, batch_id, order_id FROM rider_delivery_batch_orders WHERE order_id = $1 LIMIT 100`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.RiderDeliveryBatchOrder
	for rows.Next() {
		var bo entity.RiderDeliveryBatchOrder
		if err := rows.Scan(&bo.ID, &bo.BatchID, &bo.OrderID); err != nil {
			return nil, err
		}
		out = append(out, &bo)
	}
	return out, rows.Err()
}

// ---- RiderLocationUpdate ----

type RiderLocationUpdateRepository interface {
	Create(ctx context.Context, u *entity.RiderLocationUpdate) error
	FindByRiderID(ctx context.Context, riderID int64, offset, limit int) ([]*entity.RiderLocationUpdate, error)
	FindLatestByRiderID(ctx context.Context, riderID int64) (*entity.RiderLocationUpdate, error)
}

type SQLRiderLocationUpdateRepository struct{ db *sql.DB }

func NewSQLRiderLocationUpdateRepository(db *sql.DB) *SQLRiderLocationUpdateRepository { return &SQLRiderLocationUpdateRepository{db: db} }

func (r *SQLRiderLocationUpdateRepository) Create(ctx context.Context, u *entity.RiderLocationUpdate) error {
	if u.CreatedAt.IsZero() {
		u.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO rider_location_updates (id, rider_id, lat, lng, created_at) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
		u.ID, u.RiderID, u.Lat, u.Lng, u.CreatedAt).Scan(&u.ID)
}

func (r *SQLRiderLocationUpdateRepository) FindByRiderID(ctx context.Context, riderID int64, offset, limit int) ([]*entity.RiderLocationUpdate, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, rider_id, lat, lng, created_at FROM rider_location_updates WHERE rider_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, riderID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.RiderLocationUpdate
	for rows.Next() {
		var u entity.RiderLocationUpdate
		if err := rows.Scan(&u.ID, &u.RiderID, &u.Lat, &u.Lng, &u.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &u)
	}
	return out, rows.Err()
}

func (r *SQLRiderLocationUpdateRepository) FindLatestByRiderID(ctx context.Context, riderID int64) (*entity.RiderLocationUpdate, error) {
	var u entity.RiderLocationUpdate
	err := r.db.QueryRowContext(ctx, `SELECT id, rider_id, lat, lng, created_at FROM rider_location_updates WHERE rider_id = $1 ORDER BY created_at DESC LIMIT 1`, riderID).
		Scan(&u.ID, &u.RiderID, &u.Lat, &u.Lng, &u.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("location update not found")
		}
		return nil, err
	}
	return &u, nil
}

// ---- ZoneSurgeRule ----

type ZoneSurgeRuleRepository interface {
	Create(ctx context.Context, r *entity.ZoneSurgeRule) error
	FindByID(ctx context.Context, id int64) (*entity.ZoneSurgeRule, error)
	FindByZoneID(ctx context.Context, zoneID int64) ([]*entity.ZoneSurgeRule, error)
	FindActiveByZoneID(ctx context.Context, zoneID int64) (*entity.ZoneSurgeRule, error)
	Update(ctx context.Context, r *entity.ZoneSurgeRule) error
}

type SQLZoneSurgeRuleRepository struct{ db *sql.DB }

func NewSQLZoneSurgeRuleRepository(db *sql.DB) *SQLZoneSurgeRuleRepository { return &SQLZoneSurgeRuleRepository{db: db} }

func (r *SQLZoneSurgeRuleRepository) Create(ctx context.Context, z *entity.ZoneSurgeRule) error {
	return r.db.QueryRowContext(ctx, `INSERT INTO zone_surge_rules (id, zone_id, multiplier, is_active) VALUES ($1,$2,$3,$4) RETURNING id`, z.ID, z.ZoneID, z.Multiplier, z.IsActive).Scan(&z.ID)
}

func (r *SQLZoneSurgeRuleRepository) FindByID(ctx context.Context, id int64) (*entity.ZoneSurgeRule, error) {
	var z entity.ZoneSurgeRule
	err := r.db.QueryRowContext(ctx, `SELECT id, zone_id, multiplier, is_active FROM zone_surge_rules WHERE id = $1`, id).
		Scan(&z.ID, &z.ZoneID, &z.Multiplier, &z.IsActive)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("zone surge rule not found")
		}
		return nil, err
	}
	return &z, nil
}

func (r *SQLZoneSurgeRuleRepository) FindByZoneID(ctx context.Context, zoneID int64) ([]*entity.ZoneSurgeRule, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, zone_id, multiplier, is_active FROM zone_surge_rules WHERE zone_id = $1 ORDER BY is_active DESC, multiplier DESC LIMIT 100`, zoneID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.ZoneSurgeRule
	for rows.Next() {
		var z entity.ZoneSurgeRule
		if err := rows.Scan(&z.ID, &z.ZoneID, &z.Multiplier, &z.IsActive); err != nil {
			return nil, err
		}
		out = append(out, &z)
	}
	return out, rows.Err()
}

func (r *SQLZoneSurgeRuleRepository) FindActiveByZoneID(ctx context.Context, zoneID int64) (*entity.ZoneSurgeRule, error) {
	var z entity.ZoneSurgeRule
	err := r.db.QueryRowContext(ctx, `SELECT id, zone_id, multiplier, is_active FROM zone_surge_rules WHERE zone_id = $1 AND is_active = true ORDER BY multiplier DESC LIMIT 1`, zoneID).
		Scan(&z.ID, &z.ZoneID, &z.Multiplier, &z.IsActive)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("active surge rule not found")
		}
		return nil, err
	}
	return &z, nil
}

func (r *SQLZoneSurgeRuleRepository) Update(ctx context.Context, z *entity.ZoneSurgeRule) error {
	_, err := r.db.ExecContext(ctx, `UPDATE zone_surge_rules SET multiplier=$2, is_active=$3 WHERE id=$1`, z.ID, z.Multiplier, z.IsActive)
	return err
}

// ---- Subscription (for coupon usage tracking) ----

type SubscriptionRepository interface {
	Create(ctx context.Context, s *entity.Subscription) error
	FindByCustomerID(ctx context.Context, customerID int64) ([]*entity.Subscription, error)
	FindByID(ctx context.Context, id int64) (*entity.Subscription, error)
	Update(ctx context.Context, s *entity.Subscription) error
}

type SQLSubscriptionRepository struct{ db *sql.DB }

func NewSQLSubscriptionRepository(db *sql.DB) *SQLSubscriptionRepository { return &SQLSubscriptionRepository{db: db} }

func (r *SQLSubscriptionRepository) Create(ctx context.Context, s *entity.Subscription) error {
	if s.CreatedAt.IsZero() {
		s.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO subscriptions (id, customer_id, restaurant_id, plan, status, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id, created_at, updated_at`,
		s.ID, s.CustomerID, s.RestaurantID, s.Plan, s.Status, s.CreatedAt, s.UpdatedAt).Scan(&s.ID, &s.CreatedAt, &s.UpdatedAt)
}

func (r *SQLSubscriptionRepository) FindByCustomerID(ctx context.Context, customerID int64) ([]*entity.Subscription, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, customer_id, restaurant_id, plan, status, created_at, updated_at FROM subscriptions WHERE customer_id = $1`, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.Subscription
	for rows.Next() {
		var s entity.Subscription
		if err := rows.Scan(&s.ID, &s.CustomerID, &s.RestaurantID, &s.Plan, &s.Status, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, &s)
	}
	return out, rows.Err()
}

func (r *SQLSubscriptionRepository) FindByID(ctx context.Context, id int64) (*entity.Subscription, error) {
	var s entity.Subscription
	err := r.db.QueryRowContext(ctx, `SELECT id, customer_id, restaurant_id, plan, status, created_at, updated_at FROM subscriptions WHERE id = $1`, id).
		Scan(&s.ID, &s.CustomerID, &s.RestaurantID, &s.Plan, &s.Status, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("subscription not found")
		}
		return nil, err
	}
	return &s, nil
}
func (r *SQLSubscriptionRepository) Update(ctx context.Context, s *entity.Subscription) error {
	_, err := r.db.ExecContext(ctx, `UPDATE subscriptions SET status=$2, updated_at=now() WHERE id=$1`, s.ID, s.Status)
	return err
}