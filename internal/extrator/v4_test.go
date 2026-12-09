package extrator

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"studio-reversa/internal/platform/config"
)

func TestCompararParidadeCleanRoom(t *testing.T) {
	alvo := SpecIR{
		Meta: SpecMeta{Slug: "app-alvo"},
		RotasAPI: []SpecRota{
			{Metodo: "GET", Caminho: "/api/v1/users"},
			{Metodo: "POST", Caminho: "/api/v1/orders"},
		},
		Dados: SpecDados{
			Tabelas:     []SpecTabela{{Nome: "users"}, {Nome: "orders"}},
			PoliciesRLS: []SpecPolicyRLS{{Tabela: "orders", Nome: "orders_owner_sel"}},
		},
		DesignSystem: SpecDesignSystem{PaletaHex: []string{"#0B534C", "#FFFFFF"}},
	}
	rebuilt := SpecIR{
		Meta: SpecMeta{Slug: "app-rebuilt"},
		RotasAPI: []SpecRota{
			{Metodo: "GET", Caminho: "/api/v1/users"},
		},
		Dados: SpecDados{
			Tabelas: []SpecTabela{{Nome: "users"}},
		},
		DesignSystem: SpecDesignSystem{PaletaHex: []string{"#0B534C"}},
	}

	rel := CompararParidade(alvo, rebuilt, "job-1", "job-2")
	if rel.ScoreGlobalPct <= 0 || rel.ScoreGlobalPct >= 100 {
		t.Fatalf("score inesperado: %d", rel.ScoreGlobalPct)
	}
	if len(rel.Dimensoes) < 6 {
		t.Fatalf("esperava 6 dimensoes de paridade, veio %d", len(rel.Dimensoes))
	}

	full := CompararParidade(alvo, alvo, "job-1", "job-1")
	if full.ScoreGlobalPct != 100 {
		t.Fatalf("auto-paridade deveria ser 100%%, veio %d%%", full.ScoreGlobalPct)
	}
}

func TestCarregarTraceRedeEAnalisarWorkspace(t *testing.T) {
	tmp := t.TempDir()
	_ = os.WriteFile(filepath.Join(tmp, "index.html"), []byte(`<html><body><h1>App</h1></body></html>`), 0o600)
	trace := SpecRedeDinamica{
		URLAlvo:      "https://exemplo.dev",
		EndpointsAPI: []string{"GET https://exemplo.dev/api/v1/profile"},
		Requisicoes: []SpecReqDinamica{
			{Metodo: "GET", URL: "https://exemplo.dev/api/v1/profile", Tipo: "XHR", Status: 200, AuthHeader: "Authorization=[REDACTED]"},
		},
		StorageKeys: []string{"local:session_token"},
	}
	if err := writeJSONPretty(filepath.Join(tmp, runtimeTraceFilename), trace); err != nil {
		t.Fatal(err)
	}
	_, ir, err := ExecutarAnaliseCompleta(PedidoReversa{JobID: "j-test", SlugAlvo: "exemplo", TipoOrigem: "url"}, Classificacao{TipoOrigem: "url", ClasseAlvo: "web_spa"}, tmp)
	if err != nil {
		t.Fatal(err)
	}
	if ir.RedeDinamica == nil || len(ir.RedeDinamica.Requisicoes) != 1 {
		t.Fatalf("esperava trace dinamico carregado no SpecIR")
	}
	achouRotaCDP := false
	for _, r := range ir.RotasAPI {
		if r.Tipo == "runtime_cdp_api" && r.Caminho == "/api/v1/profile" {
			achouRotaCDP = true
		}
	}
	if !achouRotaCDP {
		t.Fatalf("endpoint CDP nao foi promovido para ir.RotasAPI")
	}
}

