import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable } from '@angular/core';
import {
  Dashboard,
  EventList,
  History,
  PaginatedAssets,
  Session,
} from './models';

const withCredentials = { withCredentials: true };

@Injectable({ providedIn: 'root' })
export class MarketService {
  private readonly base = '/api/v1';

  constructor(private readonly http: HttpClient) {}

  session() {
    return this.http.get<Session>(`${this.base}/session`, withCredentials);
  }

  login(username: string, password: string) {
    return this.http.post<Session>(`${this.base}/login`, {
      username,
      password,
    });
  }

  logout() {
    return this.http.post<void>(`${this.base}/logout`, {}, withCredentials);
  }

  dashboard() {
    return this.http.get<Dashboard>(`${this.base}/dashboard`, withCredentials);
  }

  assets(page: number, pageSize: number, search: string) {
    const params = new HttpParams()
      .set('page', page)
      .set('page_size', pageSize)
      .set('search', search);
    return this.http.get<PaginatedAssets>(`${this.base}/assets`, {
      params,
      ...withCredentials,
    });
  }

  history(assetId: string, hours: number) {
    const params = new HttpParams().set('hours', hours);
    return this.http.get<History>(
      `${this.base}/assets/${encodeURIComponent(assetId)}/history`,
      { params, ...withCredentials },
    );
  }

  events() {
    return this.http.get<EventList>(`${this.base}/events`, {
      params: new HttpParams().set('limit', 8),
      ...withCredentials,
    });
  }
}
