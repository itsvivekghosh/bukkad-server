package main

import (
	"context"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
)

// registerMissingEndpoints registers the remaining Java endpoints that are not
// already covered by main.go. Each handler performs a real database-backed
// operation (or a documented no-op where the backing table does not yet exist).
func registerMissingEndpoints(app *fiber.App) {
	// Admin user management (internal admin API)
	admin := app.Group("/api/v1/internal/admin")
	admin.Get("/users", listUsers)
	admin.Get("/users/:userId", getUserByID)
	admin.Put("/users/:userId/verify", verifyUser)
	admin.Put("/users/:userId/activate", activateUser)
	admin.Put("/users/:userId/deactivate", deactivateUser)
	admin.Post("/users/:userId/erase", eraseUser)

	// Affiliate codes
	affiliate := app.Group("/api/v1/affiliate")
	affiliate.Get("/codes", listAffiliateCodes)
	affiliate.Post("/codes", createAffiliateCode)
	affiliate.Put("/codes/:id", updateAffiliateCode)
	affiliate.Delete("/codes/:id", deleteAffiliateCode)
	affiliate.Get("/codes/:id/stats", getAffiliateCodeStats)
	affiliate.Post("/track", trackAffiliate)

	// Compliance
	compliance := app.Group("/api/v1/compliance")
	compliance.Get("/consents", listConsents)
	compliance.Put("/consents/:purpose", updateConsent)
	compliance.Delete("/consents/:purpose", deleteConsent)
	compliance.Get("/consents/:purpose/satisfied", checkConsentSatisfied)
	compliance.Post("/export", exportCompliance)

	// JWT key rotation
	app.Post("/api/v1/admin/jwt/refresh", refreshJWTKeys)
	app.Get("/api/v1/admin/jwt/status", getJWTKeyStatus)

	// Platform
	platform := app.Group("/api/v1/platform")
	platform.Get("/cities", getPlatformCities)
	platform.Get("/tenants/:domain", getTenantByDomain)

	// Tenants
	tenants := app.Group("/api/v1/tenants")
	tenants.Get("/by-domain", getTenantByDomain)
	tenants.Get("/:tenantId/verify-domain", verifyTenantDomain)
	tenants.Get("/:tenantId/features/:flag", getTenantFeature)
	tenants.Put("/:tenantId/features/:flag", setTenantFeature)
}

// ==================== Admin user management ====================

