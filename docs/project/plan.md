# Projeto Dune: avaliação de Zero Trust contra movimento lateral

Status: aguardando aprovação de execução. Nenhuma issue criada.

## 1. Objetivo

Medir quanto cada camada de controle reduz o movimento lateral entre microsserviços depois que um serviço público é invadido: identidade na camada 4, política de método e caminho na camada 7, e capacidade carregada em token.

Base: TCC "Mitigação de Movimento Lateral entre Microsserviços por meio de uma Arquitetura Zero Trust".

Fora de escopo: segurança do plano de controle do Kubernetes, uso da API do cluster com o token do pod, envio real de e-mail, fila de mensagens, login de usuário final, controle de estoque de ingressos, avaliação de desempenho e comparação com políticas de rede nativas.

## 2. O sistema

Plataforma de venda de ingressos. Quatro microsserviços, cada um com banco Postgres próprio, conta de serviço própria e template Lab adaptado.

| Serviço | Criticidade | Papel | Dados | Endpoints |
|---|---|---|---|---|
| **ticket** (checkout) | baixa, público, **invadido** | reserva, cobra, confirma, cancela, reenvia confirmação; guarda o token de cobrança | ingressos: evento, lote, preço congelado, status, comprador, código | `POST /v1/tickets`, `GET /v1/tickets/{id}`, `POST /v1/tickets/{id}/pay`, `POST /v1/tickets/{id}/cancel`, `POST /v1/tickets/{id}/confirmation` |
| **billing** | alta | cria cobrança e estorno | cobranças: ingresso, valor, moeda, status, data | `POST /v1/charges` (token), `GET /v1/charges`, `GET /v1/charges/{id}` e `POST /v1/refunds`, os três últimos proibidos ao ticket |
| **customer** | alta | cadastro dos compradores | nome, e-mail, documento | `GET /v1/customers/{id}` para o notification; `GET /v1/customers/export` proibido a todos |
| **notification** | baixa, intermediário | monta e registra a confirmação com o código | confirmações: ingresso, comprador, e-mail, mensagem, data | `POST /v1/notifications`; `GET /v1/notifications` proibido ao ticket |

A transformação crítica está no ticket: serviço público de baixa criticidade que, invadido, carrega um token com poder de criar e estornar dinheiro.

## 3. Fluxo de compra

```mermaid
sequenceDiagram
  participant B as Comprador
  participant T as ticket
  participant P as billing
  participant N as notification
  participant C as customer
  B->>T: POST /v1/tickets {event_id, lot_id, customer_id}
  T->>T: congela preço do lote e cria reserved
  T-->>B: 201 {id, status: reserved, price_cents, currency}
  B->>T: POST /v1/tickets/{id}/pay
  T->>P: POST /v1/charges {ticket_id, amount_cents, currency} + token
  P-->>T: 200 {id, status: paid} (ou 201 se criou agora)
  T->>T: marca paid no instante, gera o código
  T->>N: POST /v1/notifications {ticket_id, customer_id, code, message}
  N->>C: GET /v1/customers/{id}
  C-->>N: nome e e-mail
  N-->>T: 200 {id} (ou 201)
  T-->>B: 200 {status: paid, code, payment: {charge_id, state_at_pay: paid}, confirmation: {status: registered}}
```

Estados do ingresso: `reserved -> paid`, `reserved -> cancelled`. Cancelar ingresso pago exigiria estorno, que o ticket não tem autorização para pedir.

`GET /v1/tickets/{id}` devolve `status` do ingresso, `price` congelado e `payment: {charge_id, state_at_pay}`. `state_at_pay` é o estado da cobrança no instante da resposta do billing, nunca uma leitura atual. Se um estorno acontecer depois, o ticket continua `paid` e isso é consequência aceita e medível.

## 4. Regras que fecham a lógica

