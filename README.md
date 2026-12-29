# AI Usage Tracker

Registra o consumo de ferramentas de IA (Devin, GitHub Copilot e Amazon Bedrock) e mostra, em uma tela, quanto cada pessoa desenvolvedora consumiu no mês.

| Parte | Tecnologia | Endereço local |
|---|---|---|
| Frontend | Angular 22 + Angular Material, servido por nginx | http://localhost:4200 |
| API | Go 1.27, `net/http` | http://localhost:8080 |
| Banco | DynamoDB no LocalStack 4.12.0 | http://localhost:4566 |

## Como rodar

É preciso ter apenas o Docker com Docker Compose. Não é necessário ter conta na AWS.

Os comandos deste README são para bash. No Windows, use o Git Bash.

```bash
docker compose up --build
```

A tabela é criada automaticamente. A API só inicia depois que a tabela existe. Execute para inserir os dados de demonstração:

```bash
./scripts/seed.sh
```

O seed envia 18 eventos válidos (developers `dev-123`, `dev-456` e `dev-789`, no mês atual e no anterior) e 3 inválidos, mostrando o status de cada envio. Cada execução grava 18 eventos novos.

Abra http://localhost:4200, informe `dev-123` e clique em **Consultar**.

Para apagar tudo: `docker compose down -v`.

### Rodar sem Docker, para desenvolver

Deixe só o LocalStack no Docker e rode a API com Go 1.27 e o frontend com Node 24:

```bash
docker compose up -d localstack

# Terminal 1
cd api
DYNAMODB_ENDPOINT=http://localhost:4566 AWS_REGION=us-east-1 \
AWS_ACCESS_KEY_ID=test AWS_SECRET_ACCESS_KEY=test go run ./cmd/api

# Terminal 2 (o proxy.conf.json encaminha /api para a porta 8080)
cd frontend
npm ci
npm start
```

### Variáveis de ambiente da API

| Variável | Padrão | Uso |
|---|---|---|
| `PORT` | `8080` | Porta da API |
| `TABLE_NAME` | `usage-events` | Nome da tabela |
| `DYNAMODB_ENDPOINT` | vazio | Endereço do DynamoDB. Vazio usa a AWS real |
| `LOG_LEVEL` | `INFO` | `DEBUG`, `INFO`, `WARN` ou `ERROR` |
| `AWS_REGION`, `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` | — | Lidas pelo SDK da AWS. Localmente, as credenciais são `test` |

## Como testar

```bash
# A partir da raiz do projeto; os parênteses mantêm o terminal nela
(cd api && go test ./...)
(cd frontend && npm ci && npm test)
```

- **Validação:** cada regra do evento, vários erros juntos, campo ausente e custo zero.
- **Resumo:** somas por ferramenta, arredondamento, mês vazio e última atividade.
- **HTTP:** status 201, 400, 404, 500 e 503, além do middleware de log.
- **Frontend:** chamadas do `usage.service` e todos os estados da tela.

Esses testes usam um repositório falso em memória, por isso não dependem do Docker.

### Testes de integração

Verificam o acesso ao DynamoDB usando o LocalStack de verdade:

```bash
docker compose up -d --wait localstack
(cd api && go test -tags=integration ./internal/data)
```

- **Listagem:** ordem do mais recente para o mais antigo, `limit` e separação entre pessoas.
- **Mês:** primeiro e último instante do mês entram; os meses vizinhos não.
- **Paginação interna:** um mês com mais de 1 MB é lido até o fim.
- **Health:** falha quando a tabela não existe.

Cada teste cria uma tabela temporária e a apaga no final, sem tocar nos dados do seed. A tag `integration` mantém esses testes fora do `go test ./...`.

### Cobertura

| Parte | Cobertura | Sem teste automático |
|---|---|---|
| API (`internal/`), só testes unitários | 76,4% | Chamadas ao DynamoDB e leitura das variáveis de ambiente |
| API (`internal/`), com os de integração | 91,6% | Leitura das variáveis de ambiente |
| Frontend | 99,7% | — |

