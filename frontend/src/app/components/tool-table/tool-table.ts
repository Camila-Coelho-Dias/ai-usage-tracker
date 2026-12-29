import { CurrencyPipe, DecimalPipe } from '@angular/common';
import { Component, computed, input } from '@angular/core';
import { MatProgressBarModule } from '@angular/material/progress-bar';
import { MatTableModule } from '@angular/material/table';
import { Summary, Tool, TOOL_INFO } from '../../models/usage';

@Component({
  selector: 'app-tool-table',
  imports: [MatTableModule, MatProgressBarModule, CurrencyPipe, DecimalPipe],
  templateUrl: './tool-table.html',
  styleUrl: './tool-table.css',
})
export class ToolTable {
  readonly summary = input.required<Summary>();

  protected readonly columns = ['tool', 'quantity', 'events', 'cost', 'share'];

  // Transforma o objeto by_tool em linhas para a tabela.
  protected readonly rows = computed(() => {
    const { by_tool, total_cost_usd } = this.summary();
    const tools = Object.keys(TOOL_INFO) as Tool[];
    return tools.map((tool) => ({
      ...TOOL_INFO[tool],
      ...by_tool[tool],
      // Com custo total zero, a divisão daria NaN.
      share: total_cost_usd > 0 ? (by_tool[tool].cost_usd / total_cost_usd) * 100 : 0,
    }));
  });
}
