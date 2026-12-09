package extrator

import (
	"archive/zip"
	"bytes"
	"context"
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

func TestGatesDeterministicos(t *testing.T) {
	ped := PedidoReversa{
		Schema:            SchemaPedido,
		JobID:             "rev-001",
		TipoOrigem:        "pasta",
		Referencia:        "/tmp/alvo",
		SlugAlvo:          "app-teste",
		BaseLegal:         "software_proprio",
		QuebrarVendorLock: true,
	}
	if err := ValidarPedido(ped); err != nil {
		t.Fatalf("ValidarPedido valido falhou: %v", err)
	}

	pedBadSlug := ped
	pedBadSlug.SlugAlvo = "App Invalido!"
	if err := ValidarPedido(pedBadSlug); err == nil {
		t.Fatal("esperava falha de slug invalido")
	}

	envParcial := EnvelopeEvidencia{
		Schema:        SchemaEnvelope,
		JobID:         "rev-001",
		ArquivosTotal: 2,
		ArquivosLidos: 1,
	}
	if err := ValidarEnvelopeEstrito(envParcial); err == nil {
		t.Fatal("Gate 2 deve vetar leitura parcial")
	}

	pmCasca := MatrizParidade{
		Schema: SchemaParidade,
		JobID:  "rev-001",
		Itens: []ItemParidade{
			{EvidenceID: "EV-1", FuncionalidadeOriginal: "GET /api/todos", Tipo: "rota", Status: "extraido", DestinoProprietario: "Not Implemented"},
		},
	}
	if err := ValidarMatrizParidadeEstrita(pmCasca, true); err == nil {
		t.Fatal("Gate 3 deve vetar termo casca no destino gerado")
	}

	pmLegadoComTodos := MatrizParidade{
		Schema: SchemaParidade,
		JobID:  "rev-001",
		Itens: []ItemParidade{
			{EvidenceID: "EV-2", FuncionalidadeOriginal: "GET /api/todos", Tipo: "rota", Status: "extraido", DestinoProprietario: "spec_blueprint/api"},
		},
	}
	if err := ValidarMatrizParidadeEstrita(pmLegadoComTodos, true); err != nil {
		t.Fatalf("Gate 3 nao deve vetar termo comum no alvo analisado: %v", err)
	}
}

func TestClassificacaoTodasOrigens(t *testing.T) {
	casos := []struct {
		tipo string
		ref  string
		want string
	}{
		{"github", "https://github.com/org/repo", "repositorio_git"},
		{"url", "https://nps.vpsconexao.org", "webapp_url"},
		{"apk", "app.apk", "mobile_android_apk"},
		{"ipa", "app.ipa", "mobile_ios_ipa"},
		{"electron", "app.asar", "desktop_electron"},
		{"tauri", "app-tauri", "desktop_tauri"},
		{"binario", "prog.exe", "binario_nativo"},
		{"zip", "fonte.zip", "pacote_zip"},
		{"pasta", "/projetos/app", "codigo_local"},
	}
	for _, tc := range casos {
		got := ClassificarAlvo(tc.tipo, tc.ref, nil, false)
		if got.ClasseAlvo != tc.want {
			t.Errorf("ClassificarAlvo(%s) = %q, esperado %q", tc.tipo, got.ClasseAlvo, tc.want)
		}
	}
}

func TestPipelineCompletoExtracaoDualEWCAG(t *testing.T) {
	tmpProjeto := t.TempDir()
	mustWrite := func(rel, content string) {
		t.Helper()
		full := filepath.Join(tmpProjeto, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	mustWrite("cmd/server/main.go", `package main
import "net/http"
func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/clientes", handleClientes)
}
func handleClientes(w http.ResponseWriter, r *http.Request) {}
`)
	mustWrite("internal/clientes/model.go", `package clientes
type Cliente struct {
	ID string
	Nome string
}
`)
	mustWrite("migrations/0001_init.sql", `CREATE TABLE clientes (
	id TEXT PRIMARY KEY,
	nome TEXT NOT NULL
);
CREATE INDEX idx_clientes_nome ON clientes(nome);
`)
	mustWrite("web/index.html", `<!doctype html><html><head><style>
:root { --brand: #034c8c; --weak: #9ca3af; }
body { overflow-x: hidden; color: var(--weak); }
</style></head><body><h1>Teste</h1></body></html>`)
	mustWrite("internal/integracao/wpp.go", `package integracao
const endpoint = "https://api.evolution-api.example.com/message/sendText"
`)
	mustWrite("src/pages/Painel.tsx", `import React from 'react'
import { formatarData } from '../lib/datas'
export function PainelDashboard() {
  if (!formatarData) { throw new Error('Data invalida') }
  const status = 'approved'
  if (status === 'approved') { console.log(status) }
  const { data } = supabase.from('clientes').select('*')
  return <button onClick={() => supabase.rpc('calcular_kpi')}>OK</button>
}
export function usePainelData() { return null }
`)
	mustWrite("package.json", `{"dependencies":{"react":"^18.3.0","@supabase/supabase-js":"^2.45.0"}}`)
	mustWrite("migrations/0002_rls.sql", `CREATE POLICY "gestor_select" ON clientes FOR SELECT USING (true);
CREATE TRIGGER trg_clientes_upd BEFORE UPDATE ON clientes FOR EACH ROW EXECUTE FUNCTION touch_upd();`)

	dataDir := t.TempDir()
	outDir := filepath.Join(t.TempDir(), "saida")
	repo, err := NewRepository(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	svc := NewService(config.Config{Mode: "local", DataDir: dataDir, MaxUploadBytes: 10 << 20}, repo, slog.Default())

	job, res, err := svc.ExecutarDireto(context.Background(), PedidoReversa{
		Schema:            SchemaPedido,
		TipoOrigem:        "pasta",
		Referencia:        tmpProjeto,
		SlugAlvo:          "alvo-demo",
		BaseLegal:         "software_proprio",
		QuebrarVendorLock: true,
	}, outDir)
	if err != nil {
		t.Fatalf("ExecutarDireto falhou: %v", err)
	}
	if job.Status != StatusCompleted {
		t.Fatalf("status inesperado: %s", job.Status)
	}
	if job.RotasTotal < 3 {
		t.Fatalf("esperava rotas Go+Supabase+RPC, obteve %d", job.RotasTotal)
	}
	if job.DependenciasTotal < 2 || job.PoliciesRLSTotal < 1 || job.SimbolosTotal < 2 || job.RegrasTotal < 1 || job.ADRsTotal < 2 {
		t.Fatalf("contadores cirurgicos v3 insuficientes: deps=%d rls=%d simb=%d rn=%d adr=%d", job.DependenciasTotal, job.PoliciesRLSTotal, job.SimbolosTotal, job.RegrasTotal, job.ADRsTotal)
	}
	if job.AlertasWCAG < 1 {
		t.Fatalf("esperava alerta WCAG para --weak #9ca3af, obteve %d", job.AlertasWCAG)
	}

	constBytes, err := os.ReadFile(res.ConstituicaoPath)
	constStr := string(constBytes)
	if err != nil || !strings.Contains(constStr, "/api/v1/clientes") || !strings.Contains(constStr, "erDiagram") {
		t.Fatalf("constituicao gerada incompleta (rota/erDiagram): %v", err)
	}

	zr, err := zip.OpenReader(res.ZipPath)
	if err != nil {
		t.Fatalf("abrir zip final: %v", err)
	}
	defer zr.Close()

	arquivosNoZip := make(map[string]bool)
	for _, f := range zr.File {
		arquivosNoZip[f.Name] = true
	}
	for _, obrigatorio := range []string{
		"AGENTS.md",
		"docs_interativa_alvo-demo.html",
		"FILE_INVENTORY.json",
		"EVIDENCE_ENVELOPE.json",
		"SPEC_IR.v1.json",
		"PARITY_MATRIX.json",
		"spec_constituicao_alvo-demo.md",
		"spec_blueprint_alvo-demo/00_INDEX_MASTER.md",
		"spec_blueprint_alvo-demo/02_DESIGN_SYSTEM_PIXEL.md",
		"spec_blueprint_alvo-demo/03_DADOS_RLS_E_ESTADOS.md",
		"spec_blueprint_alvo-demo/04_API_PAGINAS_E_EVENTOS.md",
		"spec_blueprint_alvo-demo/08_SBOM_DEPENDENCIAS.md",
		"spec_blueprint_alvo-demo/09_SEGURANCA_E_AUTH.md",
		"spec_blueprint_alvo-demo/10_CATALOGO_SIMBOLOS_E_TIPOS.md",
		"spec_blueprint_alvo-demo/11_FORENSE_BINARIA_E_MOBILE.md",
		"spec_blueprint_alvo-demo/12_REGRAS_NEGOCIO_E_ADRS.md",
		"spec_blueprint_alvo-demo/13_GRAFO_MODULOS_E_CONTRATOS.md",
		"spec_blueprint_alvo-demo/14_SIZING_E_LIMITACOES.md",
	} {
		if !arquivosNoZip[obrigatorio] {
			t.Errorf("arquivo obrigatorio ausente no bundle zip: %s", obrigatorio)
		}
	}
}

func TestHandlerPingCapabilitiesEDeleteJobs(t *testing.T) {
	dataDir := t.TempDir()
	repo, _ := NewRepository(dataDir)
	_ = repo.SaveJob(Job{ID: "job-ok", Slug: "ok", Status: StatusCompleted, CriadoEmUTC: "2026-12-08T10:00:00Z"})
	_ = repo.SaveJob(Job{ID: "job-fail-1", Slug: "f1", Status: StatusFailed, CriadoEmUTC: "2026-12-08T11:00:00Z"})
	_ = repo.SaveJob(Job{ID: "job-fail-2", Slug: "f2", Status: StatusFailed, CriadoEmUTC: "2026-12-08T12:00:00Z"})

	svc := NewService(config.Config{Mode: "vps", DataDir: dataDir}, repo, slog.Default())
	h := NewHandler(svc)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/capabilities", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status esperado 200, obteve %d", rec.Code)
	}
	var payload map[string]any
	if err := json.NewDecoder(bytes.NewReader(rec.Body.Bytes())).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if payload["mode"] != "vps" {
		t.Fatalf("esperava mode vps, obteve %v", payload["mode"])
	}

	// Limpa falhos em lote
	recPrune := httptest.NewRecorder()
	mux.ServeHTTP(recPrune, httptest.NewRequest(http.MethodPost, "/api/v1/jobs/prune-failed", nil))
	if recPrune.Code != http.StatusOK {
		t.Fatalf("prune-failed falhou: %d", recPrune.Code)
	}
	jobsAfterPrune, _ := repo.ListJobs()
	if len(jobsAfterPrune) != 1 || jobsAfterPrune[0].ID != "job-ok" {
		t.Fatalf("esperava restar apenas job-ok, obteve %+v", jobsAfterPrune)
	}

	// Exclui individualmente
	recDel := httptest.NewRecorder()
	mux.ServeHTTP(recDel, httptest.NewRequest(http.MethodDelete, "/api/v1/jobs/job-ok", nil))
	if recDel.Code != http.StatusOK {
		t.Fatalf("delete individual falhou: %d", recDel.Code)
	}
	jobsAfterDel, _ := repo.ListJobs()
	if len(jobsAfterDel) != 0 {
		t.Fatalf("esperava 0 jobs, obteve %d", len(jobsAfterDel))
	}
}
