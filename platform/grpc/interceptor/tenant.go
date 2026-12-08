package interceptor

import (
	"context"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/google/uuid"
	"github.com/bhukkad/platform/database/gormx/plugin"
)

const (
	TenantHeader     = "x-tenant-id"
	PlatformAdminHeader = "x-platform-admin"
	TenantContextKey = "tenant_context"
)

type TenantContext struct {
	TenantID       uuid.UUID
	IsPlatformAdmin bool
	UserID         uuid.UUID
	Roles          []string
	Permissions    []string
}

func TenantUnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		tc, err := extractTenantContext(ctx)
		if err != nil {
			return nil, err
		}

		// Propagate to GORM plugin context
		ctx = plugin.WithTenantID(ctx, tc.TenantID)
		if tc.IsPlatformAdmin {
			ctx = plugin.WithPlatformAdmin(ctx)
		}

		// Store full context for business logic
		ctx = context.WithValue(ctx, TenantContextKey, tc)

		return handler(ctx, req)
	}
}

func TenantStreamInterceptor() grpc.StreamServerInterceptor {
	return func(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		ctx := ss.Context()
		tc, err := extractTenantContext(ctx)
		if err != nil {
			return err
		}

		ctx = plugin.WithTenantID(ctx, tc.TenantID)
		if tc.IsPlatformAdmin {
			ctx = plugin.WithPlatformAdmin(ctx)
		}
		ctx = context.WithValue(ctx, TenantContextKey, tc)

		wrapped := &wrappedStream{ServerStream: ss, ctx: ctx}
		return handler(srv, wrapped)
	}
}

func extractTenantContext(ctx context.Context) (*TenantContext, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing metadata")
	}

	tc := &TenantContext{}

	// Extract tenant ID
	tenantIDs := md.Get(TenantHeader)
	if len(tenantIDs) == 0 {
		// Try from JWT claims (set by auth interceptor)
		if claims := getClaimsFromContext(ctx); claims != nil {
			if claims.GetTenantID() != "" {
				tid, err := uuid.Parse(claims.GetTenantID())
				if err == nil {
					tc.TenantID = tid
				}
				if claims.GetUserID() != "" {
					uid, err := uuid.Parse(claims.GetUserID())
					if err == nil {
						tc.UserID = uid
					}
				}
				tc.Roles = claims.GetRoles()
				tc.Permissions = claims.GetPermissions()
			}
		}
	} else {
		tid, err := uuid.Parse(tenantIDs[0])
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "invalid tenant ID")
		}
		tc.TenantID = tid
	}

	// Check platform admin
	if admins := md.Get(PlatformAdminHeader); len(admins) > 0 && strings.ToLower(admins[0]) == "true" {
		tc.IsPlatformAdmin = true
	}

	if tc.TenantID == uuid.Nil && !tc.IsPlatformAdmin {
		return nil, status.Error(codes.Unauthenticated, "tenant context required")
	}

	return tc, nil
}

func GetTenantContext(ctx context.Context) (*TenantContext, bool) {
	tc, ok := ctx.Value(TenantContextKey).(*TenantContext)
	return tc, ok
}

// Client-side interceptor for outgoing calls
func TenantClientInterceptor() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		tc, ok := GetTenantContext(ctx)
		if !ok {
			return invoker(ctx, method, req, reply, cc, opts...)
		}

		md := metadata.Pairs()
		if tc.TenantID != uuid.Nil {
			md.Append(TenantHeader, tc.TenantID.String())
		}
		if tc.IsPlatformAdmin {
			md.Append(PlatformAdminHeader, "true")
		}

		ctx = metadata.NewOutgoingContext(ctx, md)
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

func TenantStreamClientInterceptor() grpc.StreamClientInterceptor {
	return func(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, streamer grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
		tc, ok := GetTenantContext(ctx)
		if !ok {
			return streamer(ctx, desc, cc, method, opts...)
		}

		md := metadata.Pairs()
		if tc.TenantID != uuid.Nil {
			md.Append(TenantHeader, tc.TenantID.String())
		}
		if tc.IsPlatformAdmin {
			md.Append(PlatformAdminHeader, "true")
		}

		ctx = metadata.NewOutgoingContext(ctx, md)
		return streamer(ctx, desc, cc, method, opts...)
	}
}

type wrappedStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (w *wrappedStream) Context() context.Context {
	return w.ctx
}

// JWT Claims interface for extraction
type JWTClaims interface {
	GetTenantID() string
	GetUserID() string
	GetRoles() []string
	GetPermissions() []string
}

var claimsFromContextFunc func(context.Context) JWTClaims

func SetClaimsExtractor(f func(context.Context) JWTClaims) {
	claimsFromContextFunc = f
}
func getClaimsFromContext(ctx context.Context) JWTClaims {
	if claimsFromContextFunc != nil {
		return claimsFromContextFunc(ctx)
	}
	return nil
}
