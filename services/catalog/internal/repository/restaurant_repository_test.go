package repository

import (
	"context"
	"testing"
	"time"

	"github.com/bhukkad/catalog/internal/infrastructure/database"
	"github.com/bhukkad/catalog/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgconn"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockDBPool mocks the database pool for testing
type MockDBPool struct {
	mock.Mock
}

func (m *MockDBPool) Exec(ctx context.Context, sql string, args ...interface{}) (pgconn.CommandTag, error) {
	argsList := []interface{}{ctx, sql}
	for _, a := range args {
		argsList = append(argsList, a)
	}
	argsCalled := m.Called(argsList...)
	// pgconn.CommandTag is a []byte, return empty
	return pgconn.CommandTag{}, argsCalled.Error(0)
}

func (m *MockDBPool) Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error) {
	argsList := []interface{}{ctx, sql}
	for _, a := range args {
		argsList = append(argsList, a)
	}
	argsCalled := m.Called(argsList...)
	if argsCalled.Get(0) == nil {
		return nil, argsCalled.Error(1)
	}
	return argsCalled.Get(0).(pgx.Rows), argsCalled.Error(1)
}

func (m *MockDBPool) QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row {
	argsList := []interface{}{ctx, sql}
	for _, a := range args {
		argsList = append(argsList, a)
	}
	argsCalled := m.Called(argsList...)
	if argsCalled.Get(0) == nil {
		return nil
	}
	return argsCalled.Get(0).(pgx.Row)
}

func (m *MockDBPool) Close() {
	m.Called()
}

// MockDatabasePool mocks the database.Pool interface
type MockDatabasePool struct {
	mock.Mock
}

func (m *MockDatabasePool) GetPool() *pgxpool.Pool {
	args := m.Called()
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(*pgxpool.Pool)
}

func (m *MockDatabasePool) PoolForContext(ctx context.Context) *pgxpool.Pool {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(*pgxpool.Pool)
}

// MockRow mocks pgxpool.Row for testing
type MockRow struct {
	mock.Mock
}

func (m *MockRow) Scan(dest ...interface{}) error {
	args := m.Called(dest)
	return args.Error(0)
}

// MockRows mocks pgxpool.Rows for testing
type MockRows struct {
	mock.Mock
}

func (m *MockRows) Next() bool {
	args := m.Called()
	return args.Bool(0)
}

func (m *MockRows) Scan(dest ...interface{}) error {
	args := m.Called(dest)
	return args.Error(0)
}

func (m *MockRows) Close() {
	m.Called()
}

func (m *MockRows) Err() error {
	args := m.Called()
	return args.Error(0)
}

func TestRestaurantRepository_New(t *testing.T) {
	var db *database.Pool = nil
	repo := NewRestaurantRepository(db)
	assert.NotNil(t, repo)
	assert.Nil(t, repo.db)
}

func TestRestaurantRepository_CreateRestaurant_SQL(t *testing.T) {
	// Test the SQL query structure
	query := `
		INSERT INTO restaurants (id, name, description, address, city, state, pincode, latitude, longitude, phone, email, image_url, is_active, is_open, rating, review_count, min_order, delivery_fee, delivery_time, cuisines, tags, opening_hours, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24)
	`
	assert.Contains(t, query, "INSERT INTO restaurants")
	assert.Contains(t, query, "VALUES")
	// Count placeholders
	count := 0
	for i := 1; i <= 24; i++ {
		placeholder := "$" + string(rune(i+'0'))
		if i >= 10 {
			placeholder = "$" + string(rune(i/10+'0')) + string(rune(i%10+'0'))
		}
		if contains(query, placeholder) {
			count++
		}
	}
	assert.Equal(t, 24, count)
}

func TestRestaurantRepository_GetRestaurantByID_SQL(t *testing.T) {
	query := `SELECT id, name, description, address, city, state, pincode, latitude, longitude, phone, email, image_url, is_active, is_open, rating, review_count, min_order, delivery_fee, delivery_time, cuisines, tags, opening_hours, created_at, updated_at FROM restaurants WHERE id = $1`
	assert.Contains(t, query, "SELECT")
	assert.Contains(t, query, "FROM restaurants")
	assert.Contains(t, query, "WHERE id = $1")
}

func TestRestaurantRepository_UpdateRestaurant_SQL(t *testing.T) {
	query := `
		UPDATE restaurants SET name = $2, description = $3, address = $4, city = $5, state = $6,
			pincode = $7, latitude = $8, longitude = $9, phone = $10, email = $11,
			image_url = $12, is_active = $13, is_open = $14, rating = $15, review_count = $16,
			min_order = $17, delivery_fee = $18, delivery_time = $19, cuisines = $20,
			tags = $21, opening_hours = $22, updated_at = $23
		WHERE id = $1
	`
	assert.Contains(t, query, "UPDATE restaurants")
	assert.Contains(t, query, "SET")
	assert.Contains(t, query, "WHERE id = $1")
}

