package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"com.bhukkad/identity/internal/entity"
	"com.bhukkad/catalog/internal/entity"
	"com.bhukkad/commerce/internal/entity"
	"com.bhukkad/engagement/internal/entity"
	"com.bhukkad/admin/internal/entity"
)

func main() {
	godotenv.Load()

	service := os.Getenv("SERVICE")
	if service == "" {
		log.Fatal("SERVICE env var required")
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL env var required")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}

	var models []interface{}
	switch service {
	case "identity":
		models = []interface{}{
			&entity.User{}, &entity.Customer{}, &entity.Admin{},
			&entity.RefreshToken{}, &entity.PasswordResetToken{},
			&entity.DeviceToken{}, &entity.ApiKey{}, &entity.Tenant{},
			&entity.MembershipPlan{}, &entity.CustomerMembership{},
			&entity.AffiliateCode{}, &entity.AffiliateReferral{},
			&entity.ConsentRecord{}, &entity.FavoriteRestaurant{},
			&entity.RestaurantOwner{}, &entity.DeliveryAgent{},
			&entity.CustomerNotificationPreference{}, &entity.AuditEvent{},
			&entity.FraudEvent{}, &entity.Address{},
		}
	case "catalog":
		models = []interface{}{
			&entity.Restaurant{}, &entity.MenuItem{}, &entity.MenuCategory{},
			&entity.MenuVersion{}, &entity.Review{}, &entity.Cuisine{},
			&entity.CustomizationChoice{}, &entity.CustomizationOption{},
			&entity.DynamicPricingRule{}, &entity.InventoryAlert{},
			&entity.PromoBanner{}, &entity.PromotionCampaign{},
			&entity.MenuItemSearchEntity{}, &entity.RestaurantSearchEntity{},
			&entity.RestaurantDocument{}, &entity.Tenant{},
		}
	case "commerce":
		models = []interface{}{
			&entity.Order{}, &entity.OrderItem{}, &entity.OrderTimelineEvent{},
			&entity.OrderInvoice{}, &entity.OrderEtaSnapshot{}, &entity.OrderDeliveryProof{},
			&entity.Cart{}, &entity.CartItem{}, &entity.Coupon{}, &entity.CouponUsage{},
			&entity.GiftCard{}, &entity.GiftOrder{}, &entity.GroupOrder{},
			&entity.GroupOrderMember{}, &entity.Subscription{}, &entity.SubscriptionPlan{},
			&entity.SubscriptionDelivery{}, &entity.Payment{}, &entity.WalletBalance{},
			&entity.WalletTransaction{}, &entity.AgentCodWallet{}, &entity.CodWalletLedger{},
			&entity.CommissionTier{}, &entity.DunningRun{}, &entity.RestaurantSettlement{},
			&entity.SettlementRun{}, &entity.RiderEarning{}, &entity.DeliveryAgent{},
			&entity.DeliveryAssignment{}, &entity.CityConfig{}, &entity.DeliveryZone{},
			&entity.ZoneSurgeRule{}, &entity.AgentActiveLoad{}, &entity.AgentShift{},
			&entity.RiderDeliveryBatch{}, &entity.RiderDeliveryBatchOrder{},
			&entity.RiderLocationUpdate{},
		}
	case "engagement":
		models = []interface{}{
			&entity.Post{}, &entity.PostLike{}, &entity.PostComment{},
			&entity.PostOrderConversion{}, &entity.ChatSession{}, &entity.ChatMessage{},
			&entity.Attachment{}, &entity.FraudCase{}, &entity.FraudFlag{},
			&entity.LoyaltyPointBalance{}, &entity.LoyaltyPointsLedger{},
			&entity.ReferralRecord{}, &entity.AffiliateCode{}, &entity.AffiliateReferral{},
			&entity.ReferralRewardLedger{}, &entity.UserReferralCode{},
			&entity.Notification{}, &entity.ChatRoom{}, &entity.FraudAlert{},
			&entity.OrderReference{}, &entity.DeliverySurvey{}, &entity.TrendingDish{},
		}
	case "admin":
		models = []interface{}{
			&entity.AnalyticsExportTask{}, &entity.ApiKey{}, &entity.AuditEvent{},
			&entity.ChurnScore{}, &entity.ConsentRecord{}, &entity.DataExportRequest{},
			&entity.ExperimentExposure{}, &entity.FeatureFlag{}, &entity.FraudEvent{},
			&entity.FraudReviewAction{}, &entity.RestaurantOrderStat{},
			&entity.Dispute{}, &entity.SupportTicket{},
		}
	default:
		log.Fatalf("Unknown service: %s", service)
	}

	if err := db.AutoMigrate(models...); err != nil {
		log.Fatalf("AutoMigrate failed: %v", err)
	}
	log.Printf("AutoMigrate completed for %s service", service)
}
