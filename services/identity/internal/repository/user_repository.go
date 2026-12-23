package repository

import (
	"context"
	"errors"

	"github.com/bhukkad/identity/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) ListUsers(ctx context.Context, offset, limit int) ([]*model.User, int, error) {
	rows, queryErr := r.db.Query(ctx,
		`SELECT id_uuid as id, email, first_name, last_name, COALESCE(phone,''), password_hash, is_verified, is_active, mfa_enabled, roles, permissions, created_at, updated_at
		 FROM users ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if queryErr != nil {
		return nil, 0, queryErr
	}
	defer rows.Close()

	users := make([]*model.User, 0)
	for rows.Next() {
		var u model.User
		if scanErr := rows.Scan(&u.ID, &u.Email, &u.FirstName, &u.LastName, &u.Phone, &u.PasswordHash, &u.IsVerified, &u.IsActive, &u.MFAEnabled, &u.Roles, &u.Permissions, &u.CreatedAt, &u.UpdatedAt); scanErr != nil {
			// Surface scan failures instead of silently dropping rows
			// (this hid a wrong-column bug that emptied the admin list).
			return nil, 0, scanErr
		}
		users = append(users, &u)
	}

	var total int
	countErr := r.db.QueryRow(context.Background(), `SELECT COUNT(*) FROM users`).Scan(&total)
	if countErr != nil {
		return nil, 0, countErr
	}

	return users, total, nil
}

func (r *UserRepository) GetUserByID(ctx context.Context, id string) (*model.User, error) {
	userID, parseErr := uuid.Parse(id)
	if parseErr != nil {
		return nil, parseErr
	}

	var u model.User
	queryErr := r.db.QueryRow(context.Background(),
		`SELECT id_uuid as id, email, first_name, last_name, COALESCE(phone,''), password_hash, is_verified, is_active, mfa_enabled, roles, permissions, created_at, updated_at
		 FROM users WHERE id_uuid = $1`, userID).Scan(&u.ID, &u.Email, &u.FirstName, &u.LastName, &u.Phone, &u.PasswordHash, &u.IsVerified, &u.IsActive, &u.MFAEnabled, &u.Roles, &u.Permissions, &u.CreatedAt, &u.UpdatedAt)
	if queryErr != nil {
		return nil, queryErr
	}
	return &u, nil
}

func (r *UserRepository) UpdateProfile(ctx context.Context, userID uuid.UUID, firstName, lastName, phone string) error {
	_, err := r.db.Exec(ctx, `UPDATE users SET first_name = COALESCE(NULLIF($2,''), first_name), last_name = COALESCE(NULLIF($3,''), last_name), phone = COALESCE(NULLIF($4,''), phone), updated_at = NOW() WHERE id_uuid = $1`, userID, firstName, lastName, phone)
	return err
}

func (r *UserRepository) VerifyUser(ctx context.Context, id string) error {
	userID, parseErr := uuid.Parse(id)
	if parseErr != nil {
		return parseErr
	}
	_, execErr := r.db.Exec(ctx, `UPDATE users SET is_verified = true, updated_at = NOW() WHERE id_uuid = $1`, userID)
	return execErr
}

func (r *UserRepository) ActivateUser(ctx context.Context, id string) error {
	userID, parseErr := uuid.Parse(id)
	if parseErr != nil {
		return parseErr
	}
	_, execErr := r.db.Exec(ctx, `UPDATE users SET is_active = true, updated_at = NOW() WHERE id_uuid = $1`, userID)
	return execErr
}

func (r *UserRepository) DeactivateUser(ctx context.Context, id string) error {
	userID, parseErr := uuid.Parse(id)
	if parseErr != nil {
		return parseErr
	}
	_, execErr := r.db.Exec(ctx, `UPDATE users SET is_active = false, updated_at = NOW() WHERE id_uuid = $1`, userID)
	return execErr
}

func (r *UserRepository) EraseUser(ctx context.Context, id string) error {
	userID, parseErr := uuid.Parse(id)
	if parseErr != nil {
		return parseErr
	}
	_, execErr := r.db.Exec(ctx, `DELETE FROM users WHERE id_uuid = $1`, userID)
	return execErr
}

func (r *UserRepository) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	var u model.User
	queryErr := r.db.QueryRow(context.Background(),
		`SELECT id, id_uuid as id, email, first_name, last_name, COALESCE(phone,''), password_hash, is_verified, is_active, mfa_enabled, roles, permissions, created_at, updated_at
		 FROM users WHERE email = $1`, email).
		Scan(&u.BigIntID, &u.ID, &u.Email, &u.FirstName, &u.LastName, &u.Phone, &u.PasswordHash, &u.IsVerified, &u.IsActive, &u.MFAEnabled, &u.Roles, &u.Permissions, &u.CreatedAt, &u.UpdatedAt)
	if queryErr != nil {
		return nil, queryErr
	}
	return &u, nil
}

// Address methods
func (r *UserRepository) CreateAddress(ctx context.Context, addr *model.Address) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO user_addresses (id, user_id, user_id_uuid, address_line1, address_line2, city, state, postal_code, country, is_default, type, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW(), NOW())`,
		addr.ID, addr.UserID, addr.UserID, addr.AddressLine1, addr.AddressLine2, addr.City, addr.State, addr.PostalCode, addr.Country, addr.IsDefault, addr.Type)
	return err
}

