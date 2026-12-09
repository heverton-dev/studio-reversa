package extrator

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"studio-reversa/internal/platform/auth"
	"studio-reversa/internal/platform/capabilities"
	"studio-reversa/internal/platform/config"
	"studio-reversa/internal/platform/errs"
)

// Service orquestra extracoes assincronas (HTTP/SSE) e sincronas (CLI).
type Service struct {
	cfg    config.Config
	repo   *Repository
	logger *slog.Logger

	muSubs map[string][]chan JobEvent
	subMu  sync.Mutex
	histMu sync.RWMutex
	hist   map[string][]JobEvent
	wg     sync.WaitGroup
}

// NewService instancia o orquestrador de engenharia reversa.
func NewService(cfg config.Config, repo *Repository, logger *slog.Logger) *Service {
	return &Service{
		cfg:    cfg,
		repo:   repo,
		logger: logger,
		muSubs: make(map[string][]chan JobEvent),
		hist:   make(map[string][]JobEvent),
	}
}

// Capabilities retorna o inventario de motores ativos no ambiente atual.
func (s *Service) Capabilities() capabilities.Report {
	return capabilities.Detect(s.cfg.Mode, s.cfg.CraftCLIPath)
}

// StartJob valida o pedido (Gate 1) e dispara a extracao em background com SSE ao vivo.
func (s *Service) StartJob(ctx context.Context, p PedidoReversa, uploadPath string) (Job, error) {
	if p.Schema == "" {
		p.Schema = SchemaPedido
	}
	if p.JobID == "" {
		p.JobID = newJobID()
	}
	if p.BaseLegal == "" {
		p.BaseLegal = "software_proprio"
	}
	if err := ValidarPedido(p); err != nil {
		return Job{}, err
	}

	ownerID := "local"
	ownerEmail := "local@desktop"
	if actor, ok := auth.ActorFromContext(ctx); ok && actor.UserID != "" {
		ownerID = actor.UserID
		if actor.Email != "" {
			ownerEmail = actor.Email
		} else if actor.Username != "" {
			ownerEmail = actor.Username
		}
	}

	now := nowUTC()
	job := Job{
		ID:              p.JobID,
		OwnerID:         ownerID,
		OwnerEmail:      ownerEmail,
		Slug:            p.SlugAlvo,
		TipoOrigem:      p.TipoOrigem,
		Referencia:      p.Referencia,
		BaseLegal:       p.BaseLegal,
		QuebrarLock:     p.QuebrarVendorLock,
		Status:          StatusQueued,
		EtapaAtual:      "Enfileirado para classificacao (Gate 1 OK)",
		ProgressoPct:    5,
		CriadoEmUTC:     now,
		AtualizadoEmUTC: now,
	}
	if err := s.repo.SaveJob(job); err != nil {
		return Job{}, err
	}
	s.publish(job.ID, StatusQueued, "Gate 1", "Pedido validado e enfileirado", 5)

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		runCtx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		if uploadPath != "" {
			defer func() { _ = os.Remove(uploadPath) }()
		}
		outDir, err := s.repo.JobOutputDir(job.ID)
		if err != nil {
			s.failJob(job, "diretorio de saida", err)
			return
		}
		_ = s.executarPipeline(runCtx, job, p, uploadPath, outDir)
	}()

	return job, nil
}

// ExecutarDireto executa todo o pipeline sincronamente para o modo CLI (--extract).
func (s *Service) ExecutarDireto(ctx context.Context, p PedidoReversa, outDir string) (Job, BundleResult, error) {
	if p.Schema == "" {
		p.Schema = SchemaPedido
	}
	if p.JobID == "" {
		p.JobID = newJobID()
	}
	if p.BaseLegal == "" {
		p.BaseLegal = "software_proprio"
	}
	if err := ValidarPedido(p); err != nil {
		return Job{}, BundleResult{}, err
	}
	ownerID := "local"
	ownerEmail := "local@desktop"
	if actor, ok := auth.ActorFromContext(ctx); ok && actor.UserID != "" {
		ownerID = actor.UserID
		if actor.Email != "" {
			ownerEmail = actor.Email
		} else if actor.Username != "" {
			ownerEmail = actor.Username
		}
	}

	now := nowUTC()
	job := Job{
		ID:              p.JobID,
		OwnerID:         ownerID,
		OwnerEmail:      ownerEmail,
		Slug:            p.SlugAlvo,
		TipoOrigem:      p.TipoOrigem,
		Referencia:      p.Referencia,
		BaseLegal:       p.BaseLegal,
		QuebrarLock:     p.QuebrarVendorLock,
		Status:          StatusQueued,
		EtapaAtual:      "Iniciando modo CLI direto",
		ProgressoPct:    5,
		CriadoEmUTC:     now,
		AtualizadoEmUTC: now,
	}
	res := s.executarPipeline(ctx, job, p, "", outDir)
	finalJob, _ := s.repo.GetJob(job.ID)
	if finalJob.Status == StatusFailed {
		return finalJob, BundleResult{}, fmt.Errorf("%s", finalJob.Erro)
	}
	return finalJob, res, nil
}