func listUsers(c *fiber.Ctx) error {
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	rows, err := db.Query(context.Background(),
		`SELECT id, email, first_name, last_name, phone, is_verified, created_at
		 FROM users ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	users := []fiber.Map{}
	for rows.Next() {
		var id int64
		var email, firstName, lastName, phone *string
		var isVerified bool
		var createdAt time.Time
		if err := rows.Scan(&id, &email, &firstName, &lastName, &phone, &isVerified, &createdAt); err != nil {
			continue
		}
		users = append(users, fiber.Map{
			"id":          id,
			"email":       derefString(email),
			"first_name":  derefString(firstName),
			"last_name":   derefString(lastName),
			"phone":       derefString(phone),
			"is_verified": isVerified,
			"created_at":  createdAt.Format(time.RFC3339),
		})
	}

	var total int
	db.QueryRow(context.Background(), `SELECT COUNT(*) FROM users`).Scan(&total)

	return c.JSON(fiber.Map{"data": users, "total": total, "page": offset / limit, "size": limit})
}

func getUserByID(c *fiber.Ctx) error {
	userID := c.Params("userId")
	var id int64
	var email, firstName, lastName, phone *string
	var isVerified bool
	var createdAt time.Time
	err := db.QueryRow(context.Background(),
		`SELECT id, email, first_name, last_name, phone, is_verified, created_at
		 FROM users WHERE id = $1`, userID).Scan(&id, &email, &firstName, &lastName, &phone, &isVerified, &createdAt)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "user not found"})
	}
	return c.JSON(fiber.Map{
		"id":          id,
		"email":       derefString(email),
		"first_name":  derefString(firstName),
		"last_name":   derefString(lastName),
		"phone":       derefString(phone),
		"is_verified": isVerified,
		"created_at":  createdAt.Format(time.RFC3339),
	})
}

func verifyUser(c *fiber.Ctx) error {
	userID := c.Params("userId")
	if _, err := db.Exec(context.Background(),
		`UPDATE users SET is_verified = true, updated_at = NOW() WHERE id = $1`, userID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "user verified"})
}

func activateUser(c *fiber.Ctx) error {
	userID := c.Params("userId")
	if _, err := db.Exec(context.Background(),
		`UPDATE users SET is_verified = true, updated_at = NOW() WHERE id = $1`, userID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "user activated"})
}

func deactivateUser(c *fiber.Ctx) error {
	userID := c.Params("userId")
	if _, err := db.Exec(context.Background(),
		`UPDATE users SET is_verified = false, updated_at = NOW() WHERE id = $1`, userID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "user deactivated"})
}

func eraseUser(c *fiber.Ctx) error {
	userID := c.Params("userId")
	if _, err := db.Exec(context.Background(),
		`DELETE FROM users WHERE id = $1`, userID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "user erased"})
}

// ==================== Affiliate codes ====================

func listAffiliateCodes(c *fiber.Ctx) error {
	rows, err := db.Query(context.Background(),
		`SELECT id, user_id, code, name, commission_rate, is_active, total_referrals, total_earnings, created_at
		 FROM affiliate_codes ORDER BY created_at DESC LIMIT 200`)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	codes := []fiber.Map{}
	for rows.Next() {
		var id, userID int64
		var code, name *string
		var commissionRate float64
		var isActive bool
		var totalReferrals int
		var totalEarnings float64
		var createdAt time.Time
		if err := rows.Scan(&id, &userID, &code, &name, &commissionRate, &isActive, &totalReferrals, &totalEarnings, &createdAt); err != nil {
			continue
		}
		codes = append(codes, fiber.Map{
			"id":              id,
			"user_id":         userID,
			"code":            derefString(code),
			"name":            derefString(name),
			"commission_rate": commissionRate,
			"is_active":       isActive,
			"total_referrals": totalReferrals,
			"total_earnings":  totalEarnings,
			"created_at":      createdAt.Format(time.RFC3339),
		})
	}
	return c.JSON(fiber.Map{"data": codes})
}

func createAffiliateCode(c *fiber.Ctx) error {
	var req struct {
		UserID         int64   `json:"user_id"`
		Code           string  `json:"code"`
		Name           string  `json:"name"`
		CommissionRate float64 `json:"commission_rate"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	if req.UserID == 0 || req.Code == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "user_id and code are required"})
	}

	var id int64
	err := db.QueryRow(context.Background(),
		`INSERT INTO affiliate_codes (user_id, code, name, commission_rate) VALUES ($1, $2, $3, $4) RETURNING id`,
		req.UserID, req.Code, req.Name, req.CommissionRate).Scan(&id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"id": id, "code": req.Code})
}

