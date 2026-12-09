package extrator

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"studio-reversa/internal/platform/auth"
	"studio-reversa/internal/platform/config"
)

func TestIsolamentoMultiTenantAntiIDOR(t *testing.T) {
	dataDir := t.TempDir()
	store, err := auth.NewStore(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	sessions, err := auth.NewSessionManager(dataDir, "")
	if err != nil {
		t.Fatal(err)
	}
	admin, err := store.BootstrapSuperAdmin("super1", "super@exemplo.org", "SenhaSuperForte!123")
	if err != nil {
		t.Fatal(err)
	}
	userA, err := store.CreateUser("usuarioa", "a@exemplo.org", "SenhaUserA!123", auth.RoleUser)
	if err != nil {
		t.Fatal(err)
	}
	userB, err := store.CreateUser("usuariob", "b@exemplo.org", "SenhaUserB!123", auth.RoleUser)
	if err != nil {
		t.Fatal(err)
	}

	repo, _ := NewRepository(dataDir)
	_ = repo.SaveJob(Job{ID: "job-a1", OwnerID: userA.ID, OwnerEmail: userA.Email, Slug: "proj-a", Status: StatusCompleted, CriadoEmUTC: "2026-12-09T10:00:00Z"})
	_ = repo.SaveJob(Job{ID: "job-b1", OwnerID: userB.ID, OwnerEmail: userB.Email, Slug: "proj-b", Status: StatusCompleted, CriadoEmUTC: "2026-12-09T11:00:00Z"})

	svc := NewService(config.Config{Mode: "vps", DataDir: dataDir}, repo, slog.Default())
	mw := auth.NewMiddleware(store, sessions, "vps", false)
	h := NewHandler(svc)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux, mw)

	issueCookie := func(uid string) *http.Cookie {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		sessions.Issue(rec, req, uid)
		return rec.Result().Cookies()[0]
	}

	cookieAdmin := issueCookie(admin.ID)
	cookieA := issueCookie(userA.ID)
	cookieB := issueCookie(userB.ID)

	// Anonimo recebe 401
	recAnon := httptest.NewRecorder()
	mux.ServeHTTP(recAnon, httptest.NewRequest(http.MethodGet, "/api/v1/jobs", nil))
	if recAnon.Code != http.StatusUnauthorized {
		t.Fatalf("anonimo esperado 401, obteve %d", recAnon.Code)
	}

	// Usuario A lista apenas job-a1
	reqListA := httptest.NewRequest(http.MethodGet, "/api/v1/jobs", nil)
	reqListA.AddCookie(cookieA)
	recListA := httptest.NewRecorder()
	mux.ServeHTTP(recListA, reqListA)
	var listA struct {
		Items []Job `json:"items"`
	}
	_ = json.NewDecoder(bytes.NewReader(recListA.Body.Bytes())).Decode(&listA)
	if len(listA.Items) != 1 || listA.Items[0].ID != "job-a1" {
		t.Fatalf("usuario A deve ver apenas job-a1, obteve %+v", listA.Items)
	}

	// Usuario B tenta acessar e excluir job-a1 -> 404 (Anti-IDOR)
	reqGetB := httptest.NewRequest(http.MethodGet, "/api/v1/jobs/job-a1", nil)
	reqGetB.AddCookie(cookieB)
	recGetB := httptest.NewRecorder()
	mux.ServeHTTP(recGetB, reqGetB)
	if recGetB.Code != http.StatusNotFound {
		t.Fatalf("IDOR get esperado 404, obteve %d", recGetB.Code)
	}

	reqDelB := httptest.NewRequest(http.MethodDelete, "/api/v1/jobs/job-a1", nil)
	reqDelB.AddCookie(cookieB)
	recDelB := httptest.NewRecorder()
	mux.ServeHTTP(recDelB, reqDelB)
	if recDelB.Code != http.StatusNotFound {
		t.Fatalf("IDOR delete esperado 404, obteve %d", recDelB.Code)
	}

	// Superadmin lista todos os 2 jobs
	reqListAdm := httptest.NewRequest(http.MethodGet, "/api/v1/jobs", nil)
	reqListAdm.AddCookie(cookieAdmin)
	recListAdm := httptest.NewRecorder()
	mux.ServeHTTP(recListAdm, reqListAdm)
	var listAdm struct {
		Items []Job `json:"items"`
	}
	_ = json.NewDecoder(bytes.NewReader(recListAdm.Body.Bytes())).Decode(&listAdm)
	if len(listAdm.Items) != 2 {
		t.Fatalf("superadmin deve ver 2 jobs, obteve %d", len(listAdm.Items))
	}
}
