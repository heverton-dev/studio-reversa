package extrator

import "time"

const (
	SchemaPedido   = "reversa.pedido.v1"
	SchemaEnvelope = "reversa.envelope.v1"
	SchemaParidade = "reversa.paridade.v1"
	SchemaSpecIR   = "reversa.specir.v3"
	VersaoContrato = "4.0.0"
)

// PedidoReversa define o contrato de entrada do Gate 1.
type PedidoReversa struct {
	Schema            string `json:"schema"`
	JobID             string `json:"job_id"`
	TipoOrigem        string `json:"tipo_origem"` // pasta | zip | github | url | binario | electron | tauri | apk | ipa
	Referencia        string `json:"referencia"`
	SlugAlvo          string `json:"slug_alvo"`
	BaseLegal         string `json:"base_legal"` // software_proprio | interoperabilidade_licenca | pesquisa_autorizada
	PermitirRuntime   bool   `json:"permitir_runtime"`
	QuebrarVendorLock bool   `json:"quebrar_vendor_lock"`
}

// Classificacao descreve o tipo de alvo identificado e motores recomendados.
type Classificacao struct {
	TipoOrigem       string   `json:"tipo_origem"`
	ClasseAlvo       string   `json:"classe_alvo"`
	SomentePassivo   bool     `json:"somente_passivo"`
	ComandosCraftCLI []string `json:"comandos_craft_cli"`
	FerramentasMCP   []string `json:"ferramentas_mcp,omitempty"`
}

// ArquivoInventario registra caminho relativo, tamanho, extensao e SHA-256.
type ArquivoInventario struct {
	Caminho string `json:"caminho"`
	Tamanho int64  `json:"tamanho"`
	Ext     string `json:"ext,omitempty"`
	SHA256  string `json:"sha256"`
}

// Funcionalidade representa uma evidencia rastreavel extraida do alvo.
type Funcionalidade struct {
	EvidenceID string `json:"evidence_id"`
	Tipo       string `json:"tipo"` // rota | pagina | rpc | tela | entidade | rls | simbolo | integracao | auth | vendor_lock | formato | design_token | infra | seguranca
	Dominio    string `json:"dominio,omitempty"`
	Nome       string `json:"nome"`
	Detalhe    string `json:"detalhe,omitempty"`
	OrigemRef  string `json:"origem_ref"`
	Confianca  string `json:"confianca"` // alta | media | inferida
}

// EnvelopeEvidencia garante leitura integral antes da compilacao (Gate 2).
type EnvelopeEvidencia struct {
	Schema          string              `json:"schema"`
	JobID           string              `json:"job_id"`
	ClasseAlvo      string              `json:"classe_alvo"`
	ArquivosTotal   int                 `json:"arquivos_total"`
	ArquivosLidos   int                 `json:"arquivos_lidos"`
	Inventario      []ArquivoInventario `json:"inventario"`
	Funcionalidades []Funcionalidade    `json:"funcionalidades"`
}

// ItemParidade mapeia cada item extraido para reconstrucao ou quebra de vendor-lock.
type ItemParidade struct {
	EvidenceID             string `json:"evidence_id"`
	FuncionalidadeOriginal string `json:"funcionalidade_original"`
	Tipo                   string `json:"tipo"`
	Status                 string `json:"status"` // extraido | migrado | substituido | equivalente_neutro | descartado
	DestinoProprietario    string `json:"destino_proprietario,omitempty"`
	ProvaTesteRef          string `json:"prova_teste_ref,omitempty"`
	Motivo                 string `json:"motivo,omitempty"`
}

// MatrizParidade alimenta o Gate 3 anti-casca.
type MatrizParidade struct {
	Schema      string         `json:"schema"`
	JobID       string         `json:"job_id"`
	AprovadoPor string         `json:"aprovado_por,omitempty"`
	Itens       []ItemParidade `json:"itens"`
}

