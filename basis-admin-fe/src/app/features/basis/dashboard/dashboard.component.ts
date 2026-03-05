import { Component, OnInit } from '@angular/core';
import { Router } from '@angular/router';
import { MerchantService, Merchant } from '../../../core/services/merchant.service';

@Component({
  selector: 'app-basis-dashboard',
  templateUrl: './dashboard.component.html',
  styleUrls: ['./dashboard.component.css']
})
export class BasisDashboardComponent implements OnInit {
  merchants: Merchant[] = [];
  loading = true;

  constructor(private merchantService: MerchantService, private router: Router) {}

  ngOnInit(): void {
    this.loadMerchants();
  }

  loadMerchants(): void {
    this.loading = true;
    this.merchantService.getMerchants().subscribe({
      next: (res: {payload: Merchant[]}) => {
        // Show up to 5 most recent merchants on the dashboard
        this.merchants = (res.payload || []).slice(0, 5);
        this.loading = false;
      },
      error: (err: any) => {
        console.error('Failed to load merchants for dashboard', err);
        this.loading = false;
      }
    });
  }

  viewMerchant(id: string | undefined): void {
    if (id) {
      this.router.navigate(['/basis/merchants', id]);
    }
  }

  createMerchant(): void {
    this.router.navigate(['/basis/merchants/new']);
  }
}
