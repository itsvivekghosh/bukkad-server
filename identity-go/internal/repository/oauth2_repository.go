package repository

import (
	"context"
	"time"

	"github.com/bhukkad/identity-go/internal/model"
	"github.com/bhukkad/platform-go/v2/database"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// OAuth2AuthorizationCodeRepository handles OAuth2 authorization code storage
type OAuth2AuthorizationCodeRepository struct {
	db *database.Pool
}

func NewOAuth2AuthorizationCodeRepository(db *database.Pool) *OAuth2AuthorizationCodeRepository {
	return &OAuth2AuthorizationCodeRepository{db: db}
}

func (r *OAuth2AuthorizationCodeRepository) CreateCode(ctx context.Context, code *model.OAuth2AuthorizationCode) error {
	query := `
		INSERT INTO oauth2_authorization_codes (id, client_id, user_id, code, code_hash, redirect_uri, scopes, code_challenge, code_challenge_method, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := r.db.Exec(ctx, query,
		code.ID, code.ClientID, code.UserID, code.Code, code.CodeHash, code.RedirectURI, code.Scopes,
		code.CodeChallenge, code.CodeChallengeMethod, code.ExpiresAt, code.CreatedAt,
	)
	return err
}

func (r *OAuth2AuthorizationCodeRepository) GetCode(ctx context.Context, code string) (*model.OAuth2AuthorizationCode, error) {
	query := `SELECT id, client_id, user_id, code, code_hash, redirect_uri, scopes, code_challenge, code_challenge_method, expires_at, created_at FROM oauth2_authorization_codes WHERE code = $1`
	var authCode model.OAuth2AuthorizationCode
	err := r.db.QueryRow(ctx, query, code).Scan(
		&authCode.ID, &authCode.ClientID, &authCode.UserID, &authCode.Code, &authCode.CodeHash,
		&authCode.RedirectURI, &authCode.Scopes, &authCode.CodeChallenge, &authCode.CodeChallengeMethod,
		&authCode.ExpiresAt, &authCode.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &authCode, nil
}

func (r *OAuth2AuthorizationCodeRepository) GetCodeByHash(ctx context.Context, codeHash string) (*model.OAuth2AuthorizationCode, error) {
	query := `SELECT id, client_id, user_id, code, code_hash, redirect_uri, scopes, code_challenge, code_challenge_method, expires_at, created_at FROM oauth2_authorization_codes WHERE code_hash = $1`
	var authCode model.OAuth2AuthorizationCode
	err := r.db.QueryRow(ctx, query, codeHash).Scan(
		&authCode.ID, &authCode.ClientID, &authCode.UserID, &authCode.Code, &authCode.CodeHash,
		&authCode.RedirectURI, &authCode.Scopes, &authCode.CodeChallenge, &authCode.CodeChallengeMethod,
		&authCode.ExpiresAt, &authCode.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &authCode, nil
}

func (r *OAuth2AuthorizationCodeRepository) DeleteCode(ctx context.Context, code string) error {
	query := `DELETE FROM oauth2_authorization_codes WHERE code = $1`
	_, err := r.db.Exec(ctx, query, code)
	return err
}

func (r *OAuth2AuthorizationCodeRepository) DeleteCodeByHash(ctx context.Context, codeHash string) error {
	query := `DELETE FROM oauth2_authorization_codes WHERE code_hash = $1`
	_, err := r.db.Exec(ctx, query, codeHash)
	return err
}

// OAuth2AccessTokenRepository handles OAuth2 access token storage
type OAuth2AccessTokenRepository struct {
	db *database.Pool
}

func NewOAuth2AccessTokenRepository(db *database.Pool) *OAuth2AccessTokenRepository {
	return &OAuth2AccessTokenRepository{db: db}
}

func (r *OAuth2AccessTokenRepository) CreateToken(ctx context.Context, token *model.OAuth2AccessToken) error {
	query := `
		INSERT INTO oauth2_access_tokens (id, client_id, user_id, token_hash, scopes, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.db.Exec(ctx, query,
		token.ID, token.ClientID, token.UserID, token.TokenHash, token.Scopes, token.ExpiresAt, token.CreatedAt,
	)
	return err
}

func (r *OAuth2AccessTokenRepository) GetToken(ctx context.Context, tokenHash string) (*model.OAuth2AccessToken, error) {
	query := `SELECT id, client_id, user_id, token_hash, scopes, expires_at, created_at FROM oauth2_access_tokens WHERE token_hash = $1`
	var accessToken model.OAuth2AccessToken
	err := r.db.QueryRow(ctx, query, tokenHash).Scan(
		&accessToken.ID, &accessToken.ClientID, &accessToken.UserID, &accessToken.TokenHash,
		&accessToken.Scopes, &accessToken.ExpiresAt, &accessToken.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &accessToken, nil
}

func (r *OAuth2AccessTokenRepository) DeleteToken(ctx context.Context, tokenHash string) error {
	query := `DELETE FROM oauth2_access_tokens WHERE token_hash = $1`
	_, err := r.db.Exec(ctx, query, tokenHash)
	return err
}

func (r *OAuth2AccessTokenRepository) DeleteUserTokens(ctx context.Context, userID uuid.UUID) error {
	query := `DELETE FROM oauth2_access_tokens WHERE user_id = $1`
	_, err := r.db.Exec(ctx, query, userID)
	return err
}

func (r *OAuth2AccessTokenRepository) DeleteClientTokens(ctx context.Context, clientID uuid.UUID) error {
	query := `DELETE FROM oauth2_access_tokens WHERE client_id = $1`
	_, err := r.db.Exec(ctx, query, clientID)
	return err
}

// OAuth2RefreshTokenRepository handles OAuth2 refresh token storage
type OAuth2RefreshTokenRepository struct {
	db *database.Pool
}

func NewOAuth2RefreshTokenRepository(db *database.Pool) *OAuth2RefreshTokenRepository {
	return &OAuth2RefreshTokenRepository{db: db}
}

func (r *OAuth2RefreshTokenRepository) CreateToken(ctx context.Context, token *model.OAuth2RefreshToken) error {
	query := `
		INSERT INTO oauth2_refresh_tokens (id, client_id, user_id, token_hash, scopes, expires_at, revoked_at, created_at, family_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.db.Exec(ctx, query,
		token.ID, token.ClientID, token.UserID, token.TokenHash, token.Scopes,
		token.ExpiresAt, token.RevokedAt, token.CreatedAt, token.FamilyID,
	)
	return err
}

func (r *OAuth2RefreshTokenRepository) GetToken(ctx context.Context, tokenHash string) (*model.OAuth2RefreshToken, error) {
	query := `SELECT id, client_id, user_id, token_hash, scopes, expires_at, revoked_at, created_at, family_id FROM oauth2_refresh_tokens WHERE token_hash = $1`
	var refreshToken model.OAuth2RefreshToken
	err := r.db.QueryRow(ctx, query, tokenHash).Scan(
		&refreshToken.ID, &refreshToken.ClientID, &refreshToken.UserID, &refreshToken.TokenHash,
		&refreshToken.Scopes, &refreshToken.ExpiresAt, &refreshToken.RevokedAt, &refreshToken.CreatedAt, &refreshToken.FamilyID,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &refreshToken, nil
}

func (r *OAuth2RefreshTokenRepository) RevokeToken(ctx context.Context, tokenHash string) error {
	query := `UPDATE oauth2_refresh_tokens SET revoked_at = NOW() WHERE token_hash = $1`
	_, err := r.db.Exec(ctx, query, tokenHash)
	return err
}

func (r *OAuth2RefreshTokenRepository) RevokeFamily(ctx context.Context, familyID string) error {
	query := `UPDATE oauth2_refresh_tokens SET revoked_at = NOW() WHERE family_id = $1 AND revoked_at IS NULL`
	_, err := r.db.Exec(ctx, query, familyID)
	return err
}

func (r *OAuth2RefreshTokenRepository) RevokeUserTokens(ctx context.Context, userID uuid.UUID) error {
	query := `UPDATE oauth2_refresh_tokens SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`
	_, err := r.db.Exec(ctx, query, userID)
	return err
}

func (r *OAuth2RefreshTokenRepository) GetFamilyTokens(ctx context.Context, familyID string) ([]*model.OAuth2RefreshToken, error) {
	query := `SELECT id, client_id, user_id, token_hash, scopes, expires_at, revoked_at, created_at, family_id FROM oauth2_refresh_tokens WHERE family_id = $1 ORDER BY created_at`
	rows, err := r.db.Query(ctx, query, familyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*model.OAuth2RefreshToken, 0)
	for rows.Next() {
		var rt model.OAuth2RefreshToken
		err := rows.Scan(
			&rt.ID, &rt.ClientID, &rt.UserID, &rt.TokenHash,
			&rt.Scopes, &rt.ExpiresAt, &rt.RevokedAt, &rt.CreatedAt, &rt.FamilyID,
		)
		if err != nil {
			return nil, err
		}
		out = append(out, &rt)
	}
	return out, rows.Err()
}

// EmailVerificationRepository handles email verification tokens
type EmailVerificationRepository struct {
	db *database.Pool
}

func NewEmailVerificationRepository(db *database.Pool) *EmailVerificationRepository {
	return &EmailVerificationRepository{db: db}
}

func (r *EmailVerificationRepository) CreateToken(ctx context.Context, token *model.EmailVerificationToken) error {
	query := `INSERT INTO email_verification_tokens (id, user_id, token_hash, email, expires_at, created_at) VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := r.db.Exec(ctx, query, token.ID, token.UserID, token.TokenHash, token.Email, token.ExpiresAt, token.CreatedAt)
	return err
}

func (r *EmailVerificationRepository) GetToken(ctx context.Context, tokenHash string) (*model.EmailVerificationToken, error) {
	query := `SELECT id, user_id, token_hash, email, expires_at, created_at FROM email_verification_tokens WHERE token_hash = $1 AND expires_at > NOW()`
	var t model.EmailVerificationToken
	err := r.db.QueryRow(ctx, query, tokenHash).Scan(&t.ID, &t.UserID, &t.TokenHash, &t.Email, &t.ExpiresAt, &t.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *EmailVerificationRepository) DeleteToken(ctx context.Context, tokenHash string) error {
	query := `DELETE FROM email_verification_tokens WHERE token_hash = $1`
	_, err := r.db.Exec(ctx, query, tokenHash)
	return err
}

// PhoneVerificationRepository handles phone verification tokens
type PhoneVerificationRepository struct {
	db *database.Pool
}

func NewPhoneVerificationRepository(db *database.Pool) *PhoneVerificationRepository {
	return &PhoneVerificationRepository{db: db}
}

func (r *PhoneVerificationRepository) CreateToken(ctx context.Context, token *model.PhoneVerificationToken) error {
	query := `INSERT INTO phone_verification_tokens (id, user_id, token_hash, phone, expires_at, created_at) VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := r.db.Exec(ctx, query, token.ID, token.UserID, token.TokenHash, token.Phone, token.ExpiresAt, token.CreatedAt)
	return err
}

func (r *PhoneVerificationRepository) GetToken(ctx context.Context, tokenHash string) (*model.PhoneVerificationToken, error) {
	query := `SELECT id, user_id, token_hash, phone, expires_at, created_at FROM phone_verification_tokens WHERE token_hash = $1 AND expires_at > NOW()`
	var t model.PhoneVerificationToken
	err := r.db.QueryRow(ctx, query, tokenHash).Scan(&t.ID, &t.UserID, &t.TokenHash, &t.Phone, &t.ExpiresAt, &t.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *PhoneVerificationRepository) DeleteToken(ctx context.Context, tokenHash string) error {
	query := `DELETE FROM phone_verification_tokens WHERE token_hash = $1`
	_, err := r.db.Exec(ctx, query, tokenHash)
	return err
}

// PasswordResetRepository handles password reset tokens
type PasswordResetRepository struct {
	db *database.Pool
}

func NewPasswordResetRepository(db *database.Pool) *PasswordResetRepository {
	return &PasswordResetRepository{db: db}
}

func (r *PasswordResetRepository) CreateToken(ctx context.Context, token *model.PasswordResetToken) error {
	query := `INSERT INTO password_reset_tokens (id, user_id, token_hash, expires_at, used, created_at) VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := r.db.Exec(ctx, query, token.ID, token.UserID, token.TokenHash, token.ExpiresAt, token.Used, token.CreatedAt)
	return err
}

func (r *PasswordResetRepository) GetToken(ctx context.Context, tokenHash string) (*model.PasswordResetToken, error) {
	query := `SELECT id, user_id, token_hash, expires_at, used, created_at FROM password_reset_tokens WHERE token_hash = $1 AND expires_at > NOW() AND used = FALSE`
	var t model.PasswordResetToken
	err := r.db.QueryRow(ctx, query, tokenHash).Scan(&t.ID, &t.UserID, &t.TokenHash, &t.ExpiresAt, &t.Used, &t.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *PasswordResetRepository) DeleteToken(ctx context.Context, tokenHash string) error {
	query := `DELETE FROM password_reset_tokens WHERE token_hash = $1`
	_, err := r.db.Exec(ctx, query, tokenHash)
	return err
}

func (r *PasswordResetRepository) MarkUsed(ctx context.Context, tokenHash string) error {
	query := `UPDATE password_reset_tokens SET used = TRUE WHERE token_hash = $1`
	_, err := r.db.Exec(ctx, query, tokenHash)
	return err
}

// OAuth2ClientRepository handles OAuth2 client storage
type OAuth2ClientRepository struct {
	db *database.Pool
}

func NewOAuth2ClientRepository(db *database.Pool) *OAuth2ClientRepository {
	return &OAuth2ClientRepository{db: db}
}

func (r *OAuth2ClientRepository) CreateClient(ctx context.Context, client *model.OAuth2Client) error {
	query := `
		INSERT INTO oauth2_clients (id, name, secret, secret_hash, redirect_uris, scopes, grant_types, is_active, is_trusted, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := r.db.Exec(ctx, query,
		client.ID, client.Name, client.Secret, client.SecretHash, client.RedirectURIs,
		client.Scopes, client.GrantTypes, client.IsActive, client.IsTrusted,
		client.CreatedAt, client.UpdatedAt,
	)
	return err
}

func (r *OAuth2ClientRepository) GetClient(ctx context.Context, clientID uuid.UUID) (*model.OAuth2Client, error) {
	query := `SELECT id, name, secret, secret_hash, redirect_uris, scopes, grant_types, is_active, is_trusted, created_at, updated_at FROM oauth2_clients WHERE id = $1`
	var client model.OAuth2Client
	err := r.db.QueryRow(ctx, query, clientID).Scan(
		&client.ID, &client.Name, &client.Secret, &client.SecretHash, &client.RedirectURIs,
		&client.Scopes, &client.GrantTypes, &client.IsActive, &client.IsTrusted,
		&client.CreatedAt, &client.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &client, nil
}

func (r *OAuth2ClientRepository) GetClientBySecret(ctx context.Context, secret string) (*model.OAuth2Client, error) {
	query := `SELECT id, name, secret, secret_hash, redirect_uris, scopes, grant_types, is_active, is_trusted, created_at, updated_at FROM oauth2_clients WHERE secret = $1`
	var client model.OAuth2Client
	err := r.db.QueryRow(ctx, query, secret).Scan(
		&client.ID, &client.Name, &client.Secret, &client.SecretHash, &client.RedirectURIs,
		&client.Scopes, &client.GrantTypes, &client.IsActive, &client.IsTrusted,
		&client.CreatedAt, &client.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &client, nil
}

func (r *OAuth2ClientRepository) GetClientBySecretHash(ctx context.Context, secretHash string) (*model.OAuth2Client, error) {
	query := `SELECT id, name, secret, secret_hash, redirect_uris, scopes, grant_types, is_active, is_trusted, created_at, updated_at FROM oauth2_clients WHERE secret_hash = $1`
	var client model.OAuth2Client
	err := r.db.QueryRow(ctx, query, secretHash).Scan(
		&client.ID, &client.Name, &client.Secret, &client.SecretHash, &client.RedirectURIs,
		&client.Scopes, &client.GrantTypes, &client.IsActive, &client.IsTrusted,
		&client.CreatedAt, &client.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &client, nil
}

func (r *OAuth2ClientRepository) UpdateClient(ctx context.Context, client *model.OAuth2Client) error {
	client.UpdatedAt = time.Now()
	query := `
		UPDATE oauth2_clients SET name = $2, secret = $3, secret_hash = $4, redirect_uris = $5, scopes = $6, grant_types = $7, is_active = $8, is_trusted = $9, updated_at = $10 WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query,
		client.ID, client.Name, client.Secret, client.SecretHash, client.RedirectURIs,
		client.Scopes, client.GrantTypes, client.IsActive, client.IsTrusted, client.UpdatedAt,
	)
	return err
}

func (r *OAuth2ClientRepository) DeleteClient(ctx context.Context, clientID uuid.UUID) error {
	query := `DELETE FROM oauth2_clients WHERE id = $1`
	_, err := r.db.Exec(ctx, query, clientID)
	return err
}

func (r *OAuth2ClientRepository) ListClients(ctx context.Context, limit, offset int) ([]*model.OAuth2Client, int64, error) {
	if limit <= 0 {
		limit = 50
	}
	query := `SELECT id, name, secret, secret_hash, redirect_uris, scopes, grant_types, is_active, is_trusted, created_at, updated_at FROM oauth2_clients ORDER BY created_at DESC LIMIT $1 OFFSET $2`
	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := make([]*model.OAuth2Client, 0)
	for rows.Next() {
		var client model.OAuth2Client
		err := rows.Scan(
			&client.ID, &client.Name, &client.Secret, &client.SecretHash, &client.RedirectURIs,
			&client.Scopes, &client.GrantTypes, &client.IsActive, &client.IsTrusted,
			&client.CreatedAt, &client.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, &client)
	}

	var total int64
	err = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM oauth2_clients`).Scan(&total)
	if err != nil {
		return out, 0, err
	}

	return out, total, rows.Err()
}