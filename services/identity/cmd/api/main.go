package main

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"log/slog"
	"math/big"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/bhukkad/platform/observability"
	"golang.org/x/crypto/bcrypt"
)

var db *pgxpool.Pool
var rsaPrivateKey *rsa.PrivateKey
var rsaPublicKey *rsa.PublicKey

type Claims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

// JWKS response structures
type JWK struct {
	Kty string `json:"kty"`
	Use string `json:"use"`
	Kid string `json:"kid"`
	N   string `json:"n"`
	E   string `json:"e"`
	Alg string `json:"alg"`
}

type JWKS struct {
	Keys []JWK `json:"keys"`
}

func initRSAKeys() error {
	// Try to load RSA private key from environment variable
	privateKeyPEM := os.Getenv("JWT_PRIVATE_KEY")
	if privateKeyPEM == "" {
		// Generate RSA key pair (2048 bits) for development
		privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			return fmt.Errorf("failed to generate RSA key pair: %w", err)
		}
		rsaPrivateKey = privateKey
		rsaPublicKey = &privateKey.PublicKey
		return nil
	}

	// Parse RSA private key from PEM
	privateKey, err := jwt.ParseRSAPrivateKeyFromPEM([]byte(privateKeyPEM))
	if err != nil {
		return fmt.Errorf("failed to parse RSA private key: %w", err)
	}
	rsaPrivateKey = privateKey
	rsaPublicKey = &privateKey.PublicKey
	return nil
}

func intToBase64URLEncoding(i *big.Int) string {
	return base64.RawURLEncoding.EncodeToString(i.Bytes())
}

func getJWKS(c *fiber.Ctx) error {
	if rsaPublicKey == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "JWKS not initialized"})
	}

	n := intToBase64URLEncoding(rsaPublicKey.N)
	e := intToBase64URLEncoding(big.NewInt(int64(rsaPublicKey.E)))

	jwk := JWK{
		Kty: "RSA",
		Use: "sig",
		Kid: "bhukkad-identity-key-1",
		N:   n,
		E:   e,
		Alg: "RS256",
	}

	jwks := JWKS{
		Keys: []JWK{jwk},
	}

	c.Set("Content-Type", "application/json")
	c.Set("Cache-Control", "public, max-age=3600")
	return c.JSON(jwks)
}

func main() {
	ctx := context.Background()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		slog.Error("DATABASE_URL is required")
		os.Exit(1)
	}
	var err error
	db, err = pgxpool.New(ctx, dsn)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	app := fiber.New(fiber.Config{
		Prefork:     true,
		BodyLimit:    4 * 1024 * 1024,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	})

	app.Use(recover.New())
	app.Use(limiter.New(limiter.Config{
		Max:        1000,
		Expiration: 1 * time.Minute,
	}))
	app.Use(cors.New())

	// Observability: tracing and metrics
	_, obsShutdown, err := observability.SetupObservability("identity-service", os.Getenv("OTLP_ENDPOINT"))
	if err != nil {
		slog.Error("failed to setup observability", "error", err)
		os.Exit(1)
	}
	defer obsShutdown()

	// Initialize RSA keys for JWKS
	if err := initRSAKeys(); err != nil {
		slog.Error("failed to initialize RSA keys", "error", err)
		os.Exit(1)
	}

	app.Get("/metrics", observability.FiberMetricsHandler())

	// JWKS endpoint (public keys for JWT validation)
	app.Get("/.well-known/jwks.json", getJWKS)
	app.Get("/well-known/jwks.json", getJWKS)

	app.Get("/health/live", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})
	app.Get("/health/ready", func(c *fiber.Ctx) error {
		if err := db.Ping(ctx); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "not ready"})
		}
		return c.JSON(fiber.Map{"status": "ready"})
	})

	// Auth endpoints
	auth := app.Group("/api/v1/auth")
	auth.Post("/register", register)
	auth.Post("/login", login)
	auth.Post("/refresh", refreshToken)
	auth.Post("/forgot-password", forgotPassword)
	auth.Post("/reset-password", resetPassword)
	auth.Post("/verify-email", verifyEmail)
	auth.Post("/mfa/verify", verifyMFA)

	// Protected auth endpoints
	protectedAuth := auth.Group("", authMiddleware)
	protectedAuth.Post("/logout", logout)
	protectedAuth.Post("/change-password", changePassword)
	protectedAuth.Post("/totp/enroll", enrollTOTP)
	protectedAuth.Post("/totp/confirm", confirmTOTP)

	// Internal service verification (service-to-service)
	app.Post("/api/v1/internal/verify", internalVerify)

	// Profile endpoints
	profile := app.Group("/api/v1/customers", authMiddleware)
	profile.Get("/profile", getProfile)
	profile.Put("/profile", updateProfile)
	profile.Get("/profile/:customerId", getProfileByID)
	profile.Get("/membership/status", getMembershipStatus)
	profile.Get("/membership/plans", getMembershipPlans)
	profile.Get("/notification-preferences", getNotificationPreferences)
	profile.Put("/notification-preferences", updateNotificationPreferences)
	profile.Get("/device-tokens", listDeviceTokens)
	profile.Post("/device-tokens", createDeviceToken)
	profile.Delete("/device-tokens", deleteDeviceToken)
	profile.Get("/referral", getReferralInfo)
	profile.Get("/data-export", getDataExport)
	profile.Post("/compliance/export", exportCustomerCompliance)

	// Addresses
	addresses := profile.Group("/addresses")
	addresses.Get("/", listAddresses)
	addresses.Post("/", createAddress)
	addresses.Put("/:addressId", updateAddress)
	addresses.Put("/:addressId/set-default", setDefaultAddress)
	addresses.Delete("/:addressId", deleteAddress)

	// Favorites (customer-specific)
	customerFavorites := profile.Group("/:customerId/favorites")
	customerFavorites.Post("/:restaurantId", addCustomerFavorite)
	customerFavorites.Get("/", listCustomerFavorites)
	customerFavorites.Delete("/:restaurantId", removeCustomerFavorite)

	// Consent
	profile.Post("/:customerId/consent", createCustomerConsent)
	profile.Get("/:customerId/consent/:purpose", getCustomerConsent)

	// Favorites (me)
	favorites := app.Group("/api/v1/customers/me/favorites", authMiddleware)
	favorites.Post("/", addFavorite)
	favorites.Get("/", getFavorites)
	favorites.Delete("/:restaurantId", deleteFavorite)

	// Top-level aliases (Java paths without /customers prefix)
	app.Get("/api/v1/membership/plans", authMiddleware, getMembershipPlans)
	app.Get("/api/v1/customers/favorites", authMiddleware, getFavorites)
	app.Post("/api/v1/customers/favorites/:restaurantId", authMiddleware, addFavorite)
	app.Delete("/api/v1/customers/favorites/:restaurantId", authMiddleware, deleteFavorite)

	registerMissingEndpoints(app)

	go func() {
		slog.Info("starting identity service", "port", "8080")
		if err := app.Listen(":8080"); err != nil {
			slog.Error("server failed to start", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down identity service...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	app.ShutdownWithTimeout(60 * time.Second)
}

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func checkPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func generateAccessToken(userID, email, role string) (string, error) {
	issuer := os.Getenv("JWT_ISSUER")
	if issuer == "" {
		issuer = "bhukkad-auth"
	}
	claims := Claims{
		UserID: userID,
		Email:  email,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    issuer,
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	return token.SignedString(rsaPrivateKey)
}

func generateRefreshToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func register(c *fiber.Ctx) error {
	var req struct {
		Email      string `json:"email"`
		Password   string `json:"password"`
		FirstName  string `json:"first_name"`
		LastName   string `json:"last_name"`
		Phone      string `json:"phone"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	if req.Email == "" || req.Password == "" || req.FirstName == "" || req.LastName == "" {
		return c.Status(400).JSON(fiber.Map{"error": "all fields are required"})
	}

	// Check if user exists
	var exists bool
	err := db.QueryRow(context.Background(), "SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)", req.Email).Scan(&exists)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "database error"})
	}
	if exists {
		return c.Status(409).JSON(fiber.Map{"error": "email already registered"})
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to hash password"})
	}

	var userID string
	err = db.QueryRow(context.Background(),
		`INSERT INTO users (email, password_hash, first_name, last_name, phone) VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		req.Email, string(hash), req.FirstName, req.LastName, req.Phone).Scan(&userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to create user"})
	}

	accessToken, err := generateAccessToken(userID, req.Email, "customer")
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to generate token"})
	}
	refreshToken, err := generateRefreshToken()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to generate refresh token"})
	}

	// Store refresh token
	_, err = db.Exec(context.Background(),
		"INSERT INTO refresh_tokens (user_id, token, expires_at) VALUES ($1, $2, $3)",
		userID, refreshToken, time.Now().Add(7*24*time.Hour))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to store refresh token"})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"accessToken":  accessToken,
		"refreshToken": refreshToken,
		"user": fiber.Map{
			"id":         userID,
			"email":      req.Email,
			"fullName":   req.FirstName + " " + req.LastName,
			"phone":      req.Phone,
			"createdAt":  time.Now().Format(time.RFC3339),
		},
	})
}

