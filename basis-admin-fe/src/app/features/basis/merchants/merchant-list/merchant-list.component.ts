import { Component, OnInit } from '@angular/core';
import { Router } from '@angular/router';
import { MerchantService, Merchant } from '../../../../core/services/merchant.service';

@Component({
  selector: 'app-merchant-list',
  templateUrl: './merchant-list.component.html',
  styleUrls: ['./merchant-list.component.css']
})
export class MerchantListComponent implements OnInit {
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
        this.merchants = res.payload || [];
        this.loading = false;
      },
      error: (err: any) => {
        console.error('Failed to load merchants, using mock data for demo', err);
        // Fallback for demonstration when backend is not running
        this.merchants = [
          { id: 'mer_123', name: 'Global Mart', slug: 'global-mart', status: 'active', created_at: Math.floor(Date.now() / 1000) },
          { id: 'mer_456', name: 'Coffee Co', slug: 'coffee-co', status: 'onboarding', created_at: Math.floor(Date.now() / 1000) }
        ];
        this.loading = false;
      }
    });
  }

  addMerchant(): void {
    this.router.navigate(['/basis/merchants/new']);
  }

  viewMerchant(id: string | undefined): void {
    if (id) {
      this.router.navigate(['/basis/merchants', id]);
    }
  }
}
