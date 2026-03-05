import { Injectable } from '@angular/core';
import { HttpClient, HttpHeaders } from '@angular/common/http';
import { Observable } from 'rxjs';

@Injectable({
  providedIn: 'root'
})
export class BrandingService {
  private apiUrl = '/v1/merchants';
  private publicUrl = '/v1/public/merchants/branding';

  constructor(private http: HttpClient) { }

  getBranding(slug: string): Observable<any> {
    return this.http.get(`${this.publicUrl}/${slug}`);
  }

  updateBranding(merchantId: string, branding: any): Observable<any> {
    // When updating, we might want to trigger a cache purge
    // Basis Ops only
    return this.http.put(`${this.apiUrl}/${merchantId}`, { branding });
  }

  /**
   * Programmatically evict the Nginx cache for a specific merchant slug.
   * This is achieved by making a request with a special bypass header.
   */
  evictCache(slug: string): Observable<any> {
    const headers = new HttpHeaders().set('X-Purge-Cache', '1');
    return this.http.get(`${this.publicUrl}/${slug}`, { headers });
  }
}
