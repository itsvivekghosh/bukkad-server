package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// HTTP metrics
	HTTPLatency = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "business_http_request_duration_seconds",
		Help:    "HTTP request latency",
		Buckets: []float64{0.01, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
	}, []string{"service", "endpoint", "method", "status"})

	HTTPRequests = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "business_http_requests_total",
		Help: "Total HTTP requests (business metrics)",
	}, []string{"service", "endpoint", "method", "status"})

	HTTPErrors = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "http_errors_total",
		Help: "Total HTTP errors",
	}, []string{"service", "endpoint", "error_type"})

	// Business metrics
	OrdersCreated = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "orders_created_total",
		Help: "Total orders created",
	}, []string{"service", "status", "payment_method"})

	OrderValue = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "order_value_usd",
		Help:    "Order value in USD",
		Buckets: []float64{10, 25, 50, 100, 250, 500, 1000},
	}, []string{"service", "restaurant_id"})

	ActiveUsers = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "active_users",
		Help: "Currently active users",
	}, []string{"service", "tenant"})

	UserSignups = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "user_signups_total",
		Help: "Total user signups",
	}, []string{"service", "source"})

	PaymentLatency = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "payment_latency_seconds",
		Help:    "Payment processing latency",
		Buckets: []float64{0.1, 0.5, 1, 2, 5, 10, 30},
	}, []string{"service", "payment_method", "status"})

	DeliveryTime = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "delivery_time_minutes",
		Help:    "Delivery time in minutes",
		Buckets: []float64{15, 30, 45, 60, 90, 120, 180},
	}, []string{"service", "zone"})
)