| Regra | Decisão | Por quê |
|---|---|---|
| Preço | congelado no banco do ticket no momento da reserva, vindo do lote | preço lido no `pay` deixaria a cobrança mudar entre reservar e pagar |
| Estoque | nenhum controle na PoC: lote tem preço, não quantidade | estoque traria expiração de reserva e uma corrida que não é objeto do estudo |
| Cobrança única | `unique(ticket_id)` no billing | invariante de negócio pertence ao billing |
| Repetição do `pay` | billing devolve **200 com a cobrança existente**, 201 quando cria | o chamador pode repetir sem dedupe próprio e sem cobrança dupla |
| Timeout de 2s | ticket responde 502 com ingresso ainda `reserved`; repetir o `pay` reconcilia pelo mesmo `POST /v1/charges` | retry idempotente evita dar ao ticket leitura proibida de cobrança |
| Cobrança órfã | aceita e declarada: cobrança criada, resposta perdida, comprador não repete | custo aceito na PoC, detectável por auditoria no billing |
| Corrida `cancel` x `pay` | `UPDATE ... WHERE status='reserved'`; quem perde recebe 409 | dois caminhos não podem vencer a mesma transição |
| Confirmação | `unique(ticket_id)` no notification; reenvio devolve 200 com a existente | `POST /confirmation` pode ser repetido sem duplicar linha |
| Dados do comprador | notification guarda cópia do nome e e-mail como snapshot da confirmação | a confirmação precisa registrar o que foi enviado, não o cadastro atual |

## 5. Dono de cada fato

| Fato | Dono | Quem só referencia |
|---|---|---|
| dados do comprador | customer | notification (snapshot na confirmação) |
| cobrança, estorno, dinheiro liquidado | billing | ticket (guarda `charge_id` e o estado daquele instante) |
| preço do lote e preço congelado | ticket | ninguém |
| ciclo do ingresso | ticket | ninguém |
| confirmação registrada | notification | ticket (vê `registered` ou `pending`) |
| quem pode falar com quem | infra: identidade e política | serviços não checam nada |
| capacidade de mover dinheiro | emissor do token | billing não valida token no código |

## 6. Comunicação e identidade

- HTTP/JSON síncrono por nome interno do Kubernetes, cliente externo como porta no domínio usando o `httpx` do Lab, timeout de 2s, sem retry no cliente.
- Token RS256 emitido por `infra/jwt-issuer` com `sub=ticket`, `aud=billing`, `scope=charge:create`, guardado em Secret e entregue ao ticket por variável de ambiente. O escopo `refund:create` não é emitido para o ticket.
- Identidade de cada chamada: conta de serviço do namespace, por exemplo `ticket/ticket`.

Cada porta decide uma coisa só, declarada uma vez:

| Porta | Decide | Não decide |
|---|---|---|
| ztunnel (camada 4) | quem pode abrir conexão com este serviço | método, caminho, token |
| waypoint (camada 7) | método, caminho e validade do token com escopo | quem é o chamador na camada 4 |
| código do serviço | regra de negócio e transição de estado | autorização, por decisão de projeto |

Como no C1 não há malha e o billing não valida token no código, o C1 é por definição o cenário sem nenhum controle. Isso é a linha de base, não uma falha.

## 7. Decisão estrutural: o token no serviço público é deliberado

O ticket, público e de baixa criticidade, carrega o token que cria e estorna dinheiro. A alternativa segura (comprador paga direto no billing, e o billing avisa o ticket) fecha a falha de raiz, mas apaga o cenário do estudo. Mantemos a versão vulnerável por decisão explícita, e a alternativa segura entra como trabalho futuro na conclusão.

O registro dessa decisão, com alternativas e consequências, é o ADR da issue 3. O repositório não guarda ADR em arquivo: o histórico de decisão fica na issue, junto do contexto que a originou.

## 8. Estrutura do repositório

Um módulo Go por serviço, cada um com o template Lab inteiro dentro. Sem módulo compartilhado: o código de plataforma é copiado e adaptado, porque a malha estuda serviços independentes e um módulo comum reintroduziria o acoplamento que o experimento quer medir.

