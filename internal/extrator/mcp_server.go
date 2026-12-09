package extrator

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"studio-reversa/internal/platform/httpkit"
)

type mcpRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type mcpResponse struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id,omitempty"`
	Result  any       `json:"result,omitempty"`
	Error   *mcpError `json:"error,omitempty"`
}

type mcpError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// handleMCPManifest expoe a configuracao pronta para clientes Antigravity, Claude Code e Cursor.
func (h *Handler) handleMCPManifest(w http.ResponseWriter, r *http.Request) {
	scheme := "https"
	if strings.HasPrefix(r.Host, "127.0.0.1") || strings.HasPrefix(r.Host, "localhost") {
		scheme = "http"
	}
	endpoint := fmt.Sprintf("%s://%s/mcp", scheme, r.Host)
	httpkit.WriteJSON(w, http.StatusOK, map[string]any{
		"name":             "studio-reversa",
		"version":          VersaoContrato,
		"protocol_version": "2024-11-05",
		"transport":        "http-jsonrpc",
		"endpoint":         endpoint,
		"mcpServers": map[string]any{
			"studio-reversa": map[string]any{
				"url":       endpoint,
				"transport": "http",
			},
		},
	})
}

// handleMCP implementa o servidor Model Context Protocol (JSON-RPC 2.0) nativo em /mcp.
func (h *Handler) handleMCP(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req mcpRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpkit.WriteJSON(w, http.StatusBadRequest, mcpResponse{
			JSONRPC: "2.0",
			Error:   &mcpError{Code: -32700, Message: "JSON-RPC parse error"},
		})
		return
	}
	if req.Method == "notifications/initialized" || strings.HasPrefix(req.Method, "notifications/") {
		w.WriteHeader(http.StatusOK)
		return
	}

	writeResult := func(res any) {
		httpkit.WriteJSON(w, http.StatusOK, mcpResponse{JSONRPC: "2.0", ID: req.ID, Result: res})
	}
	writeErr := func(code int, msg string) {
		httpkit.WriteJSON(w, http.StatusOK, mcpResponse{JSONRPC: "2.0", ID: req.ID, Error: &mcpError{Code: code, Message: msg}})
	}

	switch req.Method {
	case "initialize":
		writeResult(map[string]any{
			"protocolVersion": "2024-11-05",
			"capabilities": map[string]any{
				"tools":     map[string]any{},
				"resources": map[string]any{},
			},
			"serverInfo": map[string]any{
				"name":    "studio-reversa",
				"version": VersaoContrato,
			},
		})
	case "ping":
		writeResult(map[string]any{})
	case "tools/list":
		writeResult(map[string]any{"tools": listarFerramentasMCP()})
	case "tools/call":
		var call struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &call); err != nil {
			writeErr(-32602, "parametros invalidos em tools/call")
			return
		}
		outText, err := h.executarFerramentaMCP(r.Context(), call.Name, call.Arguments)
		if err != nil {
			writeResult(map[string]any{
				"content": []map[string]string{{"type": "text", "text": "Erro: " + err.Error()}},
				"isError": true,
			})
			return
		}
		writeResult(map[string]any{
			"content": []map[string]string{{"type": "text", "text": outText}},
		})
	case "resources/list":
		jobs, _ := h.svc.ListJobsForActor(actorFromCtx(r.Context()))
		var resList []map[string]string
		for _, j := range jobs {
			if j.Status != StatusCompleted {
				continue
			}
			resList = append(resList,
				map[string]string{
					"uri":      "reversa://jobs/" + j.ID + "/constituicao",
					"name":     j.Slug + " (Constituicao MD)",
					"mimeType": "text/markdown",
				},
				map[string]string{
					"uri":      "reversa://jobs/" + j.ID + "/spec-ir",
					"name":     j.Slug + " (SPEC_IR JSON)",
					"mimeType": "application/json",
				},
			)
		}
		writeResult(map[string]any{"resources": resList})
	case "resources/read":
		var p struct {
			URI string `json:"uri"`
		}
		_ = json.Unmarshal(req.Params, &p)
		txt, mime, err := h.lerRecursoMCP(r.Context(), p.URI)
		if err != nil {
			writeErr(-32602, err.Error())
			return
		}
		writeResult(map[string]any{
			"contents": []map[string]string{{"uri": p.URI, "mimeType": mime, "text": txt}},
		})
	default:
		writeErr(-32601, "metodo MCP nao encontrado: "+req.Method)
	}
}

