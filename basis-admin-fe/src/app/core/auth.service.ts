import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { BehaviorSubject, Observable, map, tap } from 'rxjs';
import { environment } from '../../environments/environment';

export enum UserType {
  BASIS_OPS = 'BASIS_OPS',
  MERCHANT_ADMIN = 'MERCHANT_ADMIN'
}

export interface User {
  id: string;
  email: string;
  type: UserType;
  merchant_id?: string;
  first_name: string;
  last_name: string;
  name?: string;
}

export interface AuthResponse {
  payload: {
    token: string;
    user: User;
  };
  error: any[];
}

@Injectable({
  providedIn: 'root'
})
export class AuthService {
  private currentUserSubject: BehaviorSubject<User | null>;
  public currentUser: Observable<User | null>;
  private apiUrl = environment.apiUrl + '/v1/auth';

  constructor(private http: HttpClient) {
    const storedUser = localStorage.getItem('currentUser');
    this.currentUserSubject = new BehaviorSubject<User | null>(storedUser ? JSON.parse(storedUser) : null);
    this.currentUser = this.currentUserSubject.asObservable();
  }

  public get currentUserValue(): User | null {
    return this.currentUserSubject.value;
  }

  public getToken(): string | null {
    return localStorage.getItem('token');
  }

  login(email: string, password: string): Observable<User> {
    return this.http.post<AuthResponse>(`${this.apiUrl}/login`, { email, password }).pipe(
      map(response => {
        if (response.error && response.error.length > 0) {
          throw new Error(response.error[0].message);
        }
        
        const token = response.payload.token;
        const user = response.payload.user;
        
        // Add a combined name field for UI convenience
        user.name = `${user.first_name} ${user.last_name}`;

        localStorage.setItem('token', token);
        localStorage.setItem('currentUser', JSON.stringify(user));
        this.currentUserSubject.next(user);
        
        return user;
      })
    );
  }

  register(userData: any): Observable<User> {
    return this.http.post<{payload: User, error: any[]}>(`${this.apiUrl}/register`, userData).pipe(
      map(response => {
        if (response.error && response.error.length > 0) {
          throw new Error(response.error[0].message);
        }
        return response.payload;
      })
    );
  }

  getMerchantAdmins(merchantId: string): Observable<User[]> {
    return this.http.get<{payload: User[], error: any[]}>(`${environment.apiUrl}/v1/merchants/${merchantId}/admins`).pipe(
      map(response => {
        if (response.error && response.error.length > 0) {
          throw new Error(response.error[0].message);
        }
        return response.payload || [];
      })
    );
  }

  logout(): void {
    localStorage.removeItem('currentUser');
    localStorage.removeItem('token');
    this.currentUserSubject.next(null);
  }

  isBasisOps(): boolean {
    return this.currentUserValue?.type === UserType.BASIS_OPS || false;
  }

  isMerchantAdmin(): boolean {
    return this.currentUserValue?.type === UserType.MERCHANT_ADMIN || false;
  }
}
