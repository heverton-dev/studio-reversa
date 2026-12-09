# 01 • Topologia e Inventario (nps-conexao)

**Topologia:** Monolito Modular por Pacotes (10 modulos)

## Binarios Analisados (PE/ELF/Mach-O)

- `nps-server.exe`: **PE** (Machine 0x8664) • Secoes: 16 • Imports: ``
- `nps-sync.exe`: **PE** (Machine 0x8664) • Secoes: 16 • Imports: ``

## Inventario Integral SHA-256

| Caminho | Tamanho (B) | SHA-256 (prefixo) |
| :--- | ---: | :--- |
| `.env` | 4003 | `e09cc2efbb49b69e` |
| `.gitignore` | 57 | `17a61da38e6c16b8` |
| `AGENTS.md` | 3490 | `9e627bc1cba859ac` |
| `Dockerfile` | 302 | `2acff2df0639f677` |
| `MEMORY.md` | 5917 | `cbd861b643d47f80` |
| `cmd/seed/main.go` | 734 | `a14161190f796d2b` |
| `cmd/server/main.go` | 9090 | `e6d088383133661c` |
| `docker-compose.yml` | 837 | `7fdd3081af0d2f8e` |
| `docs/dags/2026-11-12_DAG_NPS_SYNC.json` | 19719 | `493fef158e99d380` |
| `docs/intents/2026-11-12_INTENT_NPS_SYNC.md` | 2264 | `75bd2bec41fb96cf` |
| `docs/plans/2026-11-12_PLAN_NPS_SYNC.md` | 3766 | `e818489a822fec44` |
| `docs/specs/2026-11-12_SPEC_NPS_SYNC.md` | 4924 | `4563ec6e737749c4` |
| `go.mod` | 710 | `6b5ca344b98ef1f1` |
| `go.sum` | 2497 | `6e044004facbda70` |
| `internal/admin/e2e.go` | 16813 | `325f2c8ef21b15c2` |
| `internal/admin/e2e_test.go` | 2920 | `723159f29da595c1` |
| `internal/admin/handler.go` | 47204 | `eb1bd0d3d260d183` |
| `internal/admin/handler_test.go` | 24331 | `bf8a24df943055c4` |
| `internal/auth/auth.go` | 5942 | `b93bc95b4a2aa617` |
| `internal/auth/auth_test.go` | 1446 | `0e98f9ff241c0aed` |
| `internal/bi/handler.go` | 11643 | `f682d13b274f751d` |
| `internal/bi/handler_test.go` | 6636 | `bb70e781d490764f` |
| `internal/bi/metrics.go` | 25053 | `8b873392bdb0c77d` |
| `internal/bi/metrics_test.go` | 4822 | `8c302b14204393b4` |
| `internal/cron/handler.go` | 4395 | `b276c382fd253bed` |
| `internal/cron/handler_test.go` | 1849 | `381dc2c3bd5e6dd2` |
| `internal/cron/scheduler.go` | 21466 | `9f74c95e367caa15` |
| `internal/cron/scheduler_test.go` | 5860 | `80ac44494e3d83a9` |
| `internal/database/repository.go` | 16983 | `eb519b961b07ecd7` |
| `internal/database/repository_test.go` | 3742 | `2b19531231633bac` |
| `internal/database/seed_demo.go` | 7197 | `23bf30440fc9321a` |
| `internal/database/sqlite.go` | 7433 | `a53beb3d1f688304` |
| `internal/database/sqlite_test.go` | 1295 | `52ba4cac7c690b23` |
| `internal/evolution/client.go` | 2372 | `b332d7351d9cfb97` |
| `internal/evolution/client_test.go` | 1868 | `9f4ed5542fe566b0` |
| `internal/evolution/report.go` | 3776 | `5c8596c742e59268` |
| `internal/evolution/report_test.go` | 2659 | `2d1ac3003b6f5203` |
| `internal/evolution/sender.go` | 6126 | `4c7e3246d9042c5a` |
| `internal/evolution/sender_test.go` | 3631 | `ec41f9a5ef0979bf` |
| `internal/evolution/webhook.go` | 3911 | `175d3d5b0c5be2ac` |
| `internal/evolution/webhook_test.go` | 2191 | `2f2c8fec4288f3d9` |
| `internal/phone/sanitizer.go` | 2923 | `13aaf6788c78fed9` |
| `internal/phone/sanitizer_test.go` | 1877 | `26ef7e3110bca28e` |
| `internal/protheus/client.go` | 6741 | `ac764f5adf2e106e` |
| `internal/protheus/client_test.go` | 7498 | `42a879cf304fde71` |
| `internal/protheus/diagnostico.go` | 10094 | `4a0263ac9b4102db` |
| `internal/protheus/diagnostico_test.go` | 3912 | `ba7e4a8b14cb7f91` |
| `internal/protheus/enriquecedor.go` | 4391 | `97082ed2cc273bc0` |
| `internal/protheus/enriquecedor_test.go` | 3402 | `a59d90fe2a070d30` |
| `internal/protheus/integration_test.go` | 3051 | `53ef38fc45178c78` |
| `internal/protheus/models.go` | 1419 | `ebd10aeea588f86b` |
| `internal/protheus/parser.go` | 1928 | `d5f489d4da2450b7` |
| `internal/protheus/parser_test.go` | 1489 | `0aa8cb3996d803f9` |
| `internal/survey/evento.go` | 1531 | `d6de226714e282ac` |
| `internal/survey/handler.go` | 14085 | `e7c66d01ddc7867a` |
| `internal/survey/handler_test.go` | 10262 | `123b1917c0ddae26` |
| `internal/survey/schema.go` | 8162 | `5ad17d9063b20d11` |
| `internal/survey/schema_test.go` | 7115 | `354bbc4465f81068` |
| `internal/survey/theme.go` | 9685 | `ff972072b1e6f706` |
| `internal/survey/theme_test.go` | 1758 | `1098d03688f9cef0` |
| `nps-server.exe` | 20382720 | `517565a0d9331450` |
| `nps-sync-linux` | 21352241 | `50f22f79a0e9f534` |
| `nps-sync.exe` | 20380160 | `16828a99a7307b8d` |
| `nps-sync.exe~` | 20382208 | `2fffb61ffb4a0d92` |
| `nps_local.db` | 77824 | `7c7e1ed19d2e59a9` |
| `nps_local.db-shm` | 32768 | `335e82c6f34f54a3` |
| `nps_local.db-wal` | 177192 | `85db00ad95a8fb3e` |
| `references.md` | 617 | `185df01da187783a` |
| `web/static/favicon.png` | 11060 | `4ce1ac8b2a0acba3` |
| `web/static/favicon.svg` | 498 | `e97729c65ceda558` |
| `web/static/logo-horizontal-dark.png` | 60278 | `f9a668e23d53efd1` |
| `web/static/logo-horizontal-light.png` | 61994 | `ec3a7a045a75b1df` |
| `web/static/logo-vertical-dark.png` | 138688 | `eccbca2e940ecb0f` |
| `web/static/logo-vertical-light.png` | 141213 | `f1eef2aaf85c1a5d` |
| `web/templates/admin.html` | 206663 | `4a71a96b577dd049` |
| `web/templates/dashboard.html` | 67945 | `58373365312aee5d` |
| `web/templates/login.html` | 5526 | `8dd7a025296d559e` |
| `web/templates/survey.html` | 42279 | `542024d79a48427d` |