func login(c *fiber.Ctx) error {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	var userID, email, firstName, lastName, phone, hashedPassword string
	var phoneNull, firstNameNull, lastNameNull interface{}
	err := db.QueryRow(context.Background(),
		"SELECT id, email, first_name, last_name, phone, password_hash FROM users WHERE email = $1",
		req.Email).Scan(&userID, &email, &firstNameNull, &lastNameNull, &phoneNull, &hashedPassword)
	if firstNameNull != nil {
		firstName = firstNameNull.(string)
	}
	if lastNameNull != nil {
		lastName = lastNameNull.(string)
	}
	if phoneNull != nil {
		phone = phoneNull.(string)
	}
	if err != nil {
		slog.Error("login query error", "error", err, "email", req.Email)
		return c.Status(401).JSON(fiber.Map{"error": "invalid credentials"})
	}

	if !checkPasswordHash(req.Password, hashedPassword) {
		slog.Warn("login failed: invalid credentials", "email", email)
		return c.Status(401).JSON(fiber.Map{"error": "invalid credentials"})
	}

	accessToken, err := generateAccessToken(userID, req.Email, "customer")
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to generate token"})
	}
	refreshToken, err := generateRefreshToken()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to generate refresh token"})
	}

	// Store refresh token
	_, err = db.Exec(context.Background(),
		"INSERT INTO refresh_tokens (user_id, token, expires_at) VALUES ($1, $2, $3)",
		userID, refreshToken, time.Now().Add(7*24*time.Hour))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to store refresh token"})
	}

	return c.JSON(fiber.Map{
		"accessToken":  accessToken,
		"refreshToken": refreshToken,
		"user": fiber.Map{
			"id":         userID,
			"email":      email,
			"fullName":   firstName + " " + lastName,
			"phone":      phone,
			"createdAt":  time.Now().Format(time.RFC3339),
		},
	})
}

func refreshToken(c *fiber.Ctx) error {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	var userID string
	err := db.QueryRow(context.Background(),
		"SELECT user_id FROM refresh_tokens WHERE token = $1 AND expires_at > NOW()",
		req.RefreshToken).Scan(&userID)
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "invalid refresh token"})
	}

	// Delete old refresh token
	_, err = db.Exec(context.Background(), "DELETE FROM refresh_tokens WHERE token = $1", req.RefreshToken)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to revoke old token"})
	}

	// Generate new tokens
	accessToken, err := generateAccessToken(userID, "", "customer")
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to generate access token"})
	}
	newRefreshToken, err := generateRefreshToken()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to generate refresh token"})
	}

	// Store new refresh token
	_, err = db.Exec(context.Background(),
		"INSERT INTO refresh_tokens (user_id, token, expires_at) VALUES ($1, $2, $3)",
		userID, newRefreshToken, time.Now().Add(7*24*time.Hour))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to store refresh token"})
	}

	return c.JSON(fiber.Map{
		"accessToken":  accessToken,
		"refreshToken": newRefreshToken,
	})
}

func authMiddleware(c *fiber.Ctx) error {
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return c.Status(401).JSON(fiber.Map{"error": "authorization header required"})
	}
	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return c.Status(401).JSON(fiber.Map{"error": "invalid authorization header"})
	}
	token := parts[1]

	claims := &Claims{}
	_, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return rsaPublicKey, nil
	})
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "invalid token"})
	}

	c.Locals("user_id", claims.UserID)
	c.Locals("email", claims.Email)
	return c.Next()
}

