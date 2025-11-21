# EDA Wallet Core (Go + MySQL + Kafka)

Este projeto implementa um núcleo de carteira digital (wallet core) com foco em Event-Driven Architecture (EDA). Ele expõe uma API HTTP para criação de clientes, contas e transações; persiste dados em MySQL; e publica eventos no Kafka quando transações são realizadas e saldos são atualizados.

Principais pontos:
- API HTTP com Go (chi router)
- Banco de dados MySQL com schema inicial automático
- Publicação de eventos no Kafka (tópicos: `transactions` e `balances`)
- Padrões de arquitetura: Use Cases, Gateways/Repositories, UoW (Unit of Work), Event Dispatcher
- Ambiente de desenvolvimento com Docker Compose, incluindo phpMyAdmin e Redpanda Console


## Sumário
- Visão Geral da Arquitetura
- Serviços (Docker Compose)
- Variáveis de Ambiente
- Estrutura do Projeto
- Esquema do Banco de Dados
- API HTTP (Endpoints e Exemplos)
- Eventos (Kafka)
- Como Executar
- Testes
- Dicas de Troubleshooting


## Visão Geral da Arquitetura

Fluxo principal:
1. A API recebe comandos (HTTP POST) para criar clientes, criar contas e realizar transações.
2. Os casos de uso (use cases) orquestram regras de negócio, acessam repositórios (gateways) e utilizam UoW para transações no banco.
3. Ao criar transações, eventos de domínio são disparados via `EventDispatcher` e publicados no Kafka por handlers específicos.
4. Serviços externos podem consumir os tópicos Kafka para reagir a transações e atualizações de saldo.

Componentes relevantes:
- Web Server (`internal/web/webserver`): roteia requisições com chi.
- Handlers Web: traduzem HTTP <-> DTOs dos casos de uso.
- Use Cases: implementam a lógica de aplicação (create_client, create_account, create_transaction).
- Gateways/DB: repositórios para MySQL (accounts, clients, transactions).
- Event Dispatcher/Handlers: abstração para registrar e despachar eventos para múltiplos handlers (Kafka).
- Kafka Producer: publica mensagens nos tópicos configurados.


## Serviços (Docker Compose)
Arquivo: `docker-compose.yaml`

- eda_go: aplicação Go (porta mapeada de acordo com `APP_PORT`) com hot-reload via bind mount.
- eda_mysql: MySQL 8 (porta host 3307 -> 3306 container). Volumes: `.data/mysql` e `scripts/mysql` para schema inicial.
- eda_phpmyadmin: Console web do MySQL (porta 8089). Host: `eda_mysql`, usuário: `root`, senha: `root`.
- eda_kafka: Kafka single-node (KRaft) com listeners 9092/29092 e auto-criação de tópicos.
- eda_kafka_console: Redpanda Console (UI) em `http://localhost:8099` para visualizar tópicos/mensagens.

Rede: `wallet-network` (bridge).


## Variáveis de Ambiente
Arquivo de exemplo: `.env.example` (copie para `.env`)

- DB_HOST=eda_mysql
- DB_PORT=3306
- DB_USER=root
- DB_PASSWORD=root
- DB_NAME=wallet
- KAFKA_BOOTSTRAP_SERVERS=eda_kafka:29092
- KAFKA_GROUP_ID=wallet
- APP_PORT=1234

A aplicação lê essas variáveis em `cmd/walletcore/main.go` para construir o DSN do MySQL e a configuração do Kafka.


## Estrutura do Projeto (parcial)

- cmd/walletcore/main.go — Bootstrap da aplicação (DB, Kafka, eventos, webserver)
- api/client.http — Exemplos de requisições HTTP (REST Client)
- internal/
  - database/ — Repositórios MySQL (clients, accounts, transactions)
  - entity/ — Entidades de domínio (Client, Account, Transaction)
  - event/ — Eventos de domínio e handlers
  - usecase/ — Casos de uso (create_client, create_account, create_transaction)
  - web/ — Handlers HTTP e servidor web (chi)
- pkg/
  - events/ — Interfaces e dispatcher de eventos
  - kafka/ — Producer/Consumer Kafka
  - uow/ — Implementação de Unit of Work
- scripts/mysql/init.sql — Script para criação de tabelas
- docker-compose.yaml — Orquestração de serviços


## Esquema do Banco de Dados
Script: `scripts/mysql/init.sql`

Tabelas:
- clients
  - id (CHAR(36) PK), name, email (UNIQUE), created_at
