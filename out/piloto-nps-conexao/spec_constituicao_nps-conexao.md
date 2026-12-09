# Spec Suite & Constituicao Tecnologica • nps-conexao

**Gerado por:** Studio Reversa v1.0.0 (UTC: 2026-12-08T20:11:19Z)  
**Classe do Alvo:** `codigo_local`  
**Tier Estimado:** Tier 3 • Macro App / Enterprise  
**Aderencia Studio Apps V8:** Legado / Propria (requer migracao ou adaptador V8)

---

## 0. Cartao de Invariantes (3 Caminhos AIDD)

- **Caminho 1 (Novo App no Padrao):** Carregue este documento + `02_DESIGN_SYSTEM_PIXEL.md` para gerar novas aplicacoes com exatamente a mesma stack, tokens e quality gates.
- **Caminho 2 (Refatorar App Legado):** Carregue este documento + `PARITY_MATRIX.json` para migrar sistemas legados e quebrar vendor-lock.
- **Caminho 3 (Recriacao 1:1):** Carregue este documento + `spec_blueprint_nps-conexao/00_INDEX_MASTER.md` + fatias de dominio por onda.

## 1. Stack Tecnologica & Linguagens Detectadas

- **Stack Principal:** Go Backend + Web SSR/PWA
- **Linguagens:** `Docker`, `Go`, `HTML`
- **Arquivos Auditados (SHA-256 100%):** 78
- **Evidencias Rastreaveis:** 73

## 2. Arquitetura & Fronteiras de Modulos

- **Topologia:** Monolito Modular por Pacotes (10 modulos)
- **Dominios Identificados:** `admin`, `auth`, `bi`, `cmd`, `cron`, `database`, `evolution`, `phone`, `protheus`, `survey`
- **Entrypoints:** `cmd/seed/main.go`, `cmd/server/main.go`

## 3. Leis de Design System & Contraste WCAG AAA

- **Trava Overflow Mobile (`overflow-x: hidden`):** true
- **No-Wrap em Badges/Botoes (`white-space: nowrap`):** true
- **Total de Tokens CSS (`--*`):** 37
- **Violacoes WCAG < 7.0:1 detectadas:** 0

## 4. Contratos de Dados & Persistencia

- **Motores de Banco:** `SQLite`
- **Tabelas Mapeadas:** 9 | **Indices:** 5 | **Structs Go:** 58

## 5. Superficie de API, Integracoes & Quebra de Vendor-Lock

- **Rotas HTTP/API Mapeadas:** 52
  - `ANY /login` -> `biHandler.ServeHTTPLogin` (`cmd/server/main.go`)
  - `ANY /logout` -> `biHandler.ServeHTTPLogout` (`cmd/server/main.go`)
  - `ANY /dashboard` -> `biHandler.ServeHTTPDashboard` (`cmd/server/main.go`)
  - `ANY /api/admin/tratativa` -> `biHandler.ServeHTTPTratativaCS` (`cmd/server/main.go`)
  - `ANY /api/admin/export/csv` -> `biHandler.ServeHTTPExportCSV` (`cmd/server/main.go`)
  - `ANY /api/admin/metricas` -> `biHandler.ServeHTTPAPIMetricas` (`cmd/server/main.go`)
  - `ANY /api/admin/feedbacks` -> `biHandler.ServeHTTPFeedbacksAPI` (`cmd/server/main.go`)
  - `ANY /api/admin/feedbacks/` -> `biHandler.ServeHTTPFeedbackDetalheAPI` (`cmd/server/main.go`)
  - `ANY /p/` -> `surveyHandler.ServeHTTPPublicForm` (`cmd/server/main.go`)
  - `ANY /evento/` -> `surveyHandler.ServeHTTPEventoPublico` (`cmd/server/main.go`)
  - `ANY /api/public/feedback` -> `surveyHandler.ServeHTTPPublicFeedback` (`cmd/server/main.go`)
  - `ANY /api/public/consentimento` -> `surveyHandler.ServeHTTPPublicConsentimento` (`cmd/server/main.go`)
  - `ANY /api/webhook/evolution` -> `webhookHandler.ServeHTTP` (`cmd/server/main.go`)
  - `ANY /admin` -> `adminHandler.ServeHTTPAdmin` (`cmd/server/main.go`)
  - `ANY /api/admin/overview` -> `adminHandler.HandleOverview` (`cmd/server/main.go`)
  - `ANY /api/admin/andon` -> `adminHandler.HandleAndon` (`cmd/server/main.go`)
  - `ANY /api/admin/sandbox` -> `adminHandler.HandleSandbox` (`cmd/server/main.go`)
  - `ANY /api/admin/health` -> `adminHandler.HandleHealth` (`cmd/server/main.go`)
  - `ANY /api/admin/crons` -> `adminHandler.HandleCrons` (`cmd/server/main.go`)
  - `ANY /api/admin/whatsapp/template` -> `adminHandler.HandleWhatsAppConfig` (`cmd/server/main.go`)
  - `ANY /api/admin/whatsapp/teste` -> `adminHandler.HandleWhatsAppTeste` (`cmd/server/main.go`)
  - `ANY /api/admin/protheus/testar` -> `adminHandler.HandleTestarProtheus` (`cmd/server/main.go`)
  - `ANY /api/admin/protheus/carga` -> `adminHandler.HandleCargaProtheus` (`cmd/server/main.go`)
  - `ANY /api/admin/protheus/config` -> `adminHandler.HandleProtheusConfig` (`cmd/server/main.go`)
  - `ANY /api/admin/perguntas` -> `adminHandler.HandlePerguntas` (`cmd/server/main.go`)
- *(+27 rotas adicionais em 04_API_E_EVENTOS.md)*
- **Itens na Matriz de Paridade:** 73
- **Integracoes Externas:** 4

## 6. Anticorpos & Quality Gates Obrigatorios

- **[AC-MODAL-001] (aviso):** Dialogo nativo bloqueante em template embutido Go (`internal/survey/theme_test.go`)

---

## 7. Prompt-Mestre AIDD (Reconstrucao & Paridade)

```text
Voce atuara em modo AIDD estrito guiado por spec_constituicao_nps-conexao.md e spec_blueprint_nps-conexao/00_INDEX_MASTER.md.
Carregue uma fatia de dominio por vez (05_DOMINIOS/*.md), garanta contraste >= 7:1, zero overflow-x mobile e passe go test -count=1 ./... antes de concluir.
```
