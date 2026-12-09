# Especificação Mestre — Studio Apps (Constituição Gold Master de Engenharia Go, Monólito Modular + VSA, Design System & Protocolo AIDD)

**Autor:** Heverton Eduardo Peres  
**Licença Padrão:** MIT (`© 2026 Desenvolvido por Heverton Eduardo Peres • Licença MIT`)  
**Nome do Padrão:** Studio Apps (identificadores técnicos legados preservados em `kf_*` / `--kf-*`; ver Seção 2.2)  
**Versão do Documento:** 8.0 — Gold Master (Constituição Modular Go 1.24+: Quality Gate 100% Go, Portabilidade Multi-Harness, Performance/Índices, Auditoria & Máquina de Estados, Edge Hardware Resilience & Acessibilidade Operacional)  
**Última Atualização:** 02 de Dezembro de 2026  
**Revisão de design:** 02 de Dezembro de 2026 (Leis 10 a 14: cabeçalho, rodapé de créditos, navegação inferior, scrollbar e PDF; ver Seção 7.3)  
**Produção do Launcher:** `https://laucher.vpsconexao.org`  

---

## 0. Cartão de Invariantes & Ativação Modular (`AC-CTX-001` / `AC-HARNESS-001`) `[CORE]`

Este documento é a **Constituição Técnica (SSOT — Gold Master)** para qualquer sessão de **AIDD (AI-Driven Development)** — independente do modelo LLM, harness (Claude Code, Cursor, Codex, Gemini CLI, Windsurf ou agente autônomo) ou sistema operacional (Windows, Linux, macOS) — destinada a construir **Micro Apps (Tier 1)**, **Apps Médios (Tier 2)**, **Macro Apps (Tier 3)** ou executar **Refatorações Legadas**.

### 0.1 Portabilidade Multi-Harness & Travas Anti-Alucinação (`AC-HARNESS-001`)
- **Ponteiro Universal de Raiz:** Todo repositório mantém esta especificação completa em `docs/spec_suite_studio_apps_v8_0_gold_master.md` e um arquivo adaptador curto `AGENTS.md` (<= 60 linhas, referenciado por `.cursorrules`, `CLAUDE.md` e `GEMINI.md`) na raiz do projeto.
- **Consulta Antes de Supor:** Antes de usar qualquer símbolo menos trivial da biblioteca padrão, o agente valida a assinatura via `go doc <pacote.Simbolo>`.
- **Zero Dependências Impulsivas:** Nenhuma biblioteca externa (`go get`) pode ser adicionada sem justificativa explícita aprovada (exceções pré-aprovadas: `modernc.org/sqlite` no Tier 2, `jackc/pgx/v5` no Tier 3 e `github.com/google/uuid` para UUIDv7 quando necessário).

