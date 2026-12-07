package main

import (
	"fmt"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	hash := "$2a$10$W17Z/fAmpYcAcNIpj/ltSOg8TummS2QJ6wy99YHCFMJOr.XPH9aw6"
	passwords := []string{"Test123!", "securePassword123", "password123", "test123", "Test@123"}
	for _, p := range passwords {
		err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(p))
		fmt.Printf("Password: %s -> %v\n", p, err)
	}
}