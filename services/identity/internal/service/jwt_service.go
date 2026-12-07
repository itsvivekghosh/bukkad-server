package service

import (
	"context"

	"github.com/bhukkad/identity/internal/model"
	"github.com/bhukkad/identity/internal/repository"
	"github.com/golang-jwt/jwt/v5"
)

type JWTService struct {
	jwtRepo *repository.JWTRepository
}

func NewJWTService(jwtRepo *repository.JWTRepository) *JWTService {
	return &JWTService{jwtRepo: jwtRepo}
}

func (s *JWTService) RefreshJWTKeys(ctx context.Context) error {
	if err := s.jwtRepo.InitRSAKeys(); err != nil {
		return err
	}
	return nil
}

func (s *JWTService) GetJWTKeyStatus(ctx context.Context) (*model.JWTKeyStatus, error) {
	return &model.JWTKeyStatus{
		KID:      s.jwtRepo.GetKeyID(),
		Alg:      "RS256",
		Active:   true,
		Rotation: "manual",
	}, nil
}

func (s *JWTService) GetPublicKey(ctx context.Context) (string, error) {
	return s.jwtRepo.GetPublicKeyPEM()
}

func (s *JWTService) RotateKeys(ctx context.Context) error {
	return s.jwtRepo.RotateKeys(ctx)
}

func (s *JWTService) GetJWKS(ctx context.Context) (map[string]interface{}, error) {
	return s.jwtRepo.GetJWKS(ctx)
}

func (s *JWTService) GenerateToken(ctx context.Context, claims jwt.Claims) (string, error) {
	privateKey := s.jwtRepo.GetPrivateKey()
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = s.jwtRepo.GetKeyID()
	return token.SignedString(privateKey)
}

func (s *JWTService) ValidateToken(ctx context.Context, tokenString string) (*jwt.Token, error) {
	publicKey := s.jwtRepo.GetPublicKey()
	return jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, ErrInvalidToken
		}
		return publicKey, nil
	})
}

var ErrInvalidToken = &model.Error{Code: "INVALID_TOKEN", Message: "invalid token"}