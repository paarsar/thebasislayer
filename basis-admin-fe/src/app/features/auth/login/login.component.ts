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
  loading: boolean = false;
  errorMessage: string = '';

  constructor(
    private authService: AuthService,
    private router: Router
  ) {}

  login(): void {
    if (!this.email || !this.password) {
      this.errorMessage = 'Email and password are required.';
      return;
    }

    this.loading = true;
    this.errorMessage = '';

    this.authService.login(this.email, this.password).subscribe({
      next: () => {
        this.loading = false;
        if (this.authService.isBasisOps()) {
          this.router.navigate(['/basis']);
        } else {
          this.router.navigate(['/merchant']);
        }
      },
      error: (err: any) => {
        this.loading = false;
        console.error('Login failed', err);
        this.errorMessage = err.message || 'Invalid email or password.';
      }
    });
  }
}