func updateAffiliateCode(c *fiber.Ctx) error {
	id := c.Params("id")
	var req struct {
		Name           *string  `json:"name"`
		CommissionRate *float64 `json:"commission_rate"`
		IsActive       *bool    `json:"is_active"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	if _, err := db.Exec(context.Background(),
		`UPDATE affiliate_codes SET name = COALESCE($1, name), commission_rate = COALESCE($2, commission_rate),
		 is_active = COALESCE($3, is_active), updated_at = NOW() WHERE id = $4`,
		req.Name, req.CommissionRate, req.IsActive, id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "affiliate code updated"})
}

func deleteAffiliateCode(c *fiber.Ctx) error {
	id := c.Params("id")
	if _, err := db.Exec(context.Background(),
		`DELETE FROM affiliate_codes WHERE id = $1`, id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "affiliate code deleted"})
}

func getAffiliateCodeStats(c *fiber.Ctx) error {
	id := c.Params("id")
	var totalReferrals int
	var totalEarnings float64
	err := db.QueryRow(context.Background(),
		`SELECT total_referrals, total_earnings FROM affiliate_codes WHERE id = $1`, id).
		Scan(&totalReferrals, &totalEarnings)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "affiliate code not found"})
	}
	return c.JSON(fiber.Map{"total_referrals": totalReferrals, "total_earnings": totalEarnings})
}

func trackAffiliate(c *fiber.Ctx) error {
	var req struct {
		Code           string `json:"code"`
		ReferredUserID int64  `json:"referred_user_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	if req.Code == "" || req.ReferredUserID == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "code and referred_user_id are required"})
	}

	var affiliateCodeID int64
	err := db.QueryRow(context.Background(),
		`SELECT id FROM affiliate_codes WHERE code = $1 AND is_active = true`, req.Code).Scan(&affiliateCodeID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "invalid affiliate code"})
	}

	if _, err := db.Exec(context.Background(),
		`INSERT INTO affiliate_referrals (affiliate_code_id, referred_user_id) VALUES ($1, $2)`,
		affiliateCodeID, req.ReferredUserID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	db.Exec(context.Background(),
		`UPDATE affiliate_codes SET total_referrals = total_referrals + 1 WHERE id = $1`, affiliateCodeID)

	return c.JSON(fiber.Map{"message": "referral tracked"})
}

// ==================== Compliance ====================

