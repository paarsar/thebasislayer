import { Component } from '@angular/core';
import { Router } from '@angular/router';
import { AuthService } from '../../../core/auth.service';

@Component({
  selector: 'app-login',
  templateUrl: './login.component.html',
  styleUrls: ['./login.component.css']
})
export class LoginComponent {
  email: string = '';
  password: string = '';

  constructor(
    private authService: AuthService,
    private router: Router
  ) {}

  login(): void {
    if (!this.email) return;

    this.authService.login(this.email);
    
    if (this.authService.isBasisOps()) {
      this.router.navigate(['/basis']);
    } else {
      this.router.navigate(['/merchant']);
    }
  }
}
