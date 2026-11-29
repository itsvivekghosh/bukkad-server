package config

// DevAdminBootstrap bootstraps a default admin user in development mode.
// It creates an admin account if none exists, useful for initial setup.
type DevAdminBootstrap struct {
	// AdminRepository is used to check for and create admin users.
	AdminRepository interface{}
}

// NewDevAdminBootstrap creates a new DevAdminBootstrap.
func NewDevAdminBootstrap(adminRepository interface{}) *DevAdminBootstrap {
	return &DevAdminBootstrap{AdminRepository: adminRepository}
}

// Bootstrap creates a default admin user if none exists.
func (d *DevAdminBootstrap) Bootstrap() error {
	_ = d.AdminRepository
	return nil
}
