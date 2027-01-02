package fund

import (
	"database/sql"
	"fmt"
	"time"
)

// Service is the fund package's exported read API (same shape as stock.Service). Other packages (e.g. portfolio)
// use it instead of the repository, so fund rules (units incl. REINVESTED, cash invested, NAV value) have one definition.
type Service struct {
	repo *repository
}

// NewService is for callers outside this package (e.g. portfolio).
func NewService(db *sql.DB) *Service {
	return newService(newRepository(db))
}

// newService is used by fund's own route, so the handler and service share one repository.
func newService(repo *repository) *Service {
	return &Service{repo: repo}
}

// GetOverviews loads every fund with its txns and latest NAV (one query each, no N+1), and computes each overview.
func (s *Service) GetOverviews(now time.Time) ([]Overview, error) {
	funds, err := s.repo.getAllFunds()
	if err != nil {
		return nil, fmt.Errorf("get all funds: %w", err)
	}
	txns, err := s.repo.getAllTxn()
	if err != nil {
		return nil, fmt.Errorf("get all fund txn: %w", err)
	}
	navs, err := s.repo.getAllLatestNav()
	if err != nil {
		return nil, fmt.Errorf("get latest navs: %w", err)
	}
	txnByFundCode := make(map[string][]Txn)
	for _, t := range txns {
		txnByFundCode[t.FundCode] = append(txnByFundCode[t.FundCode], t)
	}
	navByFundCode := make(map[string]PriceHistory)
	for _, p := range navs {
		navByFundCode[p.FundCode] = p
	}
	overviews := make([]Overview, 0, len(funds))
	for _, f := range funds {
		var latest *PriceHistory
		if p, ok := navByFundCode[f.FundCode]; ok {
			latest = &p
		}
		overview, err := computeOverview(f, txnByFundCode[f.FundCode], latest, now)
		if err != nil {
			return nil, fmt.Errorf("compute overview for %s: %w", f.FundCode, err)
		}
		overviews = append(overviews, overview)
	}
	return overviews, nil
}

// GetOverview computes one fund's overview. It returns an error wrapping sql.ErrNoRows when the fund doesn't exist.
// A missing NAV is not an error: the price-dependent fields become nil.
func (s *Service) GetOverview(fundCode string, now time.Time) (Overview, error) {
	f, err := s.repo.getFundInfo(fundCode)
	if err != nil {
		return Overview{}, fmt.Errorf("get fund %s: %w", fundCode, err)
	}
	txns, err := s.repo.getFundTxnByFundCode(fundCode)
	if err != nil {
		return Overview{}, fmt.Errorf("get txns for %s: %w", fundCode, err)
	}
	latest, err := s.repo.getLatestNavByFundCode(fundCode)
	if err != nil {
		return Overview{}, fmt.Errorf("get latest nav for %s: %w", fundCode, err)
	}
	overview, err := computeOverview(f, txns, latest, now)
	if err != nil {
		return Overview{}, fmt.Errorf("compute overview for %s: %w", fundCode, err)
	}
	return overview, nil
}
