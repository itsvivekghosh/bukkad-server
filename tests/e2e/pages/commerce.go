// Commerce service Page Object (orders, payments, cart, wallet, delivery).
package pages

import (
	"context"
	"fmt"

	"bhukkad/e2e/framework"
)

// CommercePage is the POM for the Commerce service (:8103).
type CommercePage struct{ *BasePage }

func NewCommercePage(c *framework.HTTPClient) *CommercePage {
	return &CommercePage{NewBasePage(c, "commerce", "http://127.0.0.1:8103")}
}

// Orders
func (p *CommercePage) CreateOrder(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/orders"), token).Body(body))
}
func (p *CommercePage) GetOrder(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/orders/"+id), token))
}
func (p *CommercePage) OrderTimeline(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/orders/"+id+"/timeline"), token))
}
func (p *CommercePage) ListOrders(_ context.Context, token string, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.Auth(p.GET("/api/v1/orders"), token), params))
}
func (p *CommercePage) MyOrders(_ context.Context, token string, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.Auth(p.GET("/api/v1/orders/customer/my-orders"), token), params))
}
func (p *CommercePage) CancelOrder(_ context.Context, token, id, reason string) *framework.Response {
	r := p.Auth(p.POST("/api/v1/orders/"+id+"/cancel"), token)
	if reason != "" {
		r.Query("reason", reason)
	}
	return p.Exec(r)
}
func (p *CommercePage) Reorder(_ context.Context, token, customerID, orderID string) *framework.Response {
	return p.Exec(p.Auth(p.POST(fmt.Sprintf("/api/v1/orders/customer/%s/reorder/%s", customerID, orderID)), token))
}
func (p *CommercePage) TrackOrder(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/orders/customer/track/"+id), token))
}
func (p *CommercePage) Invoice(_ context.Context, token, customerID, orderID string) *framework.Response {
	return p.Exec(p.Auth(p.GET(fmt.Sprintf("/api/v1/customers/%s/orders/%s/invoice", customerID, orderID)), token))
}
func (p *CommercePage) InternalOrderCustomer(_ context.Context, token, orderID string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/internal/orders/"+orderID+"/customer"), token))
}

// Payments
func (p *CommercePage) CreatePayment(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/payments"), token).Body(body))
}
func (p *CommercePage) PaymentsForOrder(_ context.Context, token, orderID string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/payments/orders/"+orderID), token))
}
func (p *CommercePage) RazorpayWebhook(_ context.Context, sig string, body interface{}) *framework.Response {
	return p.Exec(p.POST("/api/v1/payments/webhooks/razorpay").Header("X-Razorpay-Signature", sig).Body(body))
}
func (p *CommercePage) PaymentWebhook(_ context.Context, sig string, body interface{}) *framework.Response {
	return p.Exec(p.POST("/api/v1/webhook/payment").Header("X-Razorpay-Signature", sig).Body(body))
}
func (p *CommercePage) WebhooksPayment(_ context.Context, sig string, body interface{}) *framework.Response {
	return p.Exec(p.POST("/api/v1/webhooks/payment").Header("X-Razorpay-Signature", sig).Body(body))
}

// Cart
func (p *CommercePage) GetCart(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/cart"), token))
}
func (p *CommercePage) AddCartItem(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/cart/items"), token).Body(body))
}
func (p *CommercePage) UpdateCartItem(_ context.Context, token, itemID string, qty int) *framework.Response {
	return p.Exec(p.Auth(p.PUT("/api/v1/cart/items/"+itemID), token).Query("quantity", fmt.Sprint(qty)))
}
func (p *CommercePage) RemoveCartItem(_ context.Context, token, itemID string) *framework.Response {
	return p.Exec(p.Auth(p.DELETE("/api/v1/cart/items/"+itemID), token))
}
func (p *CommercePage) ClearCart(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.DELETE("/api/v1/cart"), token))
}
func (p *CommercePage) ApplyCoupon(_ context.Context, token, code string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/cart/apply-coupon"), token).Body(map[string]string{"coupon_code": code}))
}
func (p *CommercePage) CartSubtotal(_ context.Context, token, customerID string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/customers/"+customerID+"/cart/subtotal"), token))
}
func (p *CommercePage) CustomerCartItems(_ context.Context, token, customerID string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/customers/"+customerID+"/cart/items"), token))
}
func (p *CommercePage) AddCustomerCartItem(_ context.Context, token, customerID string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/customers/"+customerID+"/cart/items"), token).Body(body))
}

