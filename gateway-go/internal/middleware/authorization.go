package middleware

import (
	"net/http"
	"strings"

	"github.com/bhukkad/platform-go/v2/auth"
	"github.com/gin-gonic/gin"
)

// AuthorizationConfig configures gateway authorization
type AuthorizationConfig struct {
	// Auth service for token validation
	AuthService *auth.AuthService
	// Paths that require authentication
	ProtectedPaths []string
	// Paths that are public (no auth required)
	PublicPaths []string
	// Role-based access control rules
	RBACRules []RBACRule
	// Whether to pass claims to upstream
	PassClaimsToUpstream bool
	// Header prefix for forwarded claims
	ClaimsHeaderPrefix string
}

// RBACRule defines a role-based access control rule
type RBACRule struct {
	Path       string   // Path pattern (prefix match)
	Methods    []string // HTTP methods (empty = all)
	Roles      []string // Required roles
	Scopes     []string // Required scopes
	AllowAny   bool     // Allow any authenticated user
}

// AuthorizationMiddleware handles gateway-level authorization
func AuthorizationMiddleware(cfg AuthorizationConfig) gin.HandlerFunc {
	if cfg.ClaimsHeaderPrefix == "" {
		cfg.ClaimsHeaderPrefix = "X-User"
	}

	return func(c *gin.Context) {
		path := c.Request.URL.Path
		method := c.Request.Method

		// Check if path is public
		for _, publicPath := range cfg.PublicPaths {
			if strings.HasPrefix(path, publicPath) {
				c.Next()
				return
			}
		}

		// Check if path is protected
		protected := false
		for _, protectedPath := range cfg.ProtectedPaths {
			if strings.HasPrefix(path, protectedPath) {
				protected = true
				break
			}
		}

		if !protected {
			c.Next()
			return
		}

		// Validate token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error":   "Unauthorized",
				"code":    "MISSING_AUTH_TOKEN",
				"message": "Authorization header required",
			})
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error":   "Unauthorized",
				"code":    "INVALID_AUTH_FORMAT",
				"message": "Invalid authorization header format",
			})
			return
		}

		tokenString := parts[1]
		claims, err := cfg.AuthService.ValidateToken(c.Request.Context(), tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error":   "Unauthorized",
				"code":    "INVALID_TOKEN",
				"message": "Invalid or expired token",
			})
			return
		}

		// Check RBAC rules
		for _, rule := range cfg.RBACRules {
			if strings.HasPrefix(path, rule.Path) {
				// Check method
				if len(rule.Methods) > 0 {
					methodAllowed := false
					for _, m := range rule.Methods {
						if m == method {
							methodAllowed = true
							break
						}
					}
					if !methodAllowed {
						continue // Rule doesn't apply to this method
					}
				}

				// Check roles
				if len(rule.Roles) > 0 {
					hasRole := false
					for _, userRole := range claims.Roles {
						for _, requiredRole := range rule.Roles {
							if userRole == requiredRole {
								hasRole = true
								break
							}
						}
						if hasRole {
							break
						}
					}
					if !hasRole {
						c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
							"error":   "Forbidden",
							"code":    "INSUFFICIENT_ROLE",
							"message": "Required role not found",
						})
						return
					}
				}

				// Check scopes
				if len(rule.Scopes) > 0 {
					hasScope := false
					for _, userScope := range claims.Scopes {
						for _, requiredScope := range rule.Scopes {
							if userScope == requiredScope {
								hasScope = true
								break
							}
						}
						if hasScope {
							break
						}
					}
					if !hasScope {
						c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
							"error":   "Forbidden",
							"code":    "INSUFFICIENT_SCOPE",
							"message": "Required scope not found",
						})
						return
					}
				}

				// Check allow any
				if rule.AllowAny {
					break // Authenticated user is enough
				}
			}
		}

		// Pass claims to upstream via headers
		if cfg.PassClaimsToUpstream {
			c.Header(cfg.ClaimsHeaderPrefix+"-ID", claims.UserID)
			c.Header(cfg.ClaimsHeaderPrefix+"-Email", claims.Email)
			c.Header(cfg.ClaimsHeaderPrefix+"-Roles", strings.Join(claims.Roles, ","))
			c.Header(cfg.ClaimsHeaderPrefix+"-Scopes", strings.Join(claims.Scopes, ","))
			c.Header(cfg.ClaimsHeaderPrefix+"-TenantID", claims.TenantID)
			c.Header(cfg.ClaimsHeaderPrefix+"-SessionID", claims.SessionID)
		}

		// Store claims in context
		c.Set("claims", claims)
		c.Next()
	}
}