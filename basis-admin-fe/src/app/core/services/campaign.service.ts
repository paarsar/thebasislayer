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
  start_date?: number | null;
  end_date?: number | null;
}

interface ApiResponse<T> {
  payload: T;
  error: any[];
}

@Injectable({
  providedIn: 'root'
})
export class CampaignService {
  constructor(private http: HttpClient) { }

  getCampaignsByMerchant(merchantId: string): Observable<Campaign[]> {
    return this.http.get<ApiResponse<Campaign[]>>(`${environment.apiUrl}/v1/merchants/${merchantId}/campaigns`).pipe(
      map(response => {
        if (response.error && response.error.length > 0) {
          throw new Error(response.error[0].message);
        }
        return response.payload || [];
      })
    );
  }

  getCampaignById(merchantId: string, campaignId: string): Observable<Campaign> {
    return this.http.get<ApiResponse<Campaign>>(`${environment.apiUrl}/v1/merchants/${merchantId}/campaigns/${campaignId}`).pipe(
      map(response => {
        if (response.error && response.error.length > 0) {
          throw new Error(response.error[0].message);
        }
        return response.payload;
      })
    );
  }

  createCampaign(campaign: Campaign): Observable<Campaign> {
    const url = `${environment.apiUrl}/v1/merchants/${campaign.merchant_id}/campaigns`;
    // Backend expects int64 for dates, send 0 for null/empty dates
    const payload = {
      ...campaign,
      start_date: campaign.start_date === null ? 0 : campaign.start_date,
      end_date: campaign.end_date === null ? 0 : campaign.end_date
    };

    return this.http.post<ApiResponse<Campaign>>(url, payload).pipe(
      map(response => {
        if (response.error && response.error.length > 0) {
          throw new Error(response.error[0].message);
        }
        return response.payload;
      })
    );
  }

  updateCampaign(campaign: Campaign): Observable<Campaign> {
    const url = `${environment.apiUrl}/v1/merchants/${campaign.merchant_id}/campaigns/${campaign.id}`;
    // Backend expects int64 for dates, send 0 for null/empty dates
    const payload = {
      ...campaign,
      start_date: campaign.start_date === null ? 0 : campaign.start_date,
      end_date: campaign.end_date === null ? 0 : campaign.end_date
    };
    return this.http.put<ApiResponse<Campaign>>(url, payload).pipe(
      map(response => {
        if (response.error && response.error.length > 0) {
          throw new Error(response.error[0].message);
        }
        return response.payload;
      })
    );
  }
}
