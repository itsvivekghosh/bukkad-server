package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"com.bhukkad/identity/internal/dto/request"
	"com.bhukkad/identity/internal/dto/response"
	"com.bhukkad/identity/internal/entity"
	"com.bhukkad/identity/internal/repository"
)

var (
	ErrOwnerEmailExists      = errors.New("owner email already registered")
	ErrFavoriteAlreadyExists = errors.New("favorite already exists")
	ErrFavoriteNotFound      = errors.New("favorite not found")
	ErrPlanNotActive         = errors.New("membership plan is not active")
	ErrAlreadySubscribed     = errors.New("customer already has an active membership")
	ErrAddressNotFound       = errors.New("address not found")
)

// AccountProfileService handles restaurant owner, delivery agent, device tokens, and favorites.
type AccountProfileService struct {
	userRepo         repository.UserRepository
	ownerRepo        repository.RestaurantOwnerRepository
	deviceTokenRepo  repository.DeviceTokenRepository
	favoriteRepo     repository.FavoriteRestaurantRepository
	customerRepo     repository.CustomerRepository
	eventPublisher   *IdentityEventPublisher
}

func NewAccountProfileService(
	userRepo repository.UserRepository,
	ownerRepo repository.RestaurantOwnerRepository,
	deviceTokenRepo repository.DeviceTokenRepository,
	favoriteRepo repository.FavoriteRestaurantRepository,
	customerRepo repository.CustomerRepository,
	eventPublisher *IdentityEventPublisher,
) *AccountProfileService {
	return &AccountProfileService{
		userRepo:         userRepo,
		ownerRepo:        ownerRepo,
		deviceTokenRepo:  deviceTokenRepo,
		favoriteRepo:     favoriteRepo,
		customerRepo:     customerRepo,
		eventPublisher:   eventPublisher,
	}
}

// RegisterOwner registers a new restaurant owner.
func (s *AccountProfileService) RegisterOwner(ctx context.Context, email, fullName, phoneNumber, businessLicense string) (*entity.User, error) {
	exists, err := s.ownerRepo.ExistsByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrOwnerEmailExists
	}

	user := &entity.User{
		Email:        email,
		FirstName:    fullName,
		LastName:     "",
		PhoneNumber:  phoneNumber,
		Role:         entity.RoleRestaurantOwner,
		IsActive:     true,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	owner := &entity.RestaurantOwner{
		UserID:           user.ID,
		RestaurantID:     0,
		CreatedAt:        time.Now().UTC(),
		UpdatedAt:        time.Now().UTC(),
	}

	if err := s.ownerRepo.Create(ctx, owner); err != nil {
		return nil, err
	}

	return user, nil
}

// RegisterAgent registers a new delivery agent.
func (s *AccountProfileService) RegisterAgent(ctx context.Context, email, fullName, phoneNumber string) (*entity.User, error) {
	agent := &entity.User{
		Email:        email,
		FirstName:    fullName,
		LastName:     "",
		PhoneNumber:  phoneNumber,
		Role:         entity.RoleDeliveryAgent,
		IsActive:     true,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}

	if err := s.userRepo.Create(ctx, agent); err != nil {
		return nil, err
	}

	return agent, nil
}

// GetUser returns a user by ID.
func (s *AccountProfileService) GetUser(ctx context.Context, userID int64) (*entity.User, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, ErrUserNotFound
	}
	return user, nil
}

// ListUsers returns a paginated list of users.
func (s *AccountProfileService) ListUsers(ctx context.Context, offset, limit int) ([]*entity.User, error) {
	return s.userRepo.List(ctx, offset, limit)
}

// UpdateUserStatus updates a user's status/role.
func (s *AccountProfileService) UpdateUserStatus(ctx context.Context, userID int64, isActive *bool, role string) (*entity.User, error) {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, ErrUserNotFound
	}
	if isActive != nil {
		user.IsActive = *isActive
	}
	if role != "" {
		user.Role = role
	}
	user.UpdatedAt = time.Now().UTC()
	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

// UpdateProfile updates the mutable profile fields of a customer.
func (s *AccountProfileService) UpdateProfile(ctx context.Context, customerID int64, req request.UpdateProfileRequest) (*entity.Customer, error) {
	customer, err := s.customerRepo.FindByID(ctx, customerID)
	if err != nil || customer == nil {
		return nil, ErrCustomerNotFound
	}

	if req.FullName != "" {
		customer.FullName = req.FullName
	}
	if req.PhoneNumber != "" {
		customer.PhoneNumber = req.PhoneNumber
	}
	if req.ProfileImageURL != "" {
		customer.ProfileImageURL = req.ProfileImageURL
	}
	customer.UpdatedAt = time.Now().UTC()

	if err := s.customerRepo.Update(ctx, customer); err != nil {
		return nil, err
	}

	return customer, nil
}

