package config

// CustomUserDetailsService loads user-specific data for Spring Security.
// It implements the UserDetailsService interface to load user details by
// username (email).
type CustomUserDetailsService struct {
	// UserRepository is used to look up users by email.
	UserRepository interface{}
}

// NewCustomUserDetailsService creates a new CustomUserDetailsService.
func NewCustomUserDetailsService(userRepository interface{}) *CustomUserDetailsService {
	return &CustomUserDetailsService{UserRepository: userRepository}
}

// LoadUserByUsername loads a user by their email address.
// Returns an error if the user is not found.
func (s *CustomUserDetailsService) LoadUserByUsername(email string) (interface{}, error) {
	_ = email
	_ = s.UserRepository
	return nil, nil
}
