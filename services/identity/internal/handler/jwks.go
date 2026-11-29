package handler

import (
	"github.com/gofiber/fiber/v2"

	"com.bhukkad/identity/internal/service"
)

// jwksResponse builds a JWKS document from the JwtService.
func jwksResponse(jwtService *service.JwtService) fiber.Map {
	jwks, err := jwtService.GetJWKS()
	if err != nil {
		return fiber.Map{"keys": []interface{}{}}
	}
	keys := make([]fiber.Map, len(jwks.Keys))
	for i, k := range jwks.Keys {
		keys[i] = fiber.Map{
			"kty": k.Kty,
			"use": k.Use,
			"alg": k.Alg,
			"kid": k.Kid,
			"n":   k.N,
			"e":   k.E,
		}
	}
	return fiber.Map{"keys": keys}
}