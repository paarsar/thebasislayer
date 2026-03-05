import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';

@Injectable({
  providedIn: 'root'
})
export class PlaidService {
  private apiUrl = 'http://localhost:8080/api';

  constructor(private http: HttpClient) {}

  createLinkToken(): Observable<any> {
    return this.http.get(`${this.apiUrl}/create-link-token`);
  }

  setAccessToken(publicToken: string): Observable<any> {
    return this.http.post(`${this.apiUrl}/set-access-token`, { public_token: publicToken });
  }

  getTransactions(): Observable<any> {
    return this.http.get(`${this.apiUrl}/transactions`);
  }
}
