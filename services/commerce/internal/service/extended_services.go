package service

import (
	"context"
	"errors"
	"time"

	"github.com/bhukkad/commerce/internal/entity"
	"github.com/bhukkad/commerce/internal/repository"
)

// ---- GiftOrder Service ----

type GiftOrderService struct {
	repo repository.GiftOrderRepository
}

func NewGiftOrderService(repo repository.GiftOrderRepository) *GiftOrderService {
	return &GiftOrderService{repo: repo}
}

func (s *GiftOrderService) Create(ctx context.Context, giftOrder *entity.GiftOrder) error {
	return s.repo.Create(ctx, giftOrder)
}

func (s *GiftOrderService) Get(ctx context.Context, id int64) (*entity.GiftOrder, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *GiftOrderService) ListByGiftCard(ctx context.Context, giftCardID int64) ([]*entity.GiftOrder, error) {
	return s.repo.FindByGiftCardID(ctx, giftCardID)
}

func (s *GiftOrderService) Update(ctx context.Context, giftOrder *entity.GiftOrder) error {
	return s.repo.Update(ctx, giftOrder)
}

// ---- Coupon Usage Service ----

type CouponUsageService struct {
	couponUsageRepo repository.CouponUsageRepository
}

func NewCouponUsageService(couponUsageRepo repository.CouponUsageRepository) *CouponUsageService {
	return &CouponUsageService{couponUsageRepo: couponUsageRepo}
}

func (s *CouponUsageService) RecordUsage(ctx context.Context, couponID, orderID int64) error {
	return s.couponUsageRepo.Create(ctx, &entity.CouponUsage{
		CouponID: couponID,
		OrderID:  orderID,
		UsedAt:   time.Now().UTC(),
	})
}

func (s *CouponUsageService) GetUsageByCoupon(ctx context.Context, couponID int64) ([]*entity.CouponUsage, error) {
	return s.couponUsageRepo.FindByCouponID(ctx, couponID)
}

// ---- GroupOrderMember Service ----

type GroupOrderMemberService struct {
	repo repository.GroupOrderMemberRepository
}

func NewGroupOrderMemberService(repo repository.GroupOrderMemberRepository) *GroupOrderMemberService {
	return &GroupOrderMemberService{repo: repo}
}

func (s *GroupOrderMemberService) AddMember(ctx context.Context, member *entity.GroupOrderMember) error {
	return s.repo.Create(ctx, member)
}

func (s *GroupOrderMemberService) GetMembers(ctx context.Context, groupID int64) ([]*entity.GroupOrderMember, error) {
	return s.repo.FindByGroupID(ctx, groupID)
}

func (s *GroupOrderMemberService) GetUserMemberships(ctx context.Context, userID int64) ([]*entity.GroupOrderMember, error) {
	return s.repo.FindByUserID(ctx, userID)
}

func (s *GroupOrderMemberService) RemoveMember(ctx context.Context, groupID, userID int64) error {
	return s.repo.Delete(ctx, groupID, userID)
}

// ---- OrderDeliveryProof Service ----

type OrderDeliveryProofService struct {
	repo repository.OrderDeliveryProofRepository
}

func NewOrderDeliveryProofService(repo repository.OrderDeliveryProofRepository) *OrderDeliveryProofService {
	return &OrderDeliveryProofService{repo: repo}
}

func (s *OrderDeliveryProofService) Create(ctx context.Context, proof *entity.OrderDeliveryProof) error {
	return s.repo.Create(ctx, proof)
}

func (s *OrderDeliveryProofService) GetByOrderID(ctx context.Context, orderID int64) (*entity.OrderDeliveryProof, error) {
	return s.repo.FindByOrderID(ctx, orderID)
}

func (s *OrderDeliveryProofService) Update(ctx context.Context, proof *entity.OrderDeliveryProof) error {
	return s.repo.Update(ctx, proof)
}

// ---- OrderEtaSnapshot Service ----

type OrderEtaSnapshotService struct {
	repo repository.OrderEtaSnapshotRepository
}

func NewOrderEtaSnapshotService(repo repository.OrderEtaSnapshotRepository) *OrderEtaSnapshotService {
	return &OrderEtaSnapshotService{repo: repo}
}

func (s *OrderEtaSnapshotService) Create(ctx context.Context, snapshot *entity.OrderEtaSnapshot) error {
	return s.repo.Create(ctx, snapshot)
}

func (s *OrderEtaSnapshotService) GetByOrderID(ctx context.Context, orderID int64) ([]*entity.OrderEtaSnapshot, error) {
	return s.repo.FindByOrderID(ctx, orderID)
}