### 0.2 Ativação Condicional de Contexto (`AC-CTX-001`)
- **`[CORE]`**: Obrigatório em **100% dos projetos**.
- **`[TIER-DB]`**: Ativado em projetos com SQLite WAL (Tier 2) ou PostgreSQL (Tier 3).
- **`[REFACTOR]`**: Ativado em migrações de sistemas legados (Node.js, Python, Java, PHP, C#, Ruby ou Go antigo).
- **`[EDGE-OFFLINE]`**: Ativado em PWAs usados em mobilidade, mídia/hardware local ou sem conexão contínua.

### 0.3 Cartão de Invariantes (Resumo Absoluto — Nunca Quebrar)
1. **Arquitetura (`AC-VSA-001` / `AC-ARCH-001`):** Monólito Modular + VSA em `internal/<dominio>/{handler,service,repository,model,service_test}.go` + `internal/platform/*`. Zero importação cruzada entre domínios; `arch_test.go` executável obrigatório.
2. **Go 1.24+ & Supply Chain (`AC-GO-MODERN-001` / `AC-SUPPLY-001`):** `CGO_ENABLED=0`, stdlib `net/http` (zero Gin/Fiber/Echo), `os.Root` em disco, `import _ "time/tzdata"`, `log/slog` JSON (PII-safe), `GOMEMLIMIT`, build `-trimpath`, container `USER 65532:65532` (non-root) e `govulncheck ./...`.
3. **Quality Gate Nativo em Go (`AC-GATE-001`):** Validação binária (`0` ou `1`) executada exclusivamente por código Go (`go test -tags=gate ./...`), eliminando dependência de `grep`, Bash ou PowerShell.
4. **Segurança, Anti-IDOR & Auditoria (`AC-TENANT-001` / `AC-SEC-001` / `AC-AUDIT-001`):** Todo método de `repository.go` recebe `(ctx context.Context, actor auth.Actor, ...)`. Erros via `internal/platform/errs` traduzidos apenas em `httpkit.WriteError`. CSP liberando `widget.js`, anti-CSRF, anti-SSRF, zero `http.DefaultClient`, máquina de estados explícita e trilha de auditoria imutável (Tier 2/3).
5. **Dados, Performance & API (`AC-DB-001` / `AC-PERF-001` / `AC-API-001`):** Dinheiro em `int64` centavos (`fxRateMicros` em multimoeda), datas UTC RFC 3339, chaves `UUIDv7`, cursor pagination em Macro Apps, streaming em exportações grandes, índices explícitos nas migrations, concorrência otimista (`version`/`ETag`) e `VACUUM INTO` em SQLite WAL.
6. **Taxonomia & Manifesto (`AC-TAXONOMY-001` / `AC-MANIFEST-001` / `AC-CAT-001`):** Nome `Studio <Palavra>`, slug `studio-<palavra>`, pacote `studio-<palavra>.zip`, cookie `studio_<palavra>_session`, categoria em 1 palavra e `studio-app.json` estrito (`DisallowUnknownFields`).
7. **UI, Acessibilidade & Edge (`Leis 1–14` / `AC-MODAL-001` / `AC-EDGE-001` / `AC-A11Y-001`):** Tokens `--kf-*`, acromático 85/15, contraste AAA (`>= 7:1`), zero emojis, zero `alert/confirm/prompt`, tela `100dvh`, cabeçalho `56px` + `widget.js`, gaveta `440px`, olho em senhas, teclado/`aria-live`, fallback de hardware + compressão WebP no cliente, rodapé MIT fixo.
8. **Swarm & Processo (`AC-STACK-001` / `AC-PROC-002/003`):** `Dockerfile` e `docker-stack.yml` na raiz do `.zip`, labels Traefik em `deploy.labels`, `network_conexao`, `tls=true`, 1 `Host(...)` literal, `PORT=8080`. Shell sempre com `timeout` e `< /dev/null`; nunca subir servidor pelo shell.
9. **Entregáveis Desktop & Branding (`AC-BRAND-DELIVERABLES-001` / `AC-DESKTOP-WIN-001`):** Condição *sine qua non*: **APP (Web/PWA), `.exe` e `.msi` devem ser TODOS personalizados com o Design System da App** (`--kf-app-brand`, `icon.ico` multi-resolução do squircle no `.exe` e no `.msi`, `banner.bmp 493×58` e `dialog.bmp 493×312` no assistente WiX). Executáveis locais **NUNCA** podem abrir ou deixar janela de terminal exposta (`-H=windowsgui`, `CREATE_NO_WINDOW` em subprocessos e abertura em janela `--app=http://127.0.0.1:<PORT>`).
10. **Empacotamento Universal, Sincronia de Versão & Cópia Fiel da Spec (`AC-PKG-UNIVERSAL-001` / `AC-VERSION-SYNC-001` / `AC-SPEC-COPY-001`):**
    - **Matriz de 3 Camadas:** (a) **Universal 100%** via PWA completa (`manifest.webmanifest`, `sw.js`, `icon-192.png`, `icon-512.png`, `apple-touch-icon.png`) + imagem OCI (`Dockerfile`) + pacote `studio-<palavra>.zip` na raiz para instalação rápida no `studio-launcher-go`; (b) **Desktop Nativo Multi-SO** via `CGO_ENABLED=0` + `.goreleaser.yaml` (`.exe` `-H=windowsgui` + `.msi` WiX 4 no Windows, `.AppImage` no Linux, `.app`/`.dmg` universal `amd64`+`arm64` no macOS; Wails opcional); (c) **Mobile em Lojas (opcional)** via Capacitor envolvendo `web/` (`.aab` Android e `.ipa` iOS) consumindo a API na VPS com fila offline IndexedDB (`AC-OFFLINE-001`).
    - **Sincronia de Versão Única (`AC-VERSION-SYNC-001`):** o arquivo `VERSION` na raiz da app é a fonte única de verdade (SSOT). Toda atualização deve ser propagada atomicamente em **TODOS** os arquivos empacotados (`.zip`, `.exe`, `.msi`, `.AppImage`, `.dmg`, `studio-app.json`, `winres.json`, `sw.js`, `capacitor.config.json`, `main.version`). É proibido coexistir versões divergentes entre pacotes (ex.: `.zip` na v10 e `.msix`/`.msi` na v7).
    - **Cópia Fiel da Spec (`AC-SPEC-COPY-001`):** toda aplicação carrega obrigatoriamente `docs/spec_suite_studio_apps_v8.md` idêntica à SSOT canônica, validada no Quality Gate.
11. **Licença MIT Obrigatória (`AC-LICENSE-001`):** condição *sine qua non*: toda aplicação da suíte carrega o arquivo `LICENSE` (Licença MIT, `Copyright (c) 2026 Heverton Eduardo Peres`) na raiz do repositório e na raiz dos pacotes distribuídos (`.zip`, GoReleaser), validado em `gate_test.go`.

### 0.4 Separação Constituição vs. Estado Volátil (`AC-AIDD-001`)
Dados voláteis (progresso de roadmap, cores ocupadas no catálogo, pendências pontuais) residem exclusivamente em `PALETA_CORES_SUITE.md`, `HANDOFF.md` e `MAPA_MODULOS.md` (obrigatório em Tiers 2/3 e Refatorações).

---

## 1. Visão Geral, Pilares e Classificação de Porte (Tiers) `[CORE]`

A **Suíte Studio Apps** é um ecossistema de aplicações independentes compiladas em **Go 1.24+**, entregues como binário estático único (`CGO_ENABLED=0`) com frontend embutido (`//go:embed`), baixo consumo de memória, segurança por padrão e governança por **Anticorpos** e **Quality Gates binários**.

### 1.1 Matriz de Classificação de Porte (Tiers)

Antes de gerar código, o agente classifica o projeto em um dos 3 Tiers:

| Critério | Tier 1 — Micro App | Tier 2 — App Médio / Desktop | Tier 3 — Macro App / Enterprise |
| :--- | :--- | :--- | :--- |
| **Escopo** | 1 a 3 domínios simples | 3 a 8 domínios, filtros e relatórios | 8+ domínios, multi-tenant, alta concorrência |
| **Topologia Go** | `cmd/server` + `internal/platform` + VSA | `cmd/server` + `internal/platform` + VSA + `eventbus` + `audit` | `cmd/server` + `internal/platform` + VSA + `eventbus` + `outbox` + `audit` + `MAPA_MODULOS.md` |
| **Persistência** | JSON atômico (`schemaVersion` + backup) | SQLite puro (`modernc.org/sqlite`, WAL, `CGO_ENABLED=0`) | PostgreSQL (`jackc/pgx/v5/pgxpool` + SQL explícito / `sqlc`) |
| **Migrations** | Funções `migrateV1toV2` no boot | `//go:embed migrations/*.sql` em transação | `//go:embed migrations/*.sql` + *advisory lock* |
| **Frontend** | Modo A (Edge PWA Zero-Build `web/`) | Modo A ou Modo B | Modo B (SPA Compilada `frontend/` → `web/dist/`) |
| **Container RAM** | `GOMEMLIMIT=48MiB` | `GOMEMLIMIT=96MiB` | `GOMEMLIMIT=256MiB` (ajustável conforme carga) |

---

## 2. Marca, Taxonomia e Identificadores Técnicos `[CORE]`

### 2.1 Taxonomia Universal dos Apps (`AC-TAXONOMY-001`)
- **Nome Visível:** Rigorosamente **Studio [UmaPalavra]** (ex.: **Studio** `Ponto`, **Studio** `Cart`, **Studio** `Sales`, **Studio** `Rota`, **Studio** `Direct`, **Studio** `Orça`, **Studio** `QR`, **Studio** `SEO`).
  - No cabeçalho: 1ª palavra (**Studio**) em `font-weight: 900`, 2ª palavra em `font-weight: 300`.
- **Slug Técnico:** Rigorosamente `studio-[palavra]` em minúsculas ASCII sem acentos.
- **Pacote `.zip`:** Rigorosamente `studio-[palavra].zip`. Proibidos sufixos de versão (`-v5.zip`) ou ausência do prefixo `studio-`.
- **Cookie de Sessão:** `studio_[palavra]_session`.
- **Subdomínio:** `https://<palavra>.vpsconexao.org` ou `https://studio-<palavra>.vpsconexao.org`.

### 2.2 Identificadores Técnicos Imutáveis (Compatibilidade)
Nunca renomeie estes identificadores (quebram apps instalados, cookies e integrações):
- Tokens CSS: `--kf-*`.
- Cabeçalhos HTTP: `X-KF-SSO-Secret`, `X-KF-Client-IP`, `X-KF-Service-From`, `X-KF-Service-To`, `X-KF-Timestamp`, `X-KF-Service-Token`, `X-KF-User-Email`.
- Variáveis de ambiente: `KF_LAUNCHER_URL`, `KF_SSO_SECRET`, `KF_DRAWER_APPS`, `KF_E2E`, `KF_APPS_SMOKE`, `KF_ZIPS_DIR`.
- Objeto global do widget: `window.KF` (`window.KF.registerUrl()`).
- Cookie do Launcher: `kf_launcher_session`.
- Instalador Windows: `%LOCALAPPDATA%\KraftenSuite\<slug>`, chave `Uninstall\Kraften_<slug>`, arquivo `<slug>-KraftenSetup.exe`, perfil `Kraften\profile`.
- Em texto visível ao usuário (UI, README, rodapés, `<title>`), use sempre **Studio Apps** e nunca "Kraften".

### 2.3 Licença e Rodapé (`AC-LICENSE-001` / `AC-FOOTER-001`)
Condição *sine qua non*: toda aplicação inclui o arquivo `LICENSE` (Licença MIT, `Copyright (c) 2026 Heverton Eduardo Peres`) na raiz do repositório e na raiz de seus pacotes distribuídos (`.zip` e arquivos Desktop), validado em `gate_test.go`. Todo app exibe, fixo na base, o rodapé de créditos (`AC-FOOTER-001`, Lei 11): `Licença MIT` à esquerda e `© 2026 Desenvolvido por Heverton Eduardo Peres` à direita. O rodapé nunca leva botão, link com papel de botão nem badge. Os botões de navegação ficam na barra inferior da Lei 12, separada do rodapé.

---

## 3. Arquitetura de Software em Go: Monólito Modular + VSA `[CORE]`

### 3.1 Topologia Canônica de Diretórios

```text
studio-<palavra>/
├── cmd/
│   └── server/
│       └── main.go                 # Composition Root: tzdata, config, DB, migrations, eventbus, injeção de fatias, HTTP + Graceful Shutdown
├── internal/
│   ├── platform/                   # Infraestrutura transversal (ZERO regra de negócio)
│   │   ├── config/                 # Parsing e validação fail-fast de variáveis de ambiente
│   │   ├── errs/                   # Taxonomia canônica de erros sentinela (AC-ERR-001)
│   │   ├── database/               # Conexão (JSONStore / SQLite WAL / pgxpool), Tx, migrations e backup seguro
│   │   ├── eventbus/               # Barramento tipado em memória (pub/sub assíncrono com panic recovery)
│   │   ├── audit/                  # (Tier 2/3) Trilha de auditoria append-only sem PII (AC-AUDIT-001)
│   │   ├── httpkit/                # Middlewares (Recover, RequestID, Slog PII, Security/CSP, CSRF, RateLimit), WriteError, HTTP Client anti-SSRF
│   │   ├── outbox/                 # (Tier 2/3) Fila persistente local para integrações inter-apps resilientes
│   │   ├── auth/                   # Tipo Actor (UserID, TenantID, Role), sessão HMAC-SHA256, kfsso, hash de senha e RBAC
│   │   └── svckit/                 # Autenticação HMAC-SHA256 serviço-a-serviço (/api/v1/*)
│   │
│   ├── <dominio_a>/                # <-- FATIA VERTICAL 1 (ex.: pedidos)
│   │   ├── handler.go              # Rotas HTTP, decode/validação de DTOs
│   │   ├── service.go              # Casos de uso, máquina de estados explícita, interfaces mínimas de saída
│   │   ├── repository.go           # Persistência exclusiva do domínio (sempre recebendo ctx e actor)
│   │   ├── model.go                # Entidades (UUIDv7, version, status), Value Objects, DTOs
│   │   └── service_test.go         # Testes unitários table-driven + Benchmarks de hot paths
│   │
│   └── <dominio_b>/                # <-- FATIA VERTICAL 2
│       └── ...
│
├── migrations/                     # [TIER-DB] SQL numerado (0001_init.sql) embutido via //go:embed
├── frontend/                       # (Opcional — Modo B SPA) React/TanStack/Vue compilado para web/dist/
├── web/                            # Frontend PWA embutido via //go:embed web (ou web/dist)
│   ├── index.html
│   ├── manifest.webmanifest
│   ├── sw.js
│   ├── icon.svg / favicon.svg / icon-192.png / icon-512.png / apple-touch-icon.png
│   └── tokens/tokens.css
├── docs/
│   └── spec_suite_studio_apps_v8.md # Cópia fiel obrigatória da SSOT V8 (AC-SPEC-COPY-001)
├── mobile/                         # (Opcional — Lojas Android/iOS) Casca Capacitor sobre web/
│   └── capacitor.config.json
├── VERSION                         # Fonte única de verdade da versão (AC-VERSION-SYNC-001)
├── LICENSE                         # Condição sine qua non: Licença MIT padrão (AC-LICENSE-001)
├── .goreleaser.yaml                # Empacotamento Desktop Multi-SO (.exe/.msi/.AppImage/.dmg)
├── arch_test.go                    # Fitness Function executável (fronteiras VSA + Anti-IDOR) (AC-ARCH-001)
├── gate_test.go                    # Quality Gate binário 100% em Go (-tags=gate) independente de SO (AC-GATE-001)
├── AGENTS.md                       # Adaptador enxuto de raiz (<= 60 linhas) para qualquer harness (AC-HARNESS-001)
├── MAPA_MODULOS.md                 # (Obrigatório em Tiers 2/3 e Refatorações) Índice vivo de fatias e contratos
├── studio-app.json                 # Manifesto declarativo estrito (API, MCP, Code Mode)
├── go.mod / go.sum
├── Dockerfile                      # Multi-stage estático (CGO_ENABLED=0, -trimpath, GOMEMLIMIT, USER 65532:65532)
├── docker-stack.yml                # Contrato Swarm + Traefik v3 (AC-STACK-001)
├── .env.example                    # Variáveis obrigatórias sem segredos
├── build.bat / build.sh            # Scripts de build Desktop
└── COMO_INSTALAR.md
```

### 3.2 Leis de Fronteira, Acoplamento e Fitness Function (`AC-VSA-001` / `AC-ARCH-001`)
1. **Isolamento Horizontal Absoluto:** Um pacote `internal/<dominioA>` **NUNCA** importa `internal/<dominioB>`.
2. **Interfaces Definidas pelo Consumidor:** Dependências síncronas entre domínios usam interfaces mínimas declaradas no pacote consumidor e injetadas via `cmd/server/main.go`.
3. **Eventos Internos (`platform/eventbus`):** Efeitos colaterais (auditoria, notificações, projeções, webhooks) são disparados via eventos.
4. **Proibição de Pastas Horizontais Globais:** Proibido criar `internal/models`, `internal/controllers`, `internal/services` ou `internal/repositories`.
5. **Isolamento de Dados:** Cada fatia é dona exclusiva de suas tabelas; evite `JOIN` direto entre tabelas de domínios distintos.
6. **Zero `init()` e Zero Estado Global Mutável:** Toda dependência é construída e injetada explicitamente no `cmd/server/main.go`.
7. **Teste de Arquitetura Executável (`arch_test.go`):** Todo projeto com 2+ fatias inclui `arch_test.go` usando `go/parser` que falha o `go test` se detectar: (a) importação cruzada entre domínios em `internal/`, (b) `internal/platform` importando qualquer domínio, ou (c) pastas horizontais proibidas.

---

## 4. Camadas Técnicas: Go 1.24+, Performance, Erros, Persistência e Supply Chain `[CORE]`

### 4.1 Padrões Modernos de Go 1.24–1.26 & Supply Chain (`AC-GO-MODERN-001` / `AC-SUPPLY-001`)
- **`os.Root` Obrigatório:** Toda leitura, escrita e extração em `DATA_DIR` utiliza `os.OpenRoot(dataDir)` (Go 1.24+), eliminando *Path Traversal* e *ZipSlip* no nível do kernel/stdlib.
- **Timezone Embutida:** `import _ "time/tzdata"` obrigatório em `cmd/server/main.go` para garantir `America/Sao_Paulo` em containers `FROM scratch` e desktops Windows sem depender do SO.
- **Stdlib Moderna:** Utilizar `slices`, `maps`, `cmp`, `errors.Join` e iteradores (`iter.Seq`) em vez de bibliotecas utilitárias externas.
- **Build Reprodutível & Container Non-Root:** Compilar com `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" ./cmd/server`. Estágio final do `Dockerfile` define `ENV GOMEMLIMIT=<48|96|256>MiB` e executa como usuário não-privilegiado (`USER 65532:65532`) com permissão restrita a `/data`.
- **Auditoria de Vulnerabilidades:** `govulncheck ./...` integra o Quality Gate antes do empacotamento.
- **Testes Concorrentes Determinísticos:** Proibido `time.Sleep` em testes unitários; utilizar `testing/synctest` ou canais sincronizados.

### 4.2 Orçamento de Performance, Streaming e Índices (`AC-PERF-001`)
- **Alocação Consciente:** Pré-alocar slices de tamanho conhecido (`make([]T, 0, n)`) e usar `strings.Builder` em loops de concatenação.
- **Streaming Obrigatório em Exportações:** Relatórios grandes e exportações JSON/NDJSON/CSV usam `json.NewEncoder(w)` ou `csv.NewWriter(w)` com flush incremental, proibindo carregar coleções inteiras em memória.
- **Regra de Índices no Banco (`[TIER-DB]`):** Toda coluna usada em `WHERE`, `JOIN` ou `ORDER BY` nas queries de `repository.go` deve possuir índice explícito declarado nas `migrations/*.sql`.
- **Profiling & Benchmarks:** Hot paths (parsers, buscas, cálculos em lote) possuem `Benchmark*` com `b.ReportAllocs()`. `net/http/pprof` é montado apenas em listener loopback (`127.0.0.1:6060`) quando `ENABLE_PPROF=1`.

### 4.3 Prevenção de IDOR, Erros Canônicos e Auditoria (`AC-TENANT-001` / `AC-ERR-001` / `AC-AUDIT-001`)
- **Assinatura Anti-IDOR (`AC-TENANT-001`):** Todo método de `repository.go` para entidades de usuário recebe `actor auth.Actor` (`UserID`, `TenantID`, `Role`) como segundo parâmetro logo após `ctx` (ex.: `GetByID(ctx context.Context, actor auth.Actor, id string)`). Métodos globais de superadmin exigem sufixo explícito `AsAdmin` (ex.: `ListAllAsAdmin`).
- **Taxonomia de Erros (`internal/platform/errs` — `AC-ERR-001`):**
  - Erros sentinela: `ErrNotFound` (`404`), `ErrConflict` (`409`), `ErrForbidden` (`403`), `ErrUnauthorized` (`401`), `ErrValidation` (`422`), `ErrPreconditionFailed` (`412`), `ErrRateLimited` (`429`).
  - Camadas inferiores envolvem erros com `fmt.Errorf("modulo.op: %w", errs.ErrNotFound)`. Apenas `httpkit.WriteError` traduz via `errors.Is` / `errors.As` para o envelope JSON padrão sem vazar strings cruas de SQL.
- **Trilha de Auditoria & Máquina de Estados (`AC-AUDIT-001`):**
  - Entidades com ciclo de vida (pedidos, faturas, aprovações) validam transições de estado explicitamente em `service.go` (ex.: `draft -> submitted -> approved -> settled`), rejeitando mutações inválidas com `ErrPreconditionFailed`.
  - Em Tiers 2/3, ações sensíveis gravam registro *append-only* em `platform/audit` (`actor_id`, `action`, `resource_type`, `resource_id`, `request_id`, `timestamp_utc` — sem PII crua).

### 4.4 Camada HTTP e Contratos de API de Alta Escala (`AC-API-001`)
- **Roteamento Nativo (`net/http` Go 1.22+):** Exclusivamente `http.NewServeMux()` com padrões `"METHOD /path/{param}"` e `r.PathValue("param")`. Frameworks externos (Gin, Fiber, Echo) são proibidos.
- **Cadeia de Middlewares (`platform/httpkit`):** `Recover` → `RequestID` → `StructuredLogger (PII-safe)` → `SecurityHeaders/CSP` → `Anti-CSRF` → `RateLimit` → `Auth/RBAC`.
- **Hardening do `http.Server`:** `ReadHeaderTimeout: 5s`, `ReadTimeout: 15s`, `WriteTimeout: 30s` (ou `http.ResponseController` para SSE), `IdleTimeout: 60s` e `http.MaxBytesReader` (2 MB padrão para JSON).
- **Chaves Primárias `UUIDv7`:** Identificadores ordenáveis por timestamp (UUIDv7) como padrão em JSON, SQLite e PostgreSQL.
- **Paginação por Cursor (*Keyset*):** Obrigatória em listagens de Macro Apps (`?limit=30&cursor=<base64>`) em vez de `OFFSET`.
- **Concorrência Otimista:** Entidades editáveis mantêm campo inteiro `version` (ou header `ETag` / `If-Match`). Gravações sobre versão obsoleta retornam `409 Conflict` / `412 Precondition Failed`.
- **Operações Longas Assíncronas:** Importações em lote ou relatórios pesados respondem `202 Accepted` com `jobId` e expõem progresso via `GET /api/jobs/{id}` ou **SSE (`text/event-stream`)**.

### 4.5 Persistência Híbrida, Migrações e Backups Quentes (`AC-DB-001` / `AC-MIGRATE-001` / `AC-BACKUP-001`) `[TIER-DB]`
- **Tier 1 — JSON Atômico:** `sync.RWMutex` + `os.Root`; escrita em temp + `Sync()` + `Rename()`. Campo obrigatório `schemaVersion` na raiz; ao migrar no boot, grava backup `<slug>_data.vN.bak.json` antes de rodar `migrateV1toV2`.
- **Tier 2 — SQLite Puro (`modernc.org/sqlite`, `CGO_ENABLED=0`):** `PRAGMA journal_mode=WAL;`, `PRAGMA synchronous=NORMAL;`, `PRAGMA busy_timeout=5000;`, `PRAGMA foreign_keys=ON;`, `SetMaxOpenConns(1)` para escritas. Migrações via `//go:embed migrations/*.sql` em transação no boot. **Backup Quente (`AC-BACKUP-001`):** proibido copiar `.db` diretamente com o servidor ativo; usar `VACUUM INTO` para gerar snapshot íntegro.
- **Tier 3 — PostgreSQL (`jackc/pgx/v5/pgxpool`):** SQL explícito (puro ou `sqlc`), placeholders `$1, $2`, transações via `WithTx(ctx, fn)` e migrações protegidas por `pg_advisory_lock`.
- **Importação de Backup `.json` com *Dry-Run* (`AC-BACKUP-001`):** A rotina da aba *Conta & Backup* valida `schemaVersion`, integridade referencial e limites em memória antes de substituir os dados, salvando backup de segurança automático antes da troca.
- **Tipos Financeiros, Câmbio e Datas:** Dinheiro **sempre** em `int64` centavos (nunca `float`). Em apps multimoeda, congelar na transação `currency`, `fxRateMicros` (inteiro) e `baseAmountCents`. Datas **sempre** em UTC **RFC 3339**.

### 4.6 Concorrência, Resiliência Outbox e Observabilidade (`AC-LIFE-001` / `AC-RESIL-001` / `AC-OBS-001`)
- **Graceful Shutdown:** Capturar `SIGINT`/`SIGTERM` com `signal.NotifyContext`, executar `srv.Shutdown(10s)`, cancelar workers/eventbus, aguardar `sync.WaitGroup` e fechar banco/arquivos. Zero goroutines órfãs.
- **HTTP Client & Outbox:** Proibido `http.DefaultClient`. Retentativas com *exponential backoff + jitter* apenas em erros transitórios (`429`, `502`, `503`, `504`) e com `idempotencyKey`. Integrações críticas entre apps usam `internal/platform/outbox` para garantir entrega sem perda de dados.
- **Liveness vs. Readiness:** `GET /health` (processo de pé, `200`) separado de `GET /ready` (migrações concluídas e banco acessível, `200` ou `503`).
- **Logs PII-Safe & LGPD:** `log/slog` JSON com redação automática de `password`, `senha`, `token`, `secret`, `cookie`, `authorization`, `cpf`. Exportação completa e exclusão em cascata disponíveis ao titular.

---

## 5. Segurança por Padrão & Quality Gate 100% em Go (`AC-SEC-001` / `AC-GATE-001`) `[CORE]`

- **Headers & CSP:** `X-Content-Type-Options: nosniff`, `Referrer-Policy: strict-origin-when-cross-origin`, `X-Frame-Options: SAMEORIGIN`, `Permissions-Policy` e `Content-Security-Policy` liberando `https://laucher.vpsconexao.org` para o `widget.js`.
- **Anti-CSRF:** Validar `Origin` / `Sec-Fetch-Site` (`same-origin`) em toda mutação autenticada por cookie.
- **Anti-SSRF:** `DialContext` customizado bloqueando ranges privados/loopback/metadata (`127.0.0.0/8`, `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`, `169.254.169.254`, `::1`), exceto hosts em `<APP>_INTERNAL_URL`.
- **Uploads Seguros:** Checar *magic bytes* (`http.DetectContentType`), `http.MaxBytesReader` e nunca servir uploads no mesmo domínio como `text/html` ou `image/svg+xml` sem sanitização.
- **Sessão & Senhas:** Cookie `studio_<palavra>_session` (`HttpOnly; SameSite=Lax; Path=/; Max-Age=2592000`; `Secure` sob `X-Forwarded-Proto: https`) assinado com `HMAC-SHA256`. Senhas em `argon2id` ou `PBKDF2/SHA-256` iterado com salt 16 bytes e `subtle.ConstantTimeCompare`.
- **Quality Gate 100% em Go (`gate_test.go` — `AC-GATE-001`):** Para funcionar de forma idêntica em Windows, Linux e macOS sem depender de `grep`, Bash ou PowerShell, todo projeto inclui `gate_test.go` (executado via `go test -tags=gate ./...`) que valida automaticamente:
  1. Ausência de `alert(`, `confirm(`, `prompt(` e emojis nos arquivos de `web/` e `frontend/`.
  2. Ausência de cores hex soltas fora de `tokens.css` e de `border-left` >= `2px`.
  3. Validação estrita de `studio-app.json` (`DisallowUnknownFields`) e aderência 100% às rotas registradas no `ServeMux`.
  4. Validação estrutural do `docker-stack.yml` (`deploy.labels`, `network_conexao`, `tls=true`, `Host(...)` literal único, `PORT=8080`).
  5. Ausência de segredos ou arquivos proibidos (`.env`, `*.key`, `*.pem`, `*_data.json`) no diretório de build e no `.zip` final.

---

## 6. Modos de Frontend, Edge Hardware, Offline-First e Acessibilidade `[CORE]`

### 6.1 Dois Modos Oficiais no Mesmo Binário (`AC-FE-001`)
- **Modo A — Edge PWA Zero-Build (Tier 1 e Tier 2):** HTML5 + CSS (`--kf-*`) + ES Modules nativos em `web/`, embutidos com `//go:embed web`.
- **Modo B — SPA Compilada (Tier 3 / Macro Apps / Refatorações React/TanStack/Vue):** Fonte em `frontend/`, compilado no estágio `node` do `Dockerfile` multi-stage para `web/dist/` e servido com fallback SPA via `fs.ReadFile` (zero loop `301`, `AC-HTTP-001`).

### 6.2 Resiliência de Hardware, Mídia e Offline-First (`AC-EDGE-001` / `AC-OFFLINE-001`) `[EDGE-OFFLINE]`
- **Feature Detection + Fallback Manual (`AC-EDGE-001`):** Toda API de hardware/navegador (`BarcodeDetector`, `speechSynthesis`, `navigator.mediaDevices`, `WebCodecs`, `WebGPU`) testa suporte em runtime e oferece input manual equivalente caso o navegador não suporte.
- **Higiene de Mídia no Cliente:** Imagens capturadas são redimensionadas (máx. `1600px`) e convertidas para **WebP** (`0.78`) via `<canvas>` no navegador antes de gravar no IndexedDB ou enviar ao backend Go.
- **Guarda de Cota:** Consultar `navigator.storage.estimate()` antes de gravar anexos locais, exibindo toast de aviso caso o espaço disponível seja insuficiente.
- **Fila Offline-First (`AC-OFFLINE-001`):** Mutações offline gravadas em **IndexedDB** com `idempotencyKey` (UUIDv7 gerado no cliente) e status `pending`, drenadas sequencialmente ao reconectar (`online`), resolvendo conflitos `409` via modal próprio.

### 6.3 Acessibilidade Operacional & Impressão (`AC-A11Y-001` / `AC-PRINT-001`) `[CORE]`
- **Teclado & Leitores de Tela (`AC-A11Y-001`):** Navegação integral por teclado (`Tab`, `Esc`, setas em abas/listas), anel `:focus-visible` usando `--kf-app-brand`, `aria-live="polite"` em toasts e indicadores de progresso assíncrono, respeito a `prefers-reduced-motion: reduce` e formatação visual via `Intl.NumberFormat`/`Intl.DateTimeFormat`.
- **Contrato `@media print` (`AC-PRINT-001`):** Força tokens de tema claro com alto contraste, oculta cabeçalho/gaveta/botões interativos, aplica `break-inside: avoid` em cards e linhas de tabela, e preserva rodapé MIT + `Página X de Y`.

---

## 7. Leis do Design System, Tokens, Layout e Componentes `[CORE]`

### 7.1 As 14 Leis Invioláveis
| Lei | Nome | Regra Obrigatória |
| :--- | :--- | :--- |
| **Lei 1** | Determinismo de Tokens | Toda cor, borda ou métrica vem de tokens `--kf-*` (`tokens/tokens.css`). Hex literal é vetado. |
| **Lei 2** | Etching Vetorial | Zero emojis. Apenas SVG inline de traço fino (`0.75px–1.6px`, `fill="none"`, `stroke-linecap="round"`). |
| **Lei 3** | Neutralidade 85/15 | Base acromática. Cor viva só em `--kf-app-*` e semáforo (`--kf-status-ok/warn/crit`). |
| **Lei 4** | Bloqueio de Segredos | Zero chaves, senhas, `.env` reais, `.pem`, `.key` ou `*_data.json` em `.zip` ou Git. |
| **Lei 5** | Qualidade Binária | Validação com saída `0` ou `1` via `gate_test.go`: tokens, contraste, ícones/favicon/PWA (`favicon.svg`, `icon.svg`, `icon-192.png`, `icon-512.png`, `apple-touch-icon.png`, `manifest.webmanifest`, e `.ico` em instaladores desktop/MSI), anticorpos, modais nativos, SHA-256. |
| **Lei 6** | Repouso Acromático | Em catálogos, squircle e card ficam acromáticos em repouso (`currentColor`) e acendem no `:hover` (`0.18s ease`, borda `0.9px`). Exceção inviolável: o logo do cabeçalho do app não tem estado de repouso e nasce sempre na cor foco (`--kf-app-brand`). |
| **Lei 7** | Modais Proprietários (`AC-MODAL-001`) | Proibido `alert()`, `confirm()`, `prompt()`. Modal próprio com `role="dialog"`, foco preso, `Esc`, clique no overlay e scrollbar invisível. |
| **Lei 8** | Viewport & Scrollbars | Listas paginadas por `dvh` recalculadas no `resize`; a scrollbar segue a Lei 13 (invisível em modais). |
| **Lei 9** | Zero Borda Lateral Espessa (`AC-SLOP-001`) | Proibida `border-left` colorida `>= 2px` (exceção: borda estrutural `0.8px` da gaveta). |
| **Lei 10** | Cabeçalho Enxuto (`AC-HEADER-001`) | Cabeçalho de `56px` com logo ativo na cor foco (`--kf-app-brand`, nunca em repouso acromático), nome do app, abas (desktop), botão de ação opcional e os 3 `.icon-btn` (Tema, Roteador, Menu). Nunca badge, chip, pill nem tag. |
| **Lei 11** | Rodapé de Créditos (`AC-FOOTER-001`) | Fixo na base: `Licença MIT` à esquerda e `© 2026 Desenvolvido por Heverton Eduardo Peres` à direita. Nunca botão, link com papel de botão nem badge. |
| **Lei 12** | Navegação Inferior (`AC-BOTNAV-001`) | Só em mobile, separada do rodapé de créditos. Cada botão traz um SVG e uma palavra que indica a função. |
| **Lei 13** | Scrollbar Discreta (`AC-SCROLL-001`) | Mobile: invisível. Fora do mobile: no máximo `3px` e opacidade de 30% (token `--kf-scroll-thumb`). |
| **Lei 14** | PDF em Preto e Branco (`AC-PDF-001`) | Todo PDF leva no cabeçalho o logo e o nome do app em preto e branco, e sai em preto e branco ou em escala de cinza. Nunca colorido. |

### 7.2 Tokens CSS Canônicos (`:root` Claro Padrão / `[data-theme="dark"]`)
```css
:root {
  --kf-surface-canvas: #F8F9FA; --kf-surface-subtle: #F3F4F6; --kf-surface-card: #FFFFFF; --kf-surface-hover: #E5E7EB;
  --kf-border-subtle: #E5E7EB; --kf-border-focus: #9CA3AF; --kf-border-strong: #111827;
  --kf-text-primary: #111827; --kf-text-secondary: #4B5563; --kf-text-tertiary: #6B7280; --kf-text-faint: #9CA3AF;
  --kf-status-ok: #10B981; --kf-status-warn: #F59E0B; --kf-status-crit: #EF4444;
  --kf-app-brand: var(--app-unique-brand); /* AC-PALETTE-UNIQUE-001: definir HEX único livre para cada app; proibido copiar #A3E635 por padrão */ --kf-brand-ink: #111827; --kf-app-brand-text: #111827;
  --kf-scroll-thumb: rgba(17,24,39,0.30);
  --kf-pdf-ink: #000000; --kf-pdf-ink-soft: #4D4D4D; --kf-pdf-rule: #BFBFBF; --kf-pdf-paper: #FFFFFF;
}
[data-theme="dark"] {
  --kf-surface-canvas: #09090b; --kf-surface-subtle: #111114; --kf-surface-card: #18181b; --kf-surface-hover: #27272a;
  --kf-border-subtle: rgba(255,255,255,0.08); --kf-border-focus: rgba(255,255,255,0.22); --kf-border-strong: #fafafa;
  --kf-text-primary: #fafafa; --kf-text-secondary: #a1a1aa; --kf-text-tertiary: #71717a;
  --kf-scroll-thumb: rgba(250,250,250,0.30);
}
```
- **Interface (`AC-UI-001..003` / `AC-SEP-001`):** Densidade compacta (botão `28–32px`, fonte `12–13px`), tela em `100dvh` sem rolagem global, olho em todo campo de senha, `<title>` e todos os separadores tipográficos de texto/aba usando exclusivamente `•` (proibido travessão `—` em qualquer texto visível de UI), cards de altura fixa (`192/152/128px`), categoria em **uma única palavra** (`AC-CAT-001`), validação em `1280px` e `390px`.
- **Cabeçalho (`56px`, `flex-nowrap`, Lei 10):** Squircle `34×34px` com o logo + nome (`Studio` 900 / `Palavra` 300), abas centrais em desktop, botão de ação opcional e 3 `.icon-btn` (**Tema**, **Roteador 3×3 `data-kf-launcher`**, **Menu**). Nunca badge. Em mobile, as abas viram a barra de navegação inferior da Lei 12. Detalhes na Seção 7.3.
- **Widget & Gaveta (`440px`):** `<script src="https://laucher.vpsconexao.org/widget.js" data-app="<slug>"></script>` antes de `</body>`. Gaveta com abas **Manual**, **Configurações / API**, **Conta & Backup** (JSON com dry-run + LGPD) e **Admin**.
- **Aba Identidade White-Label (`AC-WHITELABEL-001`):** Em projetos de **Engenharia Reversa / Refatoração (`[REFACTOR]`)**, a aba **Identidade (White-Label)** é **obrigatória** (*condição sine qua non*). Em **novos aplicativos criados do zero**, a aba Identidade é **opcional e iterativa**: o agente deve perguntar explicitamente ao usuário na etapa inicial se deseja incluir ou não a aba Identidade White-Label.

### 7.3 Contrato de Cabeçalho, Rodapé, Navegação Inferior, Scrollbar e PDF
Pontos de quebra: mobile até `480px`, tablet de `481px` a `1023px` e desktop a partir de `1024px`. Alvos de teste: `390×844px`, `768px` e `1280px`.

**Cabeçalho (`AC-HEADER-001`, Lei 10)**
- Conteúdo: squircle com o logo, nome do app (`Studio` 900 / `Palavra` 300), abas centrais (só em desktop), botão de ação opcional e os 3 `.icon-btn` (**Tema**, **Roteador 3×3**, **Menu**).
- Botão de ação por tamanho de tela: desktop com ícone e rótulo (por exemplo `+ Novo Trecho`); tablet com ícone e rótulo compacto (fonte e espaçamento menores); mobile só ícone, com `aria-label` que traz o rótulo completo.
- Nunca badge, chip, pill nem tag no cabeçalho. Informação de contexto (categoria, contagem, status) vai para o corpo da tela.
- Gate: `web-cabecalho-sem-badge`.

**Rodapé de créditos (`AC-FOOTER-001`, Lei 11)**
- `<footer class="app-credits">` fixo na base, com dois textos: `Licença MIT` à esquerda e `© 2026 Desenvolvido por Heverton Eduardo Peres` à direita.
- Nunca `<button>`, link com papel de botão nem badge no rodapé.
- Gate: `web-rodape-sem-botao`.

**Barra de navegação inferior (`AC-BOTNAV-001`, Lei 12)**
- `<nav class="app-botnav">` só em mobile, separada do rodapé de créditos, com `safe-area-inset-bottom`.
- Cada botão traz um `<svg>` e uma palavra que indica a função (por exemplo `Painel`, `Dashboard`, `Registros`, `Config`). Botão só com ícone ou só com texto é proibido.
- Gate: `web-botnav-svg-palavra`.

**Scrollbar (`AC-SCROLL-001`, Lei 13)**
- Mobile: invisível (`scrollbar-width: none` e `::-webkit-scrollbar { display: none }`).
- Fora do mobile: `scrollbar-width: thin`, largura de no máximo `3px`, trilho transparente e cor `var(--kf-scroll-thumb)`, que tem opacidade de 30%.
- Gate: `web-scrollbar`.

**PDF (`AC-PDF-001`, Lei 14)**
- Vale para todo app que gera PDF (`@media print` ou rota que devolve `application/pdf`).
- Cabeçalho do PDF: logo e nome do app em preto e branco (logo monocromático e texto com `var(--kf-pdf-ink)`).
- O PDF inteiro sai em preto e branco ou em escala de cinza. Todo token de cor do PDF tem os três canais iguais (`--kf-pdf-ink`, `--kf-pdf-ink-soft`, `--kf-pdf-rule`, `--kf-pdf-paper`). Nunca colorido, nem imagem colorida.
- Gates: `pdf-cinza-estatico` (CSS e código) e `pdf-cinza-medido` (pixels, na auditoria de UI/UX).

---

## 8. SSO, Integração Inter-Apps, Manifesto, MCP e Swarm `[CORE]`

### 8.1 Contrato SSO (`AC-AUTH-001`)
- `POST /api/auth/login` aceita `email`/`username`/`identifier` e `password`/`senha`.
- `POST /api/auth/register` (local ou `403` com `registerUrl` quando `kfsso.go` ativo), `POST /api/auth/logout`, `GET /api/auth/me`, `GET /api/auth/sso-config`.
- Seed de superadmin via `ADMIN_USER`/`ADMIN_PASS`; `.env.example` com `KF_LAUNCHER_URL=` e `KF_SSO_SECRET=` vazios.

### 8.2 Manifesto Estrito `studio-app.json` & `svckit` (`AC-MANIFEST-001`)
- Raiz aceita exclusivamente (`DisallowUnknownFields`): `schema`, `slug`, `name`, `version`, `category` (1 palavra), `tags`, `api`, `scopes`, `operations`, `schemas`, `mcp`, `codemode`.
- Rotas `/api/v1/*` protegidas por `svckit` (`X-KF-Service-From/To/Timestamp/Token/User-Email`) + `GET /api/v1/ping`.

### 8.3 Empacotamento `.zip` & Docker Swarm (`AC-STACK-001`)
- `Dockerfile` e `docker-stack.yml` **na raiz direta de `studio-<palavra>.zip`** (sem pasta wrapper, zero segredos).
- Labels Traefik obrigatoriamente dentro de `services.<slug>.deploy.labels`: `traefik.enable=true`, 1 único `Host(\`<subdominio>.vpsconexao.org\`)` literal, `entrypoints=websecure`, `tls=true`, `tls.certresolver=letsencryptresolver`, `loadbalancer.server.port=8080`, `traefik.docker.network=network_conexao`, `networks: [network_conexao]` (`external: true`), `placement.constraints: ["node.role == manager"]` e `restart_policy.condition: on-failure`.

### 8.4 Empacotamento Universal Multi-Plataforma, Sincronia de Versão & Cópia Fiel da Spec (`AC-PKG-UNIVERSAL-001` / `AC-VERSION-SYNC-001` / `AC-SPEC-COPY-001`)

| Camada / Plataforma | Formato / Alvo | Empacotamento & Regras |
| :--- | :--- | :--- |
| **Universal (Desktop + Mobile)** | Web / PWA + OCI | `manifest.webmanifest`, `sw.js`, `icon-192.png`, `icon-512.png`, `apple-touch-icon.png`, `100dvh` e `Dockerfile` (`CGO_ENABLED=0`). |
| **Launcher Rápido** | `studio-<palavra>.zip` | `Dockerfile`, `docker-stack.yml`, `studio-app.json` e `VERSION` na **raiz direta do `.zip`** (sem pasta wrapper) para deploy instantâneo via `studio-launcher-go`. |
| **Windows Desktop** | `GOOS=windows` | `.exe` (`-H=windowsgui` + `.syso` com ícone) + `.msi` (WiX 4 com `banner.bmp`, `dialog.bmp`, `ARPPRODUCTICON` e `AllowSameVersionUpgrades="yes"`). Zero janela de terminal exposta. |
| **Linux Desktop** | `GOOS=linux` | `.AppImage` portátil (ou `.deb`/`.rpm` via `.goreleaser.yaml`) usando `CGO_ENABLED=0` + abertura `--app=http://127.0.0.1:<PORT>`. |
| **macOS Desktop** | `GOOS=darwin` | `.app` em `.dmg` binário universal (`amd64` + `arm64`, via `.goreleaser.yaml`) ou Wails opcional. |
| **Mobile Lojas (Opcional)** | Android / iOS | Capacitor em `mobile/capacitor.config.json` envolvendo `web/` -> `.aab` e `.ipa` apontando para `https://<subdominio>.vpsconexao.org` com fila offline IndexedDB (`AC-OFFLINE-001`). |

- **Propagação Atômica de Versão (`AC-VERSION-SYNC-001`):** O arquivo `VERSION` na raiz é a fonte única de verdade. Todo script de build (`build.bat`, `build.sh`, `.goreleaser.yaml`) deve sincronizar `VERSION` para `studio-app.json`, `cmd/server/winres/winres.json`, `web/sw.js`, `mobile/capacitor.config.json`, `-X main.version`, instalador `.msi` (removendo instaladores de versões obsoletas da pasta `bin/`) e `bin/studio-<palavra>.zip`. Nunca pode haver divergência de versão entre `.zip`, `.exe`, `.msi`/`.msix`, `.AppImage` e `.dmg`.
- **Cópia Fiel da Spec V8 (`AC-SPEC-COPY-001`):** Toda aplicação da suíte carrega obrigatoriamente `docs/spec_suite_studio_apps_v8.md` com conteúdo fiel à SSOT canônica, validado no `gate_test.go`.

---

## 9. Protocolo de Refatoração Legada (`AC-REA-001` / `AC-REA-002` / `AC-REA-003`) `[REFACTOR]`

1. **Leitura 100% Real (`AC-REA-001` / `AC-REA-003`):** Inspecionar integralmente 100% dos arquivos do legado (rotas, controllers, schemas, migrations, jobs, middlewares, specs e telas) gerando `FILE_INVENTORY.json` com SHA-256 por arquivo e validando `ValidateEvidenceGate` (`files_read == files_total`) antes de escrever código Go.
2. **Zero Contaminação Visual do Legado (`AC-REA-003`):** Nunca copiar paleta escura ou cores de fundo/texto do legado para `:root`. A refatoração aplica obrigatoriamente o tema claro padrão (`#F8F9FA` / `#FFFFFF` / `#111827`, contraste WCAG AAA), `[data-theme="dark"]`, cabeçalho Lei 10 sem badge com 3 `.icon-btn`, `widget.js`, gaveta e `.app-botnav` (Lei 12).
3. **Matriz de Rastreabilidade:** Entregar tabela *"Feature / Rota Legada → Fatia Vertical Go (`internal/<dominio>`) → Status (`Migrado` | `Edge PWA` | `Descartado com Justificativa`)"* com 100% dos itens resolvidos.
4. **Estratégia *Strangler Fig* (`AC-REA-002`):** Para Macro Apps em produção, colocar o binário Go à frente do legado via `net/http/httputil.ReverseProxy`, migrando uma fatia vertical por vez.
5. **Testes de Paridade, Execução Local & Caderno Comparativo (`AC-REA-003` / `AC-REA-004` / `AC-REA-005`):** Validar em `go test` e `go test -tags=gate ./...`, subir o binário localmente com dados semeados, auditar em `1280px` e `390px` e entregar como condição *sine qua non* o **Caderno Comparativo Anotado em HTML** (grid alinhado `1fr 1fr`, favicon/logo da app, folhas tela a tela e folha final com Plano Iniciativas/Épicos/Microtickets/Nanotickets + Prompt pronto para iteração).

---

## 10. Índice Completo de Anticorpos (Memória Imunológica) `[CORE]`

| ID | Defesa Obrigatória |
| :--- | :--- |
| **AC-001 / 002 / 003** | UTF-8 sem BOM; zero hex literal fora de `--kf-*`; SVG fino `<= 2px`, zero emojis. |
| **AC-MODAL-001 / SLOP-001** | Zero `alert/confirm/prompt`; zero `border-left` colorida `>= 2px`. |
| **AC-CTX-001 / AIDD-001 / HARNESS-001** | Cartão de Invariantes + tags; estado volátil fora da Constituição; `AGENTS.md` raiz + `go doc`. |
| **AC-VSA-001 / ARCH-001 / GATE-001** | Isolamento estrito entre domínios VSA + `arch_test.go` + `gate_test.go` (`-tags=gate`) 100% Go. |
| **AC-TENANT-001 / ERR-001 / AUDIT-001** | `actor auth.Actor` em `repository.go` (anti-IDOR); erros `platform/errs`; máquina de estados + auditoria append-only. |
| **AC-GO-MODERN-001 / SUPPLY-001 / PERF-001** | `os.Root`, `time/tzdata`, `GOMEMLIMIT`, `-trimpath`, `USER 65532:65532`, `govulncheck`, streaming, índices SQL, `Benchmark*`. |
| **AC-API-001 / OFFLINE-001 / EDGE-001** | `UUIDv7`, cursor pagination, `version`/`ETag`, `202`+SSE em jobs, fila IndexedDB, fallback de hardware + WebP cliente. |
| **AC-DB-001 / MIGRATE-001 / BACKUP-001** | JSON atômico (`schemaVersion`+`.bak`), SQLite WAL (`VACUUM INTO`), Postgres `pgx/v5` (`advisory_lock`), `fxRateMicros`, dry-run na importação. |
| **AC-LIFE-001 / RESIL-001 / OBS-001** | Graceful shutdown, zero `http.DefaultClient`, Outbox, `/health` + `/ready`, `log/slog` PII-safe e LGPD. |
| **AC-SEC-001 / HTTP-001** | CSP (`widget.js`), anti-CSRF, anti-SSRF, magic bytes em uploads; zero loop `301` em `/`. |
| **AC-FE-001 / A11Y-001 / PRINT-001** | Modo A (`web/`) ou Modo B (`frontend/` → `web/dist/`); teclado/`aria-live`; `@media print` determinístico. |
| **AC-TAXONOMY-001 / CAT-001 / AUTH-001** | `Studio <Palavra>`, `studio-<palavra>.zip`, categoria em 1 palavra, login universal (`email`/`username`/`identifier`). |
| **AC-MANIFEST-001 / STACK-001 / PHONE-001** | `studio-app.json` estrito, Swarm `deploy.labels` + `network_conexao`, celular BR `(00) 00000-0000` sem duplicar dígito `9`. |
| **AC-REA-001 / 002 / 003 / 004** | REA bit-a-bit com `FILE_INVENTORY.json` 100% SHA-256, zero contaminação visual do legado, zero casca/placeholder, execução local e *Strangler Fig*. |
| **AC-DB-SCHEMA-001 / PAYLOAD-001** | Inspecionar schemas externos via `PRAGMA table_info` com `?mode=ro`; proibido `fmt.Sprint` cru em `map` na UI e prever `--forcar` para reprocessamento. |
| **AC-BRAND-DELIVERABLES-001** | Condição *sine qua non*: APP (Web/PWA), `.exe` e `.msi` todos personalizados com o Design System da App (`icon.ico` squircle `--kf-app-brand`, `.syso` no `.exe`, `banner.bmp`/`dialog.bmp`/`ARPPRODUCTICON` e atalhos no `.msi`). |
| **AC-DESKTOP-WIN-001 / GATE-V8** | Executáveis Windows **NUNCA** deixam tela de terminal exposta ao iniciar localmente: compilação `-H=windowsgui`, `CREATE_NO_WINDOW` em subprocessos, `icon.ico`, janela `--app=<url>` e `gate_v8` obrigatório. |
| **AC-FLEX-SHRINK-001 / LANCADOR-PATH-001** | Filhos de `.drawer-body`/`.modal-box` exigem `flex-shrink: 0` contra esmagamento; processos GUI leem `HKCU\Environment\Path` e nunca bloqueiam o construtor de comando. |
| **AC-PKG-UNIVERSAL-001 / VERSION-SYNC-001 / SPEC-COPY-001** | Matriz 3 camadas (`PWA+OCI+.zip` + `.goreleaser.yaml` Multi-SO + Capacitor opcional), arquivo `VERSION` propagado em 100% dos empacotados sem drift entre artefatos, e cópia fiel `docs/spec_suite_studio_apps_v8.md` embarcada em toda app. |
| **AC-LICENSE-001** | Condição *sine qua non*: arquivo `LICENSE` (Licença MIT, `Copyright (c) 2026 Heverton Eduardo Peres`) na raiz do projeto e na raiz dos pacotes (`.zip`/GoReleaser), validado em `gate_test.go`. |

---

## 11. Checklist de Aceite (Definition of Done) `[CORE]`

- [ ] **Go VSA, Fitness & Gate (`AC-VSA-001` / `AC-ARCH-001` / `AC-GATE-001`):** Monólito modular em `internal/<dominio>`, `arch_test.go` e `go test -tags=gate ./...` aprovados, `AGENTS.md` na raiz e `MAPA_MODULOS.md` atualizado (Tiers 2/3).
- [ ] **Go 1.24+, Performance & Supply Chain (`AC-GO-MODERN-001` / `AC-PERF-001` / `AC-SUPPLY-001`):** `os.Root` em disco, `import _ "time/tzdata"`, `GOMEMLIMIT`, `-trimpath`, `USER 65532:65532`, streaming em exportações, índices SQL declarados, `go vet ./...`, `go test -race ./...` e `govulncheck ./...` limpos.
- [ ] **Persistência, Migrações & Auditoria (`AC-DB-001` / `AC-MIGRATE-001` / `AC-BACKUP-001` / `AC-AUDIT-001`):** Motor adequado ao Tier, migrações versionadas, `VACUUM INTO` (SQLite), `int64` centavos (`fxRateMicros`), UTC RFC 3339, `actor auth.Actor` anti-IDOR, máquina de estados e auditoria append-only.
- [ ] **Segurança, Resiliência & Observabilidade (`AC-SEC-001` / `AC-RESIL-001` / `AC-OBS-001`):** CSP (`widget.js`), anti-CSRF, anti-SSRF, zero `http.DefaultClient`, Outbox (se integrar apps), `/health` + `/ready`, `log/slog` PII-safe e exportação/exclusão LGPD.
- [ ] **Taxonomia, SSO & Manifesto (`AC-TAXONOMY-001` / `AC-AUTH-001` / `AC-MANIFEST-001`):** `Studio <Palavra>`, `studio-<palavra>.zip`, categoria em 1 palavra, cookie `HttpOnly; SameSite=Lax`, login universal, `kfsso.go`, `widget.js` e `studio-app.json` estrito + `GET /api/v1/ping` HMAC.
- [ ] **UI, Acessibilidade & Edge (`Leis 1–14` / `AC-MODAL-001` / `AC-EDGE-001` / `AC-A11Y-001` / `AC-PRINT-001`):** Tokens `--kf-*`, claro padrão, 85/15, zero emojis, zero `alert/confirm/prompt`, `100dvh`, olho em senhas, teclado/`aria-live`, `@media print`, validado em `1280px` e `390px`, rodapé MIT fixo.
- [ ] **Paridade, Caderno & Execução Local (`AC-REA-003` / `AC-REA-004` / `AC-REA-005` / `AC-SEP-001`):** Todo app criado na suíte (novo ou refatorado) gera como **última etapa obrigatória** (após todas as auditorias e gates) o `docs/caderno-auditoria.html` (arquitetura v2 paginada, prints reais 1280px/390px, passo a passo para inicialização local, separador `•`, `ROUND_ID` limpo por rodada e prompt dinâmico bloqueado quando vazio). Em refatorações, exige também `studio-forge validate-evidence` (100% SHA-256), `studio-forge validate-parity` (zero placeholder) e `studio-gate` com `exit 0`.
- [ ] **Swarm & Pacote (`AC-STACK-001`):** `Dockerfile` e `docker-stack.yml` na raiz do `.zip`, labels Traefik em `deploy.labels`, `network_conexao`, `tls=true`, 1 `Host(...)` literal, `PORT=8080`, `.env.example` limpo e zero segredos.
- [ ] **Desktop Windows, Branding & Zero Terminal (`AC-BRAND-DELIVERABLES-001` / `AC-DESKTOP-WIN-001` / `AC-GATE-V8`):** Condição *sine qua non*: APP, `.exe` e `.msi` TODOS personalizados no Design System da App (`icon.ico`, metadados `.syso`, `banner.bmp`, `dialog.bmp`, `ARPPRODUCTICON`); executável GUI (`-H=windowsgui`) sem janela de terminal exposta, `CREATE_NO_WINDOW`, abertura em `--app=<url>` e `ValidarContratoV8` verde.
- [ ] **Empacotamento Universal, Sincronia de Versão, Spec & Licença (`AC-PKG-UNIVERSAL-001` / `AC-VERSION-SYNC-001` / `AC-SPEC-COPY-001` / `AC-LICENSE-001`):** PWA completa (`manifest.webmanifest`, `sw.js`, `icon-192.png`, `icon-512.png`, `apple-touch-icon.png`), `.goreleaser.yaml`, `mobile/capacitor.config.json` (se mobile em loja), `VERSION` sincronizada em `.zip`, `.exe`, `.msi`, `.AppImage`, `.dmg`, `studio-app.json`, `winres.json` e `sw.js` sem versões divergentes, cópia fiel `docs/spec_suite_studio_apps_v8.md` e arquivo `LICENSE` (MIT) na raiz e nos pacotes verificados em `gate_test.go`.

---

## 12. Prompt-Mestre AIDD Reutilizável `[CORE]`

```markdown
Atue como Arquiteto de Software Sênior especialista em Go (1.24+), Monólito Modular + VSA e Design Systems.
Siga rigorosamente a Especificação Mestre Studio Apps v8.0 (Gold Master) anexada no contexto.

MISSÃO: [TIER 1 MICRO | TIER 2 MÉDIO | TIER 3 MACRO | REFATORAÇÃO LEGADA EM <CAMINHO>]
TAGS ATIVAS: [CORE] [+ TIER-DB] [+ REFACTOR] [+ EDGE-OFFLINE]

DADOS DO APP:
- Nome: Studio [UmaPalavra] | Slug: studio-[palavra] | Pacote: studio-[palavra].zip
- Subdomínio: https://[palavra].vpsconexao.org/ | Categoria: [UmaPalavra]
- Cor (--kf-app-brand): [HEX livre de PALETA_CORES_SUITE.md]
- Modo Frontend: [Modo A: Zero-Build | Modo B: SPA Compilada]
- Integrações: [Nenhum ou lista via <APP>_INTERNAL_URL]

REGRAS INEGOCIÁVEIS:
1. Arquitetura VSA, Fitness & Gate (AC-VSA-001 / AC-ARCH-001 / AC-GATE-001): `cmd/server/main.go`, `internal/platform/*`, domínios em `internal/<dominio>/{handler,service,repository,model,service_test}.go`, `arch_test.go`, `gate_test.go` (`-tags=gate`) e `AGENTS.md` na raiz.
2. Go 1.24+ & Supply Chain (AC-GO-MODERN-001 / AC-SUPPLY-001 / AC-PERF-001): stdlib `net/http`, `os.Root`, `time/tzdata`, `//go:embed`, `log/slog` PII-safe, `GOMEMLIMIT`, `-trimpath`, `USER 65532:65532`, `govulncheck`, streaming e índices SQL.
3. Segurança, Dados & Auditoria (AC-TENANT-001 / AC-ERR-001 / AC-AUDIT-001 / AC-SEC-001): `actor auth.Actor` em todo repositório, `platform/errs`, `UUIDv7`, `int64` centavos, UTC RFC 3339, máquina de estados, CSP/CSRF/SSRF, Outbox, `/health` + `/ready` e graceful shutdown.
4. Design System & Contratos: tokens `--kf-*` (85/15), zero emojis, zero `alert/confirm/prompt`, `100dvh`, teclado/`aria-live`, `@media print`, SSO (`kfsso.go` + `AC-AUTH-001`), `studio-app.json` estrito (`AC-MANIFEST-001`), `svckit` HMAC, `docker-stack.yml` Swarm (`AC-STACK-001`) no `.zip`, entregáveis Desktop (`APP + .exe + .msi` + `.goreleaser.yaml` + Capacitor) personalizados sem terminal exposto (`AC-BRAND-DELIVERABLES-001` / `AC-DESKTOP-WIN-001`), versão única `VERSION` propagada em 100% dos pacotes (`AC-VERSION-SYNC-001`), cópia fiel `docs/spec_suite_studio_apps_v8.md` embarcada (`AC-SPEC-COPY-001`) e `LICENSE` MIT na raiz/pacotes (`AC-LICENSE-001`).

ETAPA 1 (AGUARDAR `[1] seguir` ANTES DE CODIFICAR):
1. Se [REFACTOR]: leia 100% dos arquivos originais e entregue primeiro a Matriz de Rastreabilidade (AC-REA-001) e o plano Strangler Fig / Golden Diff (AC-REA-002).
2. Apresente: Tier, Modo Frontend, árvore VSA, entidades (`UUIDv7`, `version`, `int64` centavos, estados), assinaturas anti-IDOR (`actor auth.Actor`), plano de migrações/índices e rotas HTTP/`studio-app.json`.
```