- accounts
  - id (CHAR(36) PK), client_id (FK clients), balance (DECIMAL), created_at
- transactions
  - id (CHAR(36) PK), account_id_from (FK accounts), account_id_to (FK accounts), amount (DECIMAL > 0), created_at

Índices e FKs definidos conforme script. Delete de clients propaga para accounts (CASCADE). Restrições para transactions.


## API HTTP (Endpoints e Exemplos)
Servidor: por padrão roda em `:1234` (configurável via `APP_PORT`).

Rota de saúde:
- GET / → "hello eda"

1) Criar Cliente
- POST /clients
- Body JSON:
  {
    "name": "Wander Douglas",
    "email": "wander@dev.com"
  }
- Respostas: 201 Created com JSON do cliente criado; 400 em caso de erro de validação.

2) Criar Conta
- POST /accounts
- Body JSON:
  {
    "client_id": "<uuid-do-cliente>"
  }
- Respostas: 201 Created com JSON da conta; 400 em erros.

3) Criar Transação
- POST /transactions
- Body JSON:
  {
    "account_id_from": "<uuid-da-conta-origem>",
    "account_id_to": "<uuid-da-conta-destino>",
    "amount": 100.50
  }
- Respostas: 201 Created com JSON:
  {
    "id": "<uuid-transacao>",
    "account_id_from": "...",
    "account_id_to": "...",
    "amount": 100.5
  }
- Em caso de erro (ex.: saldo insuficiente ou IDs inválidos): 400 com mensagem de erro.

Dica: Você pode usar `api/client.http` (VS Code/JetBrains HTTP Client) com as três requisições de exemplo já prontas.


## Eventos (Kafka)
Eventos de domínio e handlers estão em `internal/event` e `internal/event/handler`.

Durante `CreateTransactionUseCase`:
- Evento `TransactionCreated` é publicado no tópico `transactions`.
  - Payload: { id, account_id_from, account_id_to, amount }
- Evento `BalanceUpdated` é publicado no tópico `balances`.
  - Payload: {
      account_id_from,
      account_id_to,
      balance_account_id_from,
      balance_account_id_to
    }

Handlers:
- `TransactionCreatedKafkaHandler` → publica em `transactions`
- `UpdateBalanceKafkaHandler` → publica em `balances`

Observações:
- `docker-compose.yaml` habilita auto-criação de tópicos.
- Use Redpanda Console em http://localhost:8099 para inspecionar mensagens.


## Como Executar
Pré-requisitos: Docker e Docker Compose.

1. Copiar variáveis de ambiente:
   cp .env.example .env

2. Subir os serviços:
   docker compose up --build

3. Aguardar saúde dos serviços MySQL e Kafka (o serviço `eda_go` depende deles). O servidor HTTP será iniciado com a mensagem "Server is running".

4. Testar as rotas usando o arquivo `api/client.http` ou curl.

Acesso rápido:
- API: http://localhost:1234 (ou porta definida em APP_PORT)
- phpMyAdmin: http://localhost:8089 (host: eda_mysql, user: root, pass: root)
- Redpanda Console: http://localhost:8099 (brokers: eda_kafka:29092)
- MySQL: localhost:3307 (user: root, pass: root)


### Execução sem Docker (avançado)
- Requer MySQL e Kafka acessíveis conforme variáveis de ambiente.
- Exporte as variáveis (veja `.env.example`) e rode:
  go run ./cmd/walletcore


## Testes
Há testes unitários para entidades, repositórios, eventos e casos de uso em `internal/...` e `pkg/...`.

Para executar (de preferência dentro do container `eda_go`):
- docker compose exec eda_go bash
- go test ./...


## Dicas de Troubleshooting
- Porta já em uso:
  - API: ajuste `APP_PORT` no `.env`.
  - MySQL/PhpMyAdmin/Redpanda Console: ajuste mapeamentos no `docker-compose.yaml`.
- Conexão MySQL falhou:
  - Verifique se `eda_mysql` está healthy e credenciais em `.env`.
  - Confirme que o schema foi aplicado (scripts em `scripts/mysql`).
- Kafka indisponível ou sem mensagens:
  - Verifique o container `eda_kafka` e sua healthcheck.
  - Confira se os tópicos `transactions` e `balances` estão visíveis no Redpanda Console.
- Erros 400 ao criar transação:
  - Confirme que as contas existem e que há saldo suficiente na conta de origem.
