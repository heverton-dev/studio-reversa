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

	"studio-reversa/internal/platform/auth"
	"studio-reversa/internal/platform/errs"
	"studio-reversa/internal/platform/httpkit"
)

// Handler expoe as rotas HTTP v1 da fatia de engenharia reversa.
type Handler struct {
	svc *Service
}

// NewHandler instancia o handler HTTP de extrator.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes registra os endpoints no ServeMux padrao Go 1.22+ com autenticacao opcional/obrigatoria.
func (h *Handler) RegisterRoutes(mux *http.ServeMux, authMW *auth.Middleware) {
	protect := func(fn http.HandlerFunc) http.HandlerFunc {
		if authMW != nil {
			return authMW.RequireAuth(fn)
		}
		return fn
	}

	mux.HandleFunc("GET /api/v1/ping", h.handlePing)
	mux.HandleFunc("GET /api/v1/capabilities", protect(h.handleCapabilities))
	mux.HandleFunc("GET /api/v1/jobs", protect(h.handleListJobs))
	mux.HandleFunc("POST /api/v1/jobs", protect(h.handleCreateJob))
	mux.HandleFunc("POST /api/v1/jobs/prune-failed", protect(h.handlePruneFailedJobs))
	mux.HandleFunc("GET /api/v1/jobs/{id}", protect(h.handleGetJob))
	mux.HandleFunc("DELETE /api/v1/jobs/{id}", protect(h.handleDeleteJob))
	mux.HandleFunc("GET /api/v1/jobs/{id}/events", protect(h.handleJobEvents))
	mux.HandleFunc("GET /api/v1/jobs/{id}/preview/index", protect(h.handlePreviewIndex))
	mux.HandleFunc("GET /api/v1/jobs/{id}/docs", protect(h.handleDocsMiniSite))
	mux.HandleFunc("GET /api/v1/jobs/{id}/download/constituicao", protect(h.handleDownloadConstituicao))
	mux.HandleFunc("GET /api/v1/jobs/{id}/download/bundle", protect(h.handleDownloadBundle))
	mux.HandleFunc("GET /api/v1/jobs/{id}/download/pdf", protect(h.handleDownloadPDF))
	mux.HandleFunc("POST /api/v1/jobs/{id}/check-parity", protect(h.handleCheckParity))
	mux.HandleFunc("GET /api/v1/mcp/manifest", protect(h.handleMCPManifest))
	mux.HandleFunc("POST /mcp", protect(h.handleMCP))
}

func actorFromCtx(ctx context.Context) auth.Actor {
	if a, ok := auth.ActorFromContext(ctx); ok && a.UserID != "" {
		return a
	}
	return localActorFallback()
}

