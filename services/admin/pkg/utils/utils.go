package utils

func CopyString(s string) string { return s }
func CopyBytes(b []byte) []byte { if b == nil { return nil }; r := make([]byte, len(b)); copy(r, b); return r }
func MinInt(a, b int) int { if a < b { return a }; return b }
func MaxInt(a, b int) int { if a > b { return a }; return b }
func PreAllocateSlice[T any](capacity int) []T { return make([]T, 0, capacity) }
func ContainsString(slice []string, s string) bool { for _, item := range slice { if item == s { return true } }; return false }
func UniqueStrings(slice []string) []string { seen := make(map[string]struct{}, len(slice)); result := make([]string, 0, len(slice)); for _, s := range slice { if _, ok := seen[s]; !ok { seen[s] = struct{}{}; result = append(result, s) } }; return result }
func MaskString(s string) string { if len(s) <= 4 { return "****" }; r := make([]byte, len(s)); for i := 0; i < len(s)-4; i++ { r[i] = '*' }; copy(r[len(s)-4:], s[len(s)-4:]); return string(r) }
func IsProduction(env string) bool { return env == "production" }