func (s *Service) executarPipeline(ctx context.Context, job Job, p PedidoReversa, uploadPath, outDir string) BundleResult {
	inicio := time.Now()

	// Etapa 1: Classificacao e ingestao
	job.Status = StatusClassifying
	job.EtapaAtual = "[Fase 1/5 Scout] Classificando alvo e preparando fonte"
	job.ProgressoPct = 20
	job.AtualizadoEmUTC = nowUTC()
	_ = s.repo.SaveJob(job)
	s.publish(job.ID, StatusClassifying, "Scout (1/5)", "Preparando fonte "+p.TipoOrigem, 20)

	prep, err := prepararFonte(ctx, s.cfg.Mode, s.cfg.CraftCLIPath, p, uploadPath)
	if err != nil {
		s.failJob(job, "ingestao", err)
		return BundleResult{}
	}
	defer prep.CleanupFunc()

	clas := ClassificarAlvo(p.TipoOrigem, p.Referencia, prep.Amostra, p.PermitirRuntime)
	if len(prep.CraftJSON) > 0 {
		_ = os.WriteFile(filepath.Join(outDir, "CRAFT_TRIAGE.json"), prep.CraftJSON, 0o600)
	}

	// Etapa 2: Inventario SHA-256 + Extracao AST/CSS/WCAG/SQL/Binario
	job.Status = StatusInventorying
	job.EtapaAtual = fmt.Sprintf("[Fase 2/5 Archaeologist] Analisando %s", clas.ClasseAlvo)
	job.ProgressoPct = 45
	job.AtualizadoEmUTC = nowUTC()
	_ = s.repo.SaveJob(job)
	s.publish(job.ID, StatusInventorying, "Archaeologist (2/5)", "Escavando SHA-256, AST, SQL/RLS, SBOM, WCAG e RN/ADRs", 45)

	env, ir, err := ExecutarAnaliseCompleta(p, clas, prep.WorkDir)
	if err != nil {
		s.failJob(job, "analise", err)
		return BundleResult{}
	}

	// Etapa 3: Gate 2 (Leitura integral 100%)
	job.Status = StatusExtracting
	job.EtapaAtual = "[Fase 3/5 Detective] Validando Gate 2 e evidencias"
	job.ProgressoPct = 65
	job.AtualizadoEmUTC = nowUTC()
	_ = s.repo.SaveJob(job)
	if err := ValidarEnvelopeEstrito(env); err != nil {
		s.failJob(job, "Gate 2", err)
		return BundleResult{}
	}
	s.publish(job.ID, StatusExtracting, "Detective (3/5)", fmt.Sprintf("Gate 2 OK: %d/%d arquivos, %d evidencias, %d RN", env.ArquivosLidos, env.ArquivosTotal, len(env.Funcionalidades), len(ir.RegrasNegocio)), 65)

	// Etapa 4: Matriz de Paridade + Gate 3 + Compilacao Dual + Mini-Site + AGENTS.md
	job.Status = StatusCompiling
	job.EtapaAtual = "[Fase 4/5 Writer] Compilando Spec Suite, Mini-Site e AGENTS.md"
	job.ProgressoPct = 85
	job.AtualizadoEmUTC = nowUTC()
	_ = s.repo.SaveJob(job)
	s.publish(job.ID, StatusCompiling, "Writer (4/5)", "Compilando Spec Suite, Mini-Site e AGENTS.md", 85)

	pm := ConstruirMatrizParidade(env, p.QuebrarVendorLock)
	if err := ValidarMatrizParidadeEstrita(pm, p.QuebrarVendorLock); err != nil {
		s.failJob(job, "Gate 3", err)
		return BundleResult{}
	}

	res, err := CompilarESalvarArtefatos(outDir, env.Inventario, env, ir, pm)
	if err != nil {
		s.failJob(job, "compilacao", err)
		return BundleResult{}
	}

	job.Status = StatusCompleted
	job.EtapaAtual = "Concluido • Spec Suite pronta para download"
	job.ProgressoPct = 100
	job.ArquivosTotal = env.ArquivosTotal
	job.EvidenciasTotal = len(env.Funcionalidades)
	job.RotasTotal = len(ir.RotasAPI)
	job.TabelasTotal = len(ir.Dados.Tabelas)
	job.SimbolosTotal = len(ir.Simbolos)
	job.DependenciasTotal = len(ir.Dependencias)
	job.PoliciesRLSTotal = len(ir.Dados.PoliciesRLS)
	job.RegrasTotal = len(ir.RegrasNegocio)
	job.ADRsTotal = len(ir.ADRsRetroativos)
	job.ComplexidadeScore = ir.Sizing.ComplexidadeScore
	job.AlertasWCAG = len(ir.DesignSystem.AlertasWCAGMenor7)
	job.DuracaoMs = time.Since(inicio).Milliseconds()
	job.AtualizadoEmUTC = nowUTC()
	_ = s.repo.SaveJob(job)
	s.publish(job.ID, StatusCompleted, "Reviewer (5/5)",
		fmt.Sprintf("Concluido em %dms • Score %d/100 • %d RN • %d ADRs • %d rotas • %d tabelas • %d RLS • %d simbolos",
			job.DuracaoMs, job.ComplexidadeScore, job.RegrasTotal, job.ADRsTotal, job.RotasTotal, job.TabelasTotal, job.PoliciesRLSTotal, job.SimbolosTotal), 100)
	return res
}