func getProfile(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	slog.Info("getProfile", "userID", userID)
	var id, email, firstName, lastName, phone string
	var createdAt time.Time
	var firstNameNull, lastNameNull, phoneNull interface{}
	err := db.QueryRow(context.Background(),
		"SELECT id, email, first_name, last_name, phone, created_at FROM users WHERE id = $1",
		userID).Scan(&id, &email, &firstNameNull, &lastNameNull, &phoneNull, &createdAt)
	if err != nil {
		slog.Error("getProfile query error", "error", err, "userID", userID)
		return c.Status(404).JSON(fiber.Map{"error": "user not found"})
	}
	if firstNameNull != nil {
		firstName = firstNameNull.(string)
	}
	if lastNameNull != nil {
		lastName = lastNameNull.(string)
	}
	if phoneNull != nil {
		phone = phoneNull.(string)
	}
	return c.JSON(fiber.Map{
		"id":         id,
		"email":      email,
		"fullName":   firstName + " " + lastName,
		"phone":      phone,
		"createdAt":  createdAt.Format(time.RFC3339),
	})
}

func updateProfile(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	var req struct {
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Phone     string `json:"phone"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	_, err := db.Exec(context.Background(),
		"UPDATE users SET first_name = $1, last_name = $2, phone = $3, updated_at = NOW() WHERE id = $4",
		req.FirstName, req.LastName, req.Phone, userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "profile updated successfully"})
}

func addFavorite(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	restaurantID := c.Query("restaurant_id")
	if restaurantID == "" {
		return c.Status(400).JSON(fiber.Map{"error": "restaurant_id is required"})
	}

	slog.Info("addFavorite", "userID", userID, "restaurantID", restaurantID)
	result, err := db.Exec(context.Background(),
		"INSERT INTO favorites (user_id, restaurant_id) VALUES ($1::bigint, $2::uuid)",
		userID, restaurantID)
	if err != nil {
		slog.Error("addFavorite error", "error", err)
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	slog.Info("addFavorite result", "rowsAffected", result.RowsAffected())
	return c.JSON(fiber.Map{"message": "favorite added"})
}

func getFavorites(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	slog.Info("getFavorites", "userID", userID)
	rows, err := db.Query(context.Background(),
		`SELECT r.id, r.name, r.description, r.address, r.city, r.state, r.phone, r.email, r.is_active, r.rating, r.review_count, r.created_at, r.updated_at
		FROM restaurants r
		JOIN favorites f ON r.id = f.restaurant_id
		WHERE f.user_id = $1::bigint LIMIT 200`, userID)
	if err != nil {
		slog.Error("getFavorites query error", "error", err)
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	var favorites []fiber.Map
	for rows.Next() {
		var r struct {
			ID          string    `json:"id"`
			Name        string    `json:"name"`
			Description string    `json:"description"`
			Address     string    `json:"address"`
			City        string    `json:"city"`
			State       string    `json:"state"`
			Phone       string    `json:"phone"`
			Email       string    `json:"email"`
			IsActive    bool      `json:"is_active"`
			Rating      float64   `json:"rating"`
			ReviewCount int       `json:"review_count"`
			CreatedAt   time.Time `json:"created_at"`
			UpdatedAt   time.Time `json:"updated_at"`
		}
		err := rows.Scan(&r.ID, &r.Name, &r.Description, &r.Address, &r.City, &r.State, &r.Phone, &r.Email, &r.IsActive, &r.Rating, &r.ReviewCount, &r.CreatedAt, &r.UpdatedAt)
		if err != nil {
			slog.Error("getFavorites scan error", "error", err)
			continue
		}
		slog.Info("getFavorites row", "id", r.ID, "name", r.Name)
		favorites = append(favorites, fiber.Map{
			"id": r.ID, "name": r.Name, "description": r.Description, "address": r.Address,
			"city": r.City, "state": r.State, "phone": r.Phone, "email": r.Email,
			"isActive": r.IsActive, "rating": r.Rating, "reviewCount": r.ReviewCount,
			"createdAt": r.CreatedAt.Format(time.RFC3339), "updatedAt": r.UpdatedAt.Format(time.RFC3339),
		})
	}
	if favorites == nil {
		favorites = []fiber.Map{}
	}
	return c.JSON(fiber.Map{"favorites": favorites})
}

func deleteFavorite(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	restaurantID := c.Params("restaurantId")
	result, err := db.Exec(context.Background(), "DELETE FROM favorites WHERE user_id = $1 AND restaurant_id = $2", userID, restaurantID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if result.RowsAffected() == 0 {
		return c.Status(404).JSON(fiber.Map{"error": "favorite not found"})
	}
	return c.JSON(fiber.Map{"message": "favorite removed"})
}

func logout(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	
	// Delete all refresh tokens for this user
	_, err := db.Exec(context.Background(), "DELETE FROM refresh_tokens WHERE user_id = $1", userID)
	if err != nil {
		slog.Error("logout error", "error", err)
		return c.Status(500).JSON(fiber.Map{"error": "failed to logout"})
	}
	
	return c.JSON(fiber.Map{"message": "logged out successfully"})
}

func changePassword(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	var req struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	
	if req.CurrentPassword == "" || req.NewPassword == "" {
		return c.Status(400).JSON(fiber.Map{"error": "current_password and new_password are required"})
	}
	
	if len(req.NewPassword) < 8 {
		return c.Status(400).JSON(fiber.Map{"error": "new_password must be at least 8 characters"})
	}
	
	var hashedPassword string
	err := db.QueryRow(context.Background(),
		"SELECT password_hash FROM users WHERE id = $1", userID).Scan(&hashedPassword)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "user not found"})
	}
	
	if !checkPasswordHash(req.CurrentPassword, hashedPassword) {
		return c.Status(401).JSON(fiber.Map{"error": "current password is incorrect"})
	}
	
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to hash password"})
	}
	
	_, err = db.Exec(context.Background(),
		"UPDATE users SET password_hash = $1, updated_at = NOW() WHERE id = $2",
		string(hash), userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to update password"})
	}
	
	// Invalidate all refresh tokens
	_, err = db.Exec(context.Background(), "DELETE FROM refresh_tokens WHERE user_id = $1", userID)
	if err != nil {
		slog.Error("failed to invalidate tokens after password change", "error", err)
	}
	
	return c.JSON(fiber.Map{"message": "password changed successfully"})
}

func verifyEmail(c *fiber.Ctx) error {
	var req struct {
		Token string `json:"token"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	
	if req.Token == "" {
		return c.Status(400).JSON(fiber.Map{"error": "token is required"})
	}
	
	var userID string
	err := db.QueryRow(context.Background(),
		"SELECT user_id FROM email_verification_tokens WHERE token = $1 AND expires_at > NOW()",
		req.Token).Scan(&userID)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid or expired verification token"})
	}
	
	// Mark user as verified
	_, err = db.Exec(context.Background(),
		"UPDATE users SET is_verified = true, updated_at = NOW() WHERE id = $1", userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to verify email"})
	}
	
	// Delete the used token
	_, err = db.Exec(context.Background(),
		"DELETE FROM email_verification_tokens WHERE token = $1", req.Token)
	
	return c.JSON(fiber.Map{"message": "email verified successfully"})
}

