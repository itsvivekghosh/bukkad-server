module github.com/bhukkad/catalog/integration_test

go 1.26.0

require (
	github.com/bhukkad/catalog v0.0.0
	github.com/bhukkad/platform v0.0.0
	github.com/testcontainers/testcontainers-go v0.45.0
	github.com/testcontainers/testcontainers-go/modules/kafka v0.45.0
	github.com/testcontainers/testcontainers-go/modules/postgres v0.45.0
	github.com/testcontainers/testcontainers-go/modules/redis v0.45.0
)

replace github.com/bhukkad/catalog => ..
replace github.com/bhukkad/platform => ../../platform
