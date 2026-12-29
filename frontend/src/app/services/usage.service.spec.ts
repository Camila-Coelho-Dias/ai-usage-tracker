import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { EventListResponse, Summary } from '../models/usage';
import { UsageService } from './usage.service';

describe('UsageService', () => {
  let service: UsageService;
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideHttpClientTesting()],
    });
    service = TestBed.inject(UsageService);
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('busca o resumo do mês informado', () => {
    const summary = { developer_id: 'dev-123', total_events: 2 } as Summary;
    let result: Summary | undefined;
    service.getSummary('dev-123', '2026-12').subscribe((value) => (result = value));

    const request = http.expectOne('/api/developers/dev-123/summary?month=2026-12');
    expect(request.request.method).toBe('GET');
    request.flush(summary);

    expect(result).toEqual(summary);
  });

  it('busca os eventos com o limite informado', () => {
    let result: EventListResponse | undefined;
    service.getEvents('dev-123', 10).subscribe((value) => (result = value));

    http.expectOne('/api/developers/dev-123/events?limit=10').flush({ items: [] });

    expect(result).toEqual({ items: [] });
  });

  it('protege caracteres especiais do developer_id na URL', () => {
    service.getEvents('ana silva?', 10).subscribe();

    http.expectOne('/api/developers/ana%20silva%3F/events?limit=10').flush({ items: [] });
  });
});
