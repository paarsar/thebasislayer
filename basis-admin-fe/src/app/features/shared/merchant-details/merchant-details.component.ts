import { Component, OnInit } from '@angular/core';
import { ActivatedRoute, Router } from '@angular/router';
import { FormBuilder, FormGroup, Validators } from '@angular/forms';
import { MerchantService, Merchant } from '../../../core/services/merchant.service';
import { AuthService, UserType } from '../../../core/auth.service';

@Component({
  selector: 'app-merchant-details',
  templateUrl: './merchant-details.component.html',
  styleUrls: ['./merchant-details.component.css']
})
export class MerchantDetailsComponent implements OnInit {
  merchant: Merchant | null = null;
  loading = true;
  merchantId: string | null = null;
  isBasisOps = false;

  // Add Admin Form
  adminForm: FormGroup;
  adminLoading = false;
  adminSuccess = false;
  adminError = '';

  constructor(
    private route: ActivatedRoute,
    private router: Router,
    private merchantService: MerchantService,
    private authService: AuthService,
    private fb: FormBuilder
  ) {
    this.adminForm = this.fb.group({
      first_name: ['', Validators.required],
      last_name: ['', Validators.required],
      email: ['', [Validators.required, Validators.email]],
      password: ['', [Validators.required, Validators.minLength(8)]]
    });
  }

  ngOnInit(): void {
    this.isBasisOps = this.authService.isBasisOps();
    
    // First try to get ID from route params (Basis Ops navigation)
    this.merchantId = this.route.snapshot.paramMap.get('id');
    
    // If no ID in route, try to get it from the logged-in user (Merchant Admin navigation)
    if (!this.merchantId) {
      this.merchantId = this.authService.currentUserValue?.merchant_id || null;
    }

    if (this.merchantId) {
      this.loadMerchant(this.merchantId);
    } else {
      this.loading = false;
      this.adminError = 'No valid merchant ID found.';
    }
  }

  loadMerchant(id: string): void {
    this.loading = true;
    this.merchantService.getMerchant(id).subscribe({
      next: (res: {payload: Merchant}) => {
        this.merchant = res.payload;
        this.loading = false;
      },
      error: (err: any) => {
        console.error('Failed to load merchant details', err);
        
        // Mock fallback for demo if backend is not running or missing merchant
        this.merchant = {
          id: id,
          name: 'Demo Merchant (Mock)',
          slug: 'demo-mock',
          status: 'active',
          logo_url: 'https://via.placeholder.com/150',
          created_at: new Date().toISOString()
        };
        this.loading = false;
      }
    });
  }

  editMerchant(): void {
    if (this.merchant?.id) {
      this.router.navigate(['/basis/merchants', this.merchant.id, 'edit']);
    }
  }

  onSubmitAdmin(): void {
    if (this.adminForm.invalid || !this.merchantId) return;

    this.adminLoading = true;
    this.adminSuccess = false;
    this.adminError = '';

    const payload = {
      ...this.adminForm.value,
      type: UserType.MERCHANT_ADMIN,
      merchant_id: this.merchantId
    };

    this.authService.register(payload).subscribe({
      next: () => {
        this.adminLoading = false;
        this.adminSuccess = true;
        this.adminForm.reset();
      },
      error: (err: any) => {
        this.adminLoading = false;
        this.adminError = err.message || 'Failed to create merchant admin.';
      }
    });
  }
}
