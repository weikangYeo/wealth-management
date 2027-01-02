package fund

import (
	"slices"
	"time"
	"wealth-management/internal/platform/xirr"

	"github.com/cockroachdb/apd/v3"
)

// computeOverview builds a fund's overview from its txns and latest NAV. latest is nil when the fund has no price
// history yet: every price-dependent field (NAV, market value, ROI, annualized return) is then nil, not 0.
func computeOverview(fund Fund, txns []Txn, latest *PriceHistory, now time.Time) (Overview, error) {
	totalUnit, err := getTotalUnit(txns)
	if err != nil {
		return Overview{}, err
	}
	invested, sellProceeds, err := getCashTotals(txns)
	if err != nil {
		return Overview{}, err
	}
	overview := Overview{
		FundCode:      fund.FundCode,
		FundName:      fund.Name,
		FsmURL:        fund.FsmURL,
		TotalUnit:     *totalUnit,
		TotalInvested: *invested,
	}
	if latest == nil {
		return overview, nil
	}
	nav := latest.Nav
	navDate := latest.PriceDate
	marketValue, err := getTotalNav(totalUnit, &nav)
	if err != nil {
		return Overview{}, err
	}
	roi, err := getRoi(marketValue, sellProceeds, invested)
	if err != nil {
		return Overview{}, err
	}
	annualizedReturn, err := getAnnualizedReturn(txns, marketValue, now)
	if err != nil {
		return Overview{}, err
	}
	overview.Nav = &nav
	overview.NavDate = &navDate
	overview.MarketValue = marketValue
	overview.Roi = roi
	overview.AnnualizedReturn = annualizedReturn
	return overview, nil
}

func getAnnualizedReturn(txns []Txn, totalNav *apd.Decimal, today time.Time) (*float64, error) {
	if len(txns) == 0 {
		return nil, nil
	}
	firstInvestmentDate := slices.MinFunc(txns, func(a, b Txn) int { return a.TxnDate.Compare(b.TxnDate) }).TxnDate
	if today.Sub(firstInvestmentDate) < 365*24*time.Hour {
		// the whole holding < 1 year which could cause wrong annualized representation
		return nil, nil
	}
	cashFlows, err := toCashFlow(txns, totalNav, today, firstInvestmentDate)
	if err != nil {
		return nil, err
	}

	return xirr.Rate(cashFlows), nil
}

func toCashFlow(txns []Txn, totalNav *apd.Decimal, today time.Time, firstInvestmentDate time.Time) ([]xirr.CashFlow, error) {
	var cashFlows []xirr.CashFlow
	for _, t := range txns {
		// included fee
		amount, err := t.TotalAmount.Float64()
		if err != nil {
			return nil, err
		}
		c := xirr.CashFlow{
			Value:                   amount,
			YearFromFirstInvestment: t.TxnDate.Sub(firstInvestmentDate).Hours() / 24 / 365,
		}
		// spend money, set as negative value
		if t.TxnType == "BUY" {
			c.Value = c.Value * -1
		}
		cashFlows = append(cashFlows, c)
	}
	holding, err := totalNav.Float64()
	if err != nil {
		return nil, err
	}
	cashFlows = append(cashFlows, xirr.CashFlow{
		Value:                   holding,
		YearFromFirstInvestment: today.Sub(firstInvestmentDate).Hours() / 24 / 365,
	})
	return cashFlows, nil

}

// getTotalUnit: BUY and REINVESTED add units, SELL removes them (units are stored positive).
func getTotalUnit(txns []Txn) (*apd.Decimal, error) {
	ctx := apd.BaseContext.WithPrecision(14)
	sum := new(apd.Decimal)
	for _, t := range txns {
		var err error
		if t.TxnType == "SELL" {
			_, err = ctx.Sub(sum, sum, &t.Unit)
		} else {
			_, err = ctx.Add(sum, sum, &t.Unit)
		}
		if err != nil {
			return nil, err
		}
	}
	return sum, nil
}

// getCashTotals returns the cash put in (sum of BUY totalAmount, sales charge included) and the cash taken out
// (sum of SELL totalAmount, after fee). REINVESTED moves no cash: its return shows up as extra units instead.
func getCashTotals(txns []Txn) (invested, sellProceeds *apd.Decimal, err error) {
	ctx := apd.BaseContext.WithPrecision(14)
	invested, sellProceeds = new(apd.Decimal), new(apd.Decimal)
	for _, t := range txns {
		switch t.TxnType {
		case "BUY":
			_, err = ctx.Add(invested, invested, &t.TotalAmount)
		case "SELL":
			_, err = ctx.Add(sellProceeds, sellProceeds, &t.TotalAmount)
		}
		if err != nil {
			return nil, nil, err
		}
	}
	return invested, sellProceeds, nil
}

// getTotalNav is the market value: units × NAV. nil when there is no NAV yet.
func getTotalNav(totalUnit *apd.Decimal, nav *apd.Decimal) (*apd.Decimal, error) {
	if nav == nil {
		return nil, nil
	}
	ctx := apd.BaseContext.WithPrecision(14)
	totalNav := new(apd.Decimal)
	if _, err := ctx.Mul(totalNav, totalUnit, nav); err != nil {
		return nil, err
	}
	return totalNav, nil
}

// getRoi = (marketValue + sellProceeds − invested) / invested. This equals stock's (unrealized + realized) / totalInvested:
// unrealized + realized = (value − remaining cost) + (proceeds − sold cost), and remaining + sold cost = invested.
// nil when the value is unknown (no NAV) or nothing was invested.
func getRoi(marketValue, sellProceeds, invested *apd.Decimal) (*apd.Decimal, error) {
	if marketValue == nil || invested.IsZero() {
		return nil, nil
	}
	ctx := apd.BaseContext.WithPrecision(14)
	result := new(apd.Decimal)
	if _, err := ctx.Add(result, marketValue, sellProceeds); err != nil {
		return nil, err
	}
	if _, err := ctx.Sub(result, result, invested); err != nil {
		return nil, err
	}
	if _, err := ctx.Quo(result, result, invested); err != nil {
		return nil, err
	}
	return result, nil
}
