export interface MonthOption {
  value: string; // formato da API: 2026-12
  label: string; // formato da tela: dezembro de 2026
}

/** Lista os últimos 12 meses, do atual para trás. Usa UTC, como a API. */
export function lastMonths(now: Date): MonthOption[] {
  return Array.from({ length: 12 }, (_, monthsAgo) => {
    // Date.UTC aceita mês negativo e volta para o ano anterior sozinho.
    const date = new Date(Date.UTC(now.getUTCFullYear(), now.getUTCMonth() - monthsAgo, 1));
    return {
      value: date.toISOString().slice(0, 7),
      label: date.toLocaleDateString('pt-BR', { month: 'long', year: 'numeric', timeZone: 'UTC' }),
    };
  });
}