func (r *UserRepository) GetAddresses(ctx context.Context, userID uuid.UUID) ([]*model.Address, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, user_id_uuid as user_id, address_line1, address_line2, city, state, postal_code, country, is_default, type, created_at, updated_at
		 FROM user_addresses WHERE user_id_uuid = $1 ORDER BY is_default DESC, created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var addresses []*model.Address
	for rows.Next() {
		var a model.Address
		if err := rows.Scan(&a.ID, &a.UserID, &a.AddressLine1, &a.AddressLine2, &a.City, &a.State, &a.PostalCode, &a.Country, &a.IsDefault, &a.Type, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		addresses = append(addresses, &a)
	}
	return addresses, nil
}

func (r *UserRepository) GetAddressByID(ctx context.Context, userID, addressID uuid.UUID) (*model.Address, error) {
	var a model.Address
	err := r.db.QueryRow(ctx,
		`SELECT id, user_id_uuid as user_id, address_line1, address_line2, city, state, postal_code, country, is_default, type, created_at, updated_at
		 FROM user_addresses WHERE id = $1 AND user_id_uuid = $2`, addressID, userID).
		Scan(&a.ID, &a.UserID, &a.AddressLine1, &a.AddressLine2, &a.City, &a.State, &a.PostalCode, &a.Country, &a.IsDefault, &a.Type, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, model.ErrAddressNotFound
		}
		return nil, err
	}
	return &a, nil
}

func (r *UserRepository) UpdateAddress(ctx context.Context, addr *model.Address) error {
	tag, err := r.db.Exec(ctx,
		`UPDATE user_addresses SET address_line1 = $3, address_line2 = $4, city = $5, state = $6, postal_code = $7, country = $8, is_default = $9, type = $10, updated_at = NOW()
		 WHERE id = $1 AND user_id_uuid = $2`,
		addr.ID, addr.UserID, addr.AddressLine1, addr.AddressLine2, addr.City, addr.State, addr.PostalCode, addr.Country, addr.IsDefault, addr.Type)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return model.ErrAddressNotFound
	}
	return nil
}

