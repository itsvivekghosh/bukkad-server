module github.com/bhukkad/auth/integration_test

go 1.26.0

require (
	github.com/bhukkad/auth v0.0.0
	github.com/bhukkad/platform v0.0.0
	github.com/testcontainers/testcontainers-go v0.45.0
	github.com/testcontainers/testcontainers-go/modules/kafka v0.45.0
	github.com/testcontainers/testcontainers-go/modules/postgres v0.45.0
	github.com/testcontainers/testcontainers-go/modules/redis v0.45.0
)

replace github.com/bhukkad/auth => ..
replace github.com/bhukkad/platform => ../../platform