func (s *Service) failJob(job Job, etapa string, err error) {
	job.Status = StatusFailed
	job.EtapaAtual = "Falha em " + etapa
	job.Erro = err.Error()
	job.AtualizadoEmUTC = nowUTC()
	_ = s.repo.SaveJob(job)
	s.publish(job.ID, StatusFailed, etapa, err.Error(), job.ProgressoPct)
	if s.logger != nil {
		s.logger.Error("extracao falhou", "job_id", job.ID, "etapa", etapa, "erro", err.Error())
	}
}

// Subscribe retorna historico inicial de eventos e um canal para updates SSE ao vivo.
func (s *Service) Subscribe(jobID string) ([]JobEvent, chan JobEvent, func()) {
	ch := make(chan JobEvent, 16)
	s.subMu.Lock()
	s.muSubs[jobID] = append(s.muSubs[jobID], ch)
	s.subMu.Unlock()

	s.histMu.RLock()
	snap := append([]JobEvent(nil), s.hist[jobID]...)
	s.histMu.RUnlock()

	cancel := func() {
		s.subMu.Lock()
		defer s.subMu.Unlock()
		subs := s.muSubs[jobID]
		for i, sub := range subs {
			if sub == ch {
				s.muSubs[jobID] = append(subs[:i], subs[i+1:]...)
				close(ch)
				break
			}
		}
	}
	return snap, ch, cancel
}

func (s *Service) publish(jobID string, st JobStatus, etapa, msg string, pct int) {
	ev := JobEvent{
		JobID:     jobID,
		Status:    st,
		Etapa:     etapa,
		Mensagem:  msg,
		Progresso: pct,
		Timestamp: nowUTC(),
	}
	s.histMu.Lock()
	s.hist[jobID] = append(s.hist[jobID], ev)
	s.histMu.Unlock()

	s.subMu.Lock()
	for _, ch := range s.muSubs[jobID] {
		select {
		case ch <- ev:
		default:
		}
	}
	s.subMu.Unlock()
}

func canAccessJob(actor auth.Actor, j Job) bool {
	if actor.IsSuperAdmin() {
		return true
	}
	return actor.UserID != "" && j.OwnerID == actor.UserID
}

func localActorFallback() auth.Actor {
	return auth.Actor{UserID: "local", Username: "local", Email: "local@desktop", Role: auth.RoleSuperAdmin, LocalMode: true}
}

// ListJobs, GetJob, DeleteJob e DeleteFailedJobs delegam para o repositorio isolado.
func (s *Service) ListJobs() ([]Job, error) { return s.repo.ListJobs() }

// ListJobsForActor filtra jobs respeitando isolamento multi-tenant (superadmin ve todos).
func (s *Service) ListJobsForActor(actor auth.Actor) ([]Job, error) {
	all, err := s.repo.ListJobs()
	if err != nil {
		return nil, err
	}
	if actor.IsSuperAdmin() {
		return all, nil
	}
	out := make([]Job, 0, len(all))
	for _, j := range all {
		if canAccessJob(actor, j) {
			out = append(out, j)
		}
	}
	return out, nil
}