func enrollTOTP(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	userIDInt, _ := strconv.ParseInt(userID, 10, 64)
	
	// Generate TOTP secret (base32 encoded)
	secretBytes := make([]byte, 20)
	if _, err := rand.Read(secretBytes); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to generate secret"})
	}
	
	// Simple base32 encoding (in production use proper base32)
	secret := hex.EncodeToString(secretBytes)[:32]
	
	// Store secret (unverified)
	_, err := db.Exec(context.Background(),
		`INSERT INTO totp_secrets (user_id, secret, is_verified) 
		 VALUES ($1, $2, false)
		 ON CONFLICT (user_id) DO UPDATE SET secret = $2, is_verified = false, updated_at = NOW()`,
		userIDInt, secret)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to store TOTP secret"})
	}
	
	// Return secret and QR code URI (for Google Authenticator)
	email := c.Locals("email").(string)
	qrCodeURI := fmt.Sprintf("otpauth://totp/Bhukkad:%s?secret=%s&issuer=Bhukkad", 
		email, secret)
	
	return c.JSON(fiber.Map{
		"secret":      secret,
		"qr_code_uri": qrCodeURI,
		"message":     "Scan QR code with authenticator app, then call /confirm with the 6-digit code",
	})
}

func confirmTOTP(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	userIDInt, _ := strconv.ParseInt(userID, 10, 64)
	var req struct {
		Code string `json:"code"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	
	if req.Code == "" || len(req.Code) != 6 {
		return c.Status(400).JSON(fiber.Map{"error": "6-digit code required"})
	}
	
	var secret string
	err := db.QueryRow(context.Background(),
		"SELECT secret FROM totp_secrets WHERE user_id = $1", userIDInt).Scan(&secret)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "TOTP not enrolled"})
	}
	
	// Verify TOTP code (simplified - in production use proper TOTP library)
	// This is a placeholder - real implementation would use HMAC-SHA1 with time steps
	expectedCode := generateTOTPCode(secret)
	if req.Code != expectedCode {
		return c.Status(401).JSON(fiber.Map{"error": "invalid TOTP code"})
	}
	
	// Mark as verified
	_, err = db.Exec(context.Background(),
		"UPDATE totp_secrets SET is_verified = true, updated_at = NOW() WHERE user_id = $1", userIDInt)
	
	return c.JSON(fiber.Map{"message": "TOTP enabled successfully"})
}

func generateTOTPCode(secret string) string {
	// Simplified TOTP - in production use github.com/pquerna/otp
	// This is just a placeholder for demonstration
	timeStep := time.Now().Unix() / 30
	hash := fmt.Sprintf("%x", timeStep)
	if len(hash) >= 6 {
		return hash[:6]
	}
	return fmt.Sprintf("%06s", hash)
}

func verifyMFA(c *fiber.Ctx) error {
	var req struct {
		Email    string `json:"email"`
		MFACode  string `json:"mfa_code"`
		Method   string `json:"method"` // "totp", "sms", "email"
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	if req.Email == "" || req.MFACode == "" {
		return c.Status(400).JSON(fiber.Map{"error": "email and mfa_code are required"})
	}

	var userID string
	err := db.QueryRow(context.Background(),
		"SELECT id FROM users WHERE email = $1", req.Email).Scan(&userID)
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "invalid credentials"})
	}

	// For TOTP verification
	if req.Method == "totp" || req.Method == "" {
		var secret string
		err := db.QueryRow(context.Background(),
			"SELECT secret FROM totp_secrets WHERE user_id = $1 AND is_verified = true", userID).Scan(&secret)
		if err != nil {
			return c.Status(401).JSON(fiber.Map{"error": "TOTP not enrolled"})
		}

		expectedCode := generateTOTPCode(secret)
		if req.MFACode != expectedCode {
			return c.Status(401).JSON(fiber.Map{"error": "invalid TOTP code"})
		}

		// Generate new tokens
		accessToken, err := generateAccessToken(userID, req.Email, "customer")
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "failed to generate token"})
		}
		refreshToken, err := generateRefreshToken()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "failed to generate refresh token"})
		}

		// Store refresh token
		_, err = db.Exec(context.Background(),
			"INSERT INTO refresh_tokens (user_id, token, expires_at) VALUES ($1, $2, $3)",
			userID, refreshToken, time.Now().Add(7*24*time.Hour))
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "failed to store refresh token"})
		}

		return c.JSON(fiber.Map{
			"access_token":  accessToken,
			"refresh_token": refreshToken,
			"user": fiber.Map{
				"id":         userID,
				"email":      req.Email,
				"created_at": time.Now().Format(time.RFC3339),
			},
		})
	}

	return c.Status(400).JSON(fiber.Map{"error": "unsupported MFA method"})
}

func internalVerify(c *fiber.Ctx) error {
	// Service-to-service verification endpoint
	// Validates a token and returns user info
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return c.Status(401).JSON(fiber.Map{"error": "authorization header required"})
	}
	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return c.Status(401).JSON(fiber.Map{"error": "invalid authorization header"})
	}
	token := parts[1]

	claims := &Claims{}
	_, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return rsaPublicKey, nil
	})
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "invalid token"})
	}

	// Return user info for service-to-service calls
	return c.JSON(fiber.Map{
		"user_id": claims.UserID,
		"email":   claims.Email,
		"role":    claims.Role,
		"valid":   true,
	})
}

func forgotPassword(c *fiber.Ctx) error {
	var req struct {
		Email string `json:"email"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	
	if req.Email == "" {
		return c.Status(400).JSON(fiber.Map{"error": "email is required"})
	}
	
	var userID int64
	err := db.QueryRow(context.Background(),
		"SELECT id FROM users WHERE email = $1", req.Email).Scan(&userID)
	if err != nil {
		// Don't reveal if email exists
		return c.JSON(fiber.Map{"message": "If email exists, reset link sent"})
	}
	
	// Generate reset token
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to generate token"})
	}
	token := hex.EncodeToString(tokenBytes)
	
	// Store reset token (expires in 1 hour)
	_, err = db.Exec(context.Background(),
		`INSERT INTO password_reset_tokens (user_id, token, expires_at) 
		 VALUES ($1, $2, $3)`,
		userID, token, time.Now().Add(1*time.Hour))
	if err != nil {
		slog.Error("failed to store reset token", "error", err)
		return c.Status(500).JSON(fiber.Map{"error": "failed to store reset token"})
	}
	
	// In production, send email with reset link containing token
	slog.Info("password reset requested", "email", req.Email, "token", token)
	
	return c.JSON(fiber.Map{"message": "If email exists, reset link sent"})
}

