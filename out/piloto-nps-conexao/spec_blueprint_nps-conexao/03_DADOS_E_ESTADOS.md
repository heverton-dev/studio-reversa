# 03 • Modelo de Dados, Tabelas e Estados (nps-conexao)

### Tabela `app_config` (`internal/database/sqlite.go`)
- Colunas: `chave`, `valor`, `atualizado_em`

### Tabela `app_usuarios` (`internal/database/sqlite.go`)
- Colunas: `id`, `email`, `senha_hash`, `nome`, `cargo`, `criado_em`

### Tabela `survey_perguntas` (`internal/database/sqlite.go`)
- Colunas: `id`, `codigo`, `titulo`, `tipo`, `obrigatorio`, `ordem`, `tipo_cliente_alvo`, `opcoes_json`, `ativo`

### Tabela `nps_disparos` (`internal/database/sqlite.go`)
- Colunas: `id`, `token`, `pedido_venda`, `nota_fiscal`, `cliente_id`, `cliente_nome`, `vendedor_id`, `vendedor_nome`, `tipo_cliente`, `ddd`, `celular`, `whatsapp_formatado`

### Tabela `nps_respostas` (`internal/database/sqlite.go`)
- Colunas: `id`, `disparo_id`, `cliente_id`, `cliente_nome`, `vendedor_nome`, `tipo_cliente`, `nps_score`, `categoria`, `csat_score`, `respostas_perguntas_json`, `comentario`, `respondido_em`

### Tabela `nps_tratativas_cs` (`internal/database/sqlite.go`)
- Colunas: `id`, `resposta_id`, `status`, `pilar_causa_raiz`, `notas_internas`, `responsavel_id`, `responsavel_nome`, `sla_status`, `resolvido_em`, `criado_em`, `atualizado_em`

### Tabela `app_logs` (`internal/database/sqlite.go`)
- Colunas: `id`, `nivel`, `origem`, `mensagem`, `criado_em`

### Tabela `blacklist_optout` (`internal/database/sqlite.go`)
- Colunas: `telefone`, `motivo`, `criado_em`

### Tabela `app_auditoria` (`internal/database/sqlite.go`)
- Colunas: `id`, `usuario_email`, `acao`, `detalhe`, `criado_em`

## Indices SQL
- `idx_disparos_token`, `idx_disparos_status`, `idx_disparos_cliente`, `idx_respostas_nps`, `idx_tratativas_status`

## Structs / Entidades Go
- `admin.E2ERequest`, `admin.HandlerAdmin`, `admin.LogItem`, `admin.PaginatedResponse`, `admin.PerguntaAdmin`, `admin.SD2PreviewItem`, `admin.ViewAdminData`, `admin.itemOrd`, `auth.SessionData`, `auth.SessionManager`, `auth.Usuario`, `bi.CausaRaizPilar`, `bi.ConsultorMetrica`, `bi.DetratorItem`, `bi.EngineBI`, `bi.EvolucaoPonto`, `bi.FeedbackDetalhe`, `bi.FeedbackItem`, `bi.FiltrosDashboard`, `bi.HandlerBI`, `bi.HeatmapBloco`, `bi.MetricasGerais`, `bi.PerguntaRespostaDetalhe`, `bi.ViewDashboardData`, `cron.HealthCheckResult`, `cron.LogItem`, `cron.OperationalHandler`, `cron.Scheduler`, `database.AuditoriaItem`, `database.BlacklistItem`, `database.Disparo`, `database.Repository`, `evolution.Client`, `evolution.RequestSendText`, `evolution.ResumoDiario`, `evolution.Sender`, `evolution.SenderConfig`, `evolution.WebhookHandler`, `evolution.evoWebhookPayload`, `phone.ResultadoSanitizacao`, `protheus.CLICliente`, `protheus.CLIResponse`, `protheus.Client`, `protheus.DiagnosticoProtheus`, `protheus.DisparoCarga`, `protheus.EtapaDiagnostico`, `protheus.ResumoCarga`, `protheus.SD2Item`, `protheus.SD2Response`, `protheus.VNDResponse`, `protheus.VNDVendedor`, `survey.Engine`, `survey.Handler`, `survey.Pergunta`, `survey.RespostaItem`, `survey.RespostaSubmissao`, `survey.SurveyTheme`, `survey.ViewSurveyData`
