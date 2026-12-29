#!/bin/bash
# Popula a API com 18 eventos válidos e 3 inválidos, usando só bash e curl.
# Uso: ./scripts/seed.sh   (ou API_URL=http://outro-host:8080 ./scripts/seed.sh)
set -euo pipefail

API_URL="${API_URL:-http://localhost:8080}"
VALID_PER_MONTH=9
unexpected=0

# Datas em segundos, sempre em UTC. Os eventos do mês atual são espalhados entre
# o dia 1º e agora: assim nunca caem no futuro nem em outro mês, em qualquer dia.
now=$(date -u +%s)
month_start=$(date -u -d "$(date -u +%Y-%m-01)" +%s)
previous_month=$(date -u -d "@$((month_start - 86400))" +%Y-%m)

new_uuid() {
  printf '%04x%04x-%04x-4%03x-8%03x-%04x%04x%04x' \
    $RANDOM $RANDOM $RANDOM $((RANDOM % 4096)) $((RANDOM % 4096)) $RANDOM $RANDOM $RANDOM
}

# post_event <status esperado> <descrição> <json>
post_event() {
  local response status
  response=$(curl -s -w '\n%{http_code}' -X POST "$API_URL/events" \
    -H 'Content-Type: application/json' -d "$3") || {
    echo "Não foi possível conectar em $API_URL. A API está no ar?" >&2
    exit 1
  }
  status="${response##*$'\n'}"
  echo "[$status] $2"
  if [ "$status" != 201 ]; then
    echo "      ${response%$'\n'*}"
  fi
  if [ "$status" != "$1" ]; then
    echo "      ^ inesperado: deveria ser $1"
    unexpected=$((unexpected + 1))
  fi
}

# send_valid <developer> <ferramenta> <quantidade> <custo> <timestamp>
send_valid() {
  post_event 201 "$1 $2 quantidade=$3 custo=$4 em $5" \
    "{\"event_id\":\"$(new_uuid)\",\"developer_id\":\"$1\",\"tool\":\"$2\",\"quantity\":$3,\"cost_usd\":$4,\"timestamp\":\"$5\"}"
}

# Custos: devin 2.25/ACU, copilot 0.04/requisição, bedrock 0.00038/token.
echo "== Mês atual =="
position=0
while read -r developer tool quantity cost; do
  position=$((position + 1))
  seconds=$((month_start + (now - month_start) * position / (VALID_PER_MONTH + 1)))
  send_valid "$developer" "$tool" "$quantity" "$cost" "$(date -u -d "@$seconds" +%Y-%m-%dT%H:%M:%SZ)"
done <<'EVENTS'
dev-123 devin 12.5 28.125
dev-456 copilot 120 4.80
dev-789 bedrock 8000 3.04
dev-123 copilot 85 3.40
dev-456 devin 4 9.00
dev-789 devin 6.5 14.625
dev-123 bedrock 15000 5.70
dev-456 bedrock 22000 8.36
dev-789 copilot 60 2.40
EVENTS

echo "== Mês anterior ($previous_month) =="
while read -r developer tool quantity cost day; do
  send_valid "$developer" "$tool" "$quantity" "$cost" "$previous_month-${day}T14:30:00Z"
done <<'EVENTS'
dev-123 devin 8 18.00 03
dev-456 copilot 200 8.00 05
dev-789 bedrock 30000 11.40 08
dev-123 copilot 150 6.00 11
dev-456 devin 3.5 7.875 14
dev-789 devin 10 22.50 17
dev-123 bedrock 9500 3.61 20
dev-456 bedrock 12000 4.56 23
dev-789 copilot 95 3.80 26
EVENTS

echo "== Inválidos (o esperado é 400) =="
tomorrow_iso=$(date -u -d "@$((now + 86400))" +%Y-%m-%dT%H:%M:%SZ)
post_event 400 "ferramenta desconhecida" \
  "{\"event_id\":\"$(new_uuid)\",\"developer_id\":\"dev-123\",\"tool\":\"chatgpt\",\"quantity\":1,\"cost_usd\":1,\"timestamp\":\"$previous_month-10T12:00:00Z\"}"
post_event 400 "vários erros juntos" \
  '{"event_id":"abc","developer_id":"","tool":"devin","quantity":0,"cost_usd":-1}'
post_event 400 "data futura" \
  "{\"event_id\":\"$(new_uuid)\",\"developer_id\":\"dev-123\",\"tool\":\"devin\",\"quantity\":1,\"cost_usd\":2.25,\"timestamp\":\"$tomorrow_iso\"}"

if [ "$unexpected" -gt 0 ]; then
  echo "Seed terminou com $unexpected resposta(s) inesperada(s)."
  exit 1
fi
echo "Seed concluído: 18 eventos gravados e 3 recusados."
