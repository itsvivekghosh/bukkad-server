package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var db *pgxpool.Pool

// In-memory stores (for demo purposes - in production use database)
var users = make(map[string]User)
var refreshTokens = make(map[string]string) // refresh_token -> user_id
var accessTokens = make(map[string]string)  // access_token -> user_id
var favorites = make(map[string][]string)   // user_id -> []restaurant_id
var resetTokens = make(map[string]string)   // reset_token -> user_id

type User struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Password  string `json:"-"`
	FullName  string `json:"full_name"`
	Phone     string `json:"phone_number"`
	CreatedAt string `json:"created_at"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	FullName  string `json:"full_name"`
	Phone     string `json:"phone_number"`
}

type AuthResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	User         User   `json:"user"`
}

func generateToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func main() {
	ctx := context.Background()

	dsn := "postgres://bhukkad:bhukkad@localhost:5432/bhukkad?sslmode=disable"
	var err error
	db, err = pgxpool.New(ctx, dsn)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	app := http.NewServeMux()

	// Health
	app.HandleFunc("GET /health/live", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	// API mux
	api := http.NewServeMux()

	// Auth endpoints
	api.HandleFunc("POST /auth/register", handleRegister)
	api.HandleFunc("POST /auth/login", handleLogin)
	api.HandleFunc("POST /auth/refresh", handleRefresh)
	api.HandleFunc("POST /auth/forgot-password", handleForgotPassword)
	api.HandleFunc("POST /auth/reset-password", handleResetPassword)

	// Customer profile (requires auth)
	api.HandleFunc("GET /customers/profile", requireAuth(handleGetProfile))
	api.HandleFunc("PUT /customers/profile", requireAuth(handleUpdateProfile))

	// Favorites (requires auth)
	api.HandleFunc("GET /customers/me/favorites", requireAuth(handleGetFavorites))
	api.HandleFunc("POST /customers/me/favorites", requireAuth(handleAddFavorite))
	api.HandleFunc("DELETE /customers/me/favorites/{id}", requireAuth(handleDeleteFavorite))

	// Mount API under /api/v1
	app.Handle("/api/v1/", http.StripPrefix("/api/v1", api))

	slog.Info("starting auth service", "port", "8080")
	if err := http.ListenAndServe(":"+"8080", app); err != nil {
		slog.Error("server failed to start", "error", err)
		os.Exit(1)
	}
}

func handleRegister(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	if req.Email == "" || req.Password == "" {
		http.Error(w, `{"error":"email and password are required"}`, http.StatusBadRequest)
		return
	}

	if _, exists := users[req.Email]; exists {
		http.Error(w, `{"error":"user already exists"}`, http.StatusConflict)
		return
	}

	userID := generateToken()
	user := User{
		ID:        userID,
		Email:     req.Email,
		Password:  req.Password,
		FullName:  req.FullName,
		Phone:     req.Phone,
		CreatedAt: time.Now().Format(time.RFC3339),
	}
	users[req.Email] = user

	token := generateToken()
	refreshToken := generateToken()
	refreshTokens[refreshToken] = userID
	accessTokens[token] = userID

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(AuthResponse{
		AccessToken:  token,
		RefreshToken: refreshToken,
		User: User{
			ID:        user.ID,
			Email:     user.Email,
			FullName:  user.FullName,
			Phone:     user.Phone,
			CreatedAt: user.CreatedAt,
		},
	})
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	user, exists := users[req.Email]
	if !exists || user.Password != req.Password {
		http.Error(w, `{"error":"invalid credentials"}`, http.StatusUnauthorized)
		return
	}

	token := generateToken()
	refreshToken := generateToken()
	refreshTokens[refreshToken] = user.ID
	accessTokens[token] = user.ID

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(AuthResponse{
		AccessToken:  token,
		RefreshToken: refreshToken,
		User: User{
			ID:        user.ID,
			Email:     user.Email,
			FullName:  user.FullName,
			Phone:     user.Phone,
			CreatedAt: user.CreatedAt,
		},
	})
}

func handleRefresh(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	userID, exists := refreshTokens[req.RefreshToken]
	if !exists {
		http.Error(w, `{"error":"invalid refresh token"}`, http.StatusUnauthorized)
		return
	}

	// Find user by ID
	var user *User
	for _, u := range users {
		if u.ID == userID {
			user = &u
			break
		}
	}
	if user == nil {
		http.Error(w, `{"error":"user not found"}`, http.StatusNotFound)
		return
	}

	token := generateToken()
	newRefreshToken := generateToken()
	refreshTokens[newRefreshToken] = userID
	delete(refreshTokens, req.RefreshToken)
	accessTokens[token] = userID

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(AuthResponse{
		AccessToken:  token,
		RefreshToken: newRefreshToken,
		User: User{
			ID:        user.ID,
			Email:     user.Email,
			FullName:  user.FullName,
			Phone:     user.Phone,
			CreatedAt: user.CreatedAt,
		},
	})
}

func handleForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	if _, exists := users[req.Email]; !exists {
		// Don't reveal if email exists
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"message": "If email exists, reset link sent"})
		return
	}

	token := generateToken()
	resetTokens[token] = req.Email

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "reset link sent", "reset_token": token})
}

func handleResetPassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token       string `json:"token"`
		NewPassword string `json:"new_password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	email, exists := resetTokens[req.Token]
	if !exists {
		http.Error(w, `{"error":"invalid or expired token"}`, http.StatusBadRequest)
		return
	}

	user, exists := users[email]
	if !exists {
		http.Error(w, `{"error":"user not found"}`, http.StatusNotFound)
		return
	}

	user.Password = req.NewPassword
	users[email] = user
	delete(resetTokens, req.Token)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "password reset successful"})
}

