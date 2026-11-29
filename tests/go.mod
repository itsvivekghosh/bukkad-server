module github.com/bhukkad/tests

go 1.23

require (
	github.com/bhukkad/platform-go/v2 v2.0.0
	github.com/bhukkad/identity-go v0.0.0
	github.com/bhukkad/catalog-go v0.0.0
	github.com/bhukkad/commerce-go v0.0.0
	github.com/bhukkad/engagement-go v0.0.0
	github.com/bhukkad/admin-go v0.0.0
	github.com/bhukkad/gateway-go v0.0.0
	github.com/docker/docker/client v1.16.1
	github.com/gin-gonic/gin v1.10.0
	github.com/google/uuid v1.6.0
	github.com/jackc/pgx/v5 v5.5.3
	github.com/redis/go-redis/v9 v9.5.1
	github.com/rs/zerolog v1.32.0
	github.com/segmentio/kafka-go v0.4.47
	github.com/stretchr/testify v1.9.0
	github.com/testcontainers/testcontainers-go v0.25.0
	github.com/testcontainers/testcontainers-go/modules/kafka v0.25.0
	github.com/testcontainers/testcontainers-go/modules/postgres v0.25.0
	github.com/testcontainers/testcontainers-go/modules/redis v0.25.0
	github.com/testcontainers/testcontainers-go/wait v0.25.0
	go.opentelemetry.io/otel v1.21.0
	golang.org/x/crypto v0.19.0
	golang.org/x/oauth2 v0.19.0
	google.golang.org/grpc v1.62.1
	google.golang.org/protobuf v1.33.0
	gopkg.in/yaml.v3 v3.0.1
)

replace github.com/bhukkad/platform-go/v2 => ../platform-go
replace github.com/bhukkad/identity-go => ../identity-go
replace github.com/bhukkad/catalog-go => ../catalog-go
replace github.com/bhukkad/commerce-go => ../commerce-go
replace github.com/bhukkad/engagement-go => ../engagement-go
replace github.com/bhukkad/admin-go => ../admin-go
replace github.com/bhukkad/gateway-go => ../gateway-go