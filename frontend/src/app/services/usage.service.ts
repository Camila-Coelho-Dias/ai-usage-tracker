import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';
import { EventListResponse, Summary } from '../models/usage';

@Injectable({ providedIn: 'root' })
export class UsageService {
  private readonly http = inject(HttpClient);

  getSummary(developerId: string, month: string): Observable<Summary> {
    return this.http.get<Summary>(`${this.developerUrl(developerId)}/summary`, { params: { month } });
  }

  getEvents(developerId: string, limit: number): Observable<EventListResponse> {
    return this.http.get<EventListResponse>(`${this.developerUrl(developerId)}/events`, { params: { limit } });
  }

  private developerUrl(developerId: string): string {
    // encodeURIComponent protege a URL de espaços e outros caracteres especiais.
    return `/api/developers/${encodeURIComponent(developerId)}`;
  }
}
