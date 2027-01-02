package fund

import (
	"math"
	"testing"
	"time"

	"github.com/cockroachdb/apd/v3"
)

func unitTxn(txnType string, unit int64) Txn {
	return Txn{TxnType: txnType, Unit: *apd.New(unit, 0)}
}

// assertDecimal compares two nullable decimals; nil only equals nil.
func assertDecimal(t *testing.T, want, got *apd.Decimal) {
	t.Helper()
	if want == nil || got == nil {
		if want != got {
			t.Fatalf("want %v, got %v", want, got)
		}
		return
	}
	if want.Cmp(got) != 0 {
		t.Errorf("want %s, got %s", want, got)
	}
}

func TestGetTotalUnit(t *testing.T) {
	tests := []struct {
		name string
		txns []Txn
		want *apd.Decimal
	}{
		{name: "no txns", txns: nil, want: apd.New(0, 0)},
		{name: "buys add", txns: []Txn{unitTxn("BUY", 100), unitTxn("BUY", 200)}, want: apd.New(300, 0)},
		{name: "reinvested adds units", txns: []Txn{unitTxn("BUY", 100), unitTxn("REINVESTED", 5)}, want: apd.New(105, 0)},
		{name: "sell subtracts", txns: []Txn{unitTxn("BUY", 300), unitTxn("SELL", 120)}, want: apd.New(180, 0)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := getTotalUnit(tc.txns)
			if err != nil {
				t.Fatal(err)
			}
			assertDecimal(t, tc.want, got)
		})
	}
}

func TestGetCashTotals(t *testing.T) {
	txns := []Txn{
		fundTxn(ymd(2025, time.January, 1), "BUY", 1000),
		fundTxn(ymd(2025, time.June, 1), "BUY", 500),
		fundTxn(ymd(2025, time.July, 1), "REINVESTED", 0),
		fundTxn(ymd(2026, time.January, 1), "SELL", 400),
	}
	invested, sellProceeds, err := getCashTotals(txns)
	if err != nil {
		t.Fatal(err)
	}
	assertDecimal(t, apd.New(1500, 0), invested)
	assertDecimal(t, apd.New(400, 0), sellProceeds)
}

func TestGetTotalNav(t *testing.T) {
	got, err := getTotalNav(apd.New(300, 0), apd.New(25, -1))
	if err != nil {
		t.Fatal(err)
	}
	assertDecimal(t, apd.New(750, 0), got)

	got, err = getTotalNav(apd.New(300, 0), nil)
	if err != nil {
		t.Fatal(err)
	}
	assertDecimal(t, nil, got)
}

func TestGetRoi(t *testing.T) {
	tests := []struct {
		name                                string
		marketValue, sellProceeds, invested *apd.Decimal
		want                                *apd.Decimal
	}{
		{name: "doubled", marketValue: apd.New(1000, 0), sellProceeds: apd.New(0, 0), invested: apd.New(500, 0), want: apd.New(1, 0)},
		{name: "loss", marketValue: apd.New(400, 0), sellProceeds: apd.New(0, 0), invested: apd.New(500, 0), want: apd.New(-2, -1)},
		// (605 + 500 - 1000) / 1000 = 0.105
		{name: "partial sell counts proceeds", marketValue: apd.New(605, 0), sellProceeds: apd.New(500, 0), invested: apd.New(1000, 0), want: apd.New(105, -3)},
		// everything sold: value 0, proceeds 1100 on 1000 invested
		{name: "fully sold", marketValue: apd.New(0, 0), sellProceeds: apd.New(1100, 0), invested: apd.New(1000, 0), want: apd.New(1, -1)},
		{name: "no nav -> nil", marketValue: nil, sellProceeds: apd.New(0, 0), invested: apd.New(500, 0), want: nil},
		{name: "nothing invested -> nil", marketValue: apd.New(500, 0), sellProceeds: apd.New(0, 0), invested: apd.New(0, 0), want: nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := getRoi(tc.marketValue, tc.sellProceeds, tc.invested)
			if err != nil {
				t.Fatal(err)
			}
			assertDecimal(t, tc.want, got)
		})
	}
}

