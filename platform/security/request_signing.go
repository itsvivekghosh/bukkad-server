package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
)

// KeyVersion represents a single HMAC key version with metadata.
type KeyVersion struct {
	// ID is the key identifier (e.g., "v1", "v2"). Included in signature header.
	ID string
	// Secret is the HMAC secret for this key version.
	Secret string
	// CreatedAt is when this key version was created.
	CreatedAt time.Time
	// ExpiresAt is when this key version expires (zero = no expiry).
	ExpiresAt time.Time
	// Active indicates if this key version can be used for signing new requests.
	Active bool
}

// SigningConfig configures HMAC request signing for service-to-service calls.
type SigningConfig struct {
	// Secret is the shared HMAC secret used to sign requests (backward compatibility).
	// Deprecated: Use KeyVersions instead.
	Secret string
	// KeyVersions maps key ID to KeyVersion for rotation support.
	KeyVersions map[string]*KeyVersion
	// ActiveKeyID is the key ID used for signing new requests.
	ActiveKeyID string
	// HeaderName is the header used to transmit the signature.
	HeaderName string
	// AlgorithmPrefix is the prefix prepended to the signature value.
	AlgorithmPrefix string
	// MaxClockSkew is the maximum allowed clock skew between services.
	MaxClockSkew time.Duration
	// ExcludedPaths are paths that skip signature verification.
	ExcludedPaths []string
	// ExcludedMethods are HTTP methods that skip signature verification.
	ExcludedMethods []string
	// mu protects keyVersions for concurrent access during rotation.
	mu sync.RWMutex
}

// DefaultSigningConfig returns a secure default signing configuration with a single key.
func DefaultSigningConfig(secret string) SigningConfig {
	return SigningConfig{
		Secret:         secret,
		KeyVersions:    map[string]*KeyVersion{"v1": {ID: "v1", Secret: secret, CreatedAt: time.Now(), Active: true}},
		ActiveKeyID:    "v1",
		HeaderName:     "X-Service-Signature",
		AlgorithmPrefix: "hmac-sha256",
		MaxClockSkew:   5 * time.Minute,
		ExcludedPaths:  []string{"/health", "/health/live", "/health/ready", "/metrics"},
		ExcludedMethods: []string{"OPTIONS"},
	}
}

// AddKeyVersion adds a new key version to the signing config.
// Returns an error if a key with the same ID already exists.
func (cfg *SigningConfig) AddKeyVersion(kv KeyVersion) error {
	cfg.mu.Lock()
	defer cfg.mu.Unlock()

	if cfg.KeyVersions == nil {
		cfg.KeyVersions = make(map[string]*KeyVersion)
	}
	if _, exists := cfg.KeyVersions[kv.ID]; exists {
		return fmt.Errorf("key version %s already exists", kv.ID)
	}
	if kv.CreatedAt.IsZero() {
		kv.CreatedAt = time.Now()
	}
	if kv.Active {
		cfg.ActiveKeyID = kv.ID
	}
	cfg.KeyVersions[kv.ID] = &kv
	return nil
}

// RotateKey deactivates the current active key and activates a new key version.
// Old keys remain valid for verification during the grace period.
func (cfg *SigningConfig) RotateKey(newKeyID, newSecret string) error {
	cfg.mu.Lock()
	defer cfg.mu.Unlock()

	if cfg.KeyVersions == nil {
		cfg.KeyVersions = make(map[string]*KeyVersion)
	}

	// Deactivate current active key
	if cfg.ActiveKeyID != "" {
		if kv, ok := cfg.KeyVersions[cfg.ActiveKeyID]; ok {
			kv.Active = false
		}
	}

	// Add/activate new key
	cfg.KeyVersions[newKeyID] = &KeyVersion{
		ID:         newKeyID,
		Secret:     newSecret,
		CreatedAt:  time.Now(),
		Active:     true,
	}
	cfg.ActiveKeyID = newKeyID
	return nil
}

// GetActiveSecret returns the secret for the currently active key version.
func (cfg *SigningConfig) GetActiveSecret() (string, string, error) {
	cfg.mu.RLock()
	defer cfg.mu.RUnlock()

	if cfg.ActiveKeyID == "" {
		// Fallback to legacy Secret field
		if cfg.Secret != "" {
			return "v1", cfg.Secret, nil
		}
		return "", "", fmt.Errorf("no active key version configured")
	}
	kv, ok := cfg.KeyVersions[cfg.ActiveKeyID]
	if !ok || !kv.Active {
		return "", "", fmt.Errorf("active key version %s not found or inactive", cfg.ActiveKeyID)
	}
	return kv.ID, kv.Secret, nil
}

// GetSecretByID returns the secret for a given key ID, or error if not found.
func (cfg *SigningConfig) GetSecretByID(keyID string) (string, error) {
	cfg.mu.RLock()
	defer cfg.mu.RUnlock()

	// Backward compatibility: if no key versions configured, use legacy Secret
	if len(cfg.KeyVersions) == 0 {
		if cfg.Secret != "" && (keyID == "" || keyID == "v1") {
			return cfg.Secret, nil
		}
		return "", fmt.Errorf("key version %s not found", keyID)
	}

	if kv, ok := cfg.KeyVersions[keyID]; ok {
		return kv.Secret, nil
	}
	return "", fmt.Errorf("key version %s not found", keyID)
}

// SigningSigner signs outgoing HTTP requests with an HMAC-SHA256 signature.
// It implements http.RoundTripper and wraps an underlying transport.
type SigningSigner struct {
	baseRT   http.RoundTripper
	config   SigningConfig
}