```bash
# API, com o LocalStack no ar. Sem "-tags=integration", mede só os unitários
(cd api && go test -tags=integration -coverpkg=./internal/... -coverprofile=/tmp/cover.out ./... && go tool cover -func=/tmp/cover.out)

# Frontend (depois do npm ci; --no-save não altera o package.json)
(cd frontend && npm install --no-save @vitest/coverage-v8@5.1.2 && npm test -- --coverage)
```

### CI

O GitHub Actions ([ci.yml](.github/workflows/ci.yml)) roda a cada push na `main` e em pull requests:

- **API:** `go vet`, testes unitários e testes de integração com o LocalStack.
- **Frontend:** testes e build de produção.
- **Ambiente completo:** sobe tudo com Docker Compose, roda o seed e confere o resumo.

## API

| Endpoint | Sucesso | Erros |
|---|---|---|
| `POST /events` | 201 com o evento gravado | 400 |
| `GET /developers/{developer_id}/events?limit=20` | 200, do mais recente para o mais antigo | 400, 404 |
| `GET /developers/{developer_id}/summary?month=2026-12` | 200 | 400, 404 |
| `GET /health` | 200 | 503 se não acessar a tabela |

Falhas inesperadas respondem 500. Todas as respostas trazem o header `X-Request-ID`.

### Gravar um evento

```bash
curl -i -X POST http://localhost:8080/events -H 'Content-Type: application/json' -d '{
  "event_id": "8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c",
  "developer_id": "dev-123",
  "tool": "devin",
  "quantity": 12.5,
  "cost_usd": 28.13,
  "timestamp": "2026-12-15T10:30:00Z"
}'
```

### Evento inválido (400)

```bash
curl -i -X POST http://localhost:8080/events -H 'Content-Type: application/json' -d '{
  "event_id": "8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c",
  "developer_id": "dev-123",
  "tool": "chatgpt",
  "quantity": 0,
  "cost_usd": 1,
  "timestamp": "2026-12-15T10:30:00Z"
}'
```

```json
{
  "errors": [
    { "field": "tool", "message": "deve ser um de: devin, copilot, bedrock" },
    { "field": "quantity", "message": "deve ser maior que 0" }
  ]
}
```

### Consultar

```bash
curl 'http://localhost:8080/developers/dev-123/events?limit=2'
curl 'http://localhost:8080/developers/dev-123/summary?month=2026-12'
curl http://localhost:8080/health
```

## Organização do código

```
api/
  cmd/api/main.go       lê a configuração, conecta as camadas e sobe o servidor
  internal/config/      variáveis de ambiente
  internal/domain/      Event, Summary e erros de negócio
  internal/handler/     rotas, JSON, status HTTP e log das requisições
  internal/service/     validação, resumo e a interface EventRepository
  internal/data/        implementação da interface com DynamoDB
frontend/src/app/
  pages/dashboard/      busca os dados e controla os estados da tela
  components/           formulário, cards, tabela por ferramenta, lista de eventos e card de status
  services/             chamadas à API
infra/localstack/       criação da tabela
scripts/seed.sh         dados de demonstração
```

O `handler` chama o `service`, que chama a interface `EventRepository`. O pacote `data` implementa essa interface. Assim, a regra de negócio não conhece HTTP nem DynamoDB e pode ser testada sozinha.

## Modelagem do DynamoDB

Tabela `usage-events`, no modo de cobrança `PAY_PER_REQUEST`:

| Chave | Formato | Exemplo |
|---|---|---|
| `pk` (partição) | `DEV#<developer_id>` | `DEV#dev-123` |
| `sk` (ordenação) | `<timestamp UTC>#<event_id>` | `2026-12-15T10:30:00.000Z#8f14e45f-...` |

**Por quê:** as duas leituras da API são sempre de uma única pessoa e ordenadas ou filtradas por data. Com essas chaves, cada uma vira uma `Query`, sem `Scan` e sem índice extra:

| Consulta | Operação |
|---|---|
| Gravar evento | `PutItem` |
| Últimos eventos | `Query` por `pk`, em ordem decrescente, com `Limit` |
| Eventos do mês | `Query` por `pk` e `begins_with(sk, "2026-12")` |

