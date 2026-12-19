// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package schema

import (
	"math/big"
	"math/rand"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestDecimalAgreesWithRat holds decimal to math/big's exact arithmetic,
// which the library Airframe used before compared numbers with.
func TestDecimalAgreesWithRat(t *testing.T) {
	nums := []string{
		"0", "-0", "0.0", "0e5", "1", "-1", "1.0", "10e-1", "100", "1e2", "1E+2", "0.001", "1e-3",
		"360", "360.0000001", "359.9999999", "1000", "1001", "-1234.5", "12345678901234567890",
		"12345678901234567891", "9007199254740993", "9007199254740992", "1.5e300", "2e21", "1e-7", "0.5",
	}
	r := rand.New(rand.NewSource(7))
	for i := 0; i < 3000; i++ {
		var s string
		switch i % 3 {
		case 0:
			s = strconv.FormatFloat((r.Float64()-0.5)*float64(r.Intn(2000)), 'g', -1, 64)
		case 1:
			s = strconv.FormatInt(r.Int63n(2000)-1000, 10)
		default:
			s = strconv.FormatFloat(r.NormFloat64()*1e5, 'e', r.Intn(8), 64)
		}
		nums = append(nums, s)
	}
	for _, a := range nums {
		da, ok := parseDecimal(a)
		require.True(t, ok, a)
		ra, _ := new(big.Rat).SetString(a)
		require.Equal(t, ra.IsInt(), da.isInt(), a)
		for _, b := range nums[:60] {
			db, _ := parseDecimal(b)
			rb, _ := new(big.Rat).SetString(b)
			require.Equal(t, ra.Cmp(rb), da.cmp(db), "%s vs %s", a, b)
		}
		want, _ := ra.Float64()
		require.Equal(t, want, float(a), a)
	}
	for _, bad := range []string{"", "-", "x", "1.2.3", "1e", "1ex", ".5", "1e+-2"} {
		_, ok := parseDecimal(bad)
		require.False(t, ok, bad)
	}
}

func TestNumberRoundTripsWithoutChangingDecimalValue(t *testing.T) {
	for _, original := range []string{"0.1", "1.50", "1e0", "-0.0", "0e9999999999999999999999"} {
		decoded, _ := strconv.ParseFloat(original, 64)
		require.True(t, NumberRoundTrips(original, decoded), original)
	}
	for _, original := range []string{"1.00000000000000000001", "-9007199254740993", "1e-10000", "invalid", "01", "1.", "+1", "1e", "[0]"} {
		decoded, _ := strconv.ParseFloat(original, 64)
		require.False(t, NumberRoundTrips(original, decoded), original)
	}
	require.False(t, NumberRoundTrips("1", 2))
}
