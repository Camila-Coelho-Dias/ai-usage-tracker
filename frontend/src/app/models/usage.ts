// Tipos das respostas da API. Os nomes seguem o JSON, por isso usam snake_case.

export type Tool = 'devin' | 'copilot' | 'bedrock';

export interface ToolSummary {
  quantity: number;
  cost_usd: number;
  events: number;
}

export interface Summary {
  developer_id: string;
  month: string;
  total_cost_usd: number;
  total_events: number;
  by_tool: Record<Tool, ToolSummary>;
  last_activity: string | null;
}

export interface UsageEvent {
  event_id: string;
  tool: Tool;
  quantity: number;
  cost_usd: number;
  timestamp: string;
}

export interface EventListResponse {
  items: UsageEvent[];
}

/** Corpo das respostas de erro da API. */
export interface ApiErrorResponse {
  errors: { field?: string; message: string }[];
}

/** O que a pessoa preencheu no formulário de busca. */
export interface SearchParams {
  developerId: string;
  month: string;
}

/** Nome e unidade de cada ferramenta, para exibir na tela. */
export const TOOL_INFO: Record<Tool, { name: string; unit: string }> = {
  devin: { name: 'Devin', unit: 'ACUs' },
  copilot: { name: 'GitHub Copilot', unit: 'requisições' },
  bedrock: { name: 'Amazon Bedrock', unit: 'tokens' },
};
