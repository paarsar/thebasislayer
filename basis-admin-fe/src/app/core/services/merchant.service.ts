import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';

export interface Merchant {
  id?: string;
  name: string;
  slug: string;
  status: string;
  logo_url?: string;
  created_at?: number;
}

@Injectable({
  providedIn: 'root'
})
export class MerchantService {
  private apiUrl = environment.apiUrl + '/v1/merchants';

  constructor(private http: HttpClient) { }

  getMerchants(): Observable<{payload: Merchant[], error: any[]}> {
    return this.http.get<{payload: Merchant[], error: any[]}>(this.apiUrl);
  }

  getMerchant(id: string): Observable<{payload: Merchant, error: any[]}> {
    return this.http.get<{payload: Merchant, error: any[]}>(`${this.apiUrl}/${id}`);
  }

  createMerchant(merchant: Merchant): Observable<{payload: Merchant, error: any[]}> {
    return this.http.post<{payload: Merchant, error: any[]}>(this.apiUrl, merchant);
  }

  updateMerchant(id: string, merchant: Merchant): Observable<{payload: Merchant, error: any[]}> {
    return this.http.put<{payload: Merchant, error: any[]}>(`${this.apiUrl}/${id}`, merchant);
  }

  uploadLogo(id: string, file: File): Observable<{payload: Merchant, error: any[]}> {
    const formData = new FormData();
    formData.append('logo', file);
    return this.http.post<{payload: Merchant, error: any[]}>(`${this.apiUrl}/${id}/logo`, formData);
  }
}
