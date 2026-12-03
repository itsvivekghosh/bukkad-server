package interceptor

import (
	"context"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/bhukkad/platform/auth/jwt"
	"github.com/google/uuid"
)

const (
	AuthorizationHeader = "authorization"
	BearerPrefix        = "Bearer "
)

type AuthInterceptor struct {
	jwksManager *jwt.JWKSManager
	publicPaths map[string]bool
}

func NewAuthInterceptor(jwksManager *jwt.JWKSManager, publicPaths ...string) *AuthInterceptor {
	public := make(map[string]bool)
	for _, p := range publicPaths {
		public[p] = true
	}
	return &AuthInterceptor{
		jwksManager: jwksManager,
		publicPaths: public,
	}
}

func (ai *AuthInterceptor) UnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		// Skip auth for public paths
		if ai.publicPaths[info.FullMethod] {
			return handler(ctx, req)
		}

		claims, err := ai.extractAndValidateToken(ctx)
		if err != nil {
			return nil, err
		}

		// Store claims in context for tenant interceptor
		ctx = context.WithValue(ctx, "auth_claims", claims)

		return handler(ctx, req)
	}
}

func (ai *AuthInterceptor) StreamInterceptor() grpc.StreamServerInterceptor {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		// Skip auth for public paths
		if ai.publicPaths[info.FullMethod] {
			return handler(srv, ss)
		}

		ctx := ss.Context()
		claims, err := ai.extractAndValidateToken(ctx)
		if err != nil {
			return err
		}

		ctx = context.WithValue(ctx, "auth_claims", claims)
		wrapped := &wrappedStream{ServerStream: ss, ctx: ctx}
		return handler(srv, wrapped)
	}
}

func (ai *AuthInterceptor) extractAndValidateToken(ctx context.Context) (*jwt.Claims, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing metadata")
	}

	authHeaders := md.Get(AuthorizationHeader)
	if len(authHeaders) == 0 {
		return nil, status.Error(codes.Unauthenticated, "missing authorization header")
	}

	authHeader := authHeaders[0]
	if !strings.HasPrefix(authHeader, BearerPrefix) {
		return nil, status.Error(codes.Unauthenticated, "invalid authorization format")
	}

	token := strings.TrimPrefix(authHeader, BearerPrefix)
	if token == "" {
		return nil, status.Error(codes.Unauthenticated, "empty token")
	}

	claims, err := ai.jwksManager.ValidateToken(token)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	return claims, nil
}

// ClaimsExtractor for tenant interceptor
type AuthClaims struct {
	UserID      uuid.UUID
	TenantID    uuid.UUID
	Email       string
	Roles       []string
	Permissions []string
}

func (c *AuthClaims) GetTenantID() uuid.UUID      { return c.TenantID }
func (c *AuthClaims) GetUserID() uuid.UUID        { return c.UserID }
func (c *AuthClaims) GetRoles() []string          { return c.Roles }
func (c *AuthClaims) GetPermissions() []string    { return c.Permissions }

func ConvertJWTClaims(claims *jwt.Claims) *AuthClaims {
	tenantID := uuid.Nil
	if claims.TenantID != "" {
		tenantID, _ = uuid.Parse(claims.TenantID)
	}

	userID := uuid.Nil
	if claims.UserID != "" {
		userID, _ = uuid.Parse(claims.UserID)
	}

	return &AuthClaims{
		UserID:      userID,
		TenantID:    tenantID,
		Email:       claims.Email,
		Roles:       claims.Roles,
		Permissions: claims.Permissions,
	}
}