- O `event_id` no fim da `sk` evita que dois eventos no mesmo instante se sobrescrevam.
- O timestamp é gravado em UTC e sempre com 3 casas de milissegundos. O DynamoDB ordena a `sk` como texto, e a ordem só coincide com a do tempo se o formato for fixo.
- Cada `Query` retorna no máximo 1 MB. O resumo segue o `LastEvaluatedKey` até o fim para não somar só uma parte do mês.

## Decisões

**Validação**
- Todos os erros são acumulados e devolvidos juntos.
- `quantity` e `cost_usd` são ponteiros na entrada. Isso permite distinguir campo ausente (erro) de zero (válido para o custo).
- JSON malformado ou com tipo errado também responde 400 no mesmo formato. Nesse caso, só o primeiro problema é informado, pois a leitura do JSON falha antes da validação.
- `event_id` deve estar no formato com hifens. Espaços nas pontas do `developer_id` são removidos.
- O timestamp aceita o formato RFC 3339, um perfil do ISO-8601 que exige hora e fuso.

**Consultas**
- Pessoa sem nenhum evento: 404. Pessoa com eventos, mas não no mês pedido: 200 com zeros e `last_activity: null`.
- `limit` fora de 1 a 100 responde 400, em vez de ser ajustado em silêncio.
- `by_tool` sempre traz as 3 ferramentas.
- O mês é calculado em UTC, e a tela também mostra as datas em UTC. Um evento das 22h de 31/12 em Brasília conta em janeiro.
- O arredondamento para 2 casas acontece só no resultado final. Por isso, a soma dos custos por ferramenta pode diferir do total em 1 centavo.
- O resumo é calculado a cada consulta. Guardar totais prontos seria mais rápido, mas exigiria mantê-los sincronizados com os eventos.

**Logs**
- JSON, com uma linha por requisição: `request_id`, `method`, `path`, `status` e `duration_ms`.
- O `request_id` volta no header `X-Request-ID` e aparece nos logs de erro. Com ele, é possível achar no log a requisição que falhou.
- No 400, o log traz os campos inválidos. No 500, traz o erro original, enquanto o cliente recebe só uma mensagem genérica.
- O corpo da requisição não é registrado. `/health` com sucesso fica em `DEBUG` para não poluir.

**Frontend**
- O nginx serve o Angular e encaminha `/api/` para a API. Como o navegador só fala com a porta 4200, não é preciso configurar CORS.
- Só a página `dashboard` usa o service. Os demais componentes recebem dados por inputs e avisam por outputs.
- Os estados da tela (inicial, carregando, erro, vazio e sucesso) são um único tipo, então dois deles nunca ocorrem juntos.
- Erro e vazio aparecem em um card com a mensagem. O status HTTP só é mostrado nos erros. A API continua respondendo JSON, e a tela o traduz.
- A lista mostra os 10 eventos mais recentes de qualquer mês, pois o endpoint de listagem não filtra por mês.

## Limitações e próximos passos

- **Evento duplicado:** reenviar o mesmo `event_id` com o mesmo timestamp sobrescreve o registro. Com outro timestamp, conta duas vezes. Eu resolveria com uma transação que grava o evento e um marcador `EVENT#<event_id>`, os dois condicionados a não existir, respondendo 409.
- **Paginação:** a listagem traz no máximo 100 eventos. Eu devolveria um `next_token` com a posição da última chave lida.
- **Dados locais:** o LocalStack gratuito não guarda os dados quando o container é recriado ou reiniciado. Basta rodar o seed de novo.
- **Custos em `float64`:** é simples e suficiente aqui. Em um sistema de cobrança, eu usaria decimal.
- **Valores extremos:** números fora da faixa do DynamoDB (acima de cerca de 10^125) e `developer_id` acima de 2 KB respondem 500 em vez de 400.
- **Segurança:** não há autenticação. Em produção, cada pessoa deveria ver só o próprio consumo.
- **Também faria:** encerramento gracioso da API e documentação OpenAPI.

## Uso de IA

Usei o Claude Code para escrever o código, os testes e a documentação a partir de regras e especificações que eu passei pra ele. Nela defini a estrutura das camadas, as chaves do DynamoDB, as regras de validação, o formato dos logs, os casos de teste e os detalhes do frontend.