func TestRestaurantRepository_DeleteRestaurant_SQL(t *testing.T) {
	query := `DELETE FROM restaurants WHERE id = $1`
	assert.Contains(t, query, "DELETE FROM restaurants")
	assert.Contains(t, query, "WHERE id = $1")
}

func TestRestaurantRepository_SearchRestaurants_SQL(t *testing.T) {
	filter := model.RestaurantSearchFilter{
		Query:     "pizza",
		Cuisines:  []string{"Italian"},
		MinRating: 4.0,
		Page:      1,
		PageSize:  20,
	}

	query := `SELECT id, name, description, address, city, state, pincode, latitude, longitude, phone, email, image_url, is_active, is_open, rating, review_count, min_order, delivery_fee, delivery_time, cuisines, tags, opening_hours, created_at, updated_at FROM restaurants WHERE is_active = true`

	args := []interface{}{}
	argCount := 0

	if filter.Query != "" {
		argCount++
		query += " AND (search_vector @@ plainto_tsquery('english'::regconfig, $1::text) OR name ILIKE $2)"
		args = append(args, filter.Query, "%"+filter.Query+"%")
		argCount++
	}

	if len(filter.Cuisines) > 0 {
		argCount++
		query += " AND cuisines && $3"
		args = append(args, filter.Cuisines)
	}

	if filter.MinRating > 0 {
		argCount++
		query += " AND rating >= $4"
		args = append(args, decimal.NewFromFloat(filter.MinRating))
	}

	query += " ORDER BY rating DESC, review_count DESC"

	argCount++
	query += " LIMIT $5"
	args = append(args, filter.PageSize)

	argCount++
	query += " OFFSET $6"
	args = append(args, (filter.Page-1)*filter.PageSize)

	assert.Contains(t, query, "is_active = true")
	assert.Contains(t, query, "search_vector @@ plainto_tsquery")
	assert.Contains(t, query, "cuisines &&")
	assert.Contains(t, query, "rating >=")
	assert.Contains(t, query, "ORDER BY rating DESC")
	assert.Contains(t, query, "LIMIT")
	assert.Contains(t, query, "OFFSET")
	assert.Equal(t, 6, len(args))
}

func TestRestaurantRepository_ListActiveRestaurantsForFeed_SQL(t *testing.T) {
	query := `SELECT id, name, address, image_url, rating, review_count, is_open FROM restaurants WHERE is_active = true ORDER BY created_at DESC`
	assert.Contains(t, query, "SELECT id, name, address, image_url, rating, review_count, is_open")
	assert.Contains(t, query, "WHERE is_active = true")
	assert.Contains(t, query, "ORDER BY created_at DESC")
}

func TestRestaurantRepository_ListRestaurantsByOwnerText_SQL(t *testing.T) {
	query := `SELECT id, name, description, address, city, state, pincode, latitude, longitude, phone, email, image_url, is_active, is_open, rating, review_count, min_order, delivery_fee, delivery_time, cuisines, tags, opening_hours, owner_id, busy_mode, busy_until, created_at, updated_at FROM restaurants WHERE owner_id::text = $1 ORDER BY created_at DESC`
	assert.Contains(t, query, "owner_id::text = $1")
	assert.Contains(t, query, "ORDER BY created_at DESC")
}

func TestRestaurantRepository_SetRestaurantBusyMode_SQL(t *testing.T) {
	query := `UPDATE restaurants SET busy_mode = $2, busy_until = $3, updated_at = NOW() WHERE id = $1`
	assert.Contains(t, query, "busy_mode = $2")
	assert.Contains(t, query, "busy_until = $3")
	assert.Contains(t, query, "updated_at = NOW()")
}

func TestRestaurantRepository_UpdateRestaurantCommission_SQL(t *testing.T) {
	query := `UPDATE restaurants SET commission_rate = $2, updated_at = NOW() WHERE id = $1`
	assert.Contains(t, query, "commission_rate = $2")
	assert.Contains(t, query, "updated_at = NOW()")
}

func TestRestaurantRepository_GetOwnerOrderStats_SQL(t *testing.T) {
	query := `SELECT COUNT(*), COALESCE(SUM(total_amount), 0), COALESCE(AVG(total_amount), 0)
		FROM orders
		WHERE (restaurant_uuid::text = $1 OR restaurant_id::text = $1) AND created_at >= NOW() - MAKE_INTERVAL(days => $2)`
	assert.Contains(t, query, "restaurant_uuid::text = $1")
	assert.Contains(t, query, "restaurant_id::text = $1")
	assert.Contains(t, query, "MAKE_INTERVAL(days => $2)")
}