func (r *UserRepository) DeleteAddress(ctx context.Context, userID, addressID uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM user_addresses WHERE id = $1 AND user_id_uuid = $2`, addressID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return model.ErrAddressNotFound
	}
	return nil
}

func (r *UserRepository) SetDefaultAddress(ctx context.Context, userID, addressID uuid.UUID) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Unset all defaults
	_, err = tx.Exec(ctx, `UPDATE user_addresses SET is_default = false WHERE user_id = $1`, userID)
	if err != nil {
		return err
	}

	// Set new default
	tag, err := tx.Exec(ctx, `UPDATE user_addresses SET is_default = true WHERE id = $1 AND user_id_uuid = $2`, addressID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return model.ErrAddressNotFound
	}

	return tx.Commit(ctx)
}

// Favorite methods
func (r *UserRepository) AddFavorite(ctx context.Context, fav *model.Favorite) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO user_favorites (id, user_id, restaurant_id, created_at) VALUES ($1, $2, $3, NOW())
		 ON CONFLICT (user_id, restaurant_id) DO NOTHING`,
		fav.ID, fav.UserID, fav.RestaurantID)
	return err
}

func (r *UserRepository) RemoveFavorite(ctx context.Context, userID, restaurantID uuid.UUID) error {
	_, err := r.db.Exec(ctx, `DELETE FROM user_favorites WHERE user_id = $1 AND restaurant_id = $2`, userID, restaurantID)
	return err
}

func (r *UserRepository) GetFavorites(ctx context.Context, userID uuid.UUID) ([]*model.Favorite, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, restaurant_id, created_at FROM user_favorites WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var favorites []*model.Favorite
	for rows.Next() {
		var f model.Favorite
		if err := rows.Scan(&f.ID, &f.UserID, &f.RestaurantID, &f.CreatedAt); err != nil {
			return nil, err
		}
		favorites = append(favorites, &f)
	}
	return favorites, nil
}

func (r *UserRepository) IsFavorite(ctx context.Context, userID, restaurantID uuid.UUID) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM user_favorites WHERE user_id = $1 AND restaurant_id = $2)`, userID, restaurantID).Scan(&exists)
	return exists, err
}

// Device token methods
func (r *UserRepository) CreateDeviceToken(ctx context.Context, dt *model.DeviceToken) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO device_tokens (id, user_id, token, platform, is_active, created_at, updated_at)
		 VALUES ($1, (SELECT id FROM users WHERE id_uuid = $2), $3, $4, $5, NOW(), NOW())`,
		dt.ID, dt.UserID, dt.Token, dt.Platform, dt.IsActive)
	return err
}

func (r *UserRepository) GetDeviceTokens(ctx context.Context, userID uuid.UUID) ([]*model.DeviceToken, error) {
	rows, err := r.db.Query(ctx,
		`SELECT dt.id, u.id_uuid, dt.token, dt.platform, dt.is_active, dt.created_at, dt.updated_at, dt.last_used_at
		 FROM device_tokens dt
		 JOIN users u ON u.id = dt.user_id
		 WHERE dt.user_id = (SELECT id FROM users WHERE id_uuid = $1) AND dt.is_active = true
		 ORDER BY dt.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tokens []*model.DeviceToken
	for rows.Next() {
		var dt model.DeviceToken
		if err := rows.Scan(&dt.ID, &dt.UserID, &dt.Token, &dt.Platform, &dt.IsActive, &dt.CreatedAt, &dt.UpdatedAt, &dt.LastUsedAt); err != nil {
			return nil, err
		}
		tokens = append(tokens, &dt)
	}
	return tokens, nil
}

func (r *UserRepository) DeactivateDeviceToken(ctx context.Context, userID uuid.UUID, token string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE device_tokens SET is_active = false, updated_at = NOW()
		 WHERE user_id = (SELECT id FROM users WHERE id_uuid = $1) AND token = $2`, userID, token)
	return err
}

func (r *UserRepository) UpdateDeviceTokenLastUsed(ctx context.Context, userID uuid.UUID, token string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE device_tokens SET last_used_at = NOW(), updated_at = NOW()
		 WHERE user_id = (SELECT id FROM users WHERE id_uuid = $1) AND token = $2`, userID, token)
	return err
}

func (r *UserRepository) DeleteDeviceToken(ctx context.Context, userID uuid.UUID, token string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM device_tokens
		 WHERE user_id = (SELECT id FROM users WHERE id_uuid = $1) AND token = $2`, userID, token)
	return err
}

