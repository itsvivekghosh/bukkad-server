package config

import (
	"com.bhukkad/identity/internal/entity"
)

// AccountFields provides field accessors for customer/account entities.
// It abstracts over the different entity types (Customer, User, Admin,
// RestaurantOwner, DeliveryAgent) so that callers can read/write common
// fields without knowing the concrete type.
type AccountFields struct{}

// NewAccountFields creates a new AccountFields instance.
func NewAccountFields() *AccountFields {
	return &AccountFields{}
}

// Email returns the email of a Customer.
func (a *AccountFields) Email(customer *entity.Customer) string {
	if customer == nil {
		return ""
	}
	return customer.Email
}

// SetEmail sets the email of a Customer.
func (a *AccountFields) SetEmail(customer *entity.Customer, email string) {
	if customer != nil {
		customer.Email = email
	}
}

// Password returns the password hash of a Customer.
func (a *AccountFields) Password(customer *entity.Customer) string {
	if customer == nil {
		return ""
	}
	return customer.PasswordHash
}

// SetPassword sets the password hash of a Customer.
func (a *AccountFields) SetPassword(customer *entity.Customer, password string) {
	if customer != nil {
		customer.PasswordHash = password
	}
}

// FullName returns the full name of a Customer.
func (a *AccountFields) FullName(customer *entity.Customer) string {
	if customer == nil {
		return ""
	}
	return customer.FullName
}

// SetFullName sets the full name of a Customer.
func (a *AccountFields) SetFullName(customer *entity.Customer, fullName string) {
	if customer != nil {
		customer.FullName = fullName
	}
}

// PhoneNumber returns the phone number of a Customer.
func (a *AccountFields) PhoneNumber(customer *entity.Customer) string {
	if customer == nil {
		return ""
	}
	return customer.PhoneNumber
}

// SetPhoneNumber sets the phone number of a Customer.
func (a *AccountFields) SetPhoneNumber(customer *entity.Customer, phoneNumber string) {
	if customer != nil {
		customer.PhoneNumber = phoneNumber
	}
}

// ProfileImageUrl returns the profile image URL of a Customer (not stored).
func (a *AccountFields) ProfileImageUrl(customer *entity.Customer) string {
	return ""
}

// SetProfileImageUrl sets the profile image URL of a Customer (not stored).
func (a *AccountFields) SetProfileImageUrl(customer *entity.Customer, profileImageUrl string) {
}

// TotpSecret returns the TOTP secret of a Customer (not stored).
func (a *AccountFields) TotpSecret(customer *entity.Customer) string {
	return ""
}

// SetTotpSecret sets the TOTP secret of a Customer (not stored).
func (a *AccountFields) SetTotpSecret(customer *entity.Customer, totpSecret string) {
}

// Email returns the email of a User (handles Admin, RestaurantOwner, DeliveryAgent).
func (a *AccountFields) UserEmail(user *entity.User) string {
	if user == nil {
		return ""
	}
	return user.Email
}

// SetEmail sets the email of a User.
func (a *AccountFields) SetUserEmail(user *entity.User, email string) {
	if user != nil {
		user.Email = email
	}
}

// Password returns the password hash of a User (not stored).
func (a *AccountFields) UserPassword(user *entity.User) string {
	return ""
}

// SetPassword sets the password hash of a User (not stored).
func (a *AccountFields) SetUserPassword(user *entity.User, password string) {
}

// FullName returns the full name of a User.
func (a *AccountFields) UserFullName(user *entity.User) string {
	if user == nil {
		return ""
	}
	if user.FirstName != "" && user.LastName != "" {
		return user.FirstName + " " + user.LastName
	}
	if user.FirstName != "" {
		return user.FirstName
	}
	if user.LastName != "" {
		return user.LastName
	}
	return ""
}

// SetFullName sets the full name of a User.
func (a *AccountFields) SetUserFullName(user *entity.User, fullName string) {
	if user != nil {
		user.FirstName = fullName
	}
}

// PhoneNumber returns the phone number of a User.
func (a *AccountFields) UserPhoneNumber(user *entity.User) string {
	if user == nil {
		return ""
	}
	return user.PhoneNumber
}

// SetPhoneNumber sets the phone number of a User.
func (a *AccountFields) SetUserPhoneNumber(user *entity.User, phoneNumber string) {
	if user != nil {
		user.PhoneNumber = phoneNumber
	}
}

// ProfileImageUrl returns the profile image URL of a User (not stored).
func (a *AccountFields) UserProfileImageUrl(user *entity.User) string {
	return ""
}

// SetProfileImageUrl sets the profile image URL of a User (not stored).
func (a *AccountFields) SetUserProfileImageUrl(user *entity.User, profileImageUrl string) {
}

// TotpSecret returns the TOTP secret of a User (not stored).
func (a *AccountFields) UserTotpSecret(user *entity.User) string {
	return ""
}

// SetTotpSecret sets the TOTP secret of a User (not stored).
func (a *AccountFields) SetUserTotpSecret(user *entity.User, totpSecret string) {
}
