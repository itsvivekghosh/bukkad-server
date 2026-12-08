package interceptor

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const (
	SignatureHeader = "x-signature"
	TimestampHeader = "x-timestamp"
	NonceHeader     = "x-nonce"
	KeyIDHeader     = "x-key-id"
	MaxClockSkew    = 5 * time.Minute
	NonceKeyPrefix  = "nonce:"
)

type Signer struct {
	secrets     map[string][]byte // keyID -> secret
	defaultKeyID string
	redis       *redis.Client
	nonceTTL    time.Duration
}

func NewSigner(secrets map[string]string, defaultKeyID string) *Signer {
	s := make(map[string][]byte)
	for k, v := range secrets {
		s[k] = []byte(v)
	}
	return &Signer{
		secrets:      s,
		defaultKeyID: defaultKeyID,
		nonceTTL:     MaxClockSkew + time.Minute,
	}
}

// NewSignerWithRedis creates a new Signer with Redis for nonce replay protection
func NewSignerWithRedis(secrets map[string]string, defaultKeyID string, redisClient *redis.Client) *Signer {
	s := NewSigner(secrets, defaultKeyID)
	s.redis = redisClient
	return s
}

func (s *Signer) SignRequest(ctx context.Context, method string, req interface{}) (context.Context, error) {
	timestamp := time.Now().Unix()
	nonce := generateNonce()
	keyID := s.defaultKeyID

	// Create canonical string
	canonical := s.canonicalize(method, req, timestamp, nonce)

	// Sign
	mac := hmac.New(sha256.New, s.secrets[keyID])
	mac.Write([]byte(canonical))
	signature := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	// Add headers to metadata
	md := metadata.Pairs(
		SignatureHeader, signature,
		TimestampHeader, fmt.Sprintf("%d", timestamp),
		NonceHeader, nonce,
		KeyIDHeader, keyID,
	)

	return metadata.NewOutgoingContext(ctx, md), nil
}

func (s *Signer) VerifyRequest(ctx context.Context, method string, req interface{}) error {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return status.Error(codes.Unauthenticated, "missing metadata")
	}

	signatures := md.Get(SignatureHeader)
	timestamps := md.Get(TimestampHeader)
	nonces := md.Get(NonceHeader)
	keyIDs := md.Get(KeyIDHeader)

	if len(signatures) == 0 || len(timestamps) == 0 || len(nonces) == 0 {
		return status.Error(codes.Unauthenticated, "missing signature headers")
	}

	signature := signatures[0]
	timestampStr := timestamps[0]
	nonce := nonces[0]
	keyID := s.defaultKeyID
	if len(keyIDs) > 0 {
		keyID = keyIDs[0]
	}

	// Check timestamp
	timestamp, err := parseTimestamp(timestampStr)
	if err != nil {
		return status.Error(codes.Unauthenticated, "invalid timestamp")
	}
	if time.Now().Unix()-timestamp > int64(MaxClockSkew.Seconds()) {
		return status.Error(codes.Unauthenticated, "request timestamp too old")
	}

	// Check nonce replay using Redis
	if !s.checkAndStoreNonce(ctx, nonce) {
		return status.Error(codes.Unauthenticated, "nonce replay detected")
	}

	// Verify signature
	canonical := s.canonicalize(method, req, timestamp, nonce)
	secret, ok := s.secrets[keyID]
	if !ok {
		return status.Error(codes.Unauthenticated, "unknown key ID")
	}

	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(canonical))
	expectedSig := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	if !hmac.Equal([]byte(signature), []byte(expectedSig)) {
		return status.Error(codes.Unauthenticated, "invalid signature")
	}

	return nil
}

func (s *Signer) canonicalize(method string, req interface{}, timestamp int64, nonce string) string {
	var parts []string
	parts = append(parts, method)

	// For gRPC, we use the method name as path
	parts = append(parts, method)

	// If req is a proto message, we could serialize it
	// For now, we'll use a simple approach
	if req != nil {
		// In production, use deterministic serialization (e.g., proto.Marshal)
		parts = append(parts, fmt.Sprintf("%v", req))
	} else {
		parts = append(parts, "")
	}

	parts = append(parts, fmt.Sprintf("%d", timestamp))
	parts = append(parts, nonce)

	return strings.Join(parts, "\n")
}

func generateNonce() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		// Fallback to time-based nonce
		return fmt.Sprintf("%d-%d", time.Now().UnixNano(), time.Now().UnixNano()%1000000)
	}
	return base64.URLEncoding.EncodeToString(b)
}

func parseTimestamp(s string) (int64, error) {
	var ts int64
	_, err := fmt.Sscanf(s, "%d", &ts)
	return ts, err
}

func (s *Signer) checkAndStoreNonce(ctx context.Context, nonce string) bool {
	if s.redis == nil {
		// No Redis configured - skip nonce check (not production safe)
		return true
	}

	key := NonceKeyPrefix + nonce
	// Use SET NX with TTL for atomic nonce check-and-store
	set, err := s.redis.SetNX(ctx, key, "1", s.nonceTTL).Result()
	if err != nil {
		// On Redis error, allow request but log error
		// In production, you might want to fail closed
		return true
	}
	return set
}

// Client interceptor for signing requests
func SigningClientInterceptor(signer *Signer) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		newCtx, err := signer.SignRequest(ctx, method, req)
		if err != nil {
			return err
		}
		return invoker(newCtx, method, req, reply, cc, opts...)
	}
}

// Server interceptor for verifying signatures
func SigningServerInterceptor(signer *Signer) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		if err := signer.VerifyRequest(ctx, info.FullMethod, req); err != nil {
			return nil, err
		}
		return handler(ctx, req)
	}
}