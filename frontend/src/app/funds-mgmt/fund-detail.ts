import {CommonModule} from '@angular/common';
import {Component, computed, inject, signal} from '@angular/core';
import {ActivatedRoute, RouterLink} from '@angular/router';
import {FundOverview, FundTxn, FundTxnType} from './fund.model';
import {FundService} from './fund.service';
import {MatSnackBar} from '@angular/material/snack-bar';

@Component({
  selector: 'app-fund-detail',
  standalone: true,
  imports: [CommonModule, RouterLink],
  templateUrl: './fund-detail-page.html',
})
export class FundDetail {
  private readonly route = inject(ActivatedRoute);
  private readonly fundService = inject(FundService);
  private snackBar = inject(MatSnackBar);

  protected fundOverview = signal<FundOverview>({
    fundCode: '', fundName: '', fsmUrl: '', totalUnit: 0, totalInvested: 0,
    nav: null, navDate: null, marketValue: null, roi: null, annualizedReturn: null,
  });
  protected transactions = signal<FundTxn[]>([]);
  protected fundCode = signal<string>('');

  protected txnCount = computed(() => this.transactions().length);

  // display-only sum; units, invested, value and returns come from the backend overview
  protected totalSalesCharge = computed(() =>
    this.transactions().reduce((sum, t) => sum + t.salesCharge, 0)
  );

  // form preview signals
  protected netInvestmentPreview = signal<number>(0);
  protected totalAmountPreview = signal<number>(0);

  ngOnInit() {
    this.route.paramMap.subscribe(params => {
      const fundCode = (params.get('code') ?? '').toUpperCase();
      this.fundCode.set(fundCode);
      this.loadFundOverview(fundCode);
      this.loadFundTxns(fundCode);
    });
  }

  private loadFundOverview(fundCode: string) {
    this.fundService.getFundOverviewByFundCode(fundCode).subscribe({
      next: data => {
        this.fundOverview.set(data)
      },
      error: err => console.log(err)
    })
  }

  private loadFundTxns(fundCode: string) {
    this.fundService.getFundTxnByFundCode(fundCode).subscribe(
      {
        next: data => {
          this.transactions.set(data.content ?? [])
        },
        error: err => console.log(err)
      }
    );
  }

  protected onUnitInput(unit: string, unitPrice: string) {
    const netInvestmentAmount = (Number(unit) || 0) * (Number(unitPrice) || 0);
    this.netInvestmentPreview.set(netInvestmentAmount);
    this.totalAmountPreview.set(netInvestmentAmount);
  }

  protected onSalesChargeInput(unit: string, unitPrice: string, salesCharge: string) {
    const netInvestmentAmount = (Number(unit) || 0) * (Number(unitPrice) || 0);
    this.netInvestmentPreview.set(netInvestmentAmount);
    this.totalAmountPreview.set(netInvestmentAmount + (Number(salesCharge) || 0));
  }

  protected resetPreview() {
    this.netInvestmentPreview.set(0);
    this.totalAmountPreview.set(0);
  }

  protected addTxn(
    txnDate: string,
    txnType: string,
    unit: string,
    unitPrice: string,
    salesCharge: string,
    remark: string
  ) {
    console.log("clicked")
    if (!txnDate || !unit || !unitPrice) {
      console.log("field not entered")
      return;
    }

    const unitNum = Number(unit);
    const unitPriceNum = Number(unitPrice);
    const salesChargeNum = Number(salesCharge) || 0;
    const netInvestmentAmount = unitNum * unitPriceNum;
    const totalAmount = netInvestmentAmount + salesChargeNum;

    if (unitNum <= 0) return;

    const newTxn: FundTxn = {
      id: crypto.randomUUID(),
      fundCode: this.fundCode(),
      txnDate,
      txnType: txnType as FundTxnType,
      unit: unitNum,
      unitPrice: unitPriceNum,
      salesCharge: salesChargeNum,
      netInvestmentAmount: netInvestmentAmount,
      totalAmount: totalAmount,
      remark: remark?.trim() || '',
    };
    this.fundService.addFundTxn(newTxn.fundCode, newTxn).subscribe({
      next: () => {
        this.snackBar.open('Create Fund Txn Successful', 'OK', {
          duration: 3000,
          verticalPosition: 'top'
        });
        this.loadFundTxns(this.fundCode());
        this.loadFundOverview(this.fundCode());
      },
      error: (error) => {
        console.log(error);
      }
    })
  }
}