func resetPassword(c *fiber.Ctx) error {
	var req struct {
		Token       string `json:"token"`
		NewPassword string `json:"new_password"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	
	if req.Token == "" || req.NewPassword == "" {
		return c.Status(400).JSON(fiber.Map{"error": "token and new_password are required"})
	}
	
	if len(req.NewPassword) < 8 {
		return c.Status(400).JSON(fiber.Map{"error": "new_password must be at least 8 characters"})
	}
	
	var userID int64
	err := db.QueryRow(context.Background(),
		"SELECT user_id FROM password_reset_tokens WHERE token = $1 AND expires_at > NOW()",
		req.Token).Scan(&userID)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid or expired reset token"})
	}
	
	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to hash password"})
	}
	
	_, err = db.Exec(context.Background(),
		"UPDATE users SET password_hash = $1, updated_at = NOW() WHERE id = $2",
		string(hash), userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to reset password"})
	}
	
	// Delete used token
	_, err = db.Exec(context.Background(),
		"DELETE FROM password_reset_tokens WHERE token = $1", req.Token)
	
	// Invalidate all refresh tokens
	_, err = db.Exec(context.Background(), "DELETE FROM refresh_tokens WHERE user_id = $1", userID)
	
	return c.JSON(fiber.Map{"message": "password reset successfully"})
}

// ==================== Customer Profile Management ====================

func getProfileByID(c *fiber.Ctx) error {
	customerID := c.Params("customerId")
	userID := c.Locals("user_id").(string)
	
	// Users can only view their own profile unless admin
	if userID != customerID {
		return c.Status(403).JSON(fiber.Map{"error": "forbidden"})
	}
	return getProfile(c)
}

func getMembershipStatus(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	
	var status string
	err := db.QueryRow(context.Background(),
		"SELECT CASE WHEN is_verified THEN 'active' ELSE 'pending' END FROM users WHERE id = $1", userID).Scan(&status)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "user not found"})
	}
	
	return c.JSON(fiber.Map{
		"status":      status,
		"member_since": time.Now().Format(time.RFC3339),
	})
}

func getMembershipPlans(c *fiber.Ctx) error {
	plans := []fiber.Map{
		{"id": "free", "name": "Free", "price": 0, "features": []string{"Basic ordering", "Order history"}},
		{"id": "premium", "name": "Premium", "price": 9.99, "features": []string{"Free delivery", "Priority support", "Exclusive offers"}},
		{"id": "pro", "name": "Pro", "price": 19.99, "features": []string{"All premium features", "Dedicated support", "API access"}},
	}
	return c.JSON(fiber.Map{"plans": plans})
}

func getNotificationPreferences(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	
	var prefs struct {
		PushEnabled     bool `json:"push_enabled"`
		EmailEnabled    bool `json:"email_enabled"`
		SMSEnabled      bool `json:"sms_enabled"`
		MarketingEnabled bool `json:"marketing_enabled"`
		OrderUpdates    bool `json:"order_updates"`
		Promotions      bool `json:"promotions"`
	}
	
	err := db.QueryRow(context.Background(),
		`SELECT push_enabled, email_enabled, sms_enabled, marketing_enabled, order_updates, promotions 
		 FROM notification_preferences WHERE user_id = $1`, userID).Scan(
		&prefs.PushEnabled, &prefs.EmailEnabled, &prefs.SMSEnabled,
		&prefs.MarketingEnabled, &prefs.OrderUpdates, &prefs.Promotions)
	
	if err != nil {
		// Return defaults if not set
		return c.JSON(fiber.Map{
			"push_enabled":      true,
			"email_enabled":     true,
			"sms_enabled":       false,
			"marketing_enabled": false,
			"order_updates":     true,
			"promotions":        true,
		})
	}
	
	return c.JSON(prefs)
}

func updateNotificationPreferences(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	var req struct {
		PushEnabled      *bool `json:"push_enabled"`
		EmailEnabled     *bool `json:"email_enabled"`
		SMSEnabled       *bool `json:"sms_enabled"`
		MarketingEnabled *bool `json:"marketing_enabled"`
		OrderUpdates     *bool `json:"order_updates"`
		Promotions       *bool `json:"promotions"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	
	// Build dynamic query
	setParts := []string{}
	args := []interface{}{}
	argCount := 0
	
	if req.PushEnabled != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("push_enabled = $%d", argCount))
		args = append(args, *req.PushEnabled)
	}
	if req.EmailEnabled != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("email_enabled = $%d", argCount))
		args = append(args, *req.EmailEnabled)
	}
	if req.SMSEnabled != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("sms_enabled = $%d", argCount))
		args = append(args, *req.SMSEnabled)
	}
	if req.MarketingEnabled != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("marketing_enabled = $%d", argCount))
		args = append(args, *req.MarketingEnabled)
	}
	if req.OrderUpdates != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("order_updates = $%d", argCount))
		args = append(args, *req.OrderUpdates)
	}
	if req.Promotions != nil {
		argCount++
		setParts = append(setParts, fmt.Sprintf("promotions = $%d", argCount))
		args = append(args, *req.Promotions)
	}
	
	if len(setParts) == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "no preferences to update"})
	}
	
	argCount++
	args = append(args, userID)
	
	// Use default values for missing fields
	defaults := map[string]bool{"push_enabled": true, "email_enabled": true, "sms_enabled": false, "marketing_enabled": false, "order_updates": true, "promotions": true}
	fullArgs := []interface{}{userID}
	for _, field := range []string{"push_enabled", "email_enabled", "sms_enabled", "marketing_enabled", "order_updates", "promotions"} {
		var val bool
		switch field {
		case "push_enabled":
			if req.PushEnabled != nil { val = *req.PushEnabled } else { val = defaults[field] }
		case "email_enabled":
			if req.EmailEnabled != nil { val = *req.EmailEnabled } else { val = defaults[field] }
		case "sms_enabled":
			if req.SMSEnabled != nil { val = *req.SMSEnabled } else { val = defaults[field] }
		case "marketing_enabled":
			if req.MarketingEnabled != nil { val = *req.MarketingEnabled } else { val = defaults[field] }
		case "order_updates":
			if req.OrderUpdates != nil { val = *req.OrderUpdates } else { val = defaults[field] }
		case "promotions":
			if req.Promotions != nil { val = *req.Promotions } else { val = defaults[field] }
		}
		fullArgs = append(fullArgs, val)
	}
	
	_, err := db.Exec(context.Background(),
		`INSERT INTO notification_preferences (user_id, push_enabled, email_enabled, sms_enabled, marketing_enabled, order_updates, promotions) 
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 ON CONFLICT (user_id) DO UPDATE SET 
			push_enabled = EXCLUDED.push_enabled,
			email_enabled = EXCLUDED.email_enabled,
			sms_enabled = EXCLUDED.sms_enabled,
			marketing_enabled = EXCLUDED.marketing_enabled,
			order_updates = EXCLUDED.order_updates,
			promotions = EXCLUDED.promotions,
			updated_at = NOW()`, fullArgs...)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to update preferences"})
	}
	
	return c.JSON(fiber.Map{"message": "notification preferences updated"})
}

