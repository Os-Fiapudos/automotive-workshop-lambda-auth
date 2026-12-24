# automotive-workshop-lambda-auth

Função serverless de **autenticação do cliente por CPF ou CNPJ** do sistema
`automotive-workshop` (Fase 3, card F3-07). Recebe o documento, consulta o cliente no
PostgreSQL da API e devolve um JWT com `role=customer`, que a API aceita nas rotas
`/api/v1/customer/me*`.

Especificação de origem (no repositório `automotive-workshop-api`):
`specs/cpf-authentication/` (requisitos BR1–BR6, AC1–AC5; design §7) e as decisões D3, D4,
D19 e D20 de `docs/project/fase-3/plano.md` §6.4.

## Diagrama

```mermaid
flowchart LR
    c["Cliente"] -- "POST /api/v1/auth/customer/login" --> gw["API Gateway<br/>(stack edge do infra-k8s)"]
    gw -- "AWS_PROXY, payload 2.0" --> fn["Lambda<br/>cmd/lambda → lambdaadapter → httpapi → authn"]
    fn -- "JWT_SECRET, DATABASE_URL<br/>(início a frio)" --> sm["Secrets Manager"]
    fn -- "SELECT em customers<br/>(usuário somente leitura)" --> rds[("RDS PostgreSQL 16")]
    fn -- "JWT role=customer, 1 h" --> c
    c -- "Bearer" --> api["API no EKS<br/>/api/v1/customer/me*"]
```

A função e a API só compartilham o `JWT_SECRET` (D4) e a tabela `customers`. Diagramas
completos: `docs/architecture/diagramas.md` no repositório da API.

## Contrato

`POST /api/v1/auth/customer/login` (rota do API Gateway HTTP API, integração `AWS_PROXY`,
payload 2.0 — criada em `automotive-workshop-infra-k8s/stacks/edge`).

| Entrada | Resposta |
|---|---|
| `{"document": "123.456.789-09"}` de cliente `ACTIVE` | **200** `{"access_token", "token_type": "Bearer", "expires_in": 3600}` |
| documento vazio, tamanho errado ou dígito inválido | **400** `INVALID_DOCUMENT` |
| documento válido sem cliente, ou cliente `INACTIVE` | **401** `UNAUTHORIZED` — corpo idêntico nos dois casos (D20) |
| falha de banco/segredo | **500** `INTERNAL_ERROR`, sem detalhe interno |
| outro método | **405** |

CPF e CNPJ (numérico e alfanumérico, em vigor desde jul/2026) são aceitos com ou sem
pontuação. A validação é uma **cópia** de `internal/shared/document` da API (D19) — ao mudar
lá, copie de novo (os testes vêm junto).

**Token** — HS256 com o **mesmo `JWT_SECRET` da API** (D4), claims `sub` (id do cliente),
`role` = `customer`, `iat`, `exp` (1 h). `internal/token/contract_test.go` verifica o token
com as mesmas regras do `Verify` da API (HS256, `exp` obrigatório, `sub` não vazio, papel
conhecido): se a API mudar essas regras, mude o teste junto.

Logs em JSON (`log/slog`), com `event` (`customer_login.succeeded`, `.unauthorized`,
`.invalid_document`, `.error`) — **o documento nunca é logado**.

## Estrutura

| Caminho | Papel |
|---|---|
| `internal/document` | cópia da validação de CPF/CNPJ da API |
| `internal/authn` | caso de uso: valida → busca → decide → emite |
| `internal/token` | emissão do JWT + teste de contrato com a API |
| `internal/store` | consulta `SELECT id, status FROM customers WHERE document = $1` (pgx) |
| `internal/secrets` | `JWT_SECRET`/`DATABASE_URL` do Secrets Manager (`*_SECRET_ARN`) ou do ambiente |
| `internal/httpapi` | `http.Handler` único com o envelope de erro da API |
| `internal/lambdaadapter` | evento API Gateway v2 ⇄ `http.Handler` |
| `cmd/lambda` | entrypoint na AWS (`bootstrap`, `provided.al2023`, arm64) |
| `cmd/local` | o mesmo handler em `net/http`, para desenvolvimento |
| `terraform/` | função, log group (7 dias), VPC config, variáveis de ambiente |

## Configuração

| Variável | Onde | Uso |
|---|---|---|
| `JWT_SECRET_ARN` | AWS | segredo `automotive-workshop/<env>/app` (JSON com `JWT_SECRET`), criado pelo infra-k8s |
| `DATABASE_URL_SECRET_ARN` | AWS | segredo `automotive-workshop/<env>/database-lambda` (JSON com `DATABASE_URL` do usuário **somente leitura** `lambda_auth_<env>`), criado pelo infra-db |
| `JWT_SECRET`, `DATABASE_URL` | local | usados quando os `*_ARN` não existem |
| `TOKEN_TTL` | ambos | padrão `1h` (D20) |
| `LISTEN_ADDR` | local | padrão `:8090` |

Nenhuma credencial vira variável de ambiente da Lambda: só os ARNs.

## Desenvolvimento local

Com a stack do `automotive-workshop-api` no ar (`docker compose up -d`, banco com o seed):

```bash
go test ./...                                   # unitários
DATABASE_URL='postgres://workshop:workshop@localhost:5432/automotive_workshop?sslmode=disable' \
  go test ./internal/store/                      # integração com o seed da API

export JWT_SECRET=<o mesmo JWT_SECRET do .env da API>
export DATABASE_URL='postgres://workshop:workshop@localhost:5432/automotive_workshop?sslmode=disable'
go run ./cmd/local &
TOKEN=$(curl -s -d '{"document":"123.456.789-09"}' localhost:8090/api/v1/auth/customer/login | jq -r .access_token)
curl -H "Authorization: Bearer $TOKEN" localhost:8080/api/v1/customer/me/service-orders
```

Clientes do seed: João `123.456.789-09` (ativo) e Carlos `111.222.333-96` (inativo → 401).

## Build e deploy

```bash
scripts/build.sh                                # build/function.zip (bootstrap linux/arm64)
cd terraform
terraform init -backend-config="bucket=<state bucket>" \
  -backend-config="key=lambda-auth/homologacao.tfstate" -backend-config="region=us-east-1"
terraform apply -var environment=homologacao -var state_bucket=<state bucket>
```

A pipeline (`.github/workflows/ci.yml`) faz o mesmo em `develop` → homologação e `main` →
produção, num push ou numa execução manual, **só com `CLOUD_DEPLOY_ENABLED=true`**. Ordem de aplicação entre os repositórios:
infra-k8s `stacks/cluster` → infra-db → **esta função** → infra-k8s `stacks/edge` (que cria a
rota e a permissão de invocação a partir dos outputs `function_name`/`invoke_arn`).

### Pré-requisitos externos (pendentes do time)

- Repositório no GitHub (org `Os-Fiapudos`), Environments `homologacao`/`producao` com os
  secrets `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_SESSION_TOKEN` (Learner Lab,
  renovar a cada ~4 h, com o `scripts/set-aws-credentials.sh` do infra-k8s) e as variáveis
  `AWS_REGION`, `CLOUD_DEPLOY_ENABLED` e, opcional, `TF_STATE_BUCKET`.
- Bucket S3 do state (o mesmo dos repositórios de infra, criado pelo job `cluster` do infra-k8s).
- `LabRole` precisa permitir à Lambda criar ENIs na VPC e ler os dois segredos — confirmar
  no Learner Lab.
- A VPC precisa de saída (NAT, criado pelo infra-k8s) ou de um VPC endpoint de Secrets
  Manager para a função ler os segredos.
