// Package main provides Postman collection sweep functionality for the E2E test suite.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"
)

// sweepPostman executes all endpoints from the Postman collection.
// It accepts any non-5xx response as a pass (validation, not-found, etc. are OK).
func SweepPostman() {
	collPath := "/Users/vivekghosh/Documents/vivekghosh/bhukkad/backend-server/postman/Bhukkad-API.postman_collection.json"
	data, err := os.ReadFile(collPath)
	if err != nil {
		fmt.Println(colorYellow + "SKIP sweep: cannot load collection: " + err.Error() + colorReset)
		return
	}
	var coll map[string]interface{}
	if err := json.Unmarshal(data, &coll); err != nil {
		fmt.Println(colorYellow + "SKIP sweep: bad json: " + err.Error() + colorReset)
		return
	}

	type endpoint struct {
		Method  string
		Raw     string
		Name    string
		BodyRaw *string
	}
	var endpoints []endpoint

	var walk func(items []interface{})
	walk = func(items []interface{}) {
		for _, it := range items {
			m, ok := it.(map[string]interface{})
			if !ok {
				continue
			}
			if sub, ok := m["item"].([]interface{}); ok {
				walk(sub)
				continue
			}
			req, ok := m["request"].(map[string]interface{})
			if !ok {
				continue
			}
			u := req["url"]
			var raw string
			if um, ok := u.(map[string]interface{}); ok {
				if r, ok := um["raw"].(string); ok {
					raw = r
				}
			} else if us, ok := u.(string); ok {
				raw = us
			}
			method := "GET"
			if mm, ok := req["method"].(string); ok {
				method = mm
			}
			name := ""
			if n, ok := m["name"].(string); ok {
				name = n
			}
			var bodyRaw *string
			if b, ok := req["body"].(map[string]interface{}); ok {
				if r, ok := b["raw"].(string); ok {
					bodyRaw = &r
				}
			}
			endpoints = append(endpoints, endpoint{Method: method, Raw: raw, Name: name, BodyRaw: bodyRaw})
		}
	}
	if items, ok := coll["item"].([]interface{}); ok {
		walk(items)
	}

	// Target service resolution based on path prefix
	targetFor := func(path string) string {
		switch {
		case strings.HasPrefix(path, "/api/v1/admin/restaurants"),
			strings.HasPrefix(path, "/api/v1/restaurants"),
			strings.HasPrefix(path, "/api/v1/menu"),
			strings.HasPrefix(path, "/api/v1/search"),
			strings.HasPrefix(path, "/api/v1/reviews"),
			strings.HasPrefix(path, "/api/v1/promotions"),
			strings.HasPrefix(path, "/api/v1/cuisines"),
			strings.HasPrefix(path, "/api/v1/feed"),
			strings.HasPrefix(path, "/api/v1/owner"),
			strings.HasPrefix(path, "/api/v1/inventory"):
			return CATALOG
		case strings.HasPrefix(path, "/api/v1/orders"),
			strings.HasPrefix(path, "/api/v1/payments"),
			strings.HasPrefix(path, "/api/v1/wallets"),
			strings.HasPrefix(path, "/api/v1/deliver"),
			strings.HasPrefix(path, "/api/v1/cart"),
			strings.HasPrefix(path, "/api/v1/coupons"),
			strings.HasPrefix(path, "/api/v1/refunds"):
			return COMMERCE
		case strings.HasPrefix(path, "/api/v1/social"),
			strings.HasPrefix(path, "/api/v1/posts"),
			strings.HasPrefix(path, "/api/v1/chat"),
			strings.HasPrefix(path, "/api/v1/live"),
			strings.HasPrefix(path, "/api/v1/referral"),
			strings.HasPrefix(path, "/api/v1/loyalty"),
			strings.HasPrefix(path, "/api/v1/fraud"),
			strings.HasPrefix(path, "/api/v1/survey"):
			return ENGAGEMENT
		case strings.HasPrefix(path, "/api/v1/admin"):
			return ADMIN
		case strings.HasPrefix(path, "/api/v1/notifications"):
			return NOTIFICATION
		case strings.HasPrefix(path, "/api/v1/tenants"):
			return TENANT
		}
		return IDENTITY
	}

	// Variable substitution values for sweep
	vals := map[string]string{
		"restaurantid":    TestContext["restaurant_id"],
		"orderid":         TestContext["order_id"],
		"userid":          "",
		"customerid":      "",
		"tenantid":        "",
		"postid":          TestContext["post_id"],
		"addressid":       TestContext["address_id"],
		"customeremail":   TestContext["email"],
		"owneremail":      fmt.Sprintf("e2e-owner-%d@example.com", time.Now().Unix()),
		"agentemail":      fmt.Sprintf("e2e-agent-%d@example.com", time.Now().Unix()),
		"email":           TestContext["email"],
		"password":        "password123",
		"accesstoken":     TestContext["customer_token"],
		"token":           TestContext["customer_token"],
		"restaurantname":  "E2E Sweep Kitchen",
	}
	reVar := regexp.MustCompile(`\{\{([^}]+)\}\}`)
	subst := func(path string) string {
		return reVar.ReplaceAllStringFunc(path, func(m string) string {
			key := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(m[2:len(m)-2], "_", ""), "-", ""))
			if v, ok := vals[key]; ok && v != "" {
				return v
			}
			// uuid fallback for any ID-like key
			if strings.Contains(key, "id") {
				return "1"
			}
			return "1"
		})
	}

	token := TestContext["customer_token"]
	sweepFail := 0

	fmt.Println(colorBold + colorCyan + fmt.Sprintf("\n--- Phase: Postman Sweep (%d endpoints) ---", len(endpoints)) + colorReset)

	for _, ep := range endpoints {
		path := ep.Raw
		for _, marker := range []string{"{{baseUrl}}", "{{baseURL}}", "{{gatewayUrl}}"} {
			path = strings.ReplaceAll(path, marker, "")
		}
		if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
			idx := strings.Index(path, "://")
			if idx >= 0 {
				rest := path[idx+3:]
				slash := strings.Index(rest, "/")
				if slash >= 0 {
					path = rest[slash:]
				} else {
					path = "/"
				}
			}
		}
		path = subst(path)
		path = strings.ReplaceAll(path, " ", "%20")
		base := targetFor(path)
		url := base + path
		// Skip invalid URLs with wrong port concatenation
		if strings.Contains(url, ":81071") {
			continue
		}
		tmo := 10 * time.Second
		if strings.Contains(url, "/stream") {
			tmo = StreamTimeout
		}
		status, text, err := doRequest(ep.Method, url, nil, token, nil, tmo)
		if err != nil {
			status = 0
			text = err.Error()
		}
		// Accept any non-5xx and non-connection-error as pass
		ok := status < 500 && status != 0
		if !ok {
			sweepFail++
			fmt.Printf(colorRed+"[FAIL] sweep %s %s -> %d :: %s\n       body: %s\n"+colorReset, ep.Method, url, status, ep.Name, truncate(text, 200))
		} else {
			fmt.Printf("[PASS] sweep %s %s -> %d :: %s\n", ep.Method, url, status, ep.Name)
		}
		_ = status
	}
	fmt.Printf("sweep complete: %d endpoints probed, %d server errors\n", len(endpoints), sweepFail)
}