// ---- OrderInvoice Service ----

// OrderInvoiceService is already defined in order_invoice.go

// ---- AgentCodWallet Service ----

type AgentCodWalletService struct {
	repo repository.AgentCodWalletRepository
}

func NewAgentCodWalletService(repo repository.AgentCodWalletRepository) *AgentCodWalletService {
	return &AgentCodWalletService{repo: repo}
}

func (s *AgentCodWalletService) Create(ctx context.Context, wallet *entity.AgentCodWallet) error {
	return s.repo.Create(ctx, wallet)
}

func (s *AgentCodWalletService) GetByAgentID(ctx context.Context, agentID int64) (*entity.AgentCodWallet, error) {
	return s.repo.FindByAgentID(ctx, agentID)
}

func (s *AgentCodWalletService) UpdateBalance(ctx context.Context, wallet *entity.AgentCodWallet) error {
	return s.repo.Update(ctx, wallet)
}

// ---- CodWalletLedger Service ----

type CodWalletLedgerService struct {
	repo repository.CodWalletLedgerRepository
}

func NewCodWalletLedgerService(repo repository.CodWalletLedgerRepository) *CodWalletLedgerService {
	return &CodWalletLedgerService{repo: repo}
}

func (s *CodWalletLedgerService) Create(ctx context.Context, ledger *entity.CodWalletLedger) error {
	return s.repo.Create(ctx, ledger)
}

func (s *CodWalletLedgerService) GetByWalletID(ctx context.Context, walletID int64, offset, limit int) ([]*entity.CodWalletLedger, error) {
	return s.repo.FindByWalletID(ctx, walletID, offset, limit)
}

// ---- CommissionTier Service ----

type CommissionTierService struct {
	repo repository.CommissionTierRepository
}

func NewCommissionTierService(repo repository.CommissionTierRepository) *CommissionTierService {
	return &CommissionTierService{repo: repo}
}

func (s *CommissionTierService) Create(ctx context.Context, tier *entity.CommissionTier) error {
	return s.repo.Create(ctx, tier)
}

func (s *CommissionTierService) Get(ctx context.Context, id int64) (*entity.CommissionTier, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *CommissionTierService) ListActive(ctx context.Context) ([]*entity.CommissionTier, error) {
	return s.repo.FindActive(ctx)
}

// ---- RiderEarning Service ----

type RiderEarningService struct {
	repo repository.RiderEarningRepository
}

func NewRiderEarningService(repo repository.RiderEarningRepository) *RiderEarningService {
	return &RiderEarningService{repo: repo}
}

func (s *RiderEarningService) Create(ctx context.Context, earning *entity.RiderEarning) error {
	return s.repo.Create(ctx, earning)
}

func (s *RiderEarningService) GetByRider(ctx context.Context, riderID int64, offset, limit int) ([]*entity.RiderEarning, error) {
	return s.repo.FindByRiderID(ctx, riderID, offset, limit)
}

func (s *RiderEarningService) GetByOrder(ctx context.Context, orderID int64) (*entity.RiderEarning, error) {
	return s.repo.FindByOrderID(ctx, orderID)
}

// ---- AgentActiveLoad Service ----

type AgentActiveLoadService struct {
	repo repository.AgentActiveLoadRepository
}

func NewAgentActiveLoadService(repo repository.AgentActiveLoadRepository) *AgentActiveLoadService {
	return &AgentActiveLoadService{repo: repo}
}

func (s *AgentActiveLoadService) Create(ctx context.Context, load *entity.AgentActiveLoad) error {
	return s.repo.Create(ctx, load)
}

func (s *AgentActiveLoadService) Get(ctx context.Context, agentID int64) (*entity.AgentActiveLoad, error) {
	return s.repo.FindByAgentID(ctx, agentID)
}

func (s *AgentActiveLoadService) UpdateLoad(ctx context.Context, load *entity.AgentActiveLoad) error {
	return s.repo.Update(ctx, load)
}

func (s *AgentActiveLoadService) Increment(ctx context.Context, agentID int64) error {
	load, err := s.repo.FindByAgentID(ctx, agentID)
	if err != nil {
		load = &entity.AgentActiveLoad{AgentID: agentID, ActiveLoad: 1}
		return s.repo.Create(ctx, load)
	}
	load.ActiveLoad++
	return s.repo.Update(ctx, load)
}

