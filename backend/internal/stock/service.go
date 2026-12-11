package stock

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/cockroachdb/apd/v3"
)

// Service is the stock package's exported read API. Other packages (e.g. portfolio) use it instead of the repository,
// so stock rules (position, ROI, nil price handling) have exactly one definition.
type Service struct {
	repo *repository
}

// NewService is for callers outside this package (e.g. portfolio).
func NewService(db *sql.DB) *Service {
	return newService(newStockRepository(db))
}

// newService is used by stock's own route, so the handler and service share one repository.
func newService(stockRepo *repository) *Service {
	return &Service{repo: stockRepo}
}

// GetOverviews loads every stock with its txns, dividends and latest price (one query each, no N+1),
// and computes each stock's overview.
func (s *Service) GetOverviews(now time.Time) ([]Overview, error) {
	stocks, err := s.repo.getAllStocks()
	if err != nil {
		return nil, fmt.Errorf("get all stocks: %w", err)
	}
	txns, err := s.repo.getAllTxn()
	if err != nil {
		return nil, fmt.Errorf("get all stock txn: %w", err)
	}
	divs, err := s.repo.getAllDividend()
	if err != nil {
		return nil, fmt.Errorf("get all dividends: %w", err)
	}
	latestPrices, err := s.repo.getAllStockLatestPrice()
	if err != nil {
		return nil, fmt.Errorf("get latest prices: %w", err)
	}
	txnByStockName := make(map[string][]Txn)
	for _, t := range txns {
		// append will "append" t to `txnByStockName[t.StockName]` collection, then assign (replace) to txnByStockName[t.StockName]
		txnByStockName[t.StockName] = append(txnByStockName[t.StockName], t)
	}
	divByStockName := make(map[string][]Dividend)
	for _, d := range divs {
		divByStockName[d.StockName] = append(divByStockName[d.StockName], d)
	}
	priceByStockName := make(map[string]apd.Decimal)
	for _, d := range latestPrices {
		priceByStockName[d.StockName] = d.LastDonePrice
	}
	// length 0 (no item), but capacity = size of stock to avoid resize in iteration
	overviews := make([]Overview, 0, len(stocks))
	for _, st := range stocks {
		var price *apd.Decimal
		if val, ok := priceByStockName[st.StockName]; ok {
			price = &val
		}
		overview, err := computeOverview(st, txnByStockName[st.StockName], divByStockName[st.StockName], price, now)
		if err != nil {
			return nil, fmt.Errorf("compute overview for %s: %w", st.StockName, err)
		}
		overviews = append(overviews, overview)
	}
	return overviews, nil
}

// GetOverview computes one stock's overview. It returns an error wrapping sql.ErrNoRows when the stock doesn't exist.
// A missing latest price is not an error: the price-dependent fields become nil.
func (s *Service) GetOverview(stockName string, now time.Time) (Overview, error) {
	st, err := s.repo.getStockByStockName(stockName)
	if err != nil {
		return Overview{}, fmt.Errorf("get stock %s: %w", stockName, err)
	}
	txns, err := s.repo.getStockTxnByStockName(stockName)
	if err != nil {
		return Overview{}, fmt.Errorf("get txns for %s: %w", stockName, err)
	}
	dividends, err := s.repo.getDividendByStockName(stockName)
	if err != nil {
		return Overview{}, fmt.Errorf("get dividends for %s: %w", stockName, err)
	}
	price, err := s.repo.getLatestPriceByStockName(stockName)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Overview{}, fmt.Errorf("get latest price for %s: %w", stockName, err)
	}
	overview, err := computeOverview(st, txns, dividends, price, now)
	if err != nil {
		return Overview{}, fmt.Errorf("compute overview for %s: %w", stockName, err)
	}
	return overview, nil
}
