package dp_test

import (
	"algorithms/dp"
	"testing"
)

func TestDPKnapsack(t *testing.T) {
	profit := []int{4, 4, 7, 1}
	weight := []int{5, 2, 3, 1}
	capacity := 8

	expected := 12
	got := dp.DP(profit, weight, capacity)
	if got != expected {
		t.Fatalf("got: %d, wanted: %d", got, expected)
	}
}