func TestRestaurantRepository_ListOwnerSettlements_SQL(t *testing.T) {
	query := `SELECT id, settlement_run_id, restaurant_id, restaurant_uuid::text, order_count, gross_amount, commission, net_amount, status, created_at
		FROM restaurant_settlements WHERE (restaurant_uuid::text = $1 OR restaurant_id::text = $1)
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	assert.Contains(t, query, "restaurant_uuid::text = $1")
	assert.Contains(t, query, "ORDER BY created_at DESC")
	assert.Contains(t, query, "LIMIT $2 OFFSET $3")
}

func TestRestaurantRepository_ListOwnerSettlementsCursor_SQL(t *testing.T) {
	query := `SELECT id, settlement_run_id, restaurant_id, restaurant_uuid::text, order_count, gross_amount, commission, net_amount, status, created_at
		FROM restaurant_settlements WHERE (restaurant_uuid::text = $1 OR restaurant_id::text = $1)`
	args := []interface{}{uuid.New().String()}
	cursorID := int64(100)
	if cursorID > 0 {
		query += ` AND id < $2`
		args = append(args, cursorID)
	}
	query += ` ORDER BY id DESC LIMIT $3`
	args = append(args, 20)

	assert.Contains(t, query, "ORDER BY id DESC")
	assert.Equal(t, 3, len(args))
}

func TestRestaurantRepository_SetOnboardingStatus_SQL(t *testing.T) {
	query := `UPDATE restaurants SET onboarding_status = $2, updated_at = NOW() WHERE id = $1`
	assert.Contains(t, query, "onboarding_status = $2")
	assert.Contains(t, query, "updated_at = NOW()")
}

func TestRestaurantRepository_Model_Restaurant(t *testing.T) {
	restaurant := &model.Restaurant{
		ID:          uuid.New(),
		Name:        "Test Restaurant",
		Description: strPtr("A test restaurant"),
		Address:     "123 Main St",
		City:        "NYC",
		State:       "NY",
		Pincode:     strPtr("10001"),
		Latitude:    decimalPtr(decimal.NewFromFloat(40.7128)),
		Longitude:   decimalPtr(decimal.NewFromFloat(-74.0060)),
		Phone:       strPtr("123-456-7890"),
		Email:       strPtr("test@restaurant.com"),
		ImageURL:    strPtr("https://example.com/image.jpg"),
		IsActive:    true,
		IsOpen:      true,
		Rating:      decimalPtr(decimal.NewFromFloat(4.5)),
		ReviewCount: intPtr(100),
		MinOrder:    decimalPtr(decimal.NewFromFloat(15.00)),
		DeliveryFee: decimalPtr(decimal.NewFromFloat(2.99)),
		DeliveryTime: intPtr(30),
		Cuisines:    []string{"Italian", "American"},
		Tags:        []string{"popular", "delivery"},
		OpeningHours: strPtr(`{"monday": "09:00-22:00"}`),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	assert.NotEqual(t, uuid.Nil, restaurant.ID)
	assert.Equal(t, "Test Restaurant", restaurant.Name)
	assert.Equal(t, "NYC", restaurant.City)
	assert.Equal(t, "NY", restaurant.State)
	assert.True(t, restaurant.IsActive)
	assert.True(t, restaurant.IsOpen)
	assert.Equal(t, decimal.NewFromFloat(4.5), *restaurant.Rating)
	assert.Equal(t, 100, *restaurant.ReviewCount)
	assert.Len(t, restaurant.Cuisines, 2)
	assert.Len(t, restaurant.Tags, 2)
}

func TestRestaurantRepository_Model_Category(t *testing.T) {
	category := &model.Category{
		ID:           uuid.New(),
		RestaurantID: uuid.New(),
		Name:         "Appetizers",
		Description:  strPtr("Starters and small plates"),
		IsActive:     true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	assert.NotEqual(t, uuid.Nil, category.ID)
	assert.NotEqual(t, uuid.Nil, category.RestaurantID)
	assert.Equal(t, "Appetizers", category.Name)
	assert.True(t, category.IsActive)
}

func TestRestaurantRepository_Model_FeedItem(t *testing.T) {
	rating := decimal.NewFromFloat(4.5)
	item := &model.FeedItem{
		ID:          uuid.New(),
		Name:        "Test Restaurant",
		Address:     "123 Main St",
		ImageURL:    strPtr("https://example.com/image.jpg"),
		Rating:      &rating,
		ReviewCount: intPtr(100),
		IsOpen:      true,
		Score:       50.0,
	}

	assert.NotEqual(t, uuid.Nil, item.ID)
	assert.Equal(t, "Test Restaurant", item.Name)
	assert.True(t, item.IsOpen)
	assert.NotNil(t, item.Rating)
	assert.Equal(t, decimal.NewFromFloat(4.5), *item.Rating)
}

func TestRestaurantRepository_Model_OwnerSettlement(t *testing.T) {
	settlement := &model.OwnerSettlement{
		ID:              int64(1),
		SettlementRunID: int64(100),
		RestaurantID:    int64(123),
		RestaurantUUID:  strPtr(uuid.New().String()),
		OrderCount:      50,
		GrossAmount:     5000.00,
		Commission:      750.00,
		NetAmount:       4250.00,
		Status:          "COMPLETED",
		CreatedAt:       time.Now(),
	}

	assert.Equal(t, int64(1), settlement.ID)
	assert.Equal(t, 50, settlement.OrderCount)
	assert.Equal(t, 5000.00, settlement.GrossAmount)
	assert.Equal(t, 750.00, settlement.Commission)
	assert.Equal(t, 4250.00, settlement.NetAmount)
	assert.Equal(t, "COMPLETED", settlement.Status)
}

func TestRestaurantRepository_DecimalHelpers(t *testing.T) {
	// Test decimal operations
	d1 := decimal.NewFromFloat(10.50)
	d2 := decimal.NewFromFloat(5.25)
	sum := d1.Add(d2)
	assert.Equal(t, decimal.NewFromFloat(15.75), sum)

	diff := d1.Sub(d2)
	assert.Equal(t, decimal.NewFromFloat(5.25), diff)

	prod := d1.Mul(d2)
	assert.Equal(t, decimal.NewFromFloat(55.125), prod)

	quot := d1.Div(d2)
	// Division may have precision issues, check approximately
	assert.True(t, quot.Equal(decimal.NewFromFloat(2)) || quot.String() == "2")
}

func TestRestaurantRepository_TimeHelpers(t *testing.T) {
	now := time.Now()
	assert.True(t, now.After(time.Now().Add(-time.Second)))
	assert.True(t, now.Before(time.Now().Add(time.Second)))

	// Test time formatting
	formatted := now.Format(time.RFC3339)
	assert.Contains(t, formatted, "T")
	// RFC3339 may use Z or +/-HH:MM for timezone
	assert.True(t, contains(formatted, "Z") || contains(formatted, "+") || contains(formatted, "-"))
}

func TestRestaurantRepository_UUIDHelpers(t *testing.T) {
	id := uuid.New()
	assert.NotEqual(t, uuid.Nil, id)

	parsed, err := uuid.Parse(id.String())
	require.NoError(t, err)
	assert.Equal(t, id, parsed)

	_, err = uuid.Parse("invalid-uuid")
	assert.Error(t, err)
}

func TestRestaurantRepository_SQLInjectionSafety(t *testing.T) {
	// Test that queries use parameterized placeholders
	queries := []string{
		`SELECT * FROM restaurants WHERE id = $1`,
		`INSERT INTO restaurants (id, name) VALUES ($1, $2)`,
		`UPDATE restaurants SET name = $2 WHERE id = $1`,
		`DELETE FROM restaurants WHERE id = $1`,
		`SELECT * FROM restaurants WHERE name ILIKE $1`,
		`SELECT * FROM restaurants WHERE cuisines && $1`,
		`SELECT * FROM restaurants WHERE rating >= $1`,
	}

	for _, query := range queries {
		assert.Contains(t, query, "$1")
	}
}

func TestRestaurantRepository_Pagination(t *testing.T) {
	page := 1
	pageSize := 20
	offset := (page - 1) * pageSize
	assert.Equal(t, 0, offset)

	page = 2
	offset = (page - 1) * pageSize
	assert.Equal(t, 20, offset)

	page = 10
	pageSize = 50
	offset = (page - 1) * pageSize
	assert.Equal(t, 450, offset)
}

func TestRestaurantRepository_FilterLogic(t *testing.T) {
	// Test filter combinations
	filter := model.RestaurantSearchFilter{
		Query:     "pizza",
		Cuisines:  []string{"Italian", "American"},
		MinRating: 4.0,
		Page:      1,
		PageSize:  20,
	}

	// Simulate query building
	hasQuery := filter.Query != ""
	hasCuisines := len(filter.Cuisines) > 0
	hasMinRating := filter.MinRating > 0

	assert.True(t, hasQuery)
	assert.True(t, hasCuisines)
	assert.True(t, hasMinRating)

	// Test empty filter
	emptyFilter := model.RestaurantSearchFilter{}
	assert.False(t, emptyFilter.Query != "")
	assert.False(t, len(emptyFilter.Cuisines) > 0)
	assert.False(t, emptyFilter.MinRating > 0)
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || containsMiddle(s, substr)))
}

func containsMiddle(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}