// RegisterDevice registers or upserts a device token for a user.
func (s *AccountProfileService) RegisterDevice(ctx context.Context, userID int64, token, deviceType string) (*entity.DeviceToken, error) {
	existing, err := s.deviceTokenRepo.FindByToken(ctx, token)
	if err == nil && existing != nil {
		existing.UserID = userID
		existing.Token = token
		existing.Platform = deviceType
		existing.UpdatedAt = time.Now().UTC()
		if err := s.deviceTokenRepo.Update(ctx, existing); err != nil {
			return nil, err
		}
		return existing, nil
	}

	dt := &entity.DeviceToken{
		UserID:    userID,
		Token:     token,
		Platform:  deviceType,
		IsActive:  true,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	if err := s.deviceTokenRepo.Create(ctx, dt); err != nil {
		return nil, err
	}

	return dt, nil
}

// GetDevices returns all device tokens for a user.
func (s *AccountProfileService) GetDevices(ctx context.Context, userID int64) ([]*entity.DeviceToken, error) {
	return s.deviceTokenRepo.FindByUserID(ctx, userID)
}

// AddFavorite adds a restaurant to a customer's favorites.
func (s *AccountProfileService) AddFavorite(ctx context.Context, customerID, restaurantID int64) (*entity.FavoriteRestaurant, error) {
	exists, err := s.favoriteRepo.Exists(ctx, customerID, restaurantID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrFavoriteAlreadyExists
	}

	favorite := &entity.FavoriteRestaurant{
		CustomerID:   customerID,
		RestaurantID: restaurantID,
		CreatedAt:    time.Now().UTC(),
	}

	if err := s.favoriteRepo.Create(ctx, favorite); err != nil {
		return nil, err
	}

	return favorite, nil
}

// RemoveFavorite removes a restaurant from a customer's favorites.
func (s *AccountProfileService) RemoveFavorite(ctx context.Context, customerID, restaurantID int64) error {
	return s.favoriteRepo.Delete(ctx, customerID, restaurantID)
}

// GetFavorites returns all favorite restaurants for a customer.
func (s *AccountProfileService) GetFavorites(ctx context.Context, customerID int64) ([]*entity.FavoriteRestaurant, error) {
	return s.favoriteRepo.FindByCustomerID(ctx, customerID)
}

// AddressService handles customer address management.
type AddressService struct {
	customerRepo   repository.CustomerRepository
	addressRepo    repository.AddressRepository
	eventPublisher *IdentityEventPublisher
}

func NewAddressService(
	customerRepo repository.CustomerRepository,
	addressRepo repository.AddressRepository,
	eventPublisher *IdentityEventPublisher,
) *AddressService {
	return &AddressService{
		customerRepo:   customerRepo,
		addressRepo:    addressRepo,
		eventPublisher: eventPublisher,
	}
}

// AddAddress adds a new address for a customer.
func (s *AddressService) AddAddress(ctx context.Context, customerID int64, req request.AddressRequest) (*entity.Address, error) {
	exists, err := s.customerRepo.ExistsByID(ctx, customerID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrCustomerNotFound
	}

	if req.IsDefault {
		addresses, err := s.addressRepo.FindByCustomerID(ctx, customerID)
		if err != nil {
			return nil, err
		}
		for _, addr := range addresses {
			if addr.IsDefault {
				addr.IsDefault = false
				addr.UpdatedAt = time.Now().UTC()
				if err := s.addressRepo.Update(ctx, addr); err != nil {
					return nil, err
				}
			}
		}
	}

	address := &entity.Address{
		CustomerID: customerID,
		Label:      req.Label,
		Line1:      req.Line1,
		Line2:      req.Line2,
		City:       req.City,
		State:      req.State,
		ZipCode:    req.ZipCode,
		Country:    req.Country,
		IsDefault:  req.IsDefault,
		Latitude:   req.Latitude,
		Longitude:  req.Longitude,
		CreatedAt:  time.Now().UTC(),
		UpdatedAt:  time.Now().UTC(),
	}

	if err := s.addressRepo.Create(ctx, address); err != nil {
		return nil, err
	}

	if s.eventPublisher != nil {
		s.eventPublisher.AddressChanged(ctx, customerID, address.ID)
	}

	return address, nil
}

// ListAddresses returns all addresses for a customer.
func (s *AddressService) ListAddresses(ctx context.Context, customerID int64) ([]*entity.Address, error) {
	return s.addressRepo.FindByCustomerID(ctx, customerID)
}

// GetAddress returns a single address owned by the customer.
func (s *AddressService) GetAddress(ctx context.Context, customerID, addressID int64) (*entity.Address, error) {
	address, err := s.addressRepo.FindByID(ctx, addressID)
	if err != nil || address == nil || address.CustomerID != customerID {
		return nil, ErrAddressNotFound
	}
	return address, nil
}

// UpdateAddress updates an existing address owned by the customer.
func (s *AddressService) UpdateAddress(ctx context.Context, customerID, addressID int64, req request.AddressRequest) (*entity.Address, error) {
	address, err := s.addressRepo.FindByID(ctx, addressID)
	if err != nil || address == nil || address.CustomerID != customerID {
		return nil, ErrAddressNotFound
	}

	if req.IsDefault {
		if err := s.clearDefault(ctx, customerID, addressID); err != nil {
			return nil, err
		}
	}

	address.Label = req.Label
	address.Line1 = req.Line1
	address.Line2 = req.Line2
	address.City = req.City
	address.State = req.State
	address.ZipCode = req.ZipCode
	address.Country = req.Country
	address.Latitude = req.Latitude
	address.Longitude = req.Longitude
	address.IsDefault = req.IsDefault
	address.UpdatedAt = time.Now().UTC()

	if err := s.addressRepo.Update(ctx, address); err != nil {
		return nil, err
	}

	if s.eventPublisher != nil {
		s.eventPublisher.AddressChanged(ctx, customerID, address.ID)
	}

	return address, nil
}

// SetDefaultAddress marks the given address as the customer's default, clearing
// the default flag on any other address.
func (s *AddressService) SetDefaultAddress(ctx context.Context, customerID, addressID int64) (*entity.Address, error) {
	address, err := s.addressRepo.FindByID(ctx, addressID)
	if err != nil || address == nil || address.CustomerID != customerID {
		return nil, ErrAddressNotFound
	}

	if err := s.clearDefault(ctx, customerID, addressID); err != nil {
		return nil, err
	}

	address.IsDefault = true
	address.UpdatedAt = time.Now().UTC()

	if err := s.addressRepo.Update(ctx, address); err != nil {
		return nil, err
	}

	if s.eventPublisher != nil {
		s.eventPublisher.AddressChanged(ctx, customerID, address.ID)
	}

	return address, nil
}

// DeleteAddress removes an address owned by the customer.
func (s *AddressService) DeleteAddress(ctx context.Context, customerID, addressID int64) error {
	address, err := s.addressRepo.FindByID(ctx, addressID)
	if err != nil || address == nil || address.CustomerID != customerID {
		return ErrAddressNotFound
	}
	return s.addressRepo.Delete(ctx, addressID)
}

// clearDefault unsets the default flag on all of the customer's addresses
// except the one identified by exceptID.
func (s *AddressService) clearDefault(ctx context.Context, customerID, exceptID int64) error {
	addresses, err := s.addressRepo.FindByCustomerID(ctx, customerID)
	if err != nil {
		return err
	}
	for _, addr := range addresses {
		if addr.IsDefault && addr.ID != exceptID {
			addr.IsDefault = false
			addr.UpdatedAt = time.Now().UTC()
			if err := s.addressRepo.Update(ctx, addr); err != nil {
				return err
			}
		}
	}
	return nil
}

// ConsentService handles GDPR/privacy consent management.
type ConsentService struct {
	consentRepo repository.ConsentRecordRepository
}

func NewConsentService(consentRepo repository.ConsentRecordRepository) *ConsentService {
	return &ConsentService{consentRepo: consentRepo}
}

// Record records or updates a consent for a user.
func (s *ConsentService) Record(ctx context.Context, userID int64, purpose string, granted bool) (*entity.ConsentRecord, error) {
	existing, err := s.consentRepo.FindByUserIDAndType(ctx, userID, purpose)
	if err == nil && existing != nil {
		existing.Granted = granted
		existing.UpdatedAt = time.Now().UTC()
		if err := s.consentRepo.Update(ctx, existing); err != nil {
			return nil, err
		}
		return existing, nil
	}

	record := &entity.ConsentRecord{
		UserID:      userID,
		ConsentType: purpose,
		Granted:     granted,
		CreatedAt:   time.Now().UTC(),
	}

	if err := s.consentRepo.Create(ctx, record); err != nil {
		return nil, err
	}

	return record, nil
}

// HasConsent checks if a user has given consent for a purpose.
func (s *ConsentService) HasConsent(ctx context.Context, userID int64, purpose string) (bool, error) {
	record, err := s.consentRepo.FindByUserIDAndType(ctx, userID, purpose)
	if err != nil {
		return false, nil
	}
	return record.Granted, nil
}

// Withdraw withdraws consent for a user.
func (s *ConsentService) Withdraw(ctx context.Context, userID int64, purpose string) error {
	record, err := s.consentRepo.FindByUserIDAndType(ctx, userID, purpose)
	if err != nil {
		return errors.New("no consent for purpose: " + purpose)
	}
	record.Granted = false
	record.UpdatedAt = time.Now().UTC()
	return s.consentRepo.Update(ctx, record)
}

// ListConsents returns all consent records for a user.
func (s *ConsentService) ListConsents(ctx context.Context, userID int64) ([]*entity.ConsentRecord, error) {
	return s.consentRepo.FindByUserID(ctx, userID)
}

// ExportUserData exports all user data for GDPR compliance.
func (s *ConsentService) ExportUserData(ctx context.Context, userID int64) (map[string]interface{}, error) {
	consents, err := s.consentRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"user_id":  userID,
		"consents": consents,
		"exported_at": time.Now().UTC(),
	}, nil
}