// SpecIR representa o modelo intermediario forense completo (IR-3 v3.0 Apex).
type SpecIR struct {
	Schema            string                `json:"schema"`
	JobID             string                `json:"job_id"`
	GeradoEmUTC       string                `json:"gerado_em_utc"`
	Meta              SpecMeta              `json:"meta"`
	Arquitetura       SpecArquitetura       `json:"arquitetura"`
	GrafoModulos      []SpecArestaModulo    `json:"grafo_modulos,omitempty"`
	DesignSystem      SpecDesignSystem      `json:"design_system"`
	Dados             SpecDados             `json:"dados"`
	RotasAPI          []SpecRota            `json:"rotas_api"`
	RegrasNegocio     []SpecRegraNegocio    `json:"regras_negocio,omitempty"`
	ADRsRetroativos   []SpecADR             `json:"adrs_retroativos,omitempty"`
	Invariantes       []string              `json:"invariantes,omitempty"`
	Simbolos          []SpecSimbolo         `json:"simbolos"`
	Dependencias      []SpecDependencia     `json:"dependencias"`
	Seguranca         SpecSeguranca         `json:"seguranca"`
	Mobile            *SpecMobileManifest   `json:"mobile,omitempty"`
	FormatosEspeciais []string              `json:"formatos_especiais,omitempty"`
	Limitacoes        []string              `json:"limitacoes,omitempty"`
	Sizing            SpecSizing            `json:"sizing"`
	Dominios          map[string][]SpecFato `json:"dominios"`
	Integracoes       []SpecIntegracao      `json:"integracoes"`
	Infra             SpecInfra             `json:"infra"`
	RedeDinamica      *SpecRedeDinamica     `json:"rede_dinamica,omitempty"`
	Anticorpos        []SpecAnticorpo       `json:"anticorpos"`
}

type SpecArestaModulo struct {
	Origem  string `json:"origem"`
	Destino string `json:"destino"`
	Peso    int    `json:"peso"`
}

type SpecRegraNegocio struct {
	ID        string `json:"id"`
	Dominio   string `json:"dominio"`
	Tipo      string `json:"tipo"` // validacao | estado | permissao | calculo | fluxo
	Descricao string `json:"descricao"`
	OrigemRef string `json:"origem_ref"`
	Confianca string `json:"confianca"`
}

type SpecADR struct {
	ID        string `json:"id"`
	Titulo    string `json:"titulo"`
	Decisao   string `json:"decisao"`
	Evidencia string `json:"evidencia"`
	Impacto   string `json:"impacto"`
}

type SpecSizing struct {
	ComplexidadeScore int    `json:"complexidade_score"`
	Nivel             string `json:"nivel"`
	HorasMVP          int    `json:"horas_mvp"`
	HorasParidade     int    `json:"horas_paridade"`
	HorasEnterprise   int    `json:"horas_enterprise"`
	OndasRecomendadas int    `json:"ondas_recomendadas"`
}

type SpecMeta struct {
	Slug              string   `json:"slug"`
	ClasseAlvo        string   `json:"classe_alvo"`
	StackPrincipal    string   `json:"stack_principal"`
	Frameworks        []string `json:"frameworks"`
	TierEstimado      string   `json:"tier_estimado"`
	Linguagens        []string `json:"linguagens"`
	AderenciaStudioV8 string   `json:"aderencia_studio_v8"`
	ArquivosTotal     int      `json:"arquivos_total"`
	LinhasCodigoTotal int      `json:"linhas_codigo_total"`
	TotalEvidencias   int      `json:"total_evidencias"`
}

type SpecArquitetura struct {
	TopologiaDetectada string            `json:"topologia_detectada"`
	Pacotes            []string          `json:"pacotes"`
	ModulosDominio     []string          `json:"modulos_dominio"`
	Entrypoints        []string          `json:"entrypoints"`
	Binarios           []SpecBinarioInfo `json:"binarios,omitempty"`
}

type SpecBinarioInfo struct {
	Caminho         string          `json:"caminho"`
	Formato         string          `json:"formato"` // PE | ELF | Mach-O | ASAR | DEX
	Arquitetura     string          `json:"arquitetura"`
	MagicFile       string          `json:"magic_file,omitempty"`
	EntropiaShannon float64         `json:"entropia_shannon"`
	PossivelPacker  bool            `json:"possivel_packer"`
	Secoes          []string         `json:"secoes,omitempty"`
	Imports         []string         `json:"imports,omitempty"`
	FuncoesR2       []SpecFuncaoBin  `json:"funcoes_r2,omitempty"`
	Decompilacoes   []SpecDecompFunc `json:"decompilacoes,omitempty"`
	StringsCriticas []string         `json:"strings_criticas,omitempty"`
}

type SpecFuncaoBin struct {
	Nome     string `json:"nome"`
	Endereco string `json:"endereco"`
	Tamanho  int    `json:"tamanho"`
}