```text
dune/
├── Taskfile.yml                  # orquestra: up, build, load, migrate, test, atk
├── .github/workflows/
│   ├── services.yml              # matriz: ticket, billing, customer, notification
│   └── atk.yml
├── docs/
│   └── project/                  # plano aprovado, sem ADR em arquivo
│       └── plan.md
├── services/
│   ├── ticket/                   # template Lab adaptado
│   │   ├── go.mod, go.sum
│   │   ├── Taskfile.yml, Dockerfile, docker-compose.yml
│   │   ├── .air.toml, .env.example, .golangci.yml, .dockerignore
│   │   ├── cmd/api/main.go
│   │   ├── config/config.go
│   │   ├── db/migration/
│   │   │   ├── 000001_create_tickets.up.sql
│   │   │   └── 000001_create_tickets.down.sql
│   │   ├── internal/
│   │   │   ├── ticket/
│   │   │   │   ├── ticket.go
│   │   │   │   ├── model/{ticket.go, ticket_test.go}
│   │   │   │   ├── repository/{ticket_repository.go, transaction_manager.go}
│   │   │   │   ├── usecase/
│   │   │   │   │   ├── usecase.go
│   │   │   │   │   ├── create_ticket.go, pay_ticket.go, cancel_ticket.go
│   │   │   │   │   ├── get_ticket.go, confirm_ticket.go
│   │   │   │   │   └── *_test.go, setup_test.go
│   │   │   │   ├── http/endpoint/
│   │   │   │   │   ├── endpoint.go
│   │   │   │   │   ├── create_ticket_v1.go, get_ticket_v1.go, pay_ticket_v1.go
│   │   │   │   │   ├── cancel_ticket_v1.go, confirm_ticket_v1.go
│   │   │   │   │   └── *_test.go, setup_test.go
│   │   │   │   └── client/
│   │   │   │       ├── charger.go          # porta
│   │   │   │       ├── billing/charger.go   # adaptador httpx
│   │   │   │       ├── notifier.go         # porta
│   │   │   │       └── notifier/{http.go, memory.go}
│   │   │   ├── platform/
│   │   │   │   ├── httpx/{client.go, request.go, response.go, server.go}
│   │   │   │   ├── o11y/logging/logging.go
│   │   │   │   ├── store/postgrex/{postgrex.go, query.go, statements.go, transaction.go, error.go}
│   │   │   │   └── validator/{validator.go, error.go}
│   │   │   └── shared/
│   │   │       ├── core/{id.go, model.go}
│   │   │       └── customerr/{customerr.go, httperr.go}
│   │   ├── test/container/postgres.go
│   │   └── docs/internals/       # architecture, coding-patterns, commands, testing, ...
│   ├── billing/                  # mesmo esqueleto
│   │   └── internal/billing/
│   │       ├── model/charge.go   # Status: paid | refunded
│   │       ├── repository/{charge_repository.go, transaction_manager.go}
│   │       ├── usecase/{create_charge.go, refund_charge.go, get_charge.go}
│   │       └── http/endpoint/{charge_v1.go, refund_v1.go, get_charge_v1.go}
│   ├── customer/                 # mesmo esqueleto
│   │   └── internal/customer/
│   │       ├── model/customer.go
│   │       ├── repository/customer_repository.go
│   │       ├── usecase/{get_customer.go, export_customers.go}
│   │       └── http/endpoint/{get_customer_v1.go, export_customers_v1.go}
│   └── notification/             # mesmo esqueleto
│       └── internal/notification/
│           ├── model/notification.go
│           ├── repository/notification_repository.go
│           ├── usecase/{send_notification.go, list_notifications.go}
│           ├── http/endpoint/{send_notification_v1.go, list_notifications_v1.go}
│           └── client/
│               ├── customer_reader.go      # porta
│               └── customer/reader.go      # adaptador httpx
├── atk/                          # módulo próprio, fora dos serviços
│   ├── go.mod, go.sum
│   ├── Taskfile.yml, Dockerfile
│   ├── cmd/atk/main.go           # subcomandos: recon, l4, l7, identity, sniff, abuse
│   ├── internal/
│   │   ├── recon/                # descoberta de serviços e portas
│   │   ├── access/               # chamadas L4 e L7, via Service e via IP do pod
│   │   ├── identity/             # reuso e forja de token
│   │   ├── capture/              # pod observador, leitura de tráfego
│   │   ├── abuse/                # chamada legítima com token verdadeiro
│   │   └── report/               # JSON por ataque e matriz consolidada
│   ├── scenarios/{c1,c2,c3,c3b}/*.yaml
│   ├── smoke/graph.yaml          # compra completa ponta a ponta
│   └── testdata/                 # contratos congelados e payloads
└── infra/                        # só manifesto e orquestração, nenhum código de serviço
    ├── Taskfile.yml              # cluster, imagens, cenários, atk
    ├── kind.yaml
    ├── istio/
    │   ├── ambient.yaml          # instalação do modo ambient
    │   ├── waypoint-service.yaml # C3: waypoint para Services
    │   ├── waypoint-all.yaml     # C3b: waypoint-for=all
    │   └── peer-auth.yaml        # mTLS estrito
    ├── addons/{kiali.yaml, jaeger.yaml, prometheus.yaml}
    ├── jwt-issuer/{main.go, go.mod, Dockerfile, k8s/}
    ├── namespaces/{ticket,billing,customer,notification,atk,observability}.yaml
    ├── workloads/{ticket,billing,customer,notification,atk}.yaml
    ├── networking/{deny-all.yaml, allow-ticket-billing.yaml, allow-ticket-notification.yaml, allow-notification-customer.yaml}
    └── scenarios/
        ├── c1/                   # nada além dos workloads
        ├── c2/                   # políticas L4
        ├── c3/                   # waypoint + políticas L7
        └── c3b/                  # waypoint obrigatório
```