// Coupons
func (p *CommercePage) CreateCoupon(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/coupons"), token).Body(body))
}
func (p *CommercePage) ListCoupons(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/coupons"), token))
}
func (p *CommercePage) ValidateCoupon(_ context.Context, token string, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.Auth(p.GET("/api/v1/coupons/validate"), token), params))
}
func (p *CommercePage) UpdateCoupon(_ context.Context, token, id string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.PUT("/api/v1/coupons/"+id), token).Body(body))
}
func (p *CommercePage) DeleteCoupon(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.DELETE("/api/v1/coupons/"+id), token))
}

// Wallet / subscriptions / gift cards / group orders / disputes
func (p *CommercePage) WalletBalance(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/wallet/balance"), token))
}
func (p *CommercePage) WalletTransactions(_ context.Context, token string, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.Auth(p.GET("/api/v1/wallet/transactions"), token), params))
}
func (p *CommercePage) WalletTransactionsCursor(_ context.Context, token string, size int) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/wallet/transactions/cursor"), token).Query("size", fmt.Sprint(size)))
}
func (p *CommercePage) CustomerWalletCursor(_ context.Context, token string, size int) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/customers/wallet/transactions/cursor"), token).Query("size", fmt.Sprint(size)))
}
func (p *CommercePage) TopUpWallet(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/wallet/top-up"), token).Body(body))
}
func (p *CommercePage) TopUpWalletAlias(_ context.Context, token, customerID string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/customers/"+customerID+"/wallet/top-up"), token).Body(body))
}
func (p *CommercePage) InternalWalletCredit(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/internal/wallet/credit"), token).Body(body))
}
func (p *CommercePage) InternalWalletDebit(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/internal/wallet/debit"), token).Body(body))
}
func (p *CommercePage) SubscriptionPlans(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/subscriptions/plans"), token))
}
func (p *CommercePage) CreateSubscription(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/subscriptions"), token).Body(body))
}
func (p *CommercePage) GetSubscription(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/subscriptions/"+id), token))
}
func (p *CommercePage) CancelSubscription(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/subscriptions/"+id+"/cancel"), token))
}
func (p *CommercePage) MySubscriptions(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/customers/subscriptions"), token))
}
func (p *CommercePage) PurchaseGiftCard(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/gift-cards/purchase"), token).Body(body))
}
func (p *CommercePage) MyGiftCards(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/gift-cards/my-cards"), token))
}
func (p *CommercePage) ReceivedGiftCards(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/gift-cards/received"), token))
}
func (p *CommercePage) CreateGroupOrder(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/group-orders"), token).Body(body))
}
func (p *CommercePage) JoinGroupOrder(_ context.Context, token, id string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/group-orders/"+id+"/join"), token).Body(body))
}
func (p *CommercePage) CreateDispute(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/disputes"), token).Body(body))
}
func (p *CommercePage) ListDisputes(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/disputes"), token))
}
func (p *CommercePage) CustomerDisputes(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/customers/disputes"), token))
}
func (p *CommercePage) GetDispute(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/disputes/"+id), token))
}