// SpecDecompFunc armazena pseudocodigo C decompilado por Ghidra Headless ou Radare2 pdc.
type SpecDecompFunc struct {
	Funcao       string `json:"funcao"`
	Endereco     string `json:"endereco"`
	Motor        string `json:"motor"`
	Pseudocodigo string `json:"pseudocodigo"`
}

// SpecReqDinamica representa uma requisicao XHR/Fetch/Document capturada via Chromium CDP.
type SpecReqDinamica struct {
	Metodo     string `json:"metodo"`
	URL        string `json:"url"`
	Tipo       string `json:"tipo"`
	Status     int    `json:"status,omitempty"`
	MimeType   string `json:"mime_type,omitempty"`
	AuthHeader string `json:"auth_header,omitempty"`
}

// SpecRedeDinamica agrupa trafego de rede, WebSockets, Storage e erros capturados em runtime.
type SpecRedeDinamica struct {
	URLAlvo      string            `json:"url_alvo"`
	Requisicoes  []SpecReqDinamica `json:"requisicoes,omitempty"`
	EndpointsAPI []string          `json:"endpoints_api,omitempty"`
	WebSockets   []string          `json:"websockets,omitempty"`
	StorageKeys  []string          `json:"storage_keys,omitempty"`
	ConsoleErros []string          `json:"console_erros,omitempty"`
}

type SpecDesignSystem struct {
	TokensCSS         map[string]string `json:"tokens_css"`
	Fontes            []string          `json:"fontes"`
	PaletaHex         []string          `json:"paleta_hex"`
	Breakpoints       []string          `json:"breakpoints"`
	Keyframes         []string          `json:"keyframes,omitempty"`
	TemTailwind       bool              `json:"tem_tailwind"`
	TemOverflowGuard  bool              `json:"tem_overflow_guard"`
	TemNowrapBadges   bool              `json:"tem_nowrap_badges"`
	AlertasWCAGMenor7 []SpecWCAGAchados `json:"alertas_wcag_menor_7"`
	TelasArquivos     []string          `json:"telas_arquivos"`
}

type SpecWCAGAchados struct {
	Arquivo  string  `json:"arquivo"`
	Cor      string  `json:"cor"`
	Fundo    string  `json:"fundo"`
	Razao    float64 `json:"razao"`
	Contexto string  `json:"contexto"`
}

type SpecDados struct {
	MotoresBanco []string        `json:"motores_banco"`
	Tabelas      []SpecTabela    `json:"tabelas"`
	RelacoesFK   []SpecRelacaoFK `json:"relacoes_fk,omitempty"`
	PoliciesRLS  []SpecPolicyRLS `json:"policies_rls,omitempty"`
	FuncoesSQL   []string        `json:"funcoes_sql,omitempty"`
	TriggersSQL  []string        `json:"triggers_sql,omitempty"`
	Indices      []string        `json:"indices"`
	StructsGo    []string        `json:"structs_go"`
}

type SpecTabela struct {
	Nome      string   `json:"nome"`
	Colunas   []string `json:"colunas"`
	OrigemRef string   `json:"origem_ref"`
}

type SpecRelacaoFK struct {
	TabelaOrigem  string `json:"tabela_origem"`
	ColunaOrigem  string `json:"coluna_origem"`
	TabelaDestino string `json:"tabela_destino"`
	ColunaDestino string `json:"coluna_destino"`
}

type SpecPolicyRLS struct {
	Nome      string `json:"nome"`
	Tabela    string `json:"tabela"`
	Acao      string `json:"acao"`
	OrigemRef string `json:"origem_ref"`
}

type SpecRota struct {
	Tipo      string `json:"tipo"` // http | page | rpc | baas | edge_function | graphql | grpc
	Metodo    string `json:"metodo"`
	Caminho   string `json:"caminho"`
	Handler   string `json:"handler"`
	OrigemRef string `json:"origem_ref"`
}

type SpecSimbolo struct {
	Tipo      string `json:"tipo"` // component | hook | function | class | interface | type | enum | struct
	Nome      string `json:"nome"`
	Dominio   string `json:"dominio"`
	OrigemRef string `json:"origem_ref"`
}

type SpecDependencia struct {
	Ecossistema string `json:"ecossistema"` // npm | go | python | rust | java | dart
	Nome        string `json:"nome"`
	Versao      string `json:"versao"`
	OrigemRef   string `json:"origem_ref"`
}

