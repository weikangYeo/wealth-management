package fund

import (
	"github.com/cockroachdb/apd/v3"
)

// todo put it to Fund aggregator api
func computeOverview(fund Fund, txns []Txn, latestPriceHistory PriceHistory) (Overview, error) {
	totalAmount, err := getTotalAmount(txns)
	if err != nil {
		return Overview{}, err
	}
	totalUnit, err := getTotalUnit(txns)
	if err != nil {
		return Overview{}, err
	}
	latestPrice := latestPriceHistory.Nav
	totalNav, err := getTotalNav(totalUnit, &latestPrice)
	if err != nil {
		return Overview{}, err
	}
	roi, err := getRoi(totalNav, totalAmount)
	if err != nil {
		return Overview{}, err
	}

	return Overview{
		FundCode:    fund.FundCode,
		FundName:    fund.Name,
		TotalAmount: totalAmount,
		TotalUnit:   totalUnit,
		TotalNav:    totalNav,
		Roi:         roi,
		NavDate:     latestPriceHistory.PriceDate,
	}, nil
}

func getTotalUnit(txns []Txn) (*apd.Decimal, error) {
	ctx := apd.BaseContext.WithPrecision(14)
	sum := new(apd.Decimal)
	for _, t := range txns {
		if _, err := ctx.Add(sum, sum, &t.Unit); err != nil {
			return nil, err
		}
	}
	return sum, nil
}

func getTotalAmount(txns []Txn) (*apd.Decimal, error) {
	ctx := apd.BaseContext.WithPrecision(14)
	sum := new(apd.Decimal)
	for _, t := range txns {
		if _, err := ctx.Add(sum, sum, &t.TotalAmount); err != nil {
			return nil, err
		}
	}
	return sum, nil
}

func getTotalNav(totalUnit *apd.Decimal, latestPrice *apd.Decimal) (*apd.Decimal, error) {
	ctx := apd.BaseContext.WithPrecision(14)
	totalNav := new(apd.Decimal)
	if _, err := ctx.Mul(totalNav, totalUnit, latestPrice); err != nil {
		return nil, err
	}
	return totalNav, nil
}

// this is rather simple because value already been calculated
func getRoi(totalNav *apd.Decimal, totalAmount *apd.Decimal) (*apd.Decimal, error) {
	result := new(apd.Decimal)
	ctx := apd.BaseContext.WithPrecision(14)
	if _, err := ctx.Sub(result, totalNav, totalAmount); err != nil {
		return nil, err
	}
	if _, err := ctx.Quo(result, result, totalAmount); err != nil {
		return nil, err
	}
	return result, nil
}