func (s *AgentActiveLoadService) Decrement(ctx context.Context, agentID int64) error {
	load, err := s.repo.FindByAgentID(ctx, agentID)
	if err != nil {
		return errors.New("active load not found")
	}
	if load.ActiveLoad > 0 {
		load.ActiveLoad--
		return s.repo.Update(ctx, load)
	}
	return nil
}

// ---- AgentShift Service ----

type AgentShiftService struct {
	repo repository.AgentShiftRepository
}

func NewAgentShiftService(repo repository.AgentShiftRepository) *AgentShiftService {
	return &AgentShiftService{repo: repo}
}

func (s *AgentShiftService) Create(ctx context.Context, shift *entity.AgentShift) error {
	return s.repo.Create(ctx, shift)
}

func (s *AgentShiftService) GetByAgentID(ctx context.Context, agentID int64, offset, limit int) ([]*entity.AgentShift, error) {
	return s.repo.FindByAgentID(ctx, agentID, offset, limit)
}

func (s *AgentShiftService) EndShift(ctx context.Context, shiftID int64) error {
	shifts, err := s.repo.FindByAgentID(ctx, 0, 1, 1) // placeholder
	if err != nil {
		return err
	}
	if len(shifts) > 0 {
		return s.repo.Update(ctx, shifts[0])
	}
	return nil
}

// ---- CityConfig Service ----

type CityConfigService struct {
	repo repository.CityConfigRepository
}

func NewCityConfigService(repo repository.CityConfigRepository) *CityConfigService {
	return &CityConfigService{repo: repo}
}

func (s *CityConfigService) Create(ctx context.Context, city *entity.CityConfig) error {
	return s.repo.Create(ctx, city)
}

func (s *CityConfigService) Get(ctx context.Context, id int64) (*entity.CityConfig, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *CityConfigService) GetByName(ctx context.Context, name string) (*entity.CityConfig, error) {
	return s.repo.FindByName(ctx, name)
}

func (s *CityConfigService) ListActive(ctx context.Context) ([]*entity.CityConfig, error) {
	return s.repo.FindActive(ctx)
}

func (s *CityConfigService) Update(ctx context.Context, city *entity.CityConfig) error {
	return s.repo.Update(ctx, city)
}

// ---- DeliveryZone Service ----

type DeliveryZoneService struct {
	repo repository.DeliveryZoneRepository
}

func NewDeliveryZoneService(repo repository.DeliveryZoneRepository) *DeliveryZoneService {
	return &DeliveryZoneService{repo: repo}
}

func (s *DeliveryZoneService) Create(ctx context.Context, zone *entity.DeliveryZone) error {
	return s.repo.Create(ctx, zone)
}

func (s *DeliveryZoneService) Get(ctx context.Context, id int64) (*entity.DeliveryZone, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *DeliveryZoneService) GetByCity(ctx context.Context, cityID int64) ([]*entity.DeliveryZone, error) {
	return s.repo.FindByCityID(ctx, cityID)
}

func (s *DeliveryZoneService) ListActive(ctx context.Context) ([]*entity.DeliveryZone, error) {
	return s.repo.FindActive(ctx)
}

func (s *DeliveryZoneService) Update(ctx context.Context, zone *entity.DeliveryZone) error {
	return s.repo.Update(ctx, zone)
}

// ---- RiderDeliveryBatch Service ----

type RiderDeliveryBatchService struct {
	repo repository.RiderDeliveryBatchRepository
}

func NewRiderDeliveryBatchService(repo repository.RiderDeliveryBatchRepository) *RiderDeliveryBatchService {
	return &RiderDeliveryBatchService{repo: repo}
}

func (s *RiderDeliveryBatchService) Create(ctx context.Context, batch *entity.RiderDeliveryBatch) error {
	return s.repo.Create(ctx, batch)
}

func (s *RiderDeliveryBatchService) Get(ctx context.Context, id int64) (*entity.RiderDeliveryBatch, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *RiderDeliveryBatchService) GetByRider(ctx context.Context, riderID int64, offset, limit int) ([]*entity.RiderDeliveryBatch, error) {
	return s.repo.FindByRiderID(ctx, riderID, offset, limit)
}

func (s *RiderDeliveryBatchService) UpdateStatus(ctx context.Context, batch *entity.RiderDeliveryBatch) error {
	return s.repo.Update(ctx, batch)
}

// ---- RiderDeliveryBatchOrder Service ----

type RiderDeliveryBatchOrderService struct {
	repo repository.RiderDeliveryBatchOrderRepository
}

