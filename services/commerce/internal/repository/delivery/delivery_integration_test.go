//go:build integration

package delivery

import (
	"context"
	"testing"
	"time"

	"github.com/bhukkad/commerce/internal/domain/delivery"
	"github.com/bhukkad/commerce/pkg/database"
	"github.com/bhukkad/platform/testutil"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDeliveryRepository_Integration(t *testing.T) {
	testutil.RequireDocker(t)

	pgDSN, pgCleanup := testutil.SetupPostgres(t)
	defer pgCleanup()

	config, err := pgxpool.ParseConfig(pgDSN)
	require.NoError(t, err)
	config.MaxConns = 10
	config.MinConns = 0
	config.MaxConnLifetime = time.Hour

	dbPool, err := pgxpool.NewWithConfig(context.Background(), config)
	require.NoError(t, err)
	defer dbPool.Close()

	pool := &database.Pool{Pool: dbPool}
	repo := New(pool)
	ctx := context.Background()

	t.Run("CreateAgent", func(t *testing.T) {
		a := &delivery.DeliveryAgent{
			Name:     "Test Rider",
			Phone:    "1234567890",
			IsActive: true,
		}
		created, err := repo.CreateAgent(ctx, a)
		require.NoError(t, err)
		assert.NotZero(t, created.ID)
		assert.Equal(t, "Test Rider", created.Name)
	})

	t.Run("GetAgent", func(t *testing.T) {
		a := &delivery.DeliveryAgent{
			Name:     "Test Rider 2",
			Phone:    "1234567891",
			IsActive: true,
		}
		created, err := repo.CreateAgent(ctx, a)
		require.NoError(t, err)

		got, err := repo.GetAgent(ctx, created.ID)
		require.NoError(t, err)
		assert.NotNil(t, got)
		assert.Equal(t, created.ID, got.ID)
	})

	t.Run("ListAgents", func(t *testing.T) {
		agents, err := repo.ListAgents(ctx, true)
		require.NoError(t, err)
		assert.NotEmpty(t, agents)
		for _, a := range agents {
			assert.True(t, a.IsActive)
		}
	})

	t.Run("UpdateAgent", func(t *testing.T) {
		a := &delivery.DeliveryAgent{
			Name:     "Test Rider 3",
			Phone:    "1234567892",
			IsActive: true,
		}
		created, err := repo.CreateAgent(ctx, a)
		require.NoError(t, err)

		created.Name = "Updated Rider"
		err = repo.UpdateAgent(ctx, created)
		require.NoError(t, err)

		updated, err := repo.GetAgent(ctx, created.ID)
		require.NoError(t, err)
		assert.Equal(t, "Updated Rider", updated.Name)
	})

	t.Run("SetAgentActive", func(t *testing.T) {
		a := &delivery.DeliveryAgent{
			Name:     "Test Rider 4",
			Phone:    "1234567893",
			IsActive: true,
		}
		created, err := repo.CreateAgent(ctx, a)
		require.NoError(t, err)

		err = repo.UpdateAgent(ctx, created)
		require.NoError(t, err)

		updated, err := repo.GetAgent(ctx, created.ID)
		require.NoError(t, err)
		assert.Equal(t, "Updated Rider", updated.Name)
	})

	t.Run("CreateAssignment", func(t *testing.T) {
		asg := &delivery.DeliveryAssignment{
			OrderID: 1,
			AgentID: 1,
			Status:  delivery.AssignmentStatusAssigned,
		}
		created, err := repo.CreateAssignment(ctx, asg)
		require.NoError(t, err)
		assert.NotZero(t, created.ID)
		assert.Equal(t, int64(1), created.OrderID)
	})

	t.Run("GetAssignment", func(t *testing.T) {
		asg := &delivery.DeliveryAssignment{
			OrderID: 2,
			AgentID: 1,
			Status:  delivery.AssignmentStatusAssigned,
		}
		created, err := repo.CreateAssignment(ctx, asg)
		require.NoError(t, err)

		got, err := repo.GetAssignment(ctx, created.ID)
		require.NoError(t, err)
		assert.NotNil(t, got)
		assert.Equal(t, created.ID, got.ID)
	})

	t.Run("GetAssignmentsByOrder", func(t *testing.T) {
		assignments, err := repo.GetAssignmentsByOrder(ctx, 1)
		require.NoError(t, err)
		assert.NotEmpty(t, assignments)
	})

	t.Run("UpdateAssignmentStatus", func(t *testing.T) {
		asg := &delivery.DeliveryAssignment{
			OrderID: 3,
			AgentID: 1,
			Status:  delivery.AssignmentStatusAssigned,
		}
		created, err := repo.CreateAssignment(ctx, asg)
		require.NoError(t, err)

		err = repo.UpdateAssignmentStatus(ctx, created.ID, delivery.AssignmentStatusPickedUp)
		require.NoError(t, err)

		updated, err := repo.GetAssignment(ctx, created.ID)
		require.NoError(t, err)
		assert.Equal(t, delivery.AssignmentStatusPickedUp, updated.Status)
	})

	t.Run("CreateZone", func(t *testing.T) {
		z := &delivery.DeliveryZone{
			Name:      "Test Zone",
			CenterLat: 12.97,
			CenterLng: 77.59,
			RadiusKm:  5.0,
			IsActive:  true,
		}
		created, err := repo.CreateZone(ctx, z)
		require.NoError(t, err)
		assert.NotZero(t, created.ID)
		assert.Equal(t, "Test Zone", created.Name)
	})

	t.Run("GetZone", func(t *testing.T) {
		z := &delivery.DeliveryZone{
			Name:      "Test Zone 2",
			CenterLat: 12.98,
			CenterLng: 77.60,
			RadiusKm:  3.0,
			IsActive:  true,
		}
		created, err := repo.CreateZone(ctx, z)
		require.NoError(t, err)

		got, err := repo.GetZone(ctx, created.ID)
		require.NoError(t, err)
		assert.NotNil(t, got)
		assert.Equal(t, created.ID, got.ID)
	})

	t.Run("ListZones", func(t *testing.T) {
		zones, err := repo.ListZones(ctx, true)
		require.NoError(t, err)
		assert.NotEmpty(t, zones)
		for _, z := range zones {
			assert.True(t, z.IsActive)
		}
	})

	t.Run("CreateBatch", func(t *testing.T) {
		b := &delivery.RiderDeliveryBatch{
			AgentID: 1,
			Status:  delivery.BatchStatusCreated,
		}
		created, err := repo.CreateBatch(ctx, b)
		require.NoError(t, err)
		assert.NotZero(t, created.ID)
	})

	t.Run("GetBatchesByAgent", func(t *testing.T) {
		batches, err := repo.GetBatchesByAgent(ctx, 1)
		require.NoError(t, err)
		assert.NotEmpty(t, batches)
	})

	t.Run("CreateLocationUpdate", func(t *testing.T) {
		loc := &delivery.RiderLocationUpdate{
			AgentID:    1,
			Latitude:   12.97,
			Longitude:  77.59,
			RecordedAt: time.Now(),
		}
		err := repo.CreateLocationUpdate(ctx, loc)
		require.NoError(t, err)
	})

	t.Run("GetAgentLocationHistory", func(t *testing.T) {
		history, err := repo.GetAgentLocationHistory(ctx, 1, 10)
		require.NoError(t, err)
		assert.NotEmpty(t, history)
	})

	t.Run("CreateEarnings", func(t *testing.T) {
		e := &delivery.RiderEarnings{
			AgentID: 1,
			OrderID: 1,
			Amount:  100.0,
			Status:  "PENDING",
		}
		err := repo.CreateEarnings(ctx, e)
		require.NoError(t, err)
	})

	t.Run("GetAgentEarnings", func(t *testing.T) {
		earnings, err := repo.GetAgentEarnings(ctx, 1, 10, 0)
		require.NoError(t, err)
		assert.NotEmpty(t, earnings)
	})

	t.Run("CreateCityConfig", func(t *testing.T) {
		c := &delivery.CityConfig{
			CityName: "Bangalore",
			Currency: "INR",
			Timezone: "Asia/Kolkata",
		}
		created, err := repo.CreateCityConfig(ctx, c)
		require.NoError(t, err)
		assert.NotZero(t, created.ID)
		assert.Equal(t, "Bangalore", created.CityName)
	})

	t.Run("ListCityConfigs", func(t *testing.T) {
		cities, err := repo.ListCityConfigs(ctx)
		require.NoError(t, err)
		assert.NotEmpty(t, cities)
	})

	t.Run("CreateAgentShift", func(t *testing.T) {
		s := &delivery.AgentShift{
			AgentID:   1,
			StartTime: time.Now(),
			Status:    "ACTIVE",
		}
		created, err := repo.CreateAgentShift(ctx, s)
		require.NoError(t, err)
		assert.NotZero(t, created.ID)
	})

	t.Run("GetAgentShifts", func(t *testing.T) {
		shifts, err := repo.GetAgentShifts(ctx, 1, 10, 0)
		require.NoError(t, err)
		assert.NotEmpty(t, shifts)
	})

	t.Run("CreateDeliveryProof", func(t *testing.T) {
		p := &delivery.OrderDeliveryProof{
			OrderID:       1,
			AgentID:       1,
			ProofType:     "OTP",
			Status:        "PENDING",
			OTPCodeHash:   "hash123",
			OTPExpiresAt:  func() *time.Time { t := time.Now().Add(time.Hour); return &t }(),
		}
		created, err := repo.CreateDeliveryProof(ctx, p)
		require.NoError(t, err)
		assert.NotZero(t, created.ID)
	})

	t.Run("GetDeliveryProof", func(t *testing.T) {
		proof, err := repo.GetDeliveryProof(ctx, 1)
		require.NoError(t, err)
		assert.NotNil(t, proof)
	})
}
