import { Component, OnInit } from '@angular/core';
import { ActivatedRoute } from '@angular/router';
import { FormBuilder, FormGroup, Validators } from '@angular/forms';
import { AuthService, UserType } from '../../../core/auth.service';

@Component({
  selector: 'app-merchant-admin-form',
  templateUrl: './merchant-admin-form.component.html',
  styleUrls: ['./merchant-admin-form.component.css']
})
export class MerchantAdminFormComponent implements OnInit {
  adminForm: FormGroup;
  adminLoading = false;
  adminSuccess = false;
  adminError = '';
  merchantId: string | null = null;

  constructor(
    private fb: FormBuilder,
    private route: ActivatedRoute,
    private authService: AuthService
  ) {
    this.adminForm = this.fb.group({
      first_name: ['', Validators.required],
      last_name: ['', Validators.required],
      email: ['', [Validators.required, Validators.email]],
      password: ['', [Validators.required, Validators.minLength(8)]]
    });
  }

  ngOnInit(): void {
    // Look at parent route params first
    this.merchantId = this.route.parent?.snapshot.paramMap.get('id') || null;
    
    // Fallback to logged-in user's merchant_id
    if (!this.merchantId) {
      this.merchantId = this.authService.currentUserValue?.merchant_id || null;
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
