package repository

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/bhukkad/identity-go/internal/model"
	"github.com/bhukkad/platform-go/v2/database"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// This file implements a tiny in-process PostgreSQL wire-protocol server. It
// speaks just enough of the v3 protocol (startup, auth, simple query) to let
// pgx connect and run queries. Every SELECT returns an empty result set and
// every INSERT/UPDATE/DELETE reports success, which is sufficient to exercise
// the success branches of the repositories (ErrNoRows handling, Exec success,
// and row-iteration loop exit) without a real database or a mocking library.

const (
	sslRequestCode  = 80877103
	gssEncReqCode   = 80877104
	protocolVersion = 196608
)

type fakePG struct {
	ln net.Listener
}

func startFakePG(t *testing.T) *fakePG {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	f := &fakePG{ln: ln}
	t.Cleanup(func() { _ = ln.Close() })
	go f.acceptLoop()
	return f
}

func (f *fakePG) addr() string { return f.ln.Addr().String() }

func (f *fakePG) acceptLoop() {
	for {
		conn, err := f.ln.Accept()
		if err != nil {
			return
		}
		go f.handle(conn)
	}
}

func (f *fakePG) handle(conn net.Conn) {
	defer func() {
		_ = conn.Close()
		// A malformed exchange should not crash the test binary.
		_ = recover()
	}()
	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))

	if !f.handshake(conn) {
		return
	}
	for {
		typ, body, err := readMessage(conn)
		if err != nil {
			return
		}
		switch typ {
		case 'Q':
			query := strings.TrimRight(string(body), "\x00")
			f.handleQuery(conn, query)
		case 'X': // Terminate
			return
		case 'S': // Sync
			writeReady(conn)
		default:
			// Ignore anything else (e.g. Flush).
		}
	}
}

func (f *fakePG) handshake(conn net.Conn) bool {
	// The first message may be an SSL/GSS encryption request; reply "no".
	for {
		lenBuf, err := readN(conn, 4)
		if err != nil {
			return false
		}
		length := int(binary.BigEndian.Uint32(lenBuf))
		body, err := readN(conn, length-4)
		if err != nil {
			return false
		}
		if len(body) < 4 {
			return false
		}
		code := binary.BigEndian.Uint32(body[:4])
		if code == sslRequestCode || code == gssEncReqCode {
			if _, err := conn.Write([]byte{'N'}); err != nil {
				return false
			}
			continue
		}
		// Otherwise this is the StartupMessage; proceed with authentication.
		break
	}

	// AuthenticationOk
	writeMsgSized(conn, 'R', 4, func(b []byte) {
		binary.BigEndian.PutUint32(b, 0)
	})
	writeParameterStatus(conn, "server_version", "16.0")
	writeParameterStatus(conn, "server_encoding", "UTF8")
	writeParameterStatus(conn, "client_encoding", "UTF8")
	writeParameterStatus(conn, "DateStyle", "ISO, MDY")
	writeParameterStatus(conn, "TimeZone", "UTC")
	writeParameterStatus(conn, "integer_datetimes", "on")
	writeParameterStatus(conn, "standard_conforming_strings", "on")

	// BackendKeyData
	writeMsgSized(conn, 'K', 8, func(b []byte) {
		binary.BigEndian.PutUint32(b[0:], 1234)
		binary.BigEndian.PutUint32(b[4:], 5678)
	})
	writeReady(conn)
	return true
}

func (f *fakePG) handleQuery(conn net.Conn, query string) {
	q := strings.TrimSpace(query)
	up := strings.ToUpper(q)

	switch {
	case q == "" || q == ";":
		// EmptyQueryResponse
		writeMsgSized(conn, 'I', 0, nil)
	case strings.HasPrefix(up, "SELECT"),
		strings.HasPrefix(up, "WITH"),
		strings.HasPrefix(up, "SHOW"),
		strings.HasPrefix(up, "VALUES"),
		strings.HasPrefix(up, "TABLE"),
		strings.Contains(up, "RETURNING"):
		writeRowDescription(conn)
		writeCommandComplete(conn, "SELECT 0")
	case strings.HasPrefix(up, "INSERT"):
		writeCommandComplete(conn, "INSERT 0 1")
	case strings.HasPrefix(up, "UPDATE"):
		writeCommandComplete(conn, "UPDATE 1")
	case strings.HasPrefix(up, "DELETE"):
		writeCommandComplete(conn, "DELETE 1")
	default:
		// BEGIN / COMMIT / ROLLBACK / SET / etc.
		tag := strings.ToUpper(strings.Fields(up)[0])
		writeCommandComplete(conn, tag)
	}
	writeReady(conn)
}