func TestMCPJSONRPCInitializeEListTools(t *testing.T) {
	tmp := t.TempDir()
	repo, err := NewRepository(tmp)
	if err != nil {
		t.Fatal(err)
	}
	svc := NewService(config.Config{Mode: "local", DataDir: tmp}, repo, slog.Default())
	h := NewHandler(svc)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux, nil)

	callMCP := func(payload map[string]any) map[string]any {
		raw, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(raw))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("esperava 200 em /mcp, veio %d: %s", rec.Code, rec.Body.String())
		}
		var resp map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		return resp
	}

	initResp := callMCP(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize"})
	resInit := initResp["result"].(map[string]any)
	if resInit["protocolVersion"] != "2024-11-05" {
		t.Fatalf("protocolVersion inesperado: %v", resInit)
	}

	toolsResp := callMCP(map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/list"})
	tools := toolsResp["result"].(map[string]any)["tools"].([]any)
	if len(tools) != 5 {
		t.Fatalf("esperava 5 tools MCP, veio %d", len(tools))
	}

	listCall := callMCP(map[string]any{
		"jsonrpc": "2.0",
		"id":      3,
		"method":  "tools/call",
		"params":  map[string]any{"name": "reversa_list_jobs", "arguments": map[string]any{}},
	})
	if listCall["error"] != nil {
		t.Fatalf("erro inesperado em tools/call: %v", listCall["error"])
	}
}

func TestRenderEnterprisePDFHTML(t *testing.T) {
	ir := SpecIR{
		Schema:      "spec_ir.v3",
		JobID:       "rev-pdf-001",
		GeradoEmUTC: "2026-12-08T20:00:00Z",
		Meta: SpecMeta{
			Slug:              "projeto-enterprise",
			ClasseAlvo:        "web_spa",
			StackPrincipal:    "Go + React",
			AderenciaStudioV8: "98%",
			ArquivosTotal:     120,
			LinhasCodigoTotal: 4500,
			Linguagens:        []string{"Go", "TypeScript"},
			Frameworks:        []string{"net/http", "Vite"},
		},
		Arquitetura:     SpecArquitetura{TopologiaDetectada: "Modular Clean"},
		ADRsRetroativos: []SpecADR{{ID: "ADR-001", Titulo: "Persistencia SQLite", Decisao: "Usar SQLite WAL", Evidencia: "db.go:10"}},
		RegrasNegocio:   []SpecRegraNegocio{{ID: "RN-001", Dominio: "auth", Tipo: "permissao", Descricao: "Exigir sessao valida", OrigemRef: "auth.go:12"}},
		RotasAPI:        []SpecRota{{Tipo: "http", Metodo: "GET", Caminho: "/api/v1/health", OrigemRef: "handler.go:20"}},
		Dados:           SpecDados{MotoresBanco: []string{"SQLite"}, Tabelas: []SpecTabela{{Nome: "jobs", Colunas: []string{"id", "slug"}, OrigemRef: "schema.sql:1"}}},
		Sizing:          SpecSizing{ComplexidadeScore: 72, Nivel: "Alto", HorasMVP: 40, HorasParidade: 120, HorasEnterprise: 210, OndasRecomendadas: 4},
	}
	pm := MatrizParidade{
		Itens: []ItemParidade{{EvidenceID: "EV-001", FuncionalidadeOriginal: "Supabase Auth", Tipo: "auth", Status: "substituido", DestinoProprietario: "OIDC + JWT Go"}},
	}
	job := Job{ID: "rev-pdf-001", Slug: "projeto-enterprise", TipoOrigem: "github", Referencia: "https://github.com/org/proj", BaseLegal: "software_proprio"}

	out := renderEnterprisePDFHTML(ir, pm, job)
	checks := []string{
		"Dossie Enterprise",
		"Sumario Executivo",
		"Inventario dos Artefatos CORE",
		"Todas as Possibilidades de Uso",
		"SPEC_IR.v1.json",
		"PARITY_MATRIX.json",
		"ADR-001",
		"RN-001",
		"/api/v1/health",
		"Pagina \" counter(page)",
	}
	for _, needle := range checks {
		if !strings.Contains(out, needle) {
			t.Fatalf("HTML PDF Enterprise nao contem trecho obrigatorio %q", needle)
		}
	}
}