func (s *Service) GetJob(id string) (Job, error) { return s.repo.GetJob(id) }

// GetJobForActor recupera um job verificando posse ou privilegio de superadmin (Anti-IDOR).
func (s *Service) GetJobForActor(actor auth.Actor, id string) (Job, error) {
	j, err := s.repo.GetJob(id)
	if err != nil {
		return Job{}, err
	}
	if !canAccessJob(actor, j) {
		return Job{}, fmt.Errorf("job %s: %w", id, errs.ErrNotFound)
	}
	return j, nil
}

func (s *Service) DeleteJob(id string) error {
	return s.DeleteJobForActor(localActorFallback(), id)
}

// DeleteJobForActor exclui um job somente se pertencer ao ator ou for superadmin.
func (s *Service) DeleteJobForActor(actor auth.Actor, id string) error {
	if err := s.repo.DeleteJobForOwner(id, actor.UserID, actor.IsSuperAdmin()); err != nil {
		return err
	}
	s.histMu.Lock()
	delete(s.hist, id)
	s.histMu.Unlock()
	return nil
}

func (s *Service) DeleteFailedJobs() (int, error) {
	return s.DeleteFailedJobsForActor(localActorFallback())
}

// DeleteFailedJobsForActor exclui jobs falhos pertencentes ao ator ou todos para superadmin.
func (s *Service) DeleteFailedJobsForActor(actor auth.Actor) (int, error) {
	removidos, err := s.repo.DeleteFailedJobsForOwner(actor.UserID, actor.IsSuperAdmin())
	if err != nil {
		return 0, err
	}
	s.histMu.Lock()
	for _, id := range removidos {
		delete(s.hist, id)
	}
	s.histMu.Unlock()
	return len(removidos), nil
}

// ArtifactPaths devolve caminhos reais de download de um job concluido.
func (s *Service) ArtifactPaths(jobID string) (Job, BundleResult, error) {
	return s.ArtifactPathsForActor(localActorFallback(), jobID)
}

// ArtifactPathsForActor devolve caminhos de artefato verificando posse ou superadmin.
func (s *Service) ArtifactPathsForActor(actor auth.Actor, jobID string) (Job, BundleResult, error) {
	j, err := s.GetJobForActor(actor, jobID)
	if err != nil {
		return Job{}, BundleResult{}, err
	}
	dir, err := s.repo.JobOutputDir(jobID)
	if err != nil {
		return Job{}, BundleResult{}, err
	}
	bp := filepath.Join(dir, fmt.Sprintf("spec_blueprint_%s", j.Slug))
	return j, BundleResult{
		ConstituicaoPath: filepath.Join(dir, fmt.Sprintf("spec_constituicao_%s.md", j.Slug)),
		IndexMasterPath:  filepath.Join(bp, "00_INDEX_MASTER.md"),
		APIPath:          filepath.Join(bp, "04_API_PAGINAS_E_EVENTOS.md"),
		DadosPath:        filepath.Join(bp, "03_DADOS_RLS_E_ESTADOS.md"),
		SimbolosPath:     filepath.Join(bp, "10_CATALOGO_SIMBOLOS_E_TIPOS.md"),
		ForensePath:      filepath.Join(bp, "11_FORENSE_BINARIA_E_MOBILE.md"),
		RegrasADRsPath:   filepath.Join(bp, "12_REGRAS_NEGOCIO_E_ADRS.md"),
		GrafoPath:        filepath.Join(bp, "13_GRAFO_MODULOS_E_CONTRATOS.md"),
		SizingPath:       filepath.Join(bp, "14_SIZING_E_LIMITACOES.md"),
		RedePath:         filepath.Join(bp, "15_REDE_DINAMICA_E_DECOMPILACAO.md"),
		AgentsMDPath:     filepath.Join(dir, "AGENTS.md"),
		MiniSitePath:     filepath.Join(dir, fmt.Sprintf("docs_interativa_%s.html", j.Slug)),
		ZipPath:          filepath.Join(dir, fmt.Sprintf("spec_suite_%s.zip", j.Slug)),
	}, nil
}

// LoadSpecIR carrega o arquivo SPEC_IR.v1.json de um job persistido.
func (s *Service) LoadSpecIR(jobID string) (SpecIR, error) {
	return s.LoadSpecIRForActor(localActorFallback(), jobID)
}

