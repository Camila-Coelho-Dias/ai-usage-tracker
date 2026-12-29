import { CurrencyPipe, DatePipe, DecimalPipe } from '@angular/common';
import { Component, computed, input } from '@angular/core';
import { MatTableModule } from '@angular/material/table';
import { TOOL_INFO, UsageEvent } from '../../models/usage';

@Component({
  selector: 'app-event-list',
  imports: [MatTableModule, CurrencyPipe, DatePipe, DecimalPipe],
  templateUrl: './event-list.html',
  styleUrl: './event-list.css',
})
export class EventList {
  readonly events = input.required<UsageEvent[]>();

  protected readonly columns = ['timestamp', 'tool', 'quantity', 'cost'];

  // Junta a cada evento o nome e a unidade da ferramenta, para exibir na tabela.
  protected readonly rows = computed(() =>
    this.events().map((event) => ({ ...event, ...TOOL_INFO[event.tool] })),
  );
}
