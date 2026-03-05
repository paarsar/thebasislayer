import { Injectable } from '@angular/core';
import { BehaviorSubject, Observable } from 'rxjs';

export enum UserType {
  BASIS_OPS = 'BASIS_OPS',
  MERCHANT_ADMIN = 'MERCHANT_ADMIN'
}

export interface User {
  id: string;
  email: string;
  roles: string[];
  merchantId?: string;
  name: string;
}

@Injectable({
  providedIn: 'root'
})
export class AuthService {
  private currentUserSubject: BehaviorSubject<User | null>;
  public currentUser: Observable<User | null>;

  constructor() {
    // Check localStorage for persisted user session
    const storedUser = localStorage.getItem('currentUser');
    this.currentUserSubject = new BehaviorSubject<User | null>(storedUser ? JSON.parse(storedUser) : null);
    this.currentUser = this.currentUserSubject.asObservable();
  }

  public get currentUserValue(): User | null {
    return this.currentUserSubject.value;
  }

  login(email: string): void {
    let user: User;

    // Simulate backend logic where role is determined by the user record
    if (email.includes('ops')) {
      user = {
        id: 'usr_basis_ops_1',
        email: 'ops@thebasislayer.com',
        roles: ['BASIS_OPS'],
        name: 'Basis Admin'
      };
    } else {
      user = {
        id: 'usr_merchant_1',
        email: 'admin@coffee-co.com',
        roles: ['MERCHANT_ADMIN'],
        merchantId: 'mer_coffee_co_1',
        name: 'Coffee Co Admin'
      };
    }

    localStorage.setItem('currentUser', JSON.stringify(user));
    this.currentUserSubject.next(user);
  }

  logout(): void {
    localStorage.removeItem('currentUser');
    this.currentUserSubject.next(null);
  }

  isBasisOps(): boolean {
    return this.currentUserValue?.roles.includes('BASIS_OPS') || false;
  }

  isMerchantAdmin(): boolean {
    return this.currentUserValue?.roles.includes('MERCHANT_ADMIN') || false;
  }
}
