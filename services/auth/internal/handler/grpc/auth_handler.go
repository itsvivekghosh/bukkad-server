package grpc

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/bhukkad/api/gen/go/auth/v1"
	"github.com/bhukkad/auth/internal/domain/service"
	"github.com/google/uuid"
)

type AuthServer struct {
	authv1.UnimplementedAuthServiceServer
	authService service.AuthService
}

func NewAuthServer(authService service.AuthService) *AuthServer {
	return &AuthServer{authService: authService}
}

func (s *AuthServer) Register(ctx context.Context, req *authv1.RegisterRequest) (*authv1.AuthResponse, error) {
	resp, err := s.authService.Register(ctx, &service.RegisterRequest{
		Email:      req.Email,
		Password:   req.Password,
		FirstName:  req.FirstName,
		LastName:  req.LastName,
		Phone:     req.Phone,
		TenantName: req.TenantName,
		TenantSlug: req.TenantSlug,
	})
	if err != nil {
		return nil, s.handleError(err)
	}

	return &authv1.AuthResponse{
		User:         toProtoUser(resp.User),
		Tenant:       toProtoTenant(resp.Tenant),
		AccessToken:  resp.AccessToken,
		RefreshToken: resp.RefreshToken,
		ExpiresIn:    resp.ExpiresIn,
	}, nil
}

func (s *AuthServer) Login(ctx context.Context, req *authv1.LoginRequest) (*authv1.AuthResponse, error) {
	resp, err := s.authService.Login(ctx, &service.LoginRequest{
		Email:    req.Email,
		Password: req.Password,
		MFACode:  req.MfaCode,
	})
	if err != nil {
		return nil, s.handleError(err)
	}

	return &authv1.AuthResponse{
		User:         toProtoUser(resp.User),
		Tenant:       toProtoTenant(resp.Tenant),
		AccessToken:  resp.AccessToken,
		RefreshToken: resp.RefreshToken,
		ExpiresIn:    resp.ExpiresIn,
	}, nil
}

func (s *AuthServer) RefreshToken(ctx context.Context, req *authv1.RefreshTokenRequest) (*authv1.TokenPair, error) {
	resp, err := s.authService.RefreshToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, s.handleError(err)
	}

	return &authv1.TokenPair{
		AccessToken:  resp.AccessToken,
		RefreshToken: resp.RefreshToken,
		ExpiresIn:    resp.ExpiresIn,
	}, nil
}

func (s *AuthServer) Logout(ctx context.Context, req *authv1.LogoutRequest) (*emptypb.Empty, error) {
	err := s.authService.Logout(ctx, req.AccessToken)
	if err != nil {
		return nil, s.handleError(err)
	}
	return &emptypb.Empty{}, nil
}

func (s *AuthServer) RevokeAllSessions(ctx context.Context, req *authv1.RevokeAllSessionsRequest) (*emptypb.Empty, error) {
	err := s.authService.RevokeAllSessions(ctx, req.UserId)
	if err != nil {
		return nil, s.handleError(err)
	}
	return &emptypb.Empty{}, nil
}

func (s *AuthServer) VerifyEmail(ctx context.Context, req *authv1.VerifyEmailRequest) (*emptypb.Empty, error) {
	err := s.authService.VerifyEmail(ctx, req.Token)
	if err != nil {
		return nil, s.handleError(err)
	}
	return &emptypb.Empty{}, nil
}

func (s *AuthServer) ResendVerification(ctx context.Context, req *authv1.ResendVerificationRequest) (*emptypb.Empty, error) {
	err := s.authService.ResendVerification(ctx, req.Email)
	if err != nil {
		return nil, s.handleError(err)
	}
	return &emptypb.Empty{}, nil
}

func (s *AuthServer) RequestPasswordReset(ctx context.Context, req *authv1.RequestPasswordResetRequest) (*emptypb.Empty, error) {
	err := s.authService.RequestPasswordReset(ctx, req.Email)
	if err != nil {
		return nil, s.handleError(err)
	}
	return &emptypb.Empty{}, nil
}

func (s *AuthServer) ResetPassword(ctx context.Context, req *authv1.ResetPasswordRequest) (*emptypb.Empty, error) {
	err := s.authService.ResetPassword(ctx, req.Token, req.NewPassword)
	if err != nil {
		return nil, s.handleError(err)
	}
	return &emptypb.Empty{}, nil
}

func (s *AuthServer) EnableMFA(ctx context.Context, req *authv1.EnableMFARequest) (*authv1.MFASetup, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user ID")
	}
	resp, err := s.authService.EnableMFA(ctx, userID)
	if err != nil {
		return nil, s.handleError(err)
	}
	return &authv1.MFASetup{
		Secret:      resp.Secret,
		QrCode:      resp.QRCode,
		BackupCodes: resp.BackupCodes,
	}, nil
}

func (s *AuthServer) VerifyMFA(ctx context.Context, req *authv1.VerifyMFARequest) (*emptypb.Empty, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user ID")
	}
	err = s.authService.VerifyMFA(ctx, userID, req.Code)
	if err != nil {
		return nil, s.handleError(err)
	}
	return &emptypb.Empty{}, nil
}