// NewSigningSigner creates a RoundTripper that signs outgoing requests.
func NewSigningSigner(baseRT http.RoundTripper, config SigningConfig) *SigningSigner {
	return &SigningSigner{baseRT: baseRT, config: config}
}

// RoundTrip signs the request before forwarding to the base transport.
func (s *SigningSigner) RoundTrip(req *http.Request) (*http.Response, error) {
	// Clone the request so we can modify headers without affecting the caller.
	req = req.Clone(req.Context())

	body, err := s.readBody(req)
	if err != nil {
		return nil, fmt.Errorf("read request body for signing: %w", err)
	}

	// Get active key for signing
	keyID, secret, err := s.config.GetActiveSecret()
	if err != nil {
		return nil, fmt.Errorf("get active signing key: %w", err)
	}

	signature := s.sign(keyID, req.Method, req.URL.String(), body, secret)
	req.Header.Set(s.config.HeaderName, s.config.AlgorithmPrefix+"="+signature)
	req.Header.Set("X-Service-Key-Id", keyID)
	req.Header.Set("X-Service-Timestamp", fmt.Sprintf("%d", time.Now().UnixMilli()))
	req.Header.Set("X-Service-ID", "service-caller")

	return s.baseRT.RoundTrip(req)
}

// readBody reads the entire body and restores it for downstream consumption.
func (s *SigningSigner) readBody(req *http.Request) ([]byte, error) {
	if req.Body == nil || req.Body == http.NoBody {
		return nil, nil
	}
	data, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	req.Body = io.NopCloser(strings.NewReader(string(data)))
	req.ContentLength = int64(len(data))
	return data, nil
}

// sign computes the HMAC-SHA256 signature for the request.
// keyID is included in the signature header for key rotation support.
func (s *SigningSigner) sign(keyID, method, url string, body []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(keyID))
	mac.Write([]byte("\n"))
	mac.Write([]byte(method))
	mac.Write([]byte("\n"))
	mac.Write([]byte(url))
	mac.Write([]byte("\n"))
	if len(body) > 0 {
		mac.Write(body)
	}
	return hex.EncodeToString(mac.Sum(nil))
}

// SignatureVerifier verifies HMAC-SHA256 signatures on incoming requests.
// It implements fiber.Handler.
type SignatureVerifier struct {
	config SigningConfig
}

// NewSignatureVerifier creates a Fiber middleware that verifies request signatures.
func NewSignatureVerifier(config SigningConfig) *SignatureVerifier {
	return &SignatureVerifier{config: config}
}

// Middleware returns the fiber.Handler for signature verification.
func (sv *SignatureVerifier) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Skip excluded paths
		path := c.Path()
		for _, excluded := range sv.config.ExcludedPaths {
			if path == excluded {
				return c.Next()
			}
		}

		// Skip excluded methods
		method := c.Method()
		for _, excluded := range sv.config.ExcludedMethods {
			if method == excluded {
				return c.Next()
			}
		}

		// Get the signature header
		signature := c.Get(sv.config.HeaderName)
		if signature == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "MISSING_SIGNATURE",
				"message": "X-Service-Signature header is required",
			})
		}

		// Get key ID header (for key rotation support)
		keyID := c.Get("X-Service-Key-Id")

		// Parse the signature (format: algorithm=hex)
		parts := strings.SplitN(signature, "=", 2)
		if len(parts) != 2 || parts[0] != sv.config.AlgorithmPrefix {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "INVALID_SIGNATURE_FORMAT",
				"message": "Expected format: hmac-sha256=<hex>",
			})
		}
		sig := parts[1]

		// Get the timestamp header
		tsStr := c.Get("X-Service-Timestamp")
		if tsStr == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "MISSING_TIMESTAMP",
				"message": "X-Service-Timestamp header is required",
			})
		}

		var ts int64
		_, err := fmt.Sscanf(tsStr, "%d", &ts)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "INVALID_TIMESTAMP",
				"message": "X-Service-Timestamp must be a Unix millisecond timestamp",
			})
		}

		// Check clock skew
		now := time.Now().UnixMilli()
		diff := now - ts
		if diff < 0 {
			diff = -diff
		}
		if diff > int64(sv.config.MaxClockSkew/time.Millisecond) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "CLOCK_SKEW_EXCEEDED",
				"message": "Request timestamp is outside acceptable skew window",
			})
		}

		// Read the body
		body := c.Body()

		// Resolve secret based on key ID (supports key rotation)
		secret, err := sv.config.GetSecretByID(keyID)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "INVALID_KEY_ID",
				"message": "Key ID not found or inactive: " + err.Error(),
			})
		}

		// Compute expected signature using the resolved secret
		mac := hmac.New(sha256.New, []byte(secret))
		// Include key ID in signature computation (matches SigningSigner.sign)
		if keyID != "" {
			mac.Write([]byte(keyID))
			mac.Write([]byte("\n"))
		}
		mac.Write([]byte(method))
		mac.Write([]byte("\n"))
		mac.Write([]byte(c.OriginalURL()))
		mac.Write([]byte("\n"))
		if len(body) > 0 {
			mac.Write(body)
		}
		expected := hex.EncodeToString(mac.Sum(nil))

		// Constant-time comparison
		if !hmac.Equal([]byte(sig), []byte(expected)) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error":   "INVALID_SIGNATURE",
				"message": "Request signature verification failed",
			})
		}

		return c.Next()
	}
}