func (h *Handler) handleCheckParity(w http.ResponseWriter, r *http.Request) {
	alvoID := r.PathValue("id")
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var body struct {
		RebuiltJobID string `json:"rebuilt_job_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.RebuiltJobID) == "" {
		httpkit.WriteError(w, r, fmt.Errorf("rebuilt_job_id obrigatorio: %w", errs.ErrValidation))
		return
	}
	rel, err := h.svc.CheckParityForActor(actorFromCtx(r.Context()), alvoID, strings.TrimSpace(body.RebuiltJobID))
	if err != nil {
		httpkit.WriteError(w, r, err)
		return
	}
	httpkit.WriteJSON(w, http.StatusOK, rel)
}

func (h *Handler) handlePing(w http.ResponseWriter, _ *http.Request) {
	httpkit.WriteJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"app":    "studio-reversa",
	})
}

func (h *Handler) handleCapabilities(w http.ResponseWriter, _ *http.Request) {
	httpkit.WriteJSON(w, http.StatusOK, h.svc.Capabilities())
}

func (h *Handler) handleListJobs(w http.ResponseWriter, r *http.Request) {
	jobs, err := h.svc.ListJobsForActor(actorFromCtx(r.Context()))
	if err != nil {
		httpkit.WriteError(w, r, err)
		return
	}
	httpkit.WriteJSON(w, http.StatusOK, map[string]any{"items": jobs})
}

func (h *Handler) handleCreateJob(w http.ResponseWriter, r *http.Request) {
	ct := strings.ToLower(r.Header.Get("Content-Type"))
	var req PedidoReversa
	req.JobID = newJobID()
	req.Schema = SchemaPedido

	var uploadPath string
	if strings.HasPrefix(ct, "multipart/form-data") {
		if err := r.ParseMultipartForm(32 << 20); err != nil {
			httpkit.WriteError(w, r, fmt.Errorf("multipart invalido: %w", errs.ErrValidation))
			return
		}
		req.TipoOrigem = strings.TrimSpace(r.FormValue("tipo_origem"))
		req.SlugAlvo = strings.TrimSpace(r.FormValue("slug_alvo"))
		req.BaseLegal = strings.TrimSpace(r.FormValue("base_legal"))
		req.QuebrarVendorLock = r.FormValue("quebrar_vendor_lock") == "true" || r.FormValue("quebrar_vendor_lock") == "on"
		req.PermitirRuntime = r.FormValue("permitir_runtime") == "true"

		f, fh, err := r.FormFile("arquivo")
		if err != nil {
			httpkit.WriteError(w, r, fmt.Errorf("arquivo obrigatorio no upload: %w", errs.ErrValidation))
			return
		}
		defer f.Close()
		req.Referencia = fh.Filename
		saved, err := h.svc.repo.SaveUpload(req.JobID, fh.Filename, f, h.svc.cfg.MaxUploadBytes)
		if err != nil {
			httpkit.WriteError(w, r, err)
			return
		}
		uploadPath = saved
	} else {
		r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
		var body struct {
			TipoOrigem        string `json:"tipo_origem"`
			Referencia        string `json:"referencia"`
			SlugAlvo          string `json:"slug_alvo"`
			BaseLegal         string `json:"base_legal"`
			QuebrarVendorLock bool   `json:"quebrar_vendor_lock"`
			PermitirRuntime   bool   `json:"permitir_runtime"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			httpkit.WriteError(w, r, fmt.Errorf("json invalido: %w", errs.ErrValidation))
			return
		}
		req.TipoOrigem = strings.TrimSpace(body.TipoOrigem)
		req.Referencia = strings.TrimSpace(body.Referencia)
		req.SlugAlvo = strings.TrimSpace(body.SlugAlvo)
		req.BaseLegal = strings.TrimSpace(body.BaseLegal)
		req.QuebrarVendorLock = body.QuebrarVendorLock
		req.PermitirRuntime = body.PermitirRuntime
	}

	job, err := h.svc.StartJob(r.Context(), req, uploadPath)
	if err != nil {
		if uploadPath != "" {
			_ = os.Remove(uploadPath)
		}
		httpkit.WriteError(w, r, err)
		return
	}
	httpkit.WriteJSON(w, http.StatusAccepted, job)
}

func (h *Handler) handleGetJob(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	j, err := h.svc.GetJobForActor(actorFromCtx(r.Context()), id)
	if err != nil {
		httpkit.WriteError(w, r, err)
		return
	}
	httpkit.WriteJSON(w, http.StatusOK, j)
}

func (h *Handler) handleDeleteJob(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.svc.DeleteJobForActor(actorFromCtx(r.Context()), id); err != nil {
		httpkit.WriteError(w, r, err)
		return
	}
	httpkit.WriteJSON(w, http.StatusOK, map[string]string{"deleted": id})
}

func (h *Handler) handlePruneFailedJobs(w http.ResponseWriter, r *http.Request) {
	n, err := h.svc.DeleteFailedJobsForActor(actorFromCtx(r.Context()))
	if err != nil {
		httpkit.WriteError(w, r, err)
		return
	}
	httpkit.WriteJSON(w, http.StatusOK, map[string]int{"deleted_count": n})
}

func (h *Handler) handleJobEvents(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := h.svc.GetJobForActor(actorFromCtx(r.Context()), id); err != nil {
		httpkit.WriteError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming nao suportado", http.StatusInternalServerError)
		return
	}

	rc := http.NewResponseController(w)
	_ = rc.SetWriteDeadline(time.Time{})

	snap, ch, cancel := h.svc.Subscribe(id)
	defer cancel()

	sendEvent := func(ev JobEvent) {
		b, _ := json.Marshal(ev)
		_, _ = fmt.Fprintf(w, "data: %s\n\n", b)
		flusher.Flush()
	}

	for _, ev := range snap {
		sendEvent(ev)
		if ev.Status == StatusCompleted || ev.Status == StatusFailed {
			return
		}
	}

	for {
		select {
		case <-r.Context().Done():
			return
		case ev, open := <-ch:
			if !open {
				return
			}
			sendEvent(ev)
			if ev.Status == StatusCompleted || ev.Status == StatusFailed {
				return
			}
		}
	}
}

func (h *Handler) handlePreviewIndex(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	_, res, err := h.svc.ArtifactPathsForActor(actorFromCtx(r.Context()), id)
	if err != nil {
		httpkit.WriteError(w, r, err)
		return
	}
	readOpt := func(p string) string {
		if p == "" {
			return ""
		}
		b, _ := os.ReadFile(p)
		return string(b)
	}
	httpkit.WriteJSON(w, http.StatusOK, map[string]string{
		"index_master": readOpt(res.IndexMasterPath),
		"constituicao": readOpt(res.ConstituicaoPath),
		"regras_adrs":  readOpt(res.RegrasADRsPath),
		"grafo_sizing": readOpt(res.GrafoPath) + "\n\n---\n\n" + readOpt(res.SizingPath),
		"api_paginas":  readOpt(res.APIPath),
		"dados_rls":    readOpt(res.DadosPath),
		"simbolos":     readOpt(res.SimbolosPath),
		"forense":      readOpt(res.ForensePath),
		"rede":         readOpt(res.RedePath),
	})
}

func (h *Handler) handleDocsMiniSite(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	actor := actorFromCtx(r.Context())
	j, res, err := h.svc.ArtifactPathsForActor(actor, id)
	if err != nil {
		httpkit.WriteError(w, r, err)
		return
	}
	if j.Status != StatusCompleted {
		httpkit.WriteError(w, r, fmt.Errorf("extracao ainda nao concluida: %w", errs.ErrPreconditionFailed))
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if htmlLive, errLive := h.svc.RenderMiniSiteLiveForActor(actor, id); errLive == nil && htmlLive != "" {
		_, _ = w.Write([]byte(htmlLive))
		return
	}
	http.ServeFile(w, r, res.MiniSitePath)
}

func (h *Handler) handleDownloadConstituicao(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	j, res, err := h.svc.ArtifactPathsForActor(actorFromCtx(r.Context()), id)
	if err != nil {
		httpkit.WriteError(w, r, err)
		return
	}
	if j.Status != StatusCompleted {
		httpkit.WriteError(w, r, fmt.Errorf("extracao ainda nao concluida: %w", errs.ErrPreconditionFailed))
		return
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filepath.Base(res.ConstituicaoPath)))
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	http.ServeFile(w, r, res.ConstituicaoPath)
}

func (h *Handler) handleDownloadBundle(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	j, res, err := h.svc.ArtifactPathsForActor(actorFromCtx(r.Context()), id)
	if err != nil {
		httpkit.WriteError(w, r, err)
		return
	}
	if j.Status != StatusCompleted {
		httpkit.WriteError(w, r, fmt.Errorf("extracao ainda nao concluida: %w", errs.ErrPreconditionFailed))
		return
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filepath.Base(res.ZipPath)))
	w.Header().Set("Content-Type", "application/zip")
	http.ServeFile(w, r, res.ZipPath)
}

func (h *Handler) handleDownloadPDF(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	filename, pdfBytes, err := h.svc.GenerateEnterprisePDFForActor(r.Context(), actorFromCtx(r.Context()), id)
	if err != nil {
		httpkit.WriteError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(pdfBytes)
}