func (s *AuthServer) DisableMFA(ctx context.Context, req *authv1.DisableMFARequest) (*emptypb.Empty, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user ID")
	}
	err = s.authService.DisableMFA(ctx, userID, req.Password)
	if err != nil {
		return nil, s.handleError(err)
	}
	return &emptypb.Empty{}, nil
}

func (s *AuthServer) ListSessions(ctx context.Context, req *authv1.ListSessionsRequest) (*authv1.ListSessionsResponse, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user ID")
	}
	limit := int(req.Limit)
	if limit == 0 {
		limit = 20
	}
	offset := int(req.Offset)
	sessions, err := s.authService.ListSessions(ctx, userID, limit, offset)
	if err != nil {
		return nil, s.handleError(err)
	}
	pbSessions := make([]*authv1.Session, len(sessions))
	for i, session := range sessions {
		pbSessions[i] = &authv1.Session{
			Id:        session.ID.String(),
			UserId:     session.UserID.String(),
			TenantId:   session.TenantID.String(),
			ExpiresAt:  timestamppb.New(session.ExpiresAt),
			UserAgent:  session.UserAgent,
			IpAddress:  session.IPAddress,
			CreatedAt:  timestamppb.New(session.CreatedAt),
		}
	}
	return &authv1.ListSessionsResponse{Sessions: pbSessions, Total: int64(len(pbSessions))}, nil
}

func (s *AuthServer) RevokeSession(ctx context.Context, req *authv1.RevokeSessionRequest) (*emptypb.Empty, error) {
	err := s.authService.RevokeSession(ctx, req.SessionId)
	if err != nil {
		return nil, s.handleError(err)
	}
	return &emptypb.Empty{}, nil
}

func (s *AuthServer) ValidateToken(ctx context.Context, req *authv1.ValidateTokenRequest) (*authv1.ValidateTokenResponse, error) {
	claims, err := s.authService.ValidateToken(ctx, req.AccessToken)
	if err != nil {
		return nil, s.handleError(err)
	}
	return &authv1.ValidateTokenResponse{
		Valid: true,
		User:  toProtoUser(&service.UserDTO{
			ID:          claims.UserID,
			Email:       claims.Email,
			Roles:       claims.Roles,
			Permissions: claims.Permissions,
		}),
		Tenant: toProtoTenant(&service.TenantDTO{
			ID:          claims.TenantID,
			Name:        "",
			Slug:        "",
			Domain:      nil,
			LogoURL:     nil,
			Status:      "",
			Settings:    nil,
			FeatureFlags: nil,
		}),
	}, nil
}

func (s *AuthServer) IntrospectToken(ctx context.Context, req *authv1.IntrospectTokenRequest) (*authv1.IntrospectTokenResponse, error) {
	return &authv1.IntrospectTokenResponse{
		Active:    true,
		Scope:     "",
		ClientId:  "",
		Username:  "",
		Exp:       int64(0),
		Iat:       int64(0),
		Sub:       int64(0),
		TenantId:  "",
		Roles:     []string{},
	}, nil
}

func (s *AuthServer) handleError(err error) error {
	switch err {
	case service.ErrUserAlreadyExists:
		return status.Error(codes.AlreadyExists, err.Error())
	case service.ErrInvalidCredentials:
		return status.Error(codes.Unauthenticated, err.Error())
	case service.ErrUserNotFound:
		return status.Error(codes.NotFound, err.Error())
	case service.ErrAccountDisabled:
		return status.Error(codes.PermissionDenied, err.Error())
	case service.ErrMFARequired:
		return status.Error(codes.Unauthenticated, err.Error())
	case service.ErrInvalidMFACode:
		return status.Error(codes.Unauthenticated, err.Error())
	case service.ErrTokenExpired:
		return status.Error(codes.Unauthenticated, err.Error())
	case service.ErrInvalidToken:
		return status.Error(codes.Unauthenticated, err.Error())
	case service.ErrMFAAlreadyEnabled:
		return status.Error(codes.AlreadyExists, err.Error())
	case service.ErrMFANotEnabled:
		return status.Error(codes.NotFound, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}

func toProtoUser(user *service.UserDTO) *authv1.User {
	if user == nil {
		return nil
	}
	var phone, avatarUrl string
	if user.Phone != nil {
		phone = *user.Phone
	}
	if user.AvatarURL != nil {
		avatarUrl = *user.AvatarURL
	}
	return &authv1.User{
		Id:        user.ID,
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Phone:     phone,
		AvatarUrl: avatarUrl,
		IsActive:  user.IsActive,
		IsVerified: user.IsVerified,
		MfaEnabled: user.MFAEnabled,
		Roles:     user.Roles,
		Permissions: user.Permissions,
	}
}

func toProtoTenant(tenant *service.TenantDTO) *authv1.Tenant {
	if tenant == nil {
		return nil
	}
	var domain, logoUrl string
	if tenant.Domain != nil {
		domain = *tenant.Domain
	}
	if tenant.LogoURL != nil {
		logoUrl = *tenant.LogoURL
	}
	return &authv1.Tenant{
		Id:          tenant.ID,
		Name:        tenant.Name,
		Slug:        tenant.Slug,
		Domain:      domain,
		LogoUrl:     logoUrl,
		Status:      tenant.Status,
		Settings:    tenant.Settings,
		FeatureFlags: tenant.FeatureFlags,
	}
}