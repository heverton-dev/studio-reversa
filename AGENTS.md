# AGENTS.md • Studio Reversa (Studio Apps V8)

1. Siga integralmente `docs/references/ref-legoloop-studio-apps/spec_suite_studio_apps_v8.md`.
2. Arquitetura VSA: `internal/platform/*` + `internal/extrator/{model,gates,ingest,analyzers,compiler,repository,service,handler,service_test}.go`.
3. Proibido import cruzado entre domínios e proibidas pastas horizontais (`models`, `controllers`, `services`, `repositories`).
4. Design System V8: tokens `--kf-*` apenas em `web/tokens/tokens.css`, contraste AAA (`>= 7:1`), zero emojis, zero `alert/confirm/prompt`, zero travessão em UI visível (`•`).
5. Quality Gates obrigatórios antes de qualquer commit: `go test -count=1 ./...` e `go test -tags=gate -count=1 ./...`.
