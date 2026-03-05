import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable, map } from 'rxjs';
import { environment } from '../../../environments/environment';

export interface Campaign {
  id?: string;
  merchant_id: string;
  name: string;
  status: string;
  total_budget: number;
  current_exposure: number;
  start_date?: number;
  end_date?: number;
}

@Injectable({
  providedIn: 'root'
})
export class CampaignService {
  constructor(private http: HttpClient) { }

  getCampaignsByMerchant(merchantId: string): Observable<Campaign[]> {
    return this.http.get<{payload: Campaign[], error: any[]}>(`${environment.apiUrl}/v1/merchants/${merchantId}/campaigns`).pipe(
      map(response => {
        if (response.error && response.error.length > 0) {
          throw new Error(response.error[0].message);
        }
        return response.payload || [];
      })
    );
  }
}