// LoadSpecIRForActor carrega SPEC_IR.v1.json verificando posse ou superadmin.
func (s *Service) LoadSpecIRForActor(actor auth.Actor, jobID string) (SpecIR, error) {
	if _, err := s.GetJobForActor(actor, jobID); err != nil {
		return SpecIR{}, err
	}
	dir, err := s.repo.JobOutputDir(jobID)
	if err != nil {
		return SpecIR{}, err
	}
	raw, err := os.ReadFile(filepath.Join(dir, "SPEC_IR.v1.json"))
	if err != nil {
		return SpecIR{}, err
	}
	var ir SpecIR
	if err := json.Unmarshal(raw, &ir); err != nil {
		return SpecIR{}, err
	}
	return ir, nil
}

// RenderMiniSiteLive renderiza o Mini-Site a partir do SPEC_IR.v1.json persistido garantindo template atualizado para jobs antigos.
func (s *Service) RenderMiniSiteLive(jobID string) (string, error) {
	return s.RenderMiniSiteLiveForActor(localActorFallback(), jobID)
}

// RenderMiniSiteLiveForActor renderiza o Mini-Site verificando posse ou superadmin.
func (s *Service) RenderMiniSiteLiveForActor(actor auth.Actor, jobID string) (string, error) {
	ir, err := s.LoadSpecIRForActor(actor, jobID)
	if err != nil {
		return "", err
	}
	var pm MatrizParidade
	if dir, errDir := s.repo.JobOutputDir(jobID); errDir == nil {
		if rawPM, errPM := os.ReadFile(filepath.Join(dir, "PARITY_MATRIX.json")); errPM == nil {
			_ = json.Unmarshal(rawPM, &pm)
		}
	}
	return renderMiniSiteHTML(ir, pm), nil
}

// GenerateEnterprisePDF gera o Dossie Executivo e Tecnico Enterprise em PDF real via Chromium Headless.
func (s *Service) GenerateEnterprisePDF(ctx context.Context, jobID string) (string, []byte, error) {
	return s.GenerateEnterprisePDFForActor(ctx, localActorFallback(), jobID)
}

// GenerateEnterprisePDFForActor gera o Dossie PDF verificando posse ou superadmin.
func (s *Service) GenerateEnterprisePDFForActor(ctx context.Context, actor auth.Actor, jobID string) (string, []byte, error) {
	j, err := s.GetJobForActor(actor, jobID)
	if err != nil {
		return "", nil, err
	}
	if j.Status != StatusCompleted {
		return "", nil, fmt.Errorf("extracao ainda nao concluida: %w", errs.ErrPreconditionFailed)
	}
	ir, err := s.LoadSpecIRForActor(actor, jobID)
	if err != nil {
		return "", nil, err
	}
	var pm MatrizParidade
	if dir, errDir := s.repo.JobOutputDir(jobID); errDir == nil {
		if rawPM, errPM := os.ReadFile(filepath.Join(dir, "PARITY_MATRIX.json")); errPM == nil {
			_ = json.Unmarshal(rawPM, &pm)
		}
	}
	htmlContent := renderEnterprisePDFHTML(ir, pm, j)
	pdfBytes, err := renderPDFBytesWithChromium(ctx, htmlContent)
	if err != nil {
		return "", nil, err
	}
	filename := fmt.Sprintf("dossie_enterprise_%s.pdf", j.Slug)
	return filename, pdfBytes, nil
}

// CheckParity executa a fase Check (Study -> Build -> Check) comparando alvo e reconstrucao.
func (s *Service) CheckParity(alvoJobID, rebuiltJobID string) (RelatorioParidade, error) {
	return s.CheckParityForActor(localActorFallback(), alvoJobID, rebuiltJobID)
}

// CheckParityForActor compara dois SpecIR garantindo acesso autorizado em ambos.
func (s *Service) CheckParityForActor(actor auth.Actor, alvoJobID, rebuiltJobID string) (RelatorioParidade, error) {
	alvoIR, err := s.LoadSpecIRForActor(actor, alvoJobID)
	if err != nil {
		return RelatorioParidade{}, fmt.Errorf("alvo: %w", err)
	}
	recIR, err := s.LoadSpecIRForActor(actor, rebuiltJobID)
	if err != nil {
		return RelatorioParidade{}, fmt.Errorf("reconstruido: %w", err)
	}
	return CompararParidade(alvoIR, recIR, alvoJobID, rebuiltJobID), nil
}

// Wait aguarda jobs em andamento no graceful shutdown.
func (s *Service) Wait() { s.wg.Wait() }

func newJobID() string {
	var b [6]byte
	_, _ = rand.Read(b[:])
	return fmt.Sprintf("rev-%s-%s", time.Now().UTC().Format("20060102-150405"), hex.EncodeToString(b[:]))
}