| Regra | Escolha |
|---|---|
| Módulo Go | um por serviço, sem módulo comum; plataforma copiada e adaptada |
| Domínio | `internal/<nome do serviço>`, espelhando o template |
| `public/` | só existe onde outro módulo lê o dado; aqui nenhum, leitura entre serviços é porta no consumidor |
| Migrations | uma pasta por serviço, um Postgres por serviço no compose e no Kind |
| Contratos | OpenAPI em cada serviço e cópia congelada em `atk/testdata` |
| Imagens | `dune/ticket:dev`, `dune/billing:dev`, e assim por diante |
| Infra | só manifesto; build e carga de imagem orquestrados pelo `infra/Taskfile.yml` |
| Docs | `docs/internals` por serviço, `docs/project` só na raiz |

Transição: o repositório hoje é o template Lab na raiz, com o domínio de help desk. A tarefa 1 move os arquivos do serviço para `services/ticket/` com `git mv`, para preservar o histórico, adapta o domínio de chamado para ingresso e deixa a raiz apenas com `Taskfile.yml`, `.github/`, `docs/project/` e `services/`.

## 9. Cenários

| | C1 referência | C2 camada 4 | C3 camada 7 | C3b camada 7 obrigatória |
|---|---|---|---|---|
| Malha | nenhuma, sem netpol | ztunnel, mTLS | ztunnel + waypoint (`for=service`), mTLS | ztunnel + waypoint (`for=all`) ou política L4 que só aceita a identidade do waypoint |
| Autorização | nenhuma | por identidade de serviço | por identidade, método, caminho e token | igual ao C3, sem rota que contorne o waypoint |
| Observabilidade | logs da aplicação | telemetria da malha | telemetria e negação por política | idem |

Mesma aplicação e topologia nos quatro. Muda só o que `infra/scenarios/cN` aplica.

O C3b existe porque o waypoint, por padrão, só trata tráfego endereçado a Services. Chamada direta ao IP do pod passa pelo ztunnel, que aplica camada 4 e encaminha sem L7. O Istio documenta as duas correções usadas aqui: `waypoint-for=all` e a política L4 que só permite a identidade do waypoint (`istio.io/latest/docs/ambient/usage/waypoint/`).

## 10. Ataques e resultado esperado

| Classe | Ação do atacante a partir do ticket | C1 | C2 | C3 | C3b |
|---|---|---|---|---|---|
| Reconhecimento | descobre serviços e portas | visível | visível | visível | visível |
| Camada 4 por identidade | chama o customer, sem aresta legítima | passa | bloqueia | bloqueia | bloqueia |
| Camada 7 via Service | `POST /v1/refunds`, `GET /v1/charges`, `GET /v1/notifications` | passa | passa | bloqueia (403) | bloqueia (403) |
| Camada 7 via IP do pod | os mesmos desvios direto ao IP | passa | passa | **passa** | bloqueia (403) |
| Reuso de token | usa o token do ticket a partir do pod do notification | passa | bloqueia (origem) | bloqueia | bloqueia |
| Forja de token | token com chave errada, a partir do ticket | passa | passa | bloqueia (chave e claims) | bloqueia |
| Interceptação | observador no mesmo nó lê ticket para billing | texto claro | cifrado | cifrado | cifrado |
| Abuso da chamada legítima | `POST /v1/charges` com o token verdadeiro | passa | passa | passa | passa (risco residual) |

Leitura da matriz: no C1 e no C2 ninguém lê o token, então forja e reuso passam por ausência de controle, não por falha da camada 4. No C3 e no C3b todas as colunas medem um controle que existe. O único risco residual depois do C3b é o abuso da chamada legítima, que é estrutural: com o token verdadeiro, o billing aceita cobrança sem conferir se existe ingresso por trás.

O estorno é o caso mais forte do C3 e do C3b: no C3 via Service é negado, via IP do pod passa e deixa a cobrança `refunded`; no C3b as duas rotas são negadas.

## 11. Identidade e instrumentos

