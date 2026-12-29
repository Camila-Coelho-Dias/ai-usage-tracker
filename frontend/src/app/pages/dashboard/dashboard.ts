import { HttpErrorResponse } from '@angular/common/http';
import { Component, inject, signal } from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatCardModule } from '@angular/material/card';
import { MatProgressSpinnerModule } from '@angular/material/progress-spinner';
import { forkJoin } from 'rxjs';
import { EventList } from '../../components/event-list/event-list';
import { SearchForm } from '../../components/search-form/search-form';
import { StatusCard } from '../../components/status-card/status-card';
import { SummaryCards } from '../../components/summary-cards/summary-cards';
import { ToolTable } from '../../components/tool-table/tool-table';
import { ApiErrorResponse, SearchParams, Summary, UsageEvent } from '../../models/usage';
import { UsageService } from '../../services/usage.service';

const RECENT_EVENTS = 10;

// A tela está sempre em exatamente um destes estados, e cada um carrega só os
// dados que usa. Assim não existe, por exemplo, "carregando" com erro ao mesmo tempo.
type DashboardState =
  | { status: 'initial' }
  | { status: 'loading' }
  | { status: 'error'; code: number; messages: string[] }
  | { status: 'empty'; code: number; messages: string[] }
  | { status: 'success'; summary: Summary; events: UsageEvent[] };

@Component({
  selector: 'app-dashboard',
  imports: [
    MatButtonModule,
    MatCardModule,
    MatProgressSpinnerModule,
    SearchForm,
    StatusCard,
    SummaryCards,
    ToolTable,
    EventList,
  ],
  templateUrl: './dashboard.html',
  styleUrl: './dashboard.css',
})
export class Dashboard {
  private readonly usageService = inject(UsageService);
  private lastSearch?: SearchParams;

  protected readonly state = signal<DashboardState>({ status: 'initial' });

  protected search(params: SearchParams): void {
    this.lastSearch = params;
    this.state.set({ status: 'loading' });

    // forkJoin faz as duas chamadas em paralelo e espera as duas terminarem.
    forkJoin({
      summary: this.usageService.getSummary(params.developerId, params.month),
      events: this.usageService.getEvents(params.developerId, RECENT_EVENTS),
    }).subscribe({
      next: ({ summary, events }) => {
        if (summary.total_events === 0) {
          const messages = [`${params.developerId} não teve consumo neste mês.`];
          this.state.set({ status: 'empty', code: 200, messages });
        } else {
          this.state.set({ status: 'success', summary, events: events.items });
        }
      },
      error: (error: HttpErrorResponse) => {
        if (error.status === 404) {
          const messages = [`Nenhum evento encontrado para ${params.developerId}.`];
          this.state.set({ status: 'empty', code: 404, messages });
        } else {
          this.state.set({ status: 'error', code: error.status, messages: errorMessages(error) });
        }
      },
    });
  }

  protected retry(): void {
    if (this.lastSearch) {
      this.search(this.lastSearch);
    }
  }
}

/** Lê as mensagens enviadas pela API. Se a resposta não veio dela, usa um texto padrão. */
function errorMessages(error: HttpErrorResponse): string[] {
  const body = error.error as ApiErrorResponse | null;
  if (!body?.errors?.length) {
    return ['Verifique se a API está no ar e tente de novo.'];
  }
  return body.errors.map(({ field, message }) => (field ? `${field}: ${message}` : message));
}
