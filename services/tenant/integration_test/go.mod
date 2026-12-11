module github.com/bhukkad/tenant/integration_test

go 1.26.0

require (
	github.com/bhukkad/tenant v0.0.0
	github.com/bhukkad/platform v0.0.0
	github.com/testcontainers/testcontainers-go v0.45.0
	github.com/testcontainers/testcontainers-go/modules/kafka v0.45.0
	github.com/testcontainers/testcontainers-go/modules/postgres v0.45.0
	github.com/testcontainers/testcontainers-go/modules/redis v0.45.0
)

replace github.com/bhukkad/tenant => ..
replace github.com/bhukkad/platform => ../../platform