func listDeviceTokens(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	
	rows, err := db.Query(context.Background(),
		`SELECT id, token, platform, device_name, last_used_at, created_at 
		 FROM device_tokens WHERE user_id = $1 ORDER BY created_at DESC LIMIT 100`, userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()
	
	var tokens []fiber.Map
	for rows.Next() {
		var t struct {
			ID          string    `json:"id"`
			Token       string    `json:"token"`
			Platform    string    `json:"platform"`
			DeviceName  string    `json:"device_name"`
			LastUsedAt  time.Time `json:"last_used_at"`
			CreatedAt   time.Time `json:"created_at"`
		}
		if err := rows.Scan(&t.ID, &t.Token, &t.Platform, &t.DeviceName, &t.LastUsedAt, &t.CreatedAt); err != nil {
			continue
		}
	tokens = append(tokens, fiber.Map{
		"id": t.ID, "token": t.Token, "platform": t.Platform,
		"deviceName": t.DeviceName, "lastUsedAt": t.LastUsedAt.Format(time.RFC3339),
		"createdAt": t.CreatedAt.Format(time.RFC3339),
	})
	}
	return c.JSON(fiber.Map{"device_tokens": tokens})
}

func createDeviceToken(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	var req struct {
		Token      string `json:"token" validate:"required"`
		Platform   string `json:"platform" validate:"required"`
		DeviceName string `json:"device_name"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	
	if req.Token == "" || req.Platform == "" {
		return c.Status(400).JSON(fiber.Map{"error": "token and platform are required"})
	}
	
	_, err := db.Exec(context.Background(),
		`INSERT INTO device_tokens (user_id, token, platform, device_name) 
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (token) DO UPDATE SET platform = EXCLUDED.platform, device_name = EXCLUDED.device_name, last_used_at = NOW()`,
		userID, req.Token, req.Platform, req.DeviceName)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to store device token"})
	}
	
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"message": "device token registered"})
}

func deleteDeviceToken(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	var req struct {
		Token string `json:"token" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	
	if req.Token == "" {
		return c.Status(400).JSON(fiber.Map{"error": "token is required"})
	}
	
	_, err := db.Exec(context.Background(),
		"DELETE FROM device_tokens WHERE user_id = $1 AND token = $2", userID, req.Token)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	
	return c.JSON(fiber.Map{"message": "device token removed"})
}

func getReferralInfo(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	
	var code string
	err := db.QueryRow(context.Background(),
		"SELECT code FROM affiliate_codes WHERE user_id = $1 AND is_active = true", userID).Scan(&code)
	
	if err != nil {
		return c.JSON(fiber.Map{"code": nil, "message": "no referral code found"})
	}
	
	var stats struct {
		TotalReferrals int     `json:"total_referrals"`
		TotalEarnings  float64 `json:"total_earnings"`
	}
	db.QueryRow(context.Background(),
		"SELECT total_referrals, total_earnings FROM affiliate_codes WHERE user_id = $1", userID).Scan(&stats.TotalReferrals, &stats.TotalEarnings)
	
	return c.JSON(fiber.Map{
		"code":             code,
		"total_referrals":  stats.TotalReferrals,
		"total_earnings":   stats.TotalEarnings,
	})
}

func getDataExport(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	
	// Get user data
	var user struct {
		ID        string    `json:"id"`
		Email     string    `json:"email"`
		FirstName string    `json:"first_name"`
		LastName  string    `json:"last_name"`
		Phone     string    `json:"phone"`
		CreatedAt time.Time `json:"created_at"`
	}
	err := db.QueryRow(context.Background(),
		"SELECT id, email, first_name, last_name, phone, created_at FROM users WHERE id = $1", userID).
		Scan(&user.ID, &user.Email, &user.FirstName, &user.LastName, &user.Phone, &user.CreatedAt)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "user not found"})
	}
	
	// Get addresses
	addressRows, _ := db.Query(context.Background(),
		"SELECT id, address_line1, address_line2, city, state, postal_code, country, is_default FROM user_addresses WHERE user_id = $1", userID)
	var addresses []fiber.Map
	if addressRows != nil {
		defer addressRows.Close()
		for addressRows.Next() {
			var a struct {
				ID            string `json:"id"`
				AddressLine1  string `json:"address_line1"`
				AddressLine2  string `json:"address_line2"`
				City          string `json:"city"`
				State         string `json:"state"`
				PostalCode    string `json:"postal_code"`
				Country       string `json:"country"`
				IsDefault     bool   `json:"is_default"`
			}
			addressRows.Scan(&a.ID, &a.AddressLine1, &a.AddressLine2, &a.City, &a.State, &a.PostalCode, &a.Country, &a.IsDefault)
			addresses = append(addresses, fiber.Map{"id": a.ID, "addressLine1": a.AddressLine1, "addressLine2": a.AddressLine2, "city": a.City, "state": a.State, "postalCode": a.PostalCode, "country": a.Country, "isDefault": a.IsDefault})
		}
	}
	
	export := fiber.Map{
		"user":       user,
		"addresses":  addresses,
		"exportedAt": time.Now().Format(time.RFC3339),
	}
	
	return c.JSON(export)
}

