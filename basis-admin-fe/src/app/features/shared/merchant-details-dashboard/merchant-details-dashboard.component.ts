import { Component, OnInit } from '@angular/core';
import { ActivatedRoute, Router } from '@angular/router';
import { AuthService, User } from '../../../core/auth.service';
import { CampaignService, Campaign } from '../../../core/services/campaign.service';

@Component({
  selector: 'app-merchant-details-dashboard',
  templateUrl: './merchant-details-dashboard.component.html',
  styleUrls: ['./merchant-details-dashboard.component.css']
})
export class MerchantDetailsDashboardComponent implements OnInit {
  merchantId: string | null = null;
  admins: any[] = [];
  loadingAdmins = true;

  campaigns: Campaign[] = [];
  loadingCampaigns = true;

  constructor(
    private route: ActivatedRoute,
    private router: Router,
    private authService: AuthService,
    private campaignService: CampaignService
  ) {}

  ngOnInit(): void {
    // Try to get ID from parent route (Basis Ops) or rely on current user context later
    this.merchantId = this.route.parent?.snapshot.paramMap.get('id') || null;
    if (!this.merchantId) {
      this.merchantId = this.authService.currentUserValue?.merchant_id || null;
    }

    if (this.merchantId) {
      this.loadAdmins(this.merchantId);
      this.loadCampaigns(this.merchantId);
    } else {
      this.loadingAdmins = false;
      this.loadingCampaigns = false;
    }
  }

  loadAdmins(id: string): void {
    this.loadingAdmins = true;
    this.authService.getMerchantAdmins(id).subscribe({
      next: (admins) => {
        this.admins = admins;
        this.loadingAdmins = false;
      },
      error: (err) => {
        console.error('Failed to load admins', err);
        this.loadingAdmins = false;
      }
    });
  }

  loadCampaigns(id: string): void {
    this.loadingCampaigns = true;
    this.campaignService.getCampaignsByMerchant(id).subscribe({
      next: (campaigns) => {
        this.campaigns = campaigns;
        this.loadingCampaigns = false;
      },
      error: (err) => {
        console.error('Failed to load campaigns', err);
        this.loadingCampaigns = false;
      }
    });
  }

  addAdmin(): void {
    // Navigate to the relative 'admins/new' route
    this.router.navigate(['admins/new'], { relativeTo: this.route.parent });
  }

  editAdmin(adminId: string): void {
    // Navigate to the relative edit route
    this.router.navigate(['admins', adminId, 'edit'], { relativeTo: this.route.parent });
  }

  addCampaign(): void {
    // Navigate to the relative 'campaigns/new' route
    console.log('Navigating to campaign creation route...');
    this.router.navigate(['campaigns/new'], { relativeTo: this.route.parent });
  }
}
