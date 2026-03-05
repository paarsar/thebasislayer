import { Component, OnInit } from '@angular/core';
import { ActivatedRoute, Router } from '@angular/router';
import { AuthService, User } from '../../../core/auth.service';

@Component({
  selector: 'app-merchant-details-dashboard',
  templateUrl: './merchant-details-dashboard.component.html',
  styleUrls: ['./merchant-details-dashboard.component.css']
})
export class MerchantDetailsDashboardComponent implements OnInit {
  merchantId: string | null = null;
  admins: any[] = [];
  loadingAdmins = true;

  // Mock data for campaigns
  campaigns = [
    { id: 'cam_1', name: 'Summer Promo', status: 'active', budget: '$5,000', exposure: '$1,200' },
    { id: 'cam_2', name: 'Welcome Bonus', status: 'paused', budget: '$10,000', exposure: '$4,500' }
  ];

  constructor(private route: ActivatedRoute, private router: Router, private authService: AuthService) {}

  ngOnInit(): void {
    // Try to get ID from parent route (Basis Ops) or rely on current user context later
    this.merchantId = this.route.parent?.snapshot.paramMap.get('id') || null;
    if (!this.merchantId) {
      this.merchantId = this.authService.currentUserValue?.merchant_id || null;
    }

    if (this.merchantId) {
      this.loadAdmins(this.merchantId);
    } else {
      this.loadingAdmins = false;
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

  addAdmin(): void {
    // Navigate to the relative 'admins/new' route
    this.router.navigate(['admins/new'], { relativeTo: this.route.parent });
  }

  addCampaign(): void {
    // Navigate to absolute or relative campaign creation route.
    // Spec assumes /merchant/campaigns/new or something similar
    this.router.navigate(['/merchant/campaigns/new']);
  }
}