type SpecSeguranca struct {
	MecanismosAuth  []string       `json:"mecanismos_auth"`
	PapeisRBAC      []string       `json:"papeis_rbac,omitempty"`
	RiscosEstaticos []SpecRiscoSeg `json:"riscos_estaticos,omitempty"`
}

type SpecRiscoSeg struct {
	Categoria string `json:"categoria"`
	Detalhe   string `json:"detalhe"`
	OrigemRef string `json:"origem_ref"`
}

type SpecMobileManifest struct {
	Plataforma  string   `json:"plataforma"` // android | ios
	PacoteID    string   `json:"pacote_id"`
	Permissoes  []string `json:"permissoes,omitempty"`
	Componentes []string `json:"componentes,omitempty"`
	OrigemRef   string   `json:"origem_ref"`
}

type SpecFato struct {
	EvidenceID string `json:"evidence_id"`
	Tipo       string `json:"tipo"`
	Nome       string `json:"nome"`
	Detalhe    string `json:"detalhe,omitempty"`
	OrigemRef  string `json:"origem_ref"`
}

type SpecIntegracao struct {
	EvidenceID string `json:"evidence_id"`
	Nome       string `json:"nome"`
	VendorLock bool   `json:"vendor_lock"`
	OrigemRef  string `json:"origem_ref"`
}

type SpecInfra struct {
	TemDockerfile  bool     `json:"tem_dockerfile"`
	TemDockerStack bool     `json:"tem_docker_stack"`
	TemCompose     bool     `json:"tem_compose"`
	EnvVars        []string `json:"env_vars"`
	Portas         []string `json:"portas"`
}

type SpecAnticorpo struct {
	Codigo     string `json:"codigo"`
	Severidade string `json:"severidade"`
	Descricao  string `json:"descricao"`
	OrigemRef  string `json:"origem_ref,omitempty"`
}

// JobStatus define a maquina de estados explicita da extracao.
type JobStatus string

const (
	StatusQueued       JobStatus = "queued"
	StatusClassifying  JobStatus = "classifying"
	StatusInventorying JobStatus = "inventorying"
	StatusExtracting   JobStatus = "extracting"
	StatusCompiling    JobStatus = "compiling"
	StatusCompleted    JobStatus = "completed"
	StatusFailed       JobStatus = "failed"
)

// Job representa uma execucao persistida de engenharia reversa.
type Job struct {
	ID                string    `json:"id"`
	OwnerID           string    `json:"owner_id,omitempty"`
	OwnerEmail        string    `json:"owner_email,omitempty"`
	Slug              string    `json:"slug"`
	TipoOrigem        string    `json:"tipo_origem"`
	Referencia        string    `json:"referencia"`
	BaseLegal         string    `json:"base_legal"`
	QuebrarLock       bool      `json:"quebrar_vendor_lock"`
	Status            JobStatus `json:"status"`
	EtapaAtual        string    `json:"etapa_atual"`
	ProgressoPct      int       `json:"progresso_pct"`
	ArquivosTotal     int       `json:"arquivos_total"`
	EvidenciasTotal   int       `json:"evidencias_total"`
	RotasTotal        int       `json:"rotas_total"`
	TabelasTotal      int       `json:"tabelas_total"`
	SimbolosTotal     int       `json:"simbolos_total"`
	DependenciasTotal int       `json:"dependencias_total"`
	PoliciesRLSTotal  int       `json:"policies_rls_total"`
	RegrasTotal       int       `json:"regras_total"`
	ADRsTotal         int       `json:"adrs_total"`
	ComplexidadeScore int       `json:"complexidade_score"`
	AlertasWCAG       int       `json:"alertas_wcag"`
	Erro              string    `json:"erro,omitempty"`
	CriadoEmUTC       string    `json:"criado_em_utc"`
	AtualizadoEmUTC   string    `json:"atualizado_em_utc"`
	DuracaoMs         int64     `json:"duracao_ms"`
}

// JobEvent alimenta o stream SSE em tempo real na interface web.
type JobEvent struct {
	JobID     string    `json:"job_id"`
	Status    JobStatus `json:"status"`
	Etapa     string    `json:"etapa"`
	Mensagem  string    `json:"mensagem"`
	Progresso int       `json:"progresso"`
	Timestamp string    `json:"timestamp"`
}

func nowUTC() string {
	return time.Now().UTC().Format(time.RFC3339)
}
