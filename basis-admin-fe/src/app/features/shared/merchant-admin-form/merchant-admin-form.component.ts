import { Component, OnInit } from '@angular/core';
import { ActivatedRoute, Router } from '@angular/router';
import { FormBuilder, FormGroup, Validators } from '@angular/forms';
import { AuthService, UserType } from '../../../core/auth.service';
import { ToastService } from '../../../core/services/toast.service';

@Component({
  selector: 'app-merchant-admin-form',
  templateUrl: './merchant-admin-form.component.html',
  styleUrls: ['./merchant-admin-form.component.css']
})
export class MerchantAdminFormComponent implements OnInit {
  adminForm: FormGroup;
  adminLoading = false;
  adminError = '';
  merchantId: string | null = null;
  adminId: string | null = null;
  isEditMode = false;
  
  // Password change mode state
  passwordForm: FormGroup;
  passwordLoading = false;
  passwordError = '';

  constructor(
    private fb: FormBuilder,
    private route: ActivatedRoute,
    private router: Router,
    private authService: AuthService,
    private toastService: ToastService
  ) {
    this.adminForm = this.fb.group({
      first_name: ['', Validators.required],
      last_name: ['', Validators.required],
      email: ['', [Validators.required, Validators.email]],
      password: [''] // Made optional here, will be conditionally required
    });

    this.passwordForm = this.fb.group({
      password: ['', [Validators.required, Validators.minLength(8)]]
    });
  }

  ngOnInit(): void {
    this.merchantId = this.route.parent?.snapshot.paramMap.get('id') || null;
    if (!this.merchantId) {
      this.merchantId = this.authService.currentUserValue?.merchant_id || null;
    }

    this.adminId = this.route.snapshot.paramMap.get('adminId');
    if (this.adminId) {
      this.isEditMode = true;
      this.loadAdminData();
    } else {
      // In create mode, password is required
      this.adminForm.get('password')?.setValidators([Validators.required, Validators.minLength(8)]);
      this.adminForm.get('password')?.updateValueAndValidity();
    }
  }

  loadAdminData(): void {
    if (!this.adminId) return;
    this.adminLoading = true;
    this.authService.getUser(this.adminId).subscribe({
      next: (user) => {
        this.adminForm.patchValue({
          first_name: user.first_name,
          last_name: user.last_name,
          email: user.email
        });
        this.adminLoading = false;
      },
      error: (err) => {
        this.adminError = err.message || 'Failed to load admin data.';
        this.adminLoading = false;
      }
    });
  }

  onSubmitAdmin(): void {
    if (this.adminForm.invalid || !this.merchantId) return;

    this.adminLoading = true;
    this.adminError = '';

    if (this.isEditMode && this.adminId) {
      const payload = {
        first_name: this.adminForm.value.first_name,
        last_name: this.adminForm.value.last_name,
        email: this.adminForm.value.email
      };
      this.authService.updateUser(this.adminId, payload).subscribe({
        next: (user) => {
          this.adminLoading = false;
          this.toastService.show(`Admin ${user.first_name} ${user.last_name} updated successfully!`, 'success');
          this.goBack();
        },
        error: (err: any) => {
          this.adminLoading = false;
          this.adminError = err.message || 'Failed to update admin.';
        }
      });
    } else {
      const payload = {
        ...this.adminForm.value,
        type: UserType.MERCHANT_ADMIN,
        merchant_id: this.merchantId
      };
      this.authService.register(payload).subscribe({
        next: (user) => {
          this.adminLoading = false;
          this.toastService.show(`Merchant Admin ${user.first_name} ${user.last_name} created successfully!`, 'success');
          this.goBack();
        },
        error: (err: any) => {
          this.adminLoading = false;
          this.adminError = err.message || 'Failed to create merchant admin.';
        }
      });
    }
  }

  onChangePassword(): void {
    if (this.passwordForm.invalid || !this.adminId) return;
    
    this.passwordLoading = true;
    this.passwordError = '';
    
    this.authService.changePassword(this.adminId, this.passwordForm.value.password).subscribe({
      next: () => {
        this.passwordLoading = false;
        this.toastService.show('Password updated successfully!', 'success');
        this.passwordForm.reset();
      },
      error: (err) => {
        this.passwordLoading = false;
        this.passwordError = err.message || 'Failed to update password.';
      }
    });
  }

  goBack(): void {
    if (this.merchantId) {
      this.router.navigate(['/basis/merchants', this.merchantId]);
    } else {
      // Fallback to merchant list if merchantId is somehow not available
      this.router.navigate(['/basis/merchants']);
    }
  }
}
