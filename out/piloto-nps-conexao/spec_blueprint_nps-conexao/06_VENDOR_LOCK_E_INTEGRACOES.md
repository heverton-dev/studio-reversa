# 06 • Integracoes Externas & Quebra de Vendor-Lock (nps-conexao)

| EvidenceID | Servico/Host | Vendor-Lock | Origem |
| :--- | :--- | :---: | :--- |
| `EV-0054` | `evoapi.vpsconexao.org` | false | `cmd/server/main.go` |
| `EV-0056` | `nps.vpsconexao.org` | false | `docker-compose.yml` |
| `EV-0057` | `legoloop.dev` | false | `docs/dags/2026-11-12_DAG_NPS_SYNC.json` |
| `EV-0058` | `g.page` | false | `internal/admin/e2e_test.go` |

## Matriz de Paridade & Destino Proprietario

| EvidenceID | Item | Status | Destino |
| :--- | :--- | :--- | :--- |
| `EV-0001` | Dockerfile containerizacao | `extraido` | `spec_blueprint/infra` |
| `EV-0002` | ANY /login | `extraido` | `spec_blueprint/cmd` |
| `EV-0003` | ANY /logout | `extraido` | `spec_blueprint/cmd` |
| `EV-0004` | ANY /dashboard | `extraido` | `spec_blueprint/cmd` |
| `EV-0005` | ANY /api/admin/tratativa | `extraido` | `spec_blueprint/cmd` |
| `EV-0006` | ANY /api/admin/export/csv | `extraido` | `spec_blueprint/cmd` |
| `EV-0007` | ANY /api/admin/metricas | `extraido` | `spec_blueprint/cmd` |
| `EV-0008` | ANY /api/admin/feedbacks | `extraido` | `spec_blueprint/cmd` |
| `EV-0009` | ANY /api/admin/feedbacks/ | `extraido` | `spec_blueprint/cmd` |
| `EV-0010` | ANY /p/ | `extraido` | `spec_blueprint/cmd` |
| `EV-0011` | ANY /evento/ | `extraido` | `spec_blueprint/cmd` |
| `EV-0012` | ANY /api/public/feedback | `extraido` | `spec_blueprint/cmd` |
| `EV-0013` | ANY /api/public/consentimento | `extraido` | `spec_blueprint/cmd` |
| `EV-0014` | ANY /api/webhook/evolution | `extraido` | `spec_blueprint/cmd` |
| `EV-0015` | ANY /admin | `extraido` | `spec_blueprint/cmd` |
| `EV-0016` | ANY /api/admin/overview | `extraido` | `spec_blueprint/cmd` |
| `EV-0017` | ANY /api/admin/andon | `extraido` | `spec_blueprint/cmd` |
| `EV-0018` | ANY /api/admin/sandbox | `extraido` | `spec_blueprint/cmd` |
| `EV-0019` | ANY /api/admin/health | `extraido` | `spec_blueprint/cmd` |
| `EV-0020` | ANY /api/admin/crons | `extraido` | `spec_blueprint/cmd` |
| `EV-0021` | ANY /api/admin/whatsapp/template | `extraido` | `spec_blueprint/cmd` |
| `EV-0022` | ANY /api/admin/whatsapp/teste | `extraido` | `spec_blueprint/cmd` |
| `EV-0023` | ANY /api/admin/protheus/testar | `extraido` | `spec_blueprint/cmd` |
| `EV-0024` | ANY /api/admin/protheus/carga | `extraido` | `spec_blueprint/cmd` |
| `EV-0025` | ANY /api/admin/protheus/config | `extraido` | `spec_blueprint/cmd` |
| `EV-0026` | ANY /api/admin/perguntas | `extraido` | `spec_blueprint/cmd` |
| `EV-0027` | ANY /api/admin/perguntas/toggle | `extraido` | `spec_blueprint/cmd` |
| `EV-0028` | ANY /api/admin/perguntas/reordenar | `extraido` | `spec_blueprint/cmd` |
| `EV-0029` | ANY /api/admin/fila | `extraido` | `spec_blueprint/cmd` |
| `EV-0030` | ANY /api/admin/fila/reenviar | `extraido` | `spec_blueprint/cmd` |
| `EV-0031` | ANY /api/admin/blacklist | `extraido` | `spec_blueprint/cmd` |
| `EV-0032` | ANY /api/admin/usuarios | `extraido` | `spec_blueprint/cmd` |
| `EV-0033` | ANY /api/admin/auditoria | `extraido` | `spec_blueprint/cmd` |
| `EV-0034` | ANY /api/admin/logs/filtrados | `extraido` | `spec_blueprint/cmd` |
| `EV-0035` | ANY /api/admin/logs/limpar | `extraido` | `spec_blueprint/cmd` |
| `EV-0036` | ANY /api/admin/survey/tema | `extraido` | `spec_blueprint/cmd` |
| `EV-0037` | ANY /api/admin/metas | `extraido` | `spec_blueprint/cmd` |
| `EV-0038` | ANY /api/admin/e2e/executar | `extraido` | `spec_blueprint/cmd` |
| `EV-0039` | ANY /api/admin/e2e/link-teste | `extraido` | `spec_blueprint/cmd` |
| `EV-0040` | ANY /api/admin/e2e/promover | `extraido` | `spec_blueprint/cmd` |
| `EV-0041` | ANY /api/admin/evento/qrcode | `extraido` | `spec_blueprint/cmd` |
| `EV-0042` | ANY /api/admin/backup/sqlite | `extraido` | `spec_blueprint/cmd` |
| `EV-0043` | ANY /api/admin/demo/limpar | `extraido` | `spec_blueprint/cmd` |
| `EV-0044` | ANY /api/admin/survey/perguntas | `extraido` | `spec_blueprint/cmd` |
| `EV-0045` | ANY /api/admin/operacao/carga | `extraido` | `spec_blueprint/cmd` |
| `EV-0046` | ANY /api/admin/operacao/disparo | `extraido` | `spec_blueprint/cmd` |
| `EV-0047` | ANY /api/admin/logs | `extraido` | `spec_blueprint/cmd` |
| `EV-0048` | ANY /api/admin/config | `extraido` | `spec_blueprint/cmd` |
| `EV-0049` | ANY /static/ | `extraido` | `spec_blueprint/cmd` |
| `EV-0050` | ANY /favicon.png | `extraido` | `spec_blueprint/cmd` |
| `EV-0051` | ANY /favicon.svg | `extraido` | `spec_blueprint/cmd` |
| `EV-0052` | ANY /favicon.ico | `extraido` | `spec_blueprint/cmd` |
| `EV-0053` | ANY / | `extraido` | `spec_blueprint/cmd` |
| `EV-0054` | Integracao externa evoapi.vpsconexao.org | `extraido` | `spec_blueprint/integracoes` |
| `EV-0055` | Docker Compose | `extraido` | `spec_blueprint/infra` |
| `EV-0056` | Integracao externa nps.vpsconexao.org | `extraido` | `spec_blueprint/integracoes` |
| `EV-0057` | Integracao externa legoloop.dev | `extraido` | `spec_blueprint/integracoes` |
| `EV-0058` | Integracao externa g.page | `extraido` | `spec_blueprint/integracoes` |
| `EV-0059` | Tabela app_config | `extraido` | `spec_blueprint/database` |
| `EV-0060` | Tabela app_usuarios | `extraido` | `spec_blueprint/database` |
| `EV-0061` | Tabela survey_perguntas | `extraido` | `spec_blueprint/database` |
| `EV-0062` | Tabela nps_disparos | `extraido` | `spec_blueprint/database` |
| `EV-0063` | Tabela nps_respostas | `extraido` | `spec_blueprint/database` |
| `EV-0064` | Tabela nps_tratativas_cs | `extraido` | `spec_blueprint/database` |
| `EV-0065` | Tabela app_logs | `extraido` | `spec_blueprint/database` |
| `EV-0066` | Tabela blacklist_optout | `extraido` | `spec_blueprint/database` |
| `EV-0067` | Tabela app_auditoria | `extraido` | `spec_blueprint/database` |
| `EV-0068` | Binario PE (Machine 0x8664) | `extraido` | `spec_blueprint/binario` |
| `EV-0069` | Binario PE (Machine 0x8664) | `extraido` | `spec_blueprint/binario` |
| `EV-0070` | Interface admin.html | `extraido` | `spec_blueprint/ui` |
| `EV-0071` | Interface dashboard.html | `extraido` | `spec_blueprint/ui` |
| `EV-0072` | Interface login.html | `extraido` | `spec_blueprint/ui` |
| `EV-0073` | Interface survey.html | `extraido` | `spec_blueprint/ui` |