// Delivery
func (p *CommercePage) DeliveryZones(_ context.Context) *framework.Response {
	return p.Exec(p.GET("/api/v1/delivery/zones"))
}
func (p *CommercePage) ServiceabilityZones(_ context.Context) *framework.Response {
	return p.Exec(p.GET("/api/v1/serviceability/zones"))
}
func (p *CommercePage) ZoneSurge(_ context.Context, zoneID string) *framework.Response {
	return p.Exec(p.GET("/api/v1/zones/" + zoneID + "/surge"))
}
func (p *CommercePage) CheckServiceability(_ context.Context, params map[string]string) *framework.Response {
	return p.Exec(QueryMap(p.GET("/api/v1/serviceability/check"), params))
}
func (p *CommercePage) RiderCODWallet(_ context.Context, token, riderID string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/deliveries/riders/"+riderID+"/cod-wallet"), token))
}
func (p *CommercePage) RiderEarnings(_ context.Context, token, riderID string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/deliveries/riders/"+riderID+"/earnings"), token))
}
func (p *CommercePage) EarningsSummary(_ context.Context, token, riderID string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/deliveries/riders/"+riderID+"/earnings/summary"), token))
}
func (p *CommercePage) CreateEarning(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/deliveries/earnings"), token).Body(body))
}
func (p *CommercePage) MarkEarningPaid(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/deliveries/earnings/"+id+"/mark-paid"), token))
}
func (p *CommercePage) AssignOrder(_ context.Context, token, orderID string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/deliveries/orders/"+orderID+"/assign"), token).Body(body))
}
func (p *CommercePage) DeliverOrder(_ context.Context, token, orderID string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/deliveries/orders/"+orderID+"/delivered"), token))
}
func (p *CommercePage) CreditCOD(_ context.Context, token, riderID string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/deliveries/riders/"+riderID+"/cod-wallet/credit"), token).Body(body))
}
func (p *CommercePage) DebitCOD(_ context.Context, token, riderID string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/deliveries/riders/"+riderID+"/cod-wallet/debit"), token).Body(body))
}
func (p *CommercePage) InternalCODWallet(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/internal/delivery/cod-wallet/"+id), token))
}
func (p *CommercePage) InternalEarnings(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/internal/delivery/earnings/"+id), token))
}
func (p *CommercePage) InternalMarkPaid(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/internal/delivery/earnings/"+id+"/mark-paid"), token))
}
func (p *CommercePage) InternalDebitCOD(_ context.Context, token, id string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/internal/delivery/cod-wallet/"+id+"/debit"), token).Body(body))
}
func (p *CommercePage) InternalCreditCOD(_ context.Context, token, agentID string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/internal/delivery/cod-wallet/"+agentID+"/credit"), token).Body(body))
}
func (p *CommercePage) DeliveryTruthETA(_ context.Context, orderID string) *framework.Response {
	return p.Exec(p.GET("/api/v1/delivery-truth/orders/" + orderID + "/eta"))
}
func (p *CommercePage) TrackDelivery(_ context.Context, orderID string) *framework.Response {
	return p.Exec(p.GET("/api/v1/deliveries/track/" + orderID))
}

// Settlements / commission / dunning
func (p *CommercePage) CreateAndProcessSettlement(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/settlement"), token).Body(body))
}
func (p *CommercePage) ListSettlementRuns(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/settlements/runs"), token))
}
func (p *CommercePage) GetSettlementRun(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/settlements/runs/"+id), token))
}
func (p *CommercePage) ProcessSettlementRun(_ context.Context, token, id string) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/settlements/runs/"+id+"/process"), token))
}
func (p *CommercePage) RestaurantSettlements(_ context.Context, token, runID string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/settlements/runs/"+runID+"/restaurant"), token))
}
func (p *CommercePage) ListCommissionTiers(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/commission/tiers"), token))
}
func (p *CommercePage) CreateCommissionTier(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/commission/tiers"), token).Body(body))
}
func (p *CommercePage) ListDunningRuns(_ context.Context, token string) *framework.Response {
	return p.Exec(p.Auth(p.GET("/api/v1/dunning/runs"), token))
}
func (p *CommercePage) CreateDunningRun(_ context.Context, token string, body map[string]interface{}) *framework.Response {
	return p.Exec(p.Auth(p.POST("/api/v1/dunning/runs"), token).Body(body))
}
