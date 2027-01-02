package fund

import (
	"encoding/json"
	"fmt"
	"time"
	"wealth-management/internal/platform/decimal"

	"github.com/cockroachdb/apd/v3"
)

type Fund struct {
	FundCode         string `json:"fundCode"`
	Name             string `json:"name"`
	FsmURL           string `json:"fsmUrl"`
	ScrapeParamValue string `json:"scrapeParamValue"`
	Provider         string `json:"provider"`
}

type PriceHistory struct {
	FundCode  string      `json:"fundCode"`
	PriceDate time.Time   `json:"priceDate"`
	Nav       apd.Decimal `json:"nav"`
}

type Txn struct {
	ID                  string      `json:"id"`
	FundCode            string      `json:"fundCode"`
	TxnDate             time.Time   `json:"txnDate"`
	Unit                apd.Decimal `json:"unit"`
	UnitPrice           apd.Decimal `json:"unitPrice"`
	SalesCharge         apd.Decimal `json:"salesCharge"`
	NetInvestmentAmount apd.Decimal `json:"netInvestmentAmount"`
	TotalAmount         apd.Decimal `json:"totalAmount"`
	TxnType             string      `json:"txnType"`
	Remark              string      `json:"remark"`
}

type TxnRequest struct {
	TxnDate     time.Time   `json:"txnDate"`
	Unit        apd.Decimal `json:"unit"`
	UnitPrice   apd.Decimal `json:"unitPrice"`
	SalesCharge apd.Decimal `json:"salesCharge"`
	TxnType     string      `json:"txnType"`
	Remark      string      `json:"remark"`
}

type Overview struct {
	FundCode         string       `json:"fundCode"`
	FundName         string       `json:"fundName"`
	FsmURL           string       `json:"fsmUrl"`
	TotalUnit        apd.Decimal  `json:"totalUnit"`
	TotalInvested    apd.Decimal  `json:"totalInvested"` // sum of BUY totalAmount: cash put in, sales charge included
	Nav              *apd.Decimal `json:"nav"`           // latest NAV per unit; nil when there is no price yet
	NavDate          *time.Time   `json:"navDate"`
	MarketValue      *apd.Decimal `json:"marketValue"` // units × NAV
	Roi              *apd.Decimal `json:"roi"`
	AnnualizedReturn *float64     `json:"annualizedReturn"`
}

// MarshalJSON has a value receiver so it also runs when an Overview is passed by value (e.g. in a slice), and emits
// decimals as JSON numbers, with nil pointers as null.
func (o Overview) MarshalJSON() ([]byte, error) {
	type Alias Overview
	return json.Marshal(struct {
		TotalUnit     json.Number  `json:"totalUnit"`
		TotalInvested json.Number  `json:"totalInvested"`
		Nav           *json.Number `json:"nav"`
		MarketValue   *json.Number `json:"marketValue"`
		Roi           *json.Number `json:"roi"`
		Alias
	}{
		TotalUnit:     json.Number(o.TotalUnit.String()),
		TotalInvested: json.Number(o.TotalInvested.String()),
		Nav:           decimal.ToJSONNumber(o.Nav),
		MarketValue:   decimal.ToJSONNumber(o.MarketValue),
		Roi:           decimal.ToJSONNumber(o.Roi),
		Alias:         Alias(o),
	})
}

func (t *TxnRequest) UnmarshalJSON(data []byte) error {
	type Alias TxnRequest
	aux := &struct {
		TxnDate     string      `json:"txnDate"`
		Unit        json.Number `json:"unit"`
		UnitPrice   json.Number `json:"unitPrice"`
		SalesCharge json.Number `json:"salesCharge"`
		*Alias
	}{
		Alias: (*Alias)(t),
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	parsedTime, err := time.Parse("2006-01-02", aux.TxnDate)
	if err != nil {
		return err
	}
	t.TxnDate = parsedTime

	ctx := apd.BaseContext
	for _, f := range []struct {
		dst *apd.Decimal
		src json.Number
	}{
		{&t.Unit, aux.Unit},
		{&t.UnitPrice, aux.UnitPrice},
		{&t.SalesCharge, aux.SalesCharge},
	} {
		if _, _, err := ctx.SetString(f.dst, f.src.String()); err != nil {
			return err
		}
	}
	return nil
}

func (t *Txn) MarshalJSON() ([]byte, error) {
	type Alias Txn
	return json.Marshal(&struct {
		Unit                json.Number `json:"unit"`
		UnitPrice           json.Number `json:"unitPrice"`
		SalesCharge         json.Number `json:"salesCharge"`
		NetInvestmentAmount json.Number `json:"netInvestmentAmount"`
		TotalAmount         json.Number `json:"totalAmount"`
		*Alias
	}{
		Unit:                json.Number(t.Unit.String()),
		UnitPrice:           json.Number(t.UnitPrice.String()),
		SalesCharge:         json.Number(t.SalesCharge.String()),
		NetInvestmentAmount: json.Number(t.NetInvestmentAmount.String()),
		TotalAmount:         json.Number(t.TotalAmount.String()),
		Alias:               (*Alias)(t),
	})
}

// CalculateTxnTotals computes netInvestmentAmount = unit * unitPrice (value of units transacted), and totalAmount,
// the actual cash that moved: netInvestmentAmount + salesCharge on BUY (fee paid on top), netInvestmentAmount -
// salesCharge on SELL (a redemption fee reduces proceeds), or 0 on REINVESTED (no fresh cash changes hands).
func (t *Txn) CalculateTxnTotals(ctx *apd.Context) error {
	netInvestmentAmount := new(apd.Decimal)
	if _, err := ctx.Mul(netInvestmentAmount, &t.Unit, &t.UnitPrice); err != nil {
		return err
	}
	t.NetInvestmentAmount = *netInvestmentAmount

	totalAmount := new(apd.Decimal)
	switch t.TxnType {
	case "BUY":
		if _, err := ctx.Add(totalAmount, netInvestmentAmount, &t.SalesCharge); err != nil {
			return err
		}
	case "SELL":
		if _, err := ctx.Sub(totalAmount, netInvestmentAmount, &t.SalesCharge); err != nil {
			return err
		}
	case "REINVESTED":
		*totalAmount = *apd.New(0, 0)
	default:
		return fmt.Errorf("unknown txn type: %s", t.TxnType)
	}
	t.TotalAmount = *totalAmount
	return nil
}