// Notification preferences
func (r *UserRepository) GetNotificationPreferences(ctx context.Context, userID uuid.UUID) (*model.NotificationPreferences, error) {
	var prefs model.NotificationPreferences
	err := r.db.QueryRow(ctx,
		`SELECT user_id, push_enabled, email_enabled, sms_enabled, marketing_enabled, order_updates, promotions, created_at, updated_at
		 FROM notification_preferences WHERE user_id = $1`, userID).
		Scan(&prefs.UserID, &prefs.PushEnabled, &prefs.EmailEnabled, &prefs.SMSEnabled, &prefs.MarketingEnabled, &prefs.OrderUpdates, &prefs.Promotions, &prefs.CreatedAt, &prefs.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &prefs, nil
}

func (r *UserRepository) UpsertNotificationPreferences(ctx context.Context, prefs *model.NotificationPreferences) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO notification_preferences (user_id, push_enabled, email_enabled, sms_enabled, marketing_enabled, order_updates, promotions, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), NOW())
		 ON CONFLICT (user_id) DO UPDATE SET
		 push_enabled = EXCLUDED.push_enabled,
		 email_enabled = EXCLUDED.email_enabled,
		 sms_enabled = EXCLUDED.sms_enabled,
		 marketing_enabled = EXCLUDED.marketing_enabled,
		 order_updates = EXCLUDED.order_updates,
		 promotions = EXCLUDED.promotions,
		 updated_at = NOW()`,
		prefs.UserID, prefs.PushEnabled, prefs.EmailEnabled, prefs.SMSEnabled, prefs.MarketingEnabled, prefs.OrderUpdates, prefs.Promotions)
	return err
}

// Data export
func (r *UserRepository) GetUserDataForExport(ctx context.Context, userID uuid.UUID) (map[string]interface{}, error) {
	user, err := r.GetUserByID(ctx, userID.String())
	if err != nil {
		return nil, err
	}

	addresses, _ := r.GetAddresses(ctx, userID)
	favorites, _ := r.GetFavorites(ctx, userID)
	deviceTokens, _ := r.GetDeviceTokens(ctx, userID)
	prefs, _ := r.GetNotificationPreferences(ctx, userID)

	return map[string]interface{}{
		"user":               user,
		"addresses":          addresses,
		"favorites":          favorites,
		"device_tokens":      deviceTokens,
		"notification_prefs": prefs,
	}, nil
}

// Erase user data (GDPR)
func (r *UserRepository) EraseUserData(ctx context.Context, userID uuid.UUID) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	tables := []string{
		"user_addresses",
		"user_favorites",
		"device_tokens",
		"notification_preferences",
		"refresh_tokens",
		"totp_secrets",
		"password_reset_tokens",
		"email_verification_tokens",
		"user_consents",
		"affiliate_referrals",
		"affiliate_codes",
	}

	// Only delete from tables that actually have a user_id column.
	// (affiliate_codes/referrals etc. use different FK names; assuming
	// user_id everywhere aborted the whole erasure with 42703.)
	rows, qerr := tx.Query(ctx, `SELECT table_name FROM information_schema.columns WHERE table_schema='public' AND column_name='user_id' AND table_name = ANY($1)`, tables)
	if qerr != nil {
		return qerr
	}
	var tablesWithUserID []string
	for rows.Next() {
		var tn string
		if scanErr := rows.Scan(&tn); scanErr != nil {
			rows.Close()
			return scanErr
		}
		tablesWithUserID = append(tablesWithUserID, tn)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	for _, table := range tablesWithUserID {
		_, err := tx.Exec(ctx, `DELETE FROM `+table+` WHERE user_id = $1`, userID)
		if err != nil {
			return err
		}
	}

	// Finally delete the user
	_, err = tx.Exec(ctx, `DELETE FROM users WHERE id_uuid = $1`, userID)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}