// DeleteByUserID deletes all consent records for a user (GDPR).
func (s *ConsentService) DeleteByUserID(ctx context.Context, userID int64) error {
	return s.consentRepo.DeleteByUserID(ctx, userID)
}

// MembershipService handles membership plans and subscriptions.
type MembershipService struct {
	planRepo         repository.MembershipPlanRepository
	membershipRepo   repository.CustomerMembershipRepository
	customerRepo     repository.CustomerRepository
}

func NewMembershipService(
	planRepo repository.MembershipPlanRepository,
	membershipRepo repository.CustomerMembershipRepository,
	customerRepo repository.CustomerRepository,
) *MembershipService {
	return &MembershipService{
		planRepo:         planRepo,
		membershipRepo:   membershipRepo,
		customerRepo:     customerRepo,
	}
}

// ListPlans returns all active membership plans.
func (s *MembershipService) ListPlans(ctx context.Context) ([]*response.MembershipPlanResponse, error) {
	plans, err := s.planRepo.ListActive(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]*response.MembershipPlanResponse, len(plans))
	for i, plan := range plans {
		result[i] = &response.MembershipPlanResponse{
			ID:                   plan.ID,
			Name:                 plan.Name,
			Description:          plan.Description,
			PricePerMonth:        plan.PricePerMonth,
			FreeDelivery:         plan.FreeDelivery,
			DiscountPercent:      plan.DiscountPercent,
			TierLevel:            plan.TierLevel,
			MaxDiscountPercent:   plan.MaxDiscountPercent,
			ReferralBonusPercent: plan.ReferralBonusPercent,
			ReferralMaxPerMonth:  plan.ReferralMaxPerMonth,
			IsActive:             plan.IsActive,
		}
	}

	return result, nil
}

