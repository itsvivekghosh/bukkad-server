package service

type UserDTO struct {
	ID          string
	Email       string
	FirstName   string
	LastName   string
	Phone       *string
	AvatarURL   *string
	IsActive    bool
	IsVerified  bool
	MFAEnabled  bool
	Roles       []string
	Permissions []string
}

type TenantDTO struct {
	ID            string
	Name          string
	Slug          string
	Domain        *string
	LogoURL       *string
	Status        string
	Settings      map[string]string
	FeatureFlags  map[string]string
}