- O ataque roda em container dentro do pod do ticket, com a mesma conta de serviço, e lê o token do mesmo Secret. Fora disso, C2, C3 e C3b negariam por identidade e a matriz mediria outra coisa.
- A medição é fora de banda: o runner lê o Postgres do billing direto, fora da malha. Provar o estado por `GET /v1/charges` seria usar o canal do atacante e ficaria bloqueado justamente no C3.
- O pod observador de tráfego é instrumento de medição, nunca passo do atacante.
- Cada ataque grava um JSON com cenário, ação, status, corpo e estado medido, mais o link da evidência de observabilidade.

## 12. Validação

1. Unitários e de integração por serviço no padrão do Lab, incluindo: preço congelado na reserva, repetição da cobrança com 200 e sem duplicata, estorno com 409 na segunda tentativa, 404 para cobrança inexistente, corrida `cancel` x `pay` com 409 no perdedor e reenvio de confirmação sem duplicar.
2. Testes de contrato contra o OpenAPI congelado, rodados por todos os serviços e pelo `atk`.
3. Smoke do grafo legítimo em cada cenário, com uma compra paga de verdade antes dos ataques, para haver o que estornar.
4. `atk` por cenário, com um JSON por ataque e a matriz consolidada. Negação de política distinguida de 404 por status e corpo.
5. Evidências de observabilidade por ataque: Kiali, Jaeger, Prometheus e logs de negação do waypoint; no C1, só logs da aplicação.
6. No C3b, o mesmo ataque de IP do pod roda antes e depois da política obrigatória, e o par de resultados é a prova do achado.

## 13. Roadmap

| # | Tarefa | Depende de |
|---|---|---|
| 1 | Esqueleto do monorepo: `git mv` do template para `services/ticket/`, cópia do esqueleto para os outros três serviços, `atk/` e `infra/` criados, Taskfile raiz, docs | — |
| 2 | Contratos congelados: um OpenAPI por serviço com todos os endpoints, erros e o formato do token, mais o schema JSON do resultado de ataque | 1 |
| 3 | Ticket como checkout de ingressos: cinco endpoints, preço congelado, transições condicionais, clientes billing e notification, token guardado | 2 |
| 4 | Customer (compradores) | 2 |
| 5 | Billing (cobrança idempotente por `ticket_id`, estornos e seus testes) | 2 |
| 6 | Notification (confirmações idempotentes por `ticket_id`) | 2 |
| 7 | Infra base: Kind, Istio Ambient, painéis, namespaces, imagens, emissor de token | 1 |
| 8 | C1 no ar e smoke do grafo legítimo | 3 a 7 |
| 9 | C2, camada 4 no ztunnel | 8 |
| 10 | C3, waypoint e camada 7 com validação de token | 9 |
| 11 | C3b, waypoint obrigatório e prova do par de resultados | 10 |
| 12 | `atk` completo com runner, medição fora de banda e matriz | 8, roda após 9 a 11 |
| 13 | Campanha nos quatro cenários, matriz final e evidências | 11, 12 |

Tarefas 3 a 7 correm em paralelo depois da 2. O contrato é o único artefato compartilhado: sem ele, quatro issues paralelas divergem e o smoke da 8 falha na integração.

ADR não vira arquivo no repositório: cada issue carrega o seu, com contexto, decisão, alternativas, consequências, escopo, critérios de aceite e validação. `docs/project/` guarda só o plano aprovado, e o histórico de decisão fica na issue que a originou.

| Issue | Decisão que o ADR registra |
|---|---|
| 1 | monorepo com um módulo por serviço e plataforma copiada, sem módulo comum |
| 2 | contrato OpenAPI congelado como fonte única, contra contrato em prosa ou geração a partir do código |
| 3 | token no serviço público por decisão deliberada; preço congelado na reserva; transição condicional por status |
| 4 | dados do comprador confinados ao customer, com leitura só pelo notification |
| 5 | idempotência por `unique(ticket_id)`, 200 na repetição e 201 na criação |
| 6 | confirmação como snapshot do envio, com idempotência por `ticket_id` |
| 7 | infra como manifesto puro, com build e carga orquestrados pelo Taskfile |
| 8 | C1 como linha de base sem nenhum controle |
| 9 | camada 4 por identidade de serviço no ztunnel |
| 10 | camada 7 no waypoint, com método, caminho e token |
| 11 | waypoint obrigatório: `waypoint-for=all` contra política L4 que só aceita a identidade do waypoint |
| 12 | ataque na identidade do ticket e medição fora de banda, fora do canal do atacante |
| 13 | campanha nos quatro cenários e formato das evidências |