func TestComputeOverview(t *testing.T) {
	fund := Fund{FundCode: "F1", Name: "Fund One", FsmURL: "https://example.com"}
	txns := []Txn{
		{TxnDate: ymd(2025, time.January, 1), TxnType: "BUY", Unit: *apd.New(1000, 0), TotalAmount: *apd.New(1000, 0)},
		{TxnDate: ymd(2026, time.January, 1), TxnType: "REINVESTED", Unit: *apd.New(100, 0), TotalAmount: *apd.New(0, 0)},
	}
	now := ymd(2027, time.January, 1)

	t.Run("no nav -> price-dependent fields nil", func(t *testing.T) {
		got, err := computeOverview(fund, txns, nil, now)
		if err != nil {
			t.Fatal(err)
		}
		assertDecimal(t, apd.New(1100, 0), &got.TotalUnit)
		assertDecimal(t, apd.New(1000, 0), &got.TotalInvested)
		if got.Nav != nil || got.NavDate != nil || got.MarketValue != nil || got.Roi != nil || got.AnnualizedReturn != nil {
			t.Errorf("want all price-dependent fields nil, got %+v", got)
		}
	})

	t.Run("with nav", func(t *testing.T) {
		latest := &PriceHistory{FundCode: "F1", PriceDate: ymd(2026, time.December, 31), Nav: *apd.New(1, 0)}
		got, err := computeOverview(fund, txns, latest, now)
		if err != nil {
			t.Fatal(err)
		}
		assertDecimal(t, apd.New(1100, 0), got.MarketValue) // 1100 units × 1.00
		assertDecimal(t, apd.New(1, -1), got.Roi)           // (1100 − 1000) / 1000
		if got.NavDate == nil || !got.NavDate.Equal(latest.PriceDate) {
			t.Errorf("want navDate %v, got %v", latest.PriceDate, got.NavDate)
		}
		// single BUY of 1000 at year 0, worth 1100 at year 2: sqrt(1.1) − 1
		if got.AnnualizedReturn == nil || math.Abs(*got.AnnualizedReturn-0.0488088) > 1e-6 {
			t.Errorf("want annualized ≈ 0.0488088, got %v", got.AnnualizedReturn)
		}
	})
}

func ymd(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// fundTxn builds a txn; totalAmount is the cash that moved (0 for REINVESTED).
func fundTxn(date time.Time, txnType string, totalAmount int64) Txn {
	return Txn{TxnDate: date, TxnType: txnType, TotalAmount: *apd.New(totalAmount, 0)}
}

func TestGetAnnualizedReturn(t *testing.T) {
	// 2025-01-01 -> 2026-01-01 -> 2027-01-01 are exactly 365 days apart, so years are exactly 0, 1, 2.
	jan25, jan26, jan27 := ymd(2025, time.January, 1), ymd(2026, time.January, 1), ymd(2027, time.January, 1)
	tests := []struct {
		name string
		txns []Txn
		nav  int64 // current market value of the holding
		// want is nil when annualized return should be N/A. Expected values are solved by hand, not copied from code.
		want  *float64
		today time.Time
	}{
		{
			name:  "no txns -> nil",
			txns:  nil,
			nav:   0,
			today: jan27,
		},
		{
			name:  "held under 1 year -> nil",
			txns:  []Txn{fundTxn(ymd(2026, time.June, 1), "BUY", 1000)},
			nav:   1030,
			today: jan27,
		},
		{
			name:  "exactly 1 year, single buy: 1000 -> 1100 is 10%",
			txns:  []Txn{fundTxn(jan26, "BUY", 1000)},
			nav:   1100,
			want:  ptr(0.10),
			today: jan27,
		},
		{
			name:  "single buy, 2 years: sqrt(1.1)-1",
			txns:  []Txn{fundTxn(jan25, "BUY", 1000)},
			nav:   1100,
			want:  ptr(0.0488088),
			today: jan27,
		},
		{
			// docs/npv-and-xirr.md example: -100 - 100/(1+r) + 400/(1+r)^2 = 0 -> 1+r = 1.5615528.
			// The second BUY is 365 days after the first, so it must be year 1 (catches a /360 typo).
			name:  "two buys at different dates (docs example)",
			txns:  []Txn{fundTxn(jan25, "BUY", 100), fundTxn(jan26, "BUY", 100)},
			nav:   400,
			want:  ptr(0.5615528),
			today: jan27,
		},
		{
			// -1000 + 500/x + 605/x^2 = 0 -> 1000x^2 - 500x - 605 = 0 -> x = 1.0670067. SELL is cash in.
			name:  "partial sell is a positive cash flow",
			txns:  []Txn{fundTxn(jan25, "BUY", 1000), fundTxn(jan26, "SELL", 500)},
			nav:   605,
			want:  ptr(0.0670067),
			today: jan27,
		},
		{
			// REINVESTED moves no cash (totalAmount 0); its return is already inside the higher nav.
			name:  "reinvested txn adds no cash flow",
			txns:  []Txn{fundTxn(jan25, "BUY", 1000), fundTxn(jan26, "REINVESTED", 0)},
			nav:   1100,
			want:  ptr(0.0488088),
			today: jan27,
		},
		{
			name:  "nothing ever paid -> nil (no rate makes NPV zero)",
			txns:  []Txn{fundTxn(jan25, "REINVESTED", 0)},
			nav:   500,
			today: jan27,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := getAnnualizedReturn(tc.txns, apd.New(tc.nav, 0), tc.today)
			if err != nil {
				t.Fatal(err)
			}
			if tc.want == nil {
				if got != nil {
					t.Fatalf("want nil, got %.8f", *got)
				}
				return
			}
			if got == nil {
				t.Fatalf("want %.8f, got nil", *tc.want)
			}
			if diff := math.Abs(*got - *tc.want); diff > 1e-6 {
				t.Errorf("want %.8f, got %.8f (diff %g)", *tc.want, *got, diff)
			}
		})
	}
}

func ptr(f float64) *float64 { return &f }
