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
    // The API expects merchant_id to be in the URL path, not the payload for POST
    const url = `${environment.apiUrl}/v1/merchants/${campaign.merchant_id}/campaigns`;
    const postPayload = { ...campaign }; // Shallow copy campaign data
    delete postPayload.id; // Remove id if it exists, as it's not needed for creation

    return this.http.post<ApiResponse<Campaign>>(url, postPayload).pipe(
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
    return this.http.put<ApiResponse<Campaign>>(url, campaign).pipe(
      map(response => {
        if (response.error && response.error.length > 0) {
          throw new Error(response.error[0].message);
        }
        return response.payload;
      })
    );
  }
}