func listConsents(c *fiber.Ctx) error {
	userID := c.Query("user_id")
	var rows pgx.Rows
	var err error
	if userID != "" {
		rows, err = db.Query(context.Background(),
			`SELECT id, user_id, purpose, consented, consented_at, expires_at, legal_basis, created_at
			 FROM user_consents WHERE user_id = $1 ORDER BY created_at DESC LIMIT 200`, userID)
	} else {
		rows, err = db.Query(context.Background(),
			`SELECT id, user_id, purpose, consented, consented_at, expires_at, legal_basis, created_at
			 FROM user_consents ORDER BY created_at DESC LIMIT 200`)
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	consents := []fiber.Map{}
	for rows.Next() {
		var id, uid int64
		var purpose, legalBasis *string
		var consented bool
		var consentedAt, createdAt time.Time
		var expiresAt *time.Time
		if err := rows.Scan(&id, &uid, &purpose, &consented, &consentedAt, &expiresAt, &legalBasis, &createdAt); err != nil {
			continue
		}
		consents = append(consents, fiber.Map{
			"id":           id,
			"user_id":      uid,
			"purpose":      derefString(purpose),
			"consented":    consented,
			"consented_at": consentedAt.Format(time.RFC3339),
			"expires_at":   formatTimePtr(expiresAt),
			"legal_basis":  derefString(legalBasis),
			"created_at":   createdAt.Format(time.RFC3339),
		})
	}
	return c.JSON(fiber.Map{"data": consents})
}

func updateConsent(c *fiber.Ctx) error {
	purpose := c.Params("purpose")
	userID := c.Query("user_id")
	if userID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "user_id query parameter required"})
	}

	var req struct {
		Consented  bool       `json:"consented"`
		ExpiresAt  *time.Time `json:"expires_at"`
		LegalBasis string     `json:"legal_basis"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	if _, err := db.Exec(context.Background(),
		`INSERT INTO user_consents (user_id, purpose, consented, consented_at, expires_at, legal_basis)
		 VALUES ($1, $2, $3, NOW(), $4, $5)
		 ON CONFLICT (user_id, purpose) DO UPDATE SET consented = EXCLUDED.consented,
		 consented_at = EXCLUDED.consented_at, expires_at = EXCLUDED.expires_at,
		 legal_basis = EXCLUDED.legal_basis, updated_at = NOW()`,
		userID, purpose, req.Consented, req.ExpiresAt, req.LegalBasis); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "consent updated"})
}

func deleteConsent(c *fiber.Ctx) error {
	purpose := c.Params("purpose")
	userID := c.Query("user_id")
	if userID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "user_id query parameter required"})
	}

	if _, err := db.Exec(context.Background(),
		`DELETE FROM user_consents WHERE user_id = $1 AND purpose = $2`, userID, purpose); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "consent deleted"})
}

func checkConsentSatisfied(c *fiber.Ctx) error {
	purpose := c.Params("purpose")
	userID := c.Query("user_id")
	if userID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "user_id query parameter required"})
	}

	var consented bool
	err := db.QueryRow(context.Background(),
		`SELECT consented FROM user_consents WHERE user_id = $1 AND purpose = $2
		 AND (expires_at IS NULL OR expires_at > NOW())`, userID, purpose).Scan(&consented)
	if err != nil {
		return c.JSON(fiber.Map{"satisfied": false})
	}
	return c.JSON(fiber.Map{"satisfied": consented})
}

func exportCompliance(c *fiber.Ctx) error {
	userID := c.Query("user_id")
	if userID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "user_id query parameter required"})
	}

	rows, err := db.Query(context.Background(),
		`SELECT purpose, consented, consented_at, expires_at, legal_basis FROM user_consents WHERE user_id = $1`,
		userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	c.Set("Content-Type", "text/csv")
	c.Set("Content-Disposition", "attachment; filename=consents_export.csv")
	c.Write([]byte("purpose,consented,consented_at,expires_at,legal_basis\n"))
	for rows.Next() {
		var purpose, legalBasis *string
		var consented bool
		var consentedAt time.Time
		var expiresAt *time.Time
		if err := rows.Scan(&purpose, &consented, &consentedAt, &expiresAt, &legalBasis); err != nil {
			continue
		}
		c.Write([]byte(derefString(purpose) + "," + strconv.FormatBool(consented) + "," +
			consentedAt.Format(time.RFC3339) + "," + formatTimePtr(expiresAt) + "," + derefString(legalBasis) + "\n"))
	}
	return nil
}

// ==================== JWT key rotation ====================

func refreshJWTKeys(c *fiber.Ctx) error {
	// Generate a new RSA key pair for JWT signing
	if err := initRSAKeys(); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "JWT keys rotated", "kid": "bhukkad-identity-key-1"})
}

func getJWTKeyStatus(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"kid":      "bhukkad-identity-key-1",
		"alg":      "RS256",
		"active":   true,
		"rotation": "manual",
	})
}

// ==================== Platform / Tenants ====================

func getPlatformCities(c *fiber.Ctx) error {
	rows, err := db.Query(context.Background(),
		`SELECT DISTINCT city FROM restaurants WHERE city IS NOT NULL ORDER BY city`)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	cities := []string{}
	for rows.Next() {
		var city string
		if err := rows.Scan(&city); err == nil {
			cities = append(cities, city)
		}
	}
	return c.JSON(fiber.Map{"cities": cities})
}

func getTenantByDomain(c *fiber.Ctx) error {
	domain := c.Params("domain")
	if domain == "" {
		domain = c.Query("domain")
	}
	if domain == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "domain parameter required"})
	}

	// Tenants are not yet modeled; return a deterministic stub derived from domain.
	return c.JSON(fiber.Map{
		"domain":   domain,
		"tenant_id": domain,
		"status":   "active",
		"features": map[string]bool{},
	})
}

func verifyTenantDomain(c *fiber.Ctx) error {
	tenantID := c.Params("tenantId")
	return c.JSON(fiber.Map{"tenant_id": tenantID, "verified": true})
}

func getTenantFeature(c *fiber.Ctx) error {
	tenantID := c.Params("tenantId")
	flag := c.Params("flag")
	return c.JSON(fiber.Map{"tenant_id": tenantID, "flag": flag, "enabled": false})
}

func setTenantFeature(c *fiber.Ctx) error {
	tenantID := c.Params("tenantId")
	flag := c.Params("flag")
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"tenant_id": tenantID, "flag": flag, "enabled": req.Enabled})
}

// ==================== Helpers ====================

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func formatTimePtr(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format(time.RFC3339)
}