func listarFerramentasMCP() []map[string]any {
	return []map[string]any{
		{
			"name":        "reversa_list_jobs",
			"description": "Lista todas as especificacoes extraidas no Studio Reversa com IDs, slugs, rotas, tabelas e scores.",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
		},
		{
			"name":        "reversa_extract",
			"description": "Inicia uma extracao reversa real (github ou url com captura CDP) e opcionalmente aguarda conclusao.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"tipo_origem": map[string]any{"type": "string", "enum": []string{"github", "url"}},
					"referencia":  map[string]any{"type": "string"},
					"slug_alvo":   map[string]any{"type": "string"},
					"wait":        map[string]any{"type": "boolean"},
				},
				"required": []string{"tipo_origem", "referencia", "slug_alvo"},
			},
		},
		{
			"name":        "reversa_get_spec",
			"description": "Retorna um documento ou capitulo extraido de um job (constituicao, index, regras, grafo, rotas, dados, simbolos, forense, rede).",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"job_id": map[string]any{"type": "string"},
					"secao":  map[string]any{"type": "string", "enum": []string{"constituicao", "index", "regras", "grafo", "rotas", "dados", "simbolos", "forense", "rede"}},
				},
				"required": []string{"job_id"},
			},
		},
		{
			"name":        "reversa_query_symbols",
			"description": "Pesquisa simbolos, rotas, regras de negocio RN-* e tabelas SQL por palavra-chave dentro do SpecIR de um job.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"job_id": map[string]any{"type": "string"},
					"query":  map[string]any{"type": "string"},
				},
				"required": []string{"job_id", "query"},
			},
		},
		{
			"name":        "reversa_verify_parity",
			"description": "Executa verificacao Study -> Build -> Check comparando o SpecIR alvo original contra um SpecIR reconstruido.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"target_job_id":  map[string]any{"type": "string"},
					"rebuilt_job_id": map[string]any{"type": "string"},
				},
				"required": []string{"target_job_id", "rebuilt_job_id"},
			},
		},
	}
}

