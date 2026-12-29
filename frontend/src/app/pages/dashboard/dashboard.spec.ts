import { registerLocaleData } from '@angular/common';
import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import localePt from '@angular/common/locales/pt';
import { LOCALE_ID } from '@angular/core';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { Summary } from '../../models/usage';
import { Dashboard } from './dashboard';

registerLocaleData(localePt);

const summary: Summary = {
  developer_id: 'dev-123',
  month: '2026-12',
  total_cost_usd: 1234.5,
  total_events: 7,
  by_tool: {
    devin: { quantity: 12.5, cost_usd: 1000, events: 3 },
    copilot: { quantity: 85, cost_usd: 234.5, events: 4 },
    bedrock: { quantity: 0, cost_usd: 0, events: 0 },
  },
  last_activity: '2026-12-15T10:30:00Z',
};

const events = {
  items: [
    { event_id: '1', tool: 'copilot', quantity: 85, cost_usd: 3.4, timestamp: '2026-12-15T10:30:00Z' },
  ],
};

describe('Dashboard', () => {
  let fixture: ComponentFixture<Dashboard>;
  let http: HttpTestingController;

  beforeEach(async () => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: LOCALE_ID, useValue: 'pt-BR' },
      ],
    });
    fixture = TestBed.createComponent(Dashboard);
    http = TestBed.inject(HttpTestingController);
    await fixture.whenStable();
  });

  const page = () => fixture.nativeElement as HTMLElement;
  // O Intl separa "US$" do valor com espaço não quebrável; aqui vira espaço comum.
  const text = () => (page().textContent ?? '').replace(/\s+/g, ' ');

  // Preenche o formulário e envia, como a pessoa faria.
  async function search(): Promise<void> {
    const input = page().querySelector('input')!;
    input.value = 'dev-123';
    input.dispatchEvent(new Event('input'));
    page().querySelector('form')!.dispatchEvent(new Event('submit'));
    await fixture.whenStable();
  }

  const summaryRequest = () => http.expectOne((request) => request.url.endsWith('/dev-123/summary'));
  const eventsRequest = () => http.expectOne((request) => request.url.endsWith('/dev-123/events'));

  it('começa no estado inicial, sem chamar a API', () => {
    expect(text()).toContain('Consulte o consumo de uma pessoa');
    http.expectNone(() => true);
  });

  it('mostra carregando e desabilita o botão durante a busca', async () => {
    await search();

    expect(page().querySelector('mat-spinner')).not.toBeNull();
    expect(page().querySelector<HTMLButtonElement>('button[type=submit]')!.disabled).toBe(true);
  });

  it('mostra cards, ferramentas e eventos no sucesso', async () => {
    await search();
    summaryRequest().flush(summary);
    eventsRequest().flush(events);
    await fixture.whenStable();

    expect(text()).toContain('US$ 1.234,50');
    expect(text()).toContain('15/12/2026 às 10:30');
    expect(page().querySelectorAll('app-tool-table tbody tr')).toHaveLength(3);
    expect(page().querySelectorAll('app-event-list tbody tr')).toHaveLength(1);
  });

  it('mostra vazio quando a pessoa não existe (404)', async () => {
    await search();
    summaryRequest().flush({ errors: [] }, { status: 404, statusText: 'Not Found' });
    await fixture.whenStable();

    expect(text()).toContain('Status 404');
    expect(text()).toContain('Nenhum evento encontrado para dev-123');
  });

  it('mostra vazio quando o mês está zerado', async () => {
    await search();
    summaryRequest().flush({ ...summary, total_events: 0, total_cost_usd: 0, last_activity: null });
    eventsRequest().flush(events);
    await fixture.whenStable();

    expect(text()).not.toContain('Status 200');
    expect(text()).toContain('dev-123 não teve consumo neste mês');
    expect(page().querySelector('app-summary-cards')).toBeNull();
  });

  it('mostra o status e todas as mensagens enviadas pela API (400)', async () => {
    await search();
    eventsRequest().flush(events);
    const body = {
      errors: [
        { field: 'month', message: 'deve estar no formato AAAA-MM' },
        { field: 'limit', message: 'deve ser um número inteiro de 1 a 100' },
      ],
    };
    summaryRequest().flush(body, { status: 400, statusText: 'Bad Request' });
    await fixture.whenStable();

    expect(text()).toContain('Status 400');
    expect(text()).toContain('month: deve estar no formato AAAA-MM');
    expect(text()).toContain('limit: deve ser um número inteiro de 1 a 100');
  });

  it('usa um texto padrão quando a resposta de erro não veio da API (504)', async () => {
    await search();
    eventsRequest().flush(events);
    summaryRequest().flush('<html>Gateway Time-out</html>', { status: 504, statusText: 'Gateway Timeout' });
    await fixture.whenStable();

    expect(text()).toContain('Status 504');
    expect(text()).toContain('Verifique se a API está no ar');
    expect(text()).not.toContain('Gateway Time-out');
  });

  it('mostra erro e permite tentar novamente', async () => {
    await search();
    // Os eventos respondem antes: no erro, o forkJoin cancela o que estiver pendente.
    eventsRequest().flush(events);
    summaryRequest().flush({ errors: [] }, { status: 500, statusText: 'Internal Server Error' });
    await fixture.whenStable();
    expect(text()).toContain('Status 500');
    expect(text()).toContain('Erro interno da API');

    page().querySelector<HTMLButtonElement>('[role=alert] button')!.click();
    await fixture.whenStable();

    expect(page().querySelector('mat-spinner')).not.toBeNull();
    summaryRequest();
    eventsRequest();
  });
});