func exportCustomerCompliance(c *fiber.Ctx) error {
	// Same as data export but formatted for compliance
	return getDataExport(c)
}

// ==================== Address Management ====================

func listAddresses(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	
	rows, err := db.Query(context.Background(),
		`SELECT id, address_line1, address_line2, city, state, postal_code, country, is_default, created_at 
		 FROM user_addresses WHERE user_id = $1 ORDER BY is_default DESC, created_at DESC`, userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()
	
	var addresses []fiber.Map
	for rows.Next() {
		var a struct {
			ID           string    `json:"id"`
			AddressLine1 string    `json:"address_line1"`
			AddressLine2 string    `json:"address_line2"`
			City         string    `json:"city"`
			State        string    `json:"state"`
			PostalCode   string    `json:"postal_code"`
			Country      string    `json:"country"`
			IsDefault    bool      `json:"is_default"`
			CreatedAt    time.Time `json:"created_at"`
		}
		if err := rows.Scan(&a.ID, &a.AddressLine1, &a.AddressLine2, &a.City, &a.State, &a.PostalCode, &a.Country, &a.IsDefault, &a.CreatedAt); err != nil {
			continue
		}
		addresses = append(addresses, fiber.Map{
			"id": a.ID, "address_line1": a.AddressLine1, "address_line2": a.AddressLine2,
			"city": a.City, "state": a.State, "postal_code": a.PostalCode, "country": a.Country,
			"is_default": a.IsDefault, "created_at": a.CreatedAt.Format(time.RFC3339),
		})
	}
	return c.JSON(fiber.Map{"addresses": addresses})
}

func createAddress(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	var req struct {
		AddressLine1 string `json:"address_line1" validate:"required"`
		AddressLine2 string `json:"address_line2"`
		City         string `json:"city" validate:"required"`
		State        string `json:"state" validate:"required"`
		PostalCode   string `json:"postal_code" validate:"required"`
		Country      string `json:"country" validate:"required"`
		IsDefault    bool   `json:"is_default"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	
	if req.AddressLine1 == "" || req.City == "" || req.State == "" || req.PostalCode == "" || req.Country == "" {
		return c.Status(400).JSON(fiber.Map{"error": "required fields: address_line1, city, state, postal_code, country"})
	}
	
	var addressID string
	err := db.QueryRow(context.Background(),
		`INSERT INTO user_addresses (user_id, type, address_line1, address_line2, city, state, postal_code, country, is_default) 
		 VALUES ($1, 'home', $2, $3, $4, $5, $6, $7, $8) RETURNING id`,
		userID, req.AddressLine1, req.AddressLine2, req.City, req.State, req.PostalCode, req.Country, req.IsDefault).Scan(&addressID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to create address"})
	}
	
	// If this is default, unset other defaults
	if req.IsDefault {
		db.Exec(context.Background(), "UPDATE user_addresses SET is_default = false WHERE user_id = $1 AND id != $2", userID, addressID)
	}
	
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"id": addressID, "message": "address created"})
}

func updateAddress(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	addressID := c.Params("addressId")
	
	var req struct {
		AddressLine1 string `json:"address_line1"`
		AddressLine2 string `json:"address_line2"`
		City         string `json:"city"`
		State        string `json:"state"`
		PostalCode   string `json:"postal_code"`
		Country      string `json:"country"`
		IsDefault    *bool `json:"is_default"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	
	setParts := []string{}
	args := []interface{}{}
	argCount := 0
	
	if req.AddressLine1 != "" {
		argCount++; setParts = append(setParts, fmt.Sprintf("address_line1 = $%d", argCount)); args = append(args, req.AddressLine1)
	}
	if req.AddressLine2 != "" {
		argCount++; setParts = append(setParts, fmt.Sprintf("address_line2 = $%d", argCount)); args = append(args, req.AddressLine2)
	}
	if req.City != "" {
		argCount++; setParts = append(setParts, fmt.Sprintf("city = $%d", argCount)); args = append(args, req.City)
	}
	if req.State != "" {
		argCount++; setParts = append(setParts, fmt.Sprintf("state = $%d", argCount)); args = append(args, req.State)
	}
	if req.PostalCode != "" {
		argCount++; setParts = append(setParts, fmt.Sprintf("postal_code = $%d", argCount)); args = append(args, req.PostalCode)
	}
	if req.Country != "" {
		argCount++; setParts = append(setParts, fmt.Sprintf("country = $%d", argCount)); args = append(args, req.Country)
	}
	if req.IsDefault != nil {
		argCount++; setParts = append(setParts, fmt.Sprintf("is_default = $%d", argCount)); args = append(args, *req.IsDefault)
	}
	
	if len(setParts) == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "no fields to update"})
	}
	
	argCount++
	args = append(args, addressID)
	argCount++
	args = append(args, userID)
	
	query := fmt.Sprintf("UPDATE user_addresses SET %s, updated_at = NOW() WHERE id = $%d AND user_id = $%d", strings.Join(setParts, ", "), argCount-1, argCount)
	_, err := db.Exec(context.Background(), query, args...)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to update address"})
	}
	
	// If setting as default, unset others
	if req.IsDefault != nil && *req.IsDefault {
		db.Exec(context.Background(), "UPDATE user_addresses SET is_default = false WHERE user_id = $1 AND id != $2", userID, addressID)
	}
	
	return c.JSON(fiber.Map{"message": "address updated"})
}