func handleGetProfile(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(string)
	for _, u := range users {
		if u.ID == userID {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(User{
				ID:        u.ID,
				Email:     u.Email,
				FullName:  u.FullName,
				Phone:     u.Phone,
				CreatedAt: u.CreatedAt,
			})
			return
		}
	}
	http.Error(w, `{"error":"user not found"}`, http.StatusNotFound)
}

func handleUpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(string)
	var req struct {
		FullName string `json:"full_name"`
		Phone    string `json:"phone_number"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	for _, u := range users {
		if u.ID == userID {
			if req.FullName != "" {
				u.FullName = req.FullName
			}
			if req.Phone != "" {
				u.Phone = req.Phone
			}
			users[u.Email] = u
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(User{
				ID:        u.ID,
				Email:     u.Email,
				FullName:  u.FullName,
				Phone:     u.Phone,
				CreatedAt: u.CreatedAt,
			})
			return
		}
	}
	http.Error(w, `{"error":"user not found"}`, http.StatusNotFound)
}

func handleGetFavorites(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(string)
	favs := favorites[userID]
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"favorites": favs})
}

func handleAddFavorite(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(string)
	restaurantID := r.URL.Query().Get("restaurant_id")
	if restaurantID == "" {
		http.Error(w, `{"error":"restaurant_id is required"}`, http.StatusBadRequest)
		return
	}
	favorites[userID] = append(favorites[userID], restaurantID)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{"message": "favorite added", "restaurant_id": restaurantID})
}

func handleDeleteFavorite(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("user_id").(string)
	restaurantID := r.PathValue("id")
	if restaurantID == "" {
		http.Error(w, `{"error":"restaurant_id is required"}`, http.StatusBadRequest)
		return
	}
	favs := favorites[userID]
	for i, f := range favs {
		if f == restaurantID {
			favorites[userID] = append(favs[:i], favs[i+1:]...)
			break
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{"message": "favorite removed"})
}

func requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, `{"error":"authorization header required"}`, http.StatusUnauthorized)
			return
		}
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			http.Error(w, `{"error":"invalid authorization header"}`, http.StatusUnauthorized)
			return
		}
		token := parts[1]

		// Find user by token
		userID, ok := accessTokens[token]
		if !ok {
			http.Error(w, `{"error":"invalid token"}`, http.StatusUnauthorized)
			return
		}
		r = r.WithContext(context.WithValue(r.Context(), "user_id", userID))
		next(w, r)
	}
}
