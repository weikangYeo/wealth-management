export type FundTxnType = 'BUY' | 'SELL' | 'REINVESTED';

export interface Fund {
  fundCode: string;
  name: string;
  fsmUrl: string;
  scrapeParamValue?: string;
}

export interface FundTxn extends FundTxnReq{
  id?: string;
  fundCode: string;
  netInvestmentAmount?: number;
  totalAmount?: number;
}

export interface FundTxnReq {
  txnDate: string;
  unit: number;
  unitPrice: number;
  salesCharge: number;
  txnType: FundTxnType;
  remark: string;
}

export interface FundPriceHistory {
  fundCode: string;
  priceDate: string;
  nav: number;
}

// Mirrors backend fund.Overview. Price-dependent fields are null when the fund has no NAV yet.
export interface FundOverview {
  fundCode: string;
  fundName: string;
  fsmUrl: string;
  totalUnit: number;
  totalInvested: number;
  nav: number | null;
  navDate: string | null;
  marketValue: number | null;
  roi: number | null;
  annualizedReturn: number | null;
}