func (h *Handler) executarFerramentaMCP(ctx context.Context, name string, args map[string]any) (string, error) {
	strArg := func(k string) string {
		if v, ok := args[k]; ok && v != nil {
			return strings.TrimSpace(fmt.Sprint(v))
		}
		return ""
	}
	actor := actorFromCtx(ctx)
	switch name {
	case "reversa_list_jobs":
		jobs, err := h.svc.ListJobsForActor(actor)
		if err != nil {
			return "", err
		}
		b, _ := json.MarshalIndent(jobs, "", "  ")
		return string(b), nil

	case "reversa_extract":
		req := PedidoReversa{
			Schema:            SchemaPedido,
			JobID:             newJobID(),
			TipoOrigem:        strArg("tipo_origem"),
			Referencia:        strArg("referencia"),
			SlugAlvo:          strArg("slug_alvo"),
			BaseLegal:         "software_proprio",
			QuebrarVendorLock: true,
		}
		job, err := h.svc.StartJob(ctx, req, "")
		if err != nil {
			return "", err
		}
		if wait, ok := args["wait"].(bool); ok && wait {
			deadline := time.Now().Add(90 * time.Second)
			for time.Now().Before(deadline) {
				cur, gErr := h.svc.GetJobForActor(actor, job.ID)
				if gErr == nil && (cur.Status == StatusCompleted || cur.Status == StatusFailed) {
					job = cur
					break
				}
				select {
				case <-ctx.Done():
					return "", ctx.Err()
				case <-time.After(750 * time.Millisecond):
				}
			}
		}
		b, _ := json.MarshalIndent(job, "", "  ")
		return string(b), nil

	case "reversa_get_spec":
		jobID := strArg("job_id")
		sec := strings.ToLower(strArg("secao"))
		if sec == "" {
			sec = "constituicao"
		}
		_, res, err := h.svc.ArtifactPathsForActor(actor, jobID)
		if err != nil {
			return "", err
		}
		pathMap := map[string]string{
			"constituicao": res.ConstituicaoPath,
			"index":        res.IndexMasterPath,
			"regras":       res.RegrasADRsPath,
			"grafo":        res.GrafoPath,
			"rotas":        res.APIPath,
			"dados":        res.DadosPath,
			"simbolos":     res.SimbolosPath,
			"forense":      res.ForensePath,
			"rede":         res.RedePath,
		}
		target := pathMap[sec]
		if target == "" {
			return "", fmt.Errorf("secao desconhecida: %s", sec)
		}
		raw, err := os.ReadFile(target)
		if err != nil {
			return "", err
		}
		return string(raw), nil

	case "reversa_query_symbols":
		jobID := strArg("job_id")
		q := strings.ToLower(strArg("query"))
		ir, err := h.svc.LoadSpecIRForActor(actor, jobID)
		if err != nil {
			return "", err
		}
		var matches struct {
			Rotas   []SpecRota         `json:"rotas,omitempty"`
			Tabelas []string           `json:"tabelas,omitempty"`
			Regras  []SpecRegraNegocio `json:"regras,omitempty"`
			Simbolos []SpecSimbolo     `json:"simbolos,omitempty"`
		}
		for _, r := range ir.RotasAPI {
			if q == "" || strings.Contains(strings.ToLower(r.Caminho+" "+r.Tipo), q) {
				matches.Rotas = append(matches.Rotas, r)
				if len(matches.Rotas) >= 30 {
					break
				}
			}
		}
		for _, t := range ir.Dados.Tabelas {
			if q == "" || strings.Contains(strings.ToLower(t.Nome), q) {
				matches.Tabelas = append(matches.Tabelas, t.Nome)
			}
		}
		for _, rn := range ir.RegrasNegocio {
			if q == "" || strings.Contains(strings.ToLower(rn.Dominio+" "+rn.Descricao), q) {
				matches.Regras = append(matches.Regras, rn)
				if len(matches.Regras) >= 30 {
					break
				}
			}
		}
		for _, s := range ir.Simbolos {
			if q == "" || strings.Contains(strings.ToLower(s.Nome+" "+s.Dominio), q) {
				matches.Simbolos = append(matches.Simbolos, s)
				if len(matches.Simbolos) >= 40 {
					break
				}
			}
		}
		b, _ := json.MarshalIndent(matches, "", "  ")
		return string(b), nil

	case "reversa_verify_parity":
		rel, err := h.svc.CheckParityForActor(actor, strArg("target_job_id"), strArg("rebuilt_job_id"))
		if err != nil {
			return "", err
		}
		b, _ := json.MarshalIndent(rel, "", "  ")
		return string(b), nil
	default:
		return "", fmt.Errorf("ferramenta MCP desconhecida: %s", name)
	}
}

func (h *Handler) lerRecursoMCP(ctx context.Context, uri string) (string, string, error) {
	if !strings.HasPrefix(uri, "reversa://jobs/") {
		return "", "", fmt.Errorf("URI invalida: %s", uri)
	}
	rest := strings.TrimPrefix(uri, "reversa://jobs/")
	parts := strings.SplitN(rest, "/", 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("URI incompleta")
	}
	jobID, kind := parts[0], parts[1]
	_, res, err := h.svc.ArtifactPathsForActor(actorFromCtx(ctx), jobID)
	if err != nil {
		return "", "", err
	}
	switch kind {
	case "constituicao":
		raw, err := os.ReadFile(res.ConstituicaoPath)
		return string(raw), "text/markdown", err
	case "spec-ir":
		dir, err := h.svc.repo.JobOutputDir(jobID)
		if err != nil {
			return "", "", err
		}
		raw, err := os.ReadFile(filepath.Join(dir, "SPEC_IR.v1.json"))
		return string(raw), "application/json", err
	default:
		return "", "", fmt.Errorf("recurso desconhecido: %s", kind)
	}
}
