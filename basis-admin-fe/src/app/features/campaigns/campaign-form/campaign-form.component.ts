import { Component, OnInit } from '@angular/core';
import { ActivatedRoute, Router } from '@angular/router';
import { FormBuilder, FormGroup, Validators } from '@angular/forms';
import { CampaignService, Campaign } from '../../../core/services/campaign.service';
import { ToastService } from '../../../core/services/toast.service';

@Component({
  selector: 'app-campaign-form',
  templateUrl: './campaign-form.component.html',
  styleUrls: ['./campaign-form.component.css']
})
export class CampaignFormComponent implements OnInit {
  campaignForm: FormGroup;
  isEditMode = false;
  merchantId: string | null = null;
  campaignId: string | null = null;
  saving = false;
  errorMessage = '';

  constructor(
    private fb: FormBuilder,
    private route: ActivatedRoute,
    private router: Router,
    private campaignService: CampaignService,
    private toastService: ToastService
  ) {
    this.campaignForm = this.fb.group({
      name: ['', Validators.required],
      status: ['paused', Validators.required],
      total_budget: [0, [Validators.required, Validators.min(0)]],
      start_date: [''],
      end_date: [''],
      description: [''] // Add description field
    });
  }

  ngOnInit(): void {
    // Get merchant ID from parent route
    this.merchantId = this.route.parent?.snapshot.paramMap.get('id') || null;

    // Check if we are in edit mode
    this.campaignId = this.route.snapshot.paramMap.get('campaignId');
    if (this.campaignId) {
      this.isEditMode = true;
      this.loadCampaignData(this.merchantId!, this.campaignId);
    } else {
      // Set default validators for create mode (e.g., password requirement if any)
    }
  }

  loadCampaignData(merchantId: string, campaignId: string): void {
    this.campaignService.getCampaignById(merchantId, campaignId).subscribe({
      next: (campaign) => {
        this.campaignForm.patchValue({
          name: campaign.name,
          status: campaign.status,
          total_budget: campaign.total_budget,
          start_date: campaign.start_date ? new Date(campaign.start_date * 1000).toISOString().split('T')[0] : '',
          end_date: campaign.end_date ? new Date(campaign.end_date * 1000).toISOString().split('T')[0] : '' // Set to empty string if null or 0 for date input
        });
      },
      error: (err) => {
        console.error('Failed to load campaign data:', err);
        this.errorMessage = 'Failed to load campaign data. Please try again.';
      }
    });
  }

  onSubmit(): void {
    if (this.campaignForm.invalid || !this.merchantId) return;

    this.saving = true;
    this.errorMessage = '';
    let campaignData = { ...this.campaignForm.value };

    // Convert dates to Unix timestamps (seconds) for the backend
    // Send null if the date is not set to avoid type conversion errors with int64
    campaignData.start_date = campaignData.start_date ? new Date(campaignData.start_date).getTime() / 1000 : null;
    campaignData.end_date = campaignData.end_date ? new Date(campaignData.end_date).getTime() / 1000 : null;

    if (this.isEditMode && this.campaignId) {
      // Update existing campaign
      const updatedCampaign: Campaign = {
        id: this.campaignId,
        merchant_id: this.merchantId,
        ...campaignData
      };
      this.campaignService.updateCampaign(updatedCampaign).subscribe({
        next: () => {
          this.saving = false;
          this.toastService.show('Campaign updated successfully!', 'success');
          this.goBack();
        },
        error: (err: any) => {
          this.saving = false;
          this.errorMessage = err.message || 'Failed to update campaign.';
        }
      });
    } else {
      // Create new campaign
      const newCampaign: Campaign = {
        merchant_id: this.merchantId,
        ...campaignData
      };
      this.campaignService.createCampaign(newCampaign).subscribe({
        next: (createdCampaign) => {
          this.saving = false;
          this.toastService.show(`Campaign '${createdCampaign.name}' created successfully!`, 'success');
          this.goBack();
        },
        error: (err) => {
          this.saving = false;
          this.errorMessage = err.message || 'Failed to create campaign.';
        }
      });
    }
  }

  cancel(): void {
    this.goBack();
  }

  goBack(): void {
    this.router.navigate(['../'], { relativeTo: this.route });
  }
  }
