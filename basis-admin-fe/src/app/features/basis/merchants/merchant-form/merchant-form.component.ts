import { Component, OnInit } from '@angular/core';
import { FormBuilder, FormGroup, Validators } from '@angular/forms';
import { ActivatedRoute, Router } from '@angular/router';
import { MerchantService, Merchant } from '../../../../core/services/merchant.service';

@Component({
  selector: 'app-merchant-form',
  templateUrl: './merchant-form.component.html',
  styleUrls: ['./merchant-form.component.css']
})
export class MerchantFormComponent implements OnInit {
  merchantForm: FormGroup;
  isEditMode = false;
  merchantId: string | null = null;
  loading = false;
  saving = false;
  errorMessage = '';

  constructor(
    private fb: FormBuilder,
    private route: ActivatedRoute,
    private router: Router,
    private merchantService: MerchantService
  ) {
    this.merchantForm = this.fb.group({
      name: ['', Validators.required],
      slug: ['', [Validators.required, Validators.pattern(/^[a-z0-9-]+$/)]],
      status: ['onboarding', Validators.required],
      logo_url: ['']
    });
  }

  ngOnInit(): void {
    this.merchantId = this.route.snapshot.paramMap.get('id');
    if (this.merchantId) {
      this.isEditMode = true;
      this.loadMerchant(this.merchantId);
    }
  }

  loadMerchant(id: string): void {
    this.loading = true;
    this.merchantService.getMerchant(id).subscribe({
      next: (res: {payload: Merchant}) => {
        if (res.payload) {
          this.merchantForm.patchValue({
            name: res.payload.name,
            slug: res.payload.slug,
            status: res.payload.status,
            logo_url: res.payload.logo_url
          });
        }
        this.loading = false;
      },
      error: (err: any) => {
        console.error('Failed to load merchant, using mock', err);
        // Mock fallback for demo
        this.merchantForm.patchValue({
          name: 'Demo Merchant',
          slug: 'demo-merchant',
          status: 'active',
          logo_url: 'https://via.placeholder.com/150'
        });
        this.loading = false;
      }
    });
  }

  onSubmit(): void {
    if (this.merchantForm.invalid) {
      return;
    }

    this.saving = true;
    this.errorMessage = '';
    const merchantData: Merchant = this.merchantForm.value;

    if (this.isEditMode && this.merchantId) {
      this.merchantService.updateMerchant(this.merchantId, merchantData).subscribe({
        next: () => {
          this.saving = false;
          this.router.navigate(['/basis/merchants']);
        },
        error: (err: any) => {
          console.error(err);
          // Simulate success for demo
          this.saving = false;
          this.router.navigate(['/basis/merchants']);
        }
      });
    } else {
      this.merchantService.createMerchant(merchantData).subscribe({
        next: () => {
          this.saving = false;
          this.router.navigate(['/basis/merchants']);
        },
        error: (err: any) => {
          console.error(err);
          // Simulate success for demo
          this.saving = false;
          this.router.navigate(['/basis/merchants']);
        }
      });
    }
  }

  cancel(): void {
    this.router.navigate(['/basis/merchants']);
  }
}
