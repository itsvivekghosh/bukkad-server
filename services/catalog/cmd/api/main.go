package main

import (
	"context"
	"encoding/hex"
	"log/slog"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

var db *pgxpool.Pool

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

	app := fiber.New(fiber.Config{
		BodyLimit: 4 * 1024 * 1024,
	})

	app.Get("/health/live", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})
	app.Get("/health/ready", func(c *fiber.Ctx) error {
		if err := db.Ping(ctx); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).SendString("NOT READY")
		}
		return c.SendString("OK")
	})

	api := app.Group("/api/v1")

	api.Get("/restaurants", func(c *fiber.Ctx) error {
		rows, err := db.Query(ctx, `
			SELECT id, name, description, address, city, state, phone, email,
				   is_active, rating, review_count, created_at, updated_at
			FROM restaurants
		`)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		defer rows.Close()

		var restaurants []fiber.Map
		for rows.Next() {
			var id []byte
			var name, desc, addr, city, state, phone, email string
			var isActive bool
			var rating float64
			var reviewCount int
			var createdAt, updatedAt time.Time
			err := rows.Scan(&id, &name, &desc, &addr, &city, &state, &phone, &email,
				&isActive, &rating, &reviewCount, &createdAt, &updatedAt)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
			}
			restaurants = append(restaurants, fiber.Map{
				"id":          hex.EncodeToString(id),
				"name":        name,
				"description": desc,
				"address":     addr,
				"city":        city,
				"state":       state,
				"phone":       phone,
				"email":       email,
				"is_active":   isActive,
				"rating":      rating,
				"review_count": reviewCount,
				"created_at":  createdAt,
				"updated_at":  updatedAt,
			})
		}
		return c.JSON(fiber.Map{"data": restaurants, "total": len(restaurants)})
	})

	api.Post("/restaurants", func(c *fiber.Ctx) error {
		var req struct {
			Name        string `json:"name"`
			Description string `json:"description"`
			Address     string `json:"address"`
			City        string `json:"city"`
			State       string `json:"state"`
			Phone       string `json:"phone"`
			Email       string `json:"email"`
		}
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}

		if req.Name == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "name is required"})
		}

		var id string
		err := db.QueryRow(ctx, `
			INSERT INTO restaurants (name, description, address, city, state, phone, email)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id
		`, req.Name, req.Description, req.Address, req.City, req.State, req.Phone, req.Email).Scan(&id)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"id":      id,
			"name":    req.Name,
			"message": "restaurant created successfully",
		})
	})

	api.Get("/restaurants/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		var idStr, name, desc, addr, city, state, phone, email string
		var isActive bool
		var rating float64
		var reviewCount int
		var createdAt, updatedAt time.Time
		err := db.QueryRow(ctx, `
			SELECT id, name, description, address, city, state, phone, email,
				   is_active, rating, review_count, created_at, updated_at
			FROM restaurants WHERE id = $1
		`, id).Scan(&idStr, &name, &desc, &addr, &city, &state, &phone,
			&email, &isActive, &rating, &reviewCount, &createdAt, &updatedAt)
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "restaurant not found"})
		}
		return c.JSON(fiber.Map{
			"id":          hex.EncodeToString([]byte(idStr)),
			"name":        name,
			"description": desc,
			"address":     addr,
			"city":        city,
			"state":       state,
			"phone":       phone,
			"email":       email,
			"is_active":   isActive,
			"rating":      rating,
			"review_count": reviewCount,
			"created_at":  createdAt,
			"updated_at":  updatedAt,
		})
	})

	api.Put("/restaurants/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		var req struct {
			Name        string `json:"name"`
			Description string `json:"description"`
			Address     string `json:"address"`
			City        string `json:"city"`
			State       string `json:"state"`
			Phone       string `json:"phone"`
			Email       string `json:"email"`
			IsActive    *bool  `json:"is_active"`
		}
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}

		_, err := db.Exec(ctx, `
			UPDATE restaurants SET name = COALESCE($2, name),
				description = COALESCE($3, description),
				address = COALESCE($4, address),
				city = COALESCE($5, city),
				state = COALESCE($6, state),
				phone = COALESCE($7, phone),
				email = COALESCE($8, email),
				is_active = COALESCE($9, is_active),
				updated_at = NOW()
			WHERE id = $1
		`, id, req.Name, req.Description, req.Address, req.City, req.State,
			req.Phone, req.Email, req.IsActive)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(fiber.Map{"id": id, "message": "restaurant updated successfully"})
	})

	api.Delete("/restaurants/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		// Delete related records to avoid FK violations (ignore errors for non-existent tables)
		_, _ = db.Exec(ctx, "DELETE FROM menu_items WHERE category_id IN (SELECT id FROM menu_categories WHERE restaurant_id = $1)", id)
		_, _ = db.Exec(ctx, "DELETE FROM menu_categories WHERE restaurant_id = $1", id)
		result, err := db.Exec(ctx, "DELETE FROM restaurants WHERE id = $1", id)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		if result.RowsAffected() == 0 {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "restaurant not found"})
		}
		return c.JSON(fiber.Map{"id": id, "message": "restaurant deleted successfully"})
	})

	// Restaurant menu endpoint
	api.Get("/restaurants/:id/menu", func(c *fiber.Ctx) error {
		id := c.Params("id")
		
		// Get categories for this restaurant
		categoryRows, err := db.Query(ctx, `
			SELECT id, restaurant_id, name, description, display_order, active, created_at, updated_at
			FROM menu_categories 
			WHERE restaurant_id = $1 AND active = true
			ORDER BY display_order
		`, id)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		defer categoryRows.Close()

		var categories []fiber.Map
		for categoryRows.Next() {
			var catId, catRestId, name, desc string
			var displayOrder int
			var active bool
			var createdAt, updatedAt time.Time
			err := categoryRows.Scan(&catId, &catRestId, &name, &desc, &displayOrder, &active, &createdAt, &updatedAt)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
			}
			categories = append(categories, fiber.Map{
				"id":             catId,
				"restaurant_id":  catRestId,
				"name":           name,
				"description":    desc,
				"display_order":  displayOrder,
				"active":         active,
				"created_at":     createdAt,
				"updated_at":     updatedAt,
			})
		}

		// Get menu items for this restaurant
		itemRows, err := db.Query(ctx, `
			SELECT id, restaurant_id, category_id, name, description, price, image_url,
			       is_active, is_vegetarian, is_vegan, is_gluten_free, is_spicy, allergens,
			       preparation_time, calories, tags, sort_order, created_at, updated_at
			FROM menu_items
			WHERE restaurant_id = $1 AND is_active = true
			ORDER BY category_id, sort_order
		`, id)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		defer itemRows.Close()

		var items []fiber.Map
		for itemRows.Next() {
			var itemId, itemRestId, catId, name, desc, imageUrl string
			var price int64
			var active, isVeg, isVegan, isGf, isSpicy bool
			var allergens, prepTime, calories, tags, sortOrder string
			var createdAt, updatedAt time.Time
			err := itemRows.Scan(&itemId, &itemRestId, &catId, &name, &desc, &price, &imageUrl,
				&active, &isVeg, &isVegan, &isGf, &isSpicy, &allergens,
				&prepTime, &calories, &tags, &sortOrder, &createdAt, &updatedAt)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
			}
			items = append(items, fiber.Map{
				"id":              itemId,
				"restaurant_id":   itemRestId,
				"category_id":     catId,
				"name":            name,
				"description":     desc,
				"price":           price,
				"image_url":       imageUrl,
				"is_active":       active,
				"is_vegetarian":   isVeg,
				"is_vegan":        isVegan,
				"is_gluten_free":  isGf,
				"is_spicy":        isSpicy,
				"allergens":       allergens,
				"preparation_time": prepTime,
				"calories":        calories,
				"tags":            tags,
				"sort_order":      sortOrder,
				"created_at":      createdAt,
				"updated_at":      updatedAt,
			})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"categories": categories,
			"items":      items,
			"total":      len(items),
		})
	})

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8101"
	}

	slog.Info("starting server", "port", port)
	if err := app.Listen(":" + port); err != nil {
		slog.Error("server failed to start", "error", err)
		os.Exit(1)
	}
}
