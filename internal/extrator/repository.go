package extrator

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"studio-reversa/internal/platform/errs"
)

// Repository persiste jobs e artefatos confinados em DATA_DIR via os.OpenRoot (Go 1.24+).
type Repository struct {
	mu      sync.RWMutex
	dataDir string
}

// NewRepository inicializa DATA_DIR e retorna repositorio seguro.
func NewRepository(dataDir string) (*Repository, error) {
	if err := os.MkdirAll(filepath.Join(dataDir, "jobs"), 0o755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(dataDir, "uploads"), 0o755); err != nil {
		return nil, err
	}
	return &Repository{dataDir: dataDir}, nil
}

// SaveJob grava ou atualiza um registro no indice atomico de jobs.
func (r *Repository) SaveJob(j Job) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	jobs, err := r.loadAllLocked()
	if err != nil {
		jobs = make(map[string]Job)
	}
	jobs[j.ID] = j
	return r.writeAllLocked(jobs)
}

// GetJob recupera um job pelo ID.
func (r *Repository) GetJob(id string) (Job, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	jobs, err := r.loadAllLocked()
	if err != nil {
		return Job{}, fmt.Errorf("job %s: %w", id, errs.ErrNotFound)
	}
	j, ok := jobs[id]
	if !ok {
		return Job{}, fmt.Errorf("job %s: %w", id, errs.ErrNotFound)
	}
	return j, nil
}

// ListJobs retorna os jobs ordenados do mais recente ao mais antigo.
func (r *Repository) ListJobs() ([]Job, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	jobs, err := r.loadAllLocked()
	if err != nil {
		return []Job{}, nil
	}
	out := make([]Job, 0, len(jobs))
	for _, j := range jobs {
		out = append(out, j)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CriadoEmUTC > out[j].CriadoEmUTC
	})
	return out, nil
}

// JobOutputDir devolve o diretorio isolado de saida do job.
func (r *Repository) JobOutputDir(jobID string) (string, error) {
	cleanID := safeDomainSlug(jobID)
	if cleanID == "" {
		return "", fmt.Errorf("job_id invalido: %w", errs.ErrValidation)
	}
	dir := filepath.Join(r.dataDir, "jobs", cleanID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

// SaveUpload grava arquivo enviado via multipart dentro de DATA_DIR/uploads de forma confinada.
func (r *Repository) SaveUpload(jobID, origName string, src io.Reader, maxBytes int64) (string, error) {
	root, err := os.OpenRoot(filepath.Join(r.dataDir, "uploads"))
	if err != nil {
		return "", err
	}
	defer root.Close()

	ext := strings.ToLower(filepath.Ext(filepath.Base(origName)))
	fname := fmt.Sprintf("%s%s", safeDomainSlug(jobID), ext)
	f, err := root.Create(fname)
	if err != nil {
		return "", err
	}
	defer f.Close()

	n, err := io.Copy(f, io.LimitReader(src, maxBytes+1))
	if n > maxBytes {
		_ = root.Remove(fname)
		return "", fmt.Errorf("upload excede limite de %d bytes: %w", maxBytes, errs.ErrValidation)
	}
	if err != nil {
		return "", err
	}
	return filepath.Join(r.dataDir, "uploads", fname), nil
}

// DeleteJob exclui um registro finalizado ou falho e remove seus artefatos do disco.
func (r *Repository) DeleteJob(id string) error {
	return r.DeleteJobForOwner(id, "", true)
}

// DeleteJobForOwner exclui um job respeitando isolamento multi-tenant.
func (r *Repository) DeleteJobForOwner(id, ownerID string, isSuperAdmin bool) error {
	cleanID := safeDomainSlug(id)
	if cleanID == "" {
		return fmt.Errorf("job_id invalido: %w", errs.ErrValidation)
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	jobs, err := r.loadAllLocked()
	if err != nil {
		return fmt.Errorf("job %s: %w", id, errs.ErrNotFound)
	}
	j, ok := jobs[id]
	if !ok {
		return fmt.Errorf("job %s: %w", id, errs.ErrNotFound)
	}
	if !isSuperAdmin && (ownerID == "" || j.OwnerID != ownerID) {
		return fmt.Errorf("job %s: %w", id, errs.ErrNotFound)
	}
	if j.Status != StatusCompleted && j.Status != StatusFailed {
		return fmt.Errorf("nao e possivel excluir job em andamento (%s): %w", j.Status, errs.ErrConflict)
	}
	delete(jobs, id)
	if err := r.writeAllLocked(jobs); err != nil {
		return err
	}
	_ = os.RemoveAll(filepath.Join(r.dataDir, "jobs", cleanID))
	return nil
}

// DeleteFailedJobs remove todos os jobs com status failed e seus artefatos.
func (r *Repository) DeleteFailedJobs() ([]string, error) {
	return r.DeleteFailedJobsForOwner("", true)
}

// DeleteFailedJobsForOwner remove jobs falhos apenas do proprietario ou todos se superadmin.
func (r *Repository) DeleteFailedJobsForOwner(ownerID string, isSuperAdmin bool) ([]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	jobs, err := r.loadAllLocked()
	if err != nil {
		return nil, nil
	}
	var removidos []string
	for id, j := range jobs {
		if j.Status != StatusFailed {
			continue
		}
		if !isSuperAdmin && (ownerID == "" || j.OwnerID != ownerID) {
			continue
		}
		delete(jobs, id)
		removidos = append(removidos, id)
	}
	if len(removidos) == 0 {
		return nil, nil
	}
	if err := r.writeAllLocked(jobs); err != nil {
		return nil, err
	}
	for _, id := range removidos {
		_ = os.RemoveAll(filepath.Join(r.dataDir, "jobs", safeDomainSlug(id)))
	}
	return removidos, nil
}

func (r *Repository) loadAllLocked() (map[string]Job, error) {
	root, err := os.OpenRoot(r.dataDir)
	if err != nil {
		return nil, err
	}
	defer root.Close()

	f, err := root.Open("jobs_index.json")
	if err != nil {
		return make(map[string]Job), nil
	}
	defer f.Close()

	var jobs map[string]Job
	if err := json.NewDecoder(f).Decode(&jobs); err != nil {
		return make(map[string]Job), nil
	}
	if jobs == nil {
		jobs = make(map[string]Job)
	}
	return jobs, nil
}

func (r *Repository) writeAllLocked(jobs map[string]Job) error {
	root, err := os.OpenRoot(r.dataDir)
	if err != nil {
		return err
	}
	defer root.Close()

	data, err := json.MarshalIndent(jobs, "", "  ")
	if err != nil {
		return err
	}
	tmpName := "jobs_index.json.tmp"
	f, err := root.Create(tmpName)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(filepath.Join(r.dataDir, tmpName), filepath.Join(r.dataDir, "jobs_index.json"))
}
