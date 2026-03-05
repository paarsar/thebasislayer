import { Component } from '@angular/core';
import { AuthService, UserType } from '../../core/auth.service';
import { Router } from '@angular/router';

@Component({
  selector: 'app-sidebar',
  templateUrl: './sidebar.component.html',
  styleUrls: ['./sidebar.component.css']
})
export class SidebarComponent {
  isCollapsed = false;

  constructor(public authService: AuthService, private router: Router) {}

  toggleSidebar(): void {
    this.isCollapsed = !this.isCollapsed;
  }

  get isBasisOps(): boolean {
    return this.authService.isBasisOps();
  }

  get isMerchantAdmin(): boolean {
    return this.authService.isMerchantAdmin();
  }

  logout(): void {
    this.authService.logout();
    this.router.navigate(['/login']);
  }
}
