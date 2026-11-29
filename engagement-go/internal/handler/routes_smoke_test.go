package handler

import (
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRoutePatternsDoNotConflict(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	api := router.Group("/api/v1")

	reviews := api.Group("/reviews")
	reviews.GET("/entity/:entity_type/:entity_id", func(c *gin.Context) {})
	reviews.POST("/replies/:id", func(c *gin.Context) {})
	reviews.GET("/replies/:id", func(c *gin.Context) {})
	reviews.POST("/helpful/:id", func(c *gin.Context) {})

	posts := api.Group("/posts")
	posts.GET("/feed", func(c *gin.Context) {})
	posts.GET("/:id", func(c *gin.Context) {})
	posts.POST("/:id/comments", func(c *gin.Context) {})
	posts.GET("/:id/comments", func(c *gin.Context) {})
	posts.POST("/:id/like", func(c *gin.Context) {})

	notifications := api.Group("/notifications")
	notifications.GET("", func(c *gin.Context) {})
	notifications.PUT("/:id/read", func(c *gin.Context) {})
	notifications.POST("/send", func(c *gin.Context) {})
	notifications.GET("/templates", func(c *gin.Context) {})
	notifications.GET("/preferences", func(c *gin.Context) {})
	notifications.PUT("/preferences", func(c *gin.Context) {})
	notifications.GET("/unread-count", func(c *gin.Context) {})

	badges := api.Group("/badges")
	badges.GET("", func(c *gin.Context) {})
	badges.GET("/user", func(c *gin.Context) {})
	badges.POST("/:id/award", func(c *gin.Context) {})
	badges.POST("/:id/progress", func(c *gin.Context) {})

	leaderboard := api.Group("/leaderboard")
	leaderboard.GET("", func(c *gin.Context) {})
	leaderboard.POST("/compute", func(c *gin.Context) {})

	referrals := api.Group("/referrals")
	referrals.POST("", func(c *gin.Context) {})
	referrals.GET("/code/:code", func(c *gin.Context) {})
	referrals.POST("/apply", func(c *gin.Context) {})
	referrals.POST("/complete", func(c *gin.Context) {})
	referrals.GET("/list", func(c *gin.Context) {})
	referrals.GET("/rewards", func(c *gin.Context) {})

	protected := api.Group("")
	protected.GET("/reviews/moderation", func(c *gin.Context) {})
	protected.PUT("/reviews/moderate/:id", func(c *gin.Context) {})

	found := false
	for _, r := range router.Routes() {
		if r.Method == "POST" && r.Path == "/api/v1/posts/:id/like" {
			found = true
		}
	}
	if !found {
		t.Fatal("expected like route to be registered")
	}
}