// Subscribe subscribes a customer to a membership plan.
func (s *MembershipService) Subscribe(ctx context.Context, customerID int64, planID int64) (*response.MembershipStatusResponse, error) {
	customer, err := s.customerRepo.FindByID(ctx, customerID)
	if err != nil {
		return nil, ErrCustomerNotFound
	}
	_ = customer

	plan, err := s.planRepo.FindByID(ctx, planID)
	if err != nil {
		return nil, errors.New("membership plan not found")
	}

	if !plan.IsActive {
		return nil, ErrPlanNotActive
	}

	existing, err := s.membershipRepo.FindByCustomerID(ctx, customerID)
	if err == nil && existing != nil && existing.IsActive {
		return nil, ErrAlreadySubscribed
	}

	now := time.Now().UTC()
	membership := &entity.CustomerMembership{
		CustomerID:     customerID,
		MembershipPlan: planID,
		StartedAt:      now,
		ExpiresAt:      now.AddDate(0, 1, 0),
		IsActive:       true,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := s.membershipRepo.Create(ctx, membership); err != nil {
		return nil, err
	}

	return &response.MembershipStatusResponse{
		PlanID:                 plan.ID,
		PlanName:               plan.Name,
		FreeDelivery:           plan.FreeDelivery,
		DiscountPercent:        plan.DiscountPercent,
		MaxDiscountPercent:     plan.MaxDiscountPercent,
		ReferralBonusPercent:   plan.ReferralBonusPercent,
		ReferralMaxPerMonth:    plan.ReferralMaxPerMonth,
		ExpiresAt:              membership.ExpiresAt.Format(time.RFC3339),
		IsActive:               true,
	}, nil
}

// GetActiveMembership returns the active membership for a customer.
func (s *MembershipService) GetActiveMembership(ctx context.Context, customerID int64) (*response.MembershipStatusResponse, error) {
	membership, err := s.membershipRepo.FindByCustomerID(ctx, customerID)
	if err != nil {
		return &response.MembershipStatusResponse{
			IsActive: false,
		}, nil
	}

	plan, err := s.planRepo.FindByID(ctx, membership.MembershipPlan)
	if err != nil {
		return nil, err
	}

	return &response.MembershipStatusResponse{
		PlanID:                 plan.ID,
		PlanName:               plan.Name,
		FreeDelivery:           plan.FreeDelivery,
		DiscountPercent:        plan.DiscountPercent,
		MaxDiscountPercent:     plan.MaxDiscountPercent,
		ReferralBonusPercent:   plan.ReferralBonusPercent,
		ReferralMaxPerMonth:    plan.ReferralMaxPerMonth,
		ExpiresAt:              membership.ExpiresAt.Format(time.RFC3339),
		IsActive:               membership.IsActive && membership.ExpiresAt.After(time.Now().UTC()),
	}, nil
}

// ApplyMembershipDiscount applies membership discount to an order subtotal.
func (s *MembershipService) ApplyMembershipDiscount(ctx context.Context, customerID int64, subtotal float64) (float64, error) {
	membership, err := s.membershipRepo.FindByCustomerID(ctx, customerID)
	if err != nil || !membership.IsActive || membership.ExpiresAt.Before(time.Now().UTC()) {
		return 0, nil
	}

	plan, err := s.planRepo.FindByID(ctx, membership.MembershipPlan)
	if err != nil {
		return 0, nil
	}

	percent := plan.DiscountPercent
	if plan.MaxDiscountPercent > 0 && percent > plan.MaxDiscountPercent {
		percent = plan.MaxDiscountPercent
	}

	discount := subtotal * (percent / 100.0)
	return roundToTwoDecimals(discount), nil
}

func roundToTwoDecimals(value float64) float64 {
	return float64(int(value*100+0.5)) / 100.0
}

// ReferralProperties holds referral configuration.
type ReferralProperties struct {
	Enabled            bool     `yaml:"enabled"`
	BonusAmount        float64  `yaml:"bonus_amount"`
	RefereeBonusAmount float64  `yaml:"referee_bonus_amount"`
}

func NewReferralProperties() *ReferralProperties {
	return &ReferralProperties{
		Enabled:            true,
		BonusAmount:        50.0,
		RefereeBonusAmount: 25.0,
	}
}

// IdentityEventPublisher publishes identity domain events via the transactional outbox.
type IdentityEventPublisher struct {
	topic  string
	outbox OutboxClient
}

// OutboxClient is the minimal outbox enqueue interface (satisfied by *outbox.Client).
type OutboxClient interface {
	Enqueue(ctx context.Context, aggregateID, aggregateType, eventType string, payload map[string]interface{}) error
}

func NewIdentityEventPublisher() *IdentityEventPublisher {
	return &IdentityEventPublisher{
		topic: "identity.events.v1",
	}
}

// SetOutbox sets the outbox client for event publishing.
func (p *IdentityEventPublisher) SetOutbox(c OutboxClient) { p.outbox = c }

func (p *IdentityEventPublisher) CustomerRegistered(ctx context.Context, customerID int64, email, fullName string) {
	payload := fmt.Sprintf("{\"id\":%d,\"email\":\"%s\",\"fullName\":\"%s\"}", customerID, email, fullName)
	p.enqueue(ctx, "CustomerRegistered", customerID, payload)
}

func (p *IdentityEventPublisher) AddressChanged(ctx context.Context, customerID, addressID int64) {
	payload := fmt.Sprintf("{\"customerId\":%d,\"addressId\":%d}", customerID, addressID)
	p.enqueue(ctx, "AddressChanged", customerID, payload)
}

func (p *IdentityEventPublisher) enqueue(ctx context.Context, eventType string, aggregateID int64, payload string) {
	if p.outbox == nil {
		return
	}
	_ = p.outbox.Enqueue(ctx, fmt.Sprintf("%d", aggregateID), "identity", eventType, map[string]interface{}{"payload": payload})
}