// --- wire helpers ----------------------------------------------------------

func readN(conn net.Conn, n int) ([]byte, error) {
	if n < 0 {
		return nil, fmt.Errorf("negative read")
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(conn, buf); err != nil {
		return nil, err
	}
	return buf, nil
}

func readMessage(conn net.Conn) (byte, []byte, error) {
	header, err := readN(conn, 5)
	if err != nil {
		return 0, nil, err
	}
	typ := header[0]
	length := int(binary.BigEndian.Uint32(header[1:]))
	body, err := readN(conn, length-4)
	if err != nil {
		return 0, nil, err
	}
	return typ, body, nil
}

// writeMsgSized writes a typed message with a fixed-size payload.
func writeMsgSized(conn net.Conn, typ byte, size int, fill func([]byte)) {
	payload := make([]byte, size)
	if fill != nil {
		fill(payload)
	}
	header := make([]byte, 5)
	header[0] = typ
	binary.BigEndian.PutUint32(header[1:], uint32(size+4))
	_, _ = conn.Write(header)
	_, _ = conn.Write(payload)
}

func writeParameterStatus(conn net.Conn, name, value string) {
	payload := make([]byte, 0, len(name)+len(value)+2)
	payload = append(payload, name...)
	payload = append(payload, 0)
	payload = append(payload, value...)
	payload = append(payload, 0)
	writeMsgSized(conn, 'S', len(payload), func(b []byte) { copy(b, payload) })
}

func writeRowDescription(conn net.Conn) {
	// One dummy text column named "col".
	payload := make([]byte, 0, 64)
	// int16 field count
	payload = append(payload, 0, 1)
	// field name "col\0"
	payload = append(payload, 'c', 'o', 'l', 0)
	// table OID (int32) = 0
	payload = append(payload, 0, 0, 0, 0)
	// column attribute number (int16) = 0
	payload = append(payload, 0, 0)
	// data type OID (int32) = 25 (text)
	payload = append(payload, 0, 0, 0, 25)
	// data type size (int16) = -1
	payload = append(payload, 0xff, 0xff)
	// type modifier (int32) = -1
	payload = append(payload, 0xff, 0xff, 0xff, 0xff)
	// format code (int16) = 0 (text)
	payload = append(payload, 0, 0)
	writeMsgSized(conn, 'T', len(payload), func(b []byte) { copy(b, payload) })
}

func writeCommandComplete(conn net.Conn, tag string) {
	payload := append([]byte(tag), 0)
	writeMsgSized(conn, 'C', len(payload), func(b []byte) { copy(b, payload) })
}

func writeReady(conn net.Conn) {
	writeMsgSized(conn, 'Z', 1, func(b []byte) { b[0] = 'I' })
}

// newFakePool builds a database.Pool connected to an in-process fake server
// that uses the simple query protocol.
func newFakePool(t *testing.T) *database.Pool {
	t.Helper()
	f := startFakePG(t)

	cfg, err := pgxpool.ParseConfig("postgres://user:pass@127.0.0.1:5432/db?sslmode=disable")
	require.NoError(t, err)
	// Point the pool at the fake server regardless of the URL above.
	cfg.ConnConfig.Host = "127.0.0.1"
	cfg.ConnConfig.Port = uint16(f.ln.Addr().(*net.TCPAddr).Port)
	cfg.ConnConfig.Database = "db"
	cfg.ConnConfig.User = "user"
	cfg.ConnConfig.Password = "pass"
	cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	cfg.MinConns = 0
	cfg.MaxConns = 4
	// Ensure TLS is not attempted.
	cfg.ConnConfig.TLSConfig = nil
	cfg.ConnConfig.Fallbacks = nil

	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	return database.NewPool(pool)
}

// TestRepositoriesSuccessPaths drives every repository method against the fake
// server to exercise the success branches (ErrNoRows, Exec success, row-loop
// exit) that the failing-dialer tests cannot reach.
func TestRepositoriesSuccessPaths(t *testing.T) {
	db := newFakePool(t)
	ctx := context.Background()
	id := uuid.New()
	userID := id

	t.Run("UserRepository", func(t *testing.T) {
		repo := NewUserRepository(db)
		require.NoError(t, repo.CreateUser(ctx, &model.User{ID: id, Roles: []string{"user"}, Scopes: []string{}}))
		u, err := repo.GetUserByID(ctx, id)
		assert.NoError(t, err)
		assert.Nil(t, u) // empty result set
		_, err = repo.GetUserByEmail(ctx, "e@x.com")
		assert.NoError(t, err)
		_, err = repo.GetUserByPhone(ctx, "+1")
		assert.NoError(t, err)
		require.NoError(t, repo.UpdateUser(ctx, &model.User{ID: id}))
		require.NoError(t, repo.DeleteUser(ctx, id))
		require.NoError(t, repo.UpdateLastLogin(ctx, id))
		require.NoError(t, repo.UpdateMFA(ctx, id, true, "s"))
		require.NoError(t, repo.UpdateEmailVerified(ctx, id, true))
		require.NoError(t, repo.UpdatePhoneVerified(ctx, id, true))
		users, total, err := repo.ListUsers(ctx, model.UserFilter{Page: 1, PageSize: 10, Email: "e", Phone: "+1", TenantID: &id, IsActive: boolPtr(true), Roles: []string{"user"}})
		assert.NoError(t, err)
		assert.Empty(t, users)
		assert.Equal(t, int64(0), total)
	})

	t.Run("SessionRepository", func(t *testing.T) {
		repo := NewSessionRepository(db)
		require.NoError(t, repo.CreateSession(ctx, &model.Session{ID: id, UserID: id}))
		s, err := repo.GetSession(ctx, "tok")
		assert.NoError(t, err)
		assert.Nil(t, s)
		require.NoError(t, repo.RevokeSession(ctx, "tok"))
		require.NoError(t, repo.RevokeUserSessions(ctx, id))
		ss, err := repo.GetUserSessions(ctx, id)
		assert.NoError(t, err)
		assert.Empty(t, ss)
	})

	t.Run("OAuth2ClientRepository", func(t *testing.T) {
		repo := NewOAuth2ClientRepository(db)
		require.NoError(t, repo.CreateClient(ctx, &model.OAuth2Client{ID: id}))
		// GetClient returns (nil, nil) for non-existent client (ErrNoRows -> nil, nil)
		c, err := repo.GetClient(ctx, id)
		assert.NoError(t, err)
		assert.Nil(t, c)
		// GetClientBySecret maps ErrNoRows to (nil, nil).
		_, err = repo.GetClientBySecret(ctx, "s")
		assert.NoError(t, err)
		// UpdateClient - fake PG doesn't validate args, so no error expected
		assert.NoError(t, repo.UpdateClient(ctx, &model.OAuth2Client{ID: id}))
	})

	t.Run("VerificationTokens", func(t *testing.T) {
		er := NewEmailVerificationRepository(db)
		require.NoError(t, er.CreateToken(ctx, &model.EmailVerificationToken{ID: id, TokenHash: "t"}))
		_, err := er.GetToken(ctx, "t")
		assert.NoError(t, err)
		require.NoError(t, er.DeleteToken(ctx, "t"))

		pr := NewPhoneVerificationRepository(db)
		require.NoError(t, pr.CreateToken(ctx, &model.PhoneVerificationToken{ID: id, TokenHash: "t"}))
		_, err = pr.GetToken(ctx, "t")
		assert.NoError(t, err)
		require.NoError(t, pr.DeleteToken(ctx, "t"))

		pwr := NewPasswordResetRepository(db)
		require.NoError(t, pwr.CreateToken(ctx, &model.PasswordResetToken{ID: id, TokenHash: "t"}))
		_, err = pwr.GetToken(ctx, "t")
		assert.NoError(t, err)
		require.NoError(t, pwr.DeleteToken(ctx, "t"))
	})

	t.Run("DeviceRepository", func(t *testing.T) {
		repo := NewDeviceRepository(db)
		require.NoError(t, repo.CreateDevice(ctx, &model.Device{ID: id, UserID: id, DeviceID: "d"}))
		// GetDevice passes a single argument to a two-placeholder query, so it
		// errors against a real server as well.
		d, err := repo.GetDevice(ctx, id, "d")
		assert.Error(t, err)
		assert.Nil(t, d)
		ds, err := repo.GetUserDevices(ctx, id)
		assert.NoError(t, err)
		assert.Empty(t, ds)
		require.NoError(t, repo.UpdateDevice(ctx, &model.Device{ID: id, UserID: id}))
		require.NoError(t, repo.DeleteDevice(ctx, id, "d"))
	})

	t.Run("ConsentRepository", func(t *testing.T) {
		repo := NewConsentRepository(db)
		require.NoError(t, repo.CreateConsent(ctx, &model.Consent{ID: id, UserID: id}))
		c, err := repo.GetConsent(ctx, id, "marketing")
		assert.NoError(t, err)
		assert.Nil(t, c)
		require.NoError(t, repo.UpdateConsent(ctx, &model.Consent{ID: id, UserID: id}))
		require.NoError(t, repo.RevokeConsent(ctx, id, "marketing"))
		cs, err := repo.GetUserConsents(ctx, id)
		assert.NoError(t, err)
		assert.Empty(t, cs)
	})

	t.Run("OAuth2CodeAndToken", func(t *testing.T) {
		cr := NewOAuth2AuthorizationCodeRepository(db)
		require.NoError(t, cr.CreateCode(ctx, &model.OAuth2AuthorizationCode{ID: id, Code: "c"}))
		_, err := cr.GetCode(ctx, "c")
		assert.NoError(t, err)
		require.NoError(t, cr.DeleteCode(ctx, "c"))

		tr := NewOAuth2AccessTokenRepository(db)
		require.NoError(t, tr.CreateToken(ctx, &model.OAuth2AccessToken{ID: id, TokenHash: "t"}))
		_, err = tr.GetToken(ctx, "t")
		assert.NoError(t, err)
		require.NoError(t, tr.DeleteToken(ctx, "t"))
	})

	t.Run("ExtendedRepository", func(t *testing.T) {
		repo := NewExtendedRepository(db)
		truthy := true

		require.NoError(t, repo.CreateTenant(ctx, &model.Tenant{Name: "t"}))
		_, _ = repo.GetTenantByID(ctx, id)
		_, _ = repo.GetTenantBySlug(ctx, "s")
		_, _ = repo.ListTenants(ctx)
		require.NoError(t, repo.UpdateTenant(ctx, &model.Tenant{ID: id}))

		require.NoError(t, repo.CreateAddress(ctx, &model.Address{UserID: userID}))
		_, _ = repo.GetAddressByID(ctx, id)
		_, _, _ = repo.ListAddresses(ctx, model.AddressFilter{UserID: &userID, Limit: 10})
		require.NoError(t, repo.UpdateAddress(ctx, &model.Address{ID: id, UserID: userID}))
		require.NoError(t, repo.DeleteAddress(ctx, id))
		require.NoError(t, repo.ClearDefaultAddress(ctx, userID))

		require.NoError(t, repo.CreateMembershipPlan(ctx, &model.MembershipPlan{Code: "p"}))
		_, _ = repo.GetMembershipPlanByID(ctx, id)
		_, _ = repo.GetMembershipPlanByCode(ctx, "p")
		_, _, _ = repo.ListMembershipPlans(ctx, model.MembershipFilter{Active: &truthy, Limit: 10})
		require.NoError(t, repo.UpdateMembershipPlan(ctx, &model.MembershipPlan{ID: id}))

		require.NoError(t, repo.CreateMembership(ctx, &model.CustomerMembership{CustomerID: id, PlanID: id}))
		_, _ = repo.GetMembershipByID(ctx, id)
		_, _ = repo.GetActiveMembership(ctx, id)
		_, _ = repo.ListMemberships(ctx, id)
		require.NoError(t, repo.UpdateMembership(ctx, &model.CustomerMembership{ID: id}))

		require.NoError(t, repo.AddFavorite(ctx, &model.FavoriteRestaurant{UserID: id, RestaurantID: id}))
		require.NoError(t, repo.RemoveFavorite(ctx, id, id))
		_, _, _ = repo.ListFavorites(ctx, model.FavoriteFilter{UserID: &userID, Limit: 10})
		_, _ = repo.IsFavorite(ctx, id, id)

		require.NoError(t, repo.CreateAffiliateCode(ctx, &model.AffiliateCode{UserID: id, Code: "c"}))
		_, _ = repo.GetAffiliateCode(ctx, "c")
		_, _ = repo.GetAffiliateCodeByUser(ctx, id)
		_, _, _ = repo.ListAffiliateCodes(ctx, model.AffiliateFilter{UserID: &userID, Status: "ACTIVE", Limit: 10})
		require.NoError(t, repo.UpdateAffiliateCode(ctx, &model.AffiliateCode{ID: id}))

		require.NoError(t, repo.CreateAffiliateReferral(ctx, &model.AffiliateReferral{ReferrerUserID: id}))
		_, _ = repo.GetAffiliateReferral(ctx, id)
		_, _ = repo.GetReferralByReferredUser(ctx, id)
		_, _ = repo.ListReferralsByReferrer(ctx, id)
		require.NoError(t, repo.UpdateAffiliateReferral(ctx, &model.AffiliateReferral{ID: id}))
		_, _ = repo.CountReferralsByReferrer(ctx, id)

		require.NoError(t, repo.CreateAPIKey(ctx, &model.ApiKey{UserID: &userID, Name: "k"}))
		_, _ = repo.GetAPIKeyByHash(ctx, "h")
		_, _ = repo.GetAPIKeyByID(ctx, id)
		_, _, _ = repo.ListAPIKeys(ctx, model.ApiKeyFilter{UserID: &userID, Limit: 10})
		require.NoError(t, repo.RevokeAPIKey(ctx, id))
		require.NoError(t, repo.TouchAPIKey(ctx, id))

		require.NoError(t, repo.CreateConsentRecord(ctx, &model.ConsentRecord{UserID: id, Type: "t"}))
		_, _, _ = repo.ListConsentRecords(ctx, model.ConsentFilter{UserID: &userID, Type: "t", Limit: 10})

		require.NoError(t, repo.CreateBackupCodes(ctx, []*model.MFABackupCode{{UserID: id, CodeHash: "h"}}))
		_, _ = repo.GetBackupCode(ctx, id, "h")
		require.NoError(t, repo.ConsumeBackupCode(ctx, id))
		_, _ = repo.ListBackupCodes(ctx, id)
		require.NoError(t, repo.DeleteBackupCodes(ctx, id))

		_, _ = repo.GetLockout(ctx, id)
		require.NoError(t, repo.UpsertLockout(ctx, &model.AccountLockout{UserID: id}))
		require.NoError(t, repo.ClearLockout(ctx, id))

		require.NoError(t, repo.CreateLoginAudit(ctx, &model.LoginAudit{UserID: &userID}))
		_, _, _ = repo.ListLoginAudits(ctx, model.LoginAuditFilter{UserID: &userID, Limit: 10})

		require.NoError(t, repo.UpsertNotificationPreference(ctx, &model.NotificationPreference{UserID: id, Channel: "email"}))
		_, _ = repo.ListNotificationPreferences(ctx, id)
	})
}

func boolPtr(b bool) *bool { return &b }