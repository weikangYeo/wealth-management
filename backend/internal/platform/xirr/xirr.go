package xirr

import "math"

// CashFlow used to calculate XIRR, positive value indicate money that come in (e.g. SELL, DIVIDEND), negative value indicate money that come out from pocket (e.g. BUY, fee)
type CashFlow struct {
	Value float64
	// using float because XIRR is just an estimation
	YearFromFirstInvestment float64
}

func npv(cashFlows []CashFlow, rate float64) float64 {
	var result float64
	for _, c := range cashFlows {
		result += c.Value / math.Pow(1+rate, c.YearFromFirstInvestment)
	}
	return result
}

// Rate calculate base on XIRR formula, referred "npv-and-xirr.md" for more details. using *float because we need nil to represent N/A annualize return case
func Rate(cashFlows []CashFlow) *float64 {
	if len(cashFlows) == 0 {
		// no cash flow
		return nil
	}
	// below are trying to find the rate that can make npv = 0 (XIRR)
	// using root finding (binary search), so it would be O(logN) time complexity
	// first set a boundary for starting ceiling and floor, FYI 1 = 100 %,
	low, high := -0.99, 10.0
	// edge case check, by right npv(extreme low) should return positive value, and npv(extreme high) should return negative
	// so if they are in both side, mean it is a zero cost stock or stock without value case (referred npv-and-xirr.md)
	npvLow, npvHigh := npv(cashFlows, low), npv(cashFlows, high)
	if (npvLow > 0) == (npvHigh > 0) {
		// no rate case
		return nil
	}
	// as long as gap close and smaller than toleranceNum, we consider it is close enough and we take the final rate
	const toleranceNum = 1e-7
	// binary search rate
	for i := 0; i < 100 && high-low > toleranceNum; i++ {
		mid := (low + high) / 2
		midNpv := npv(cashFlows, mid)
		if midNpv > 0 {
			// npv beat rate, mean rate is higher
			low = mid
		} else {
			high = mid
		}
	}
	r := (low + high) / 2
	return &r
}
