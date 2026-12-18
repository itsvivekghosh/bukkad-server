//go:build integration
// +build integration

package engagement

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/bhukkad/engagement/internal/entity"
	"github.com/bhukkad/engagement/internal/repository"
	"github.com/bhukkad/engagement/internal/service"
	"github.com/bhukkad/platform/testcontainers"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestEngagementService_Integration tests the engagement service with real database
func TestEngagementService_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testcontainers.WithTestContainers(t, func(ctx context.Context, tc *testcontainers.TestContainers) {
		// Setup repositories
		postRepo := repository.NewPostRepository(tc.PostgresPool)
		likeRepo := repository.NewLikeRepository(tc.PostgresPool)

		// Setup services
		postSvc := service.NewPostService(postRepo, likeRepo, tc.RedisClient)

		app := fiber.New()

		// Test 1: Create post
		t.Run("Create Post", func(t *testing.T) {
			reqBody := map[string]interface{}{
				"user_id": uuid.New().String(),
				"content": "Test post content",
			}
			body, _ := json.Marshal(reqBody)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/posts", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			resp, err := app.Test(req, -1)
			require.NoError(t, err)
			assert.Equal(t, http.StatusCreated, resp.StatusCode)

			var result map[string]interface{}
			json.NewDecoder(resp.Body).Decode(&result)
			assert.NotEmpty(t, result["id"])
		})

		// Test 2: Like post
		t.Run("Like Post", func(t *testing.T) {
			// First create a post
			userID := uuid.New()
			post := &entity.Post{
				UserID:  userID,
				Content: "Test post for liking",
			}
			err := postRepo.Create(ctx, post)
			require.NoError(t, err)

			// Like the post
			likeSvc := service.NewLikeService(likeRepo)
			err := likeSvc.LikePost(ctx, post.ID, userID)
			require.NoError(t, err)
		})
	})
}

// TestPostRepository_Integration tests post repository
func TestPostRepository_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testcontainers.WithTestContainers(t, func(ctx context.Context, tc *testcontainers.TestContainers) {
		repo := repository.NewPostRepository(tc.PostgresPool)

		post := &entity.Post{
			UserID:  uuid.New(),
			Content: "Integration test post",
		}

		err := repo.Create(ctx, post)
		require.NoError(t, err)
		require.NotEqual(t, uuid.Nil, post.ID)

		found, err := repo.GetByID(ctx, post.ID)
		require.NoError(t, err)
		assert.Equal(t, post.Content, found.Content)
	})
}