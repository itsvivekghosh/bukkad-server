package service

import (
	"math"
	"math/big"
)

// ---- Helper math functions ----

func priceCalculatorSubtotal(price float64, quantity int) float64 {
	return roundToTwoDecimals(price * float64(quantity))
}

func priceCalculatorTax(subtotal float64) float64 {
	return roundToTwoDecimals(subtotal * 0.05) // 5% tax
}

func roundToTwoDecimals(v float64) float64 {
	return math.Round(v*100) / 100
}

// BigDecimal-style money helpers.
var (
	HUNDRED = big.NewFloat(100)
)