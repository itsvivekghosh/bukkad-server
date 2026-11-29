package service

import (
	"testing"

	"github.com/bhukkad/admin-go/internal/model"
	"github.com/stretchr/testify/assert"
)

func TestHasPermission(t *testing.T) {
	tests := []struct {
		name       string
		user       *model.AdminUser
		permission string
		want       bool
	}{
		{
			name:       "nil user",
			user:       nil,
			permission: "users:read",
			want:       false,
		},
		{
			name:       "super admin wildcard by role",
			user:       &model.AdminUser{Role: model.RoleSuperAdmin},
			permission: "anything:at:all",
			want:       true,
		},
		{
			name:       "admin default permission",
			user:       &model.AdminUser{Role: model.RoleAdmin},
			permission: "users:read",
			want:       true,
		},
		{
			name:       "admin lacks owner-only permission",
			user:       &model.AdminUser{Role: model.RoleAdmin},
			permission: "platform:shutdown",
			want:       false,
		},
		{
			name:       "moderator default moderation permission",
			user:       &model.AdminUser{Role: model.RoleModerator},
			permission: "moderation:write",
			want:       true,
		},
		{
			name:       "moderator lacks config permission",
			user:       &model.AdminUser{Role: model.RoleModerator},
			permission: "config:write",
			want:       false,
		},
		{
			name:       "explicit grant",
			user:       &model.AdminUser{Role: model.RoleSupport, Permissions: []string{"users:read"}},
			permission: "users:read",
			want:       true,
		},
		{
			name:       "explicit grant not broader",
			user:       &model.AdminUser{Role: model.RoleSupport, Permissions: []string{"users:read"}},
			permission: "users:write",
			want:       false,
		},
		{
			name:       "wildcard grant",
			user:       &model.AdminUser{Role: model.RoleSupport, Permissions: []string{model.PermissionWildcard}},
			permission: "users:delete",
			want:       true,
		},
		{
			name:       "case insensitive match",
			user:       &model.AdminUser{Role: model.RoleSupport, Permissions: []string{"users:read"}},
			permission: "USERS:READ",
			want:       true,
		},
		{
			name:       "empty permission",
			user:       &model.AdminUser{Role: model.RoleAdmin},
			permission: "   ",
			want:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, HasPermission(tt.user, tt.permission))
		})
	}
}