func NewRiderDeliveryBatchOrderService(repo repository.RiderDeliveryBatchOrderRepository) *RiderDeliveryBatchOrderService {
	return &RiderDeliveryBatchOrderService{repo: repo}
}

func (s *RiderDeliveryBatchOrderService) AddOrder(ctx context.Context, batchOrder *entity.RiderDeliveryBatchOrder) error {
	return s.repo.Create(ctx, batchOrder)
}

func (s *RiderDeliveryBatchOrderService) GetByBatch(ctx context.Context, batchID int64) ([]*entity.RiderDeliveryBatchOrder, error) {
	return s.repo.FindByBatchID(ctx, batchID)
}

func (s *RiderDeliveryBatchOrderService) GetByOrder(ctx context.Context, orderID int64) ([]*entity.RiderDeliveryBatchOrder, error) {
	return s.repo.FindByOrderID(ctx, orderID)
}

// ---- RiderLocationUpdate Service ----

type RiderLocationUpdateService struct {
	repo repository.RiderLocationUpdateRepository
}

func NewRiderLocationUpdateService(repo repository.RiderLocationUpdateRepository) *RiderLocationUpdateService {
	return &RiderLocationUpdateService{repo: repo}
}

func (s *RiderLocationUpdateService) Record(ctx context.Context, update *entity.RiderLocationUpdate) error {
	return s.repo.Create(ctx, update)
}

func (s *RiderLocationUpdateService) GetByRider(ctx context.Context, riderID int64, offset, limit int) ([]*entity.RiderLocationUpdate, error) {
	return s.repo.FindByRiderID(ctx, riderID, offset, limit)
}

func (s *RiderLocationUpdateService) GetLatest(ctx context.Context, riderID int64) (*entity.RiderLocationUpdate, error) {
	return s.repo.FindLatestByRiderID(ctx, riderID)
}

// ---- ZoneSurgeRule Service ----

type ZoneSurgeRuleService struct {
	repo repository.ZoneSurgeRuleRepository
}

func NewZoneSurgeRuleService(repo repository.ZoneSurgeRuleRepository) *ZoneSurgeRuleService {
	return &ZoneSurgeRuleService{repo: repo}
}

func (s *ZoneSurgeRuleService) Create(ctx context.Context, rule *entity.ZoneSurgeRule) error {
	return s.repo.Create(ctx, rule)
}

func (s *ZoneSurgeRuleService) Get(ctx context.Context, id int64) (*entity.ZoneSurgeRule, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *ZoneSurgeRuleService) GetByZone(ctx context.Context, zoneID int64) ([]*entity.ZoneSurgeRule, error) {
	return s.repo.FindByZoneID(ctx, zoneID)
}

func (s *ZoneSurgeRuleService) GetActiveByZone(ctx context.Context, zoneID int64) (*entity.ZoneSurgeRule, error) {
	return s.repo.FindActiveByZoneID(ctx, zoneID)
}

func (s *ZoneSurgeRuleService) Update(ctx context.Context, rule *entity.ZoneSurgeRule) error {
	return s.repo.Update(ctx, rule)
}

// ---- Subscription Service ----

// SubscriptionService is already defined in advanced_service.go

// ---- SubscriptionDelivery Service ----

type SubscriptionDeliveryService struct {
	repo repository.SubscriptionDeliveryRepository
}

func NewSubscriptionDeliveryService(repo repository.SubscriptionDeliveryRepository) *SubscriptionDeliveryService {
	return &SubscriptionDeliveryService{repo: repo}
}

func (s *SubscriptionDeliveryService) Create(ctx context.Context, sd *entity.SubscriptionDelivery) error {
	return s.repo.Create(ctx, sd)
}

func (s *SubscriptionDeliveryService) GetByPlanAndDate(ctx context.Context, planID int64, date string) (*entity.SubscriptionDelivery, error) {
	return s.repo.FindByPlanIDAndScheduledDate(ctx, planID, date)
}

func (s *SubscriptionDeliveryService) GetByPlan(ctx context.Context, planID int64) ([]*entity.SubscriptionDelivery, error) {
	return s.repo.FindByPlanID(ctx, planID)
}

func (s *SubscriptionDeliveryService) GetUpcoming(ctx context.Context, planID int64) ([]*entity.SubscriptionDelivery, error) {
	return s.repo.FindUpcomingByPlanID(ctx, planID)
}

func (s *SubscriptionDeliveryService) Update(ctx context.Context, sd *entity.SubscriptionDelivery) error {
	return s.repo.Update(ctx, sd)
}