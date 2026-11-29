package service

import (
	"strings"

	"github.com/bhukkad/admin-go/internal/model"
)

// roleDefaultPermissions is the built-in permission set for each role. The
// super_admin role holds the wildcard permission.
var roleDefaultPermissions = map[string][]string{
	model.RoleSuperAdmin: {model.PermissionWildcard},
	model.RoleAdmin: {
		"users:read", "users:write", "users:delete",
		"config:read", "config:write",
		"flags:read", "flags:write",
		"moderation:read", "moderation:write",
		"analytics:read",
		"audit:read",
		"support:read", "support:write",
	},
	model.RoleModerator: {
		"users:read",
		"moderation:read", "moderation:write",
		"support:read", "support:write",
	},
	model.RoleSupport: {
		"users:read",
		"support:read", "support:write",
	},
}

// DefaultPermissionsForRole returns the built-in permissions for a role.
func DefaultPermissionsForRole(role string) []string {
	perms := roleDefaultPermissions[strings.ToLower(strings.TrimSpace(role))]
	if perms == nil {
		return nil
	}
	out := make([]string, len(perms))
	copy(out, perms)
	return out
}

// HasPermission reports whether the admin user holds the given permission.
// A wildcard ("*") or an exact match grants access; the role's built-in
// permissions are also considered so roles work even without explicit grants.
func HasPermission(user *model.AdminUser, permission string) bool {
	if user == nil {
		return false
	}
	permission = strings.TrimSpace(permission)
	if permission == "" {
		return false
	}
	for _, p := range user.Permissions {
		if p == model.PermissionWildcard || strings.EqualFold(p, permission) {
			return true
		}
	}
	for _, p := range DefaultPermissionsForRole(user.Role) {
		if p == model.PermissionWildcard || strings.EqualFold(p, permission) {
			return true
		}
	}
	return false
}