func setDefaultAddress(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	addressID := c.Params("addressId")
	
	_, err := db.Exec(context.Background(),
		"UPDATE user_addresses SET is_default = true, updated_at = NOW() WHERE id = $1 AND user_id = $2", addressID, userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	
	db.Exec(context.Background(), "UPDATE user_addresses SET is_default = false WHERE user_id = $1 AND id != $2", userID, addressID)
	
	return c.JSON(fiber.Map{"message": "default address set"})
}

func deleteAddress(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	addressID := c.Params("addressId")

	// Check if address exists and belongs to user
	var count int
	err := db.QueryRow(context.Background(),
		"SELECT COUNT(*) FROM user_addresses WHERE id = $1 AND user_id = $2", addressID, userID).Scan(&count)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if count == 0 {
		return c.Status(404).JSON(fiber.Map{"error": "address not found"})
	}

	// Check if it's the default address
	var isDefault bool
	err = db.QueryRow(context.Background(),
		"SELECT is_default FROM user_addresses WHERE id = $1 AND user_id = $2", addressID, userID).Scan(&isDefault)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	// Delete the address
	_, err = db.Exec(context.Background(),
		"DELETE FROM user_addresses WHERE id = $1 AND user_id = $2", addressID, userID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	// If it was the default address, set another address as default
	if isDefault {
		var newDefaultID string
		err = db.QueryRow(context.Background(),
			"SELECT id FROM user_addresses WHERE user_id = $1 ORDER BY created_at DESC LIMIT 1", userID).Scan(&newDefaultID)
		if err == nil && newDefaultID != "" {
			db.Exec(context.Background(),
				"UPDATE user_addresses SET is_default = true WHERE id = $1", newDefaultID)
		}
	}

	return c.JSON(fiber.Map{"message": "address deleted"})
}

// ==================== Customer Favorites ====================

func addCustomerFavorite(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	customerID := c.Params("customerId")
	
	if userID != customerID {
		return c.Status(403).JSON(fiber.Map{"error": "forbidden"})
	}
	
	restaurantID := c.Params("restaurantId")
	if restaurantID == "" {
		return c.Status(400).JSON(fiber.Map{"error": "restaurant_id is required"})
	}
	
	_, err := db.Exec(context.Background(),
		"INSERT INTO favorites (user_id, restaurant_id) VALUES ($1::bigint, $2::uuid) ON CONFLICT DO NOTHING",
		userID, restaurantID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "favorite added"})
}

func listCustomerFavorites(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	customerID := c.Params("customerId")
	
	if userID != customerID {
		return c.Status(403).JSON(fiber.Map{"error": "forbidden"})
	}
	
	// Reuse getFavorites logic
	c.Locals("user_id", userID)
	return getFavorites(c)
}

func removeCustomerFavorite(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	customerID := c.Params("customerId")
	
	if userID != customerID {
		return c.Status(403).JSON(fiber.Map{"error": "forbidden"})
	}
	
	restaurantID := c.Params("restaurantId")
	result, err := db.Exec(context.Background(), "DELETE FROM favorites WHERE user_id = $1 AND restaurant_id = $2", userID, restaurantID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if result.RowsAffected() == 0 {
		return c.Status(404).JSON(fiber.Map{"error": "favorite not found"})
	}
	return c.JSON(fiber.Map{"message": "favorite removed"})
}

// ==================== Consent Management ====================

func createCustomerConsent(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	customerID := c.Params("customerId")
	
	if userID != customerID {
		return c.Status(403).JSON(fiber.Map{"error": "forbidden"})
	}
	
	var req struct {
		Purpose       string    `json:"purpose" validate:"required"`
		Consented     bool      `json:"consented" validate:"required"`
		ConsentedAt   time.Time `json:"consented_at" validate:"required"`
		ExpiresAt     *time.Time `json:"expires_at"`
		LegalBasis    string    `json:"legal_basis"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	
	if req.Purpose == "" {
		return c.Status(400).JSON(fiber.Map{"error": "purpose is required"})
	}
	
	_, err := db.Exec(context.Background(),
		`INSERT INTO user_consents (user_id, purpose, consented, consented_at, expires_at, legal_basis) 
		 VALUES ($1, $2, $3, $4, $5, $6)
		 ON CONFLICT (user_id, purpose) DO UPDATE SET consented = EXCLUDED.consented, consented_at = EXCLUDED.consented_at, expires_at = EXCLUDED.expires_at, legal_basis = EXCLUDED.legal_basis, updated_at = NOW()`,
		userID, req.Purpose, req.Consented, req.ConsentedAt, req.ExpiresAt, req.LegalBasis)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"message": "consent recorded"})
}

func getCustomerConsent(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	customerID := c.Params("customerId")
	
	if userID != customerID {
		return c.Status(403).JSON(fiber.Map{"error": "forbidden"})
	}
	
	purpose := c.Params("purpose")
	
	var consent struct {
		Purpose      string     `json:"purpose"`
		Consented    bool       `json:"consented"`
		ConsentedAt  time.Time  `json:"consented_at"`
		ExpiresAt    *time.Time `json:"expires_at,omitempty"`
		LegalBasis   string     `json:"legal_basis,omitempty"`
		CreatedAt    time.Time  `json:"created_at"`
	}
	err := db.QueryRow(context.Background(),
		"SELECT purpose, consented, consented_at, expires_at, legal_basis, created_at FROM user_consents WHERE user_id = $1 AND purpose = $2",
		userID, purpose).Scan(&consent.Purpose, &consent.Consented, &consent.ConsentedAt, &consent.ExpiresAt, &consent.LegalBasis, &consent.CreatedAt)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "consent not found"})
	}
	
	return c.JSON(consent)
}
