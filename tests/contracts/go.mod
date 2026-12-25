module github.com/bhukkad/tests/contracts

go 1.26.0

replace github.com/bhukkad/auth => ../../services/auth

replace github.com/bhukkad/catalog => ../../services/catalog

replace github.com/bhukkad/commerce => ../../services/commerce

replace github.com/bhukkad/identity => ../../services/identity

require github.com/stretchr/testify v1.12.1

require go.yaml.in/yaml/v3 v3.0.5 // indirect
