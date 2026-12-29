import { Component, computed, input } from '@angular/core';
import { MatCardModule } from '@angular/material/card';

const TITLES: Record<number, string> = {
  0: 'API sem resposta',
  200: 'Sem consumo no mês',
  400: 'Consulta inválida',
  404: 'Nenhum dado encontrado',
  500: 'Erro interno da API',
  502: 'API fora do ar',
  503: 'API indisponível',
  504: 'API não respondeu a tempo',
};

/** Card que explica o resultado da consulta. Em caso de erro, mostra também o status HTTP. */
@Component({
  selector: 'app-status-card',
  imports: [MatCardModule],
  templateUrl: './status-card.html',
  styleUrl: './status-card.css',
})
export class StatusCard {
  readonly code = input.required<number>();
  readonly messages = input.required<string[]>();

  protected readonly title = computed(() => TITLES[this.code()] ?? 'Não foi possível carregar os dados');

  // Azul para sucesso, laranja para problema na consulta (4xx) e vermelho para falha da API.
  protected readonly level = computed(() => {
    const code = this.code();
    if (code >= 200 && code < 300) return 'info';
    if (code >= 400 && code < 500) return 'warning';
    return 'failure';
  });
}
