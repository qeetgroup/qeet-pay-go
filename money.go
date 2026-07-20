package qeetpay

import "math"

// Money in Qeet Pay is always an integer count of the currency's minor unit —
// paise for INR, cents for USD — carried in int64 fields named with a *Minor
// suffix (AmountMinor, GrossMinor, TaxMinor, …). This avoids the rounding
// errors of float amounts. The helpers below convert to and from the major unit
// for display only; do arithmetic on the minor-unit integers.

// RupeesToMinor converts a major-unit amount (e.g. rupees) to minor units
// (paise), rounding to the nearest minor unit. RupeesToMinor(1500.50) == 150050.
func RupeesToMinor(major float64) int64 {
	return int64(math.Round(major * 100))
}

// MinorToRupees converts minor units (paise) to a major-unit float for display.
// MinorToRupees(150050) == 1500.50. Do not use the result for further money
// arithmetic — keep computing on the minor-unit integers.
func MinorToRupees(minor int64) float64 {
	return float64(minor) / 100
}
