import { Component, OnInit } from '@angular/core';
import { FormBuilder, FormGroup, Validators } from '@angular/forms';
import { ActivatedRoute, Router } from '@angular/router';
import { MerchantService, Merchant } from '../../../../core/services/merchant.service';
import { ImageCroppedEvent } from 'ngx-image-cropper';
import { environment } from '../../../../../environments/environment';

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
  apiUrl = environment.apiUrl.replace('/v1', '');

  // Logo Upload State
  imageChangedEvent: any = '';
  croppedImageFile: File | null = null;
  scale = 1;
  rotation = 0;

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
          let logoUrl = res.payload.logo_url || '';
          if (logoUrl.startsWith('/images')) {
            logoUrl = this.apiUrl + logoUrl;
          }
          this.merchantForm.patchValue({
            name: res.payload.name,
            slug: res.payload.slug,
            status: res.payload.status,
            logo_url: logoUrl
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
          logo_url: 'https://via.placeholder.com/150?text=Blank+Logo'
        });
        this.loading = false;
      }
    });
  }

  // --- Image Cropper Methods ---
  fileChangeEvent(event: any): void {
      this.imageChangedEvent = event;
      this.croppedImageFile = null;
      this.scale = 1;
      this.rotation = 0;
  }
  
  imageCropped(event: ImageCroppedEvent) {
      if (event.blob) {
         this.croppedImageFile = new File([event.blob], 'logo.png', { type: 'image/png' });
      }
  }

  zoomOut() { this.scale -= .1; }
  zoomIn() { this.scale += .1; }
  rotateLeft() { this.rotation -= 90; }
  rotateRight() { this.rotation += 90; }
  
  cancelUpload() {
      this.imageChangedEvent = '';
      this.croppedImageFile = null;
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
          this.handleLogoUploadAndRedirect(this.merchantId!);
        },
        error: (err: any) => {
          console.error(err);
          this.handleLogoUploadAndRedirect(this.merchantId!);
        }
      });
    } else {
      this.merchantService.createMerchant(merchantData).subscribe({
        next: (res) => {
          const newId = res.payload?.id;
          if (newId) {
            this.handleLogoUploadAndRedirect(newId);
          } else {
            this.saving = false;
            this.router.navigate(['/basis/merchants']);
          }
        },
        error: (err: any) => {
          console.error(err);
          this.saving = false;
          this.router.navigate(['/basis/merchants']);
        }
      });
    }
  }

  handleLogoUploadAndRedirect(id: string): void {
    if (this.croppedImageFile) {
      this.merchantService.uploadLogo(id, this.croppedImageFile).subscribe({
        next: () => {
          this.saving = false;
          this.router.navigate(['/basis/merchants']);
        },
        error: (err: any) => {
          console.error('Failed to upload logo during save', err);
          this.saving = false;
          this.router.navigate(['/basis/merchants']);
        }
      });
    } else {
      this.saving = false;
      this.router.navigate(['/basis/merchants']);
    }
  }

  cancel(): void {
    this.router.navigate(['/basis/merchants']);
  }
}
