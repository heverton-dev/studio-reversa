package auth

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBootstrapLoginBloqueioETokenAPI(t *testing.T) {
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	sessions, err := NewSessionManager(dir, "")
	if err != nil {
		t.Fatalf("NewSessionManager: %v", err)
	}
	mw := NewMiddleware(store, sessions, "vps", false)
	h := NewHandler(store, sessions, "")
	mux := http.NewServeMux()
	h.RegisterRoutes(mux, mw)
	mux.HandleFunc("GET /api/protegido", mw.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		a, _ := ActorFromContext(r.Context())
		_ = json.NewEncoder(w).Encode(a)
	}))

	// 1. Bootstrap cria o primeiro superadmin
	reqBoot := httptest.NewRequest(http.MethodPost, "/api/auth/bootstrap", bytes.NewBufferString(`{"username":"rootadmin","email":"root@exemplo.org","password":"SenhaSuperForte!123"}`))
	recBoot := httptest.NewRecorder()
	mux.ServeHTTP(recBoot, reqBoot)
	if recBoot.Code != http.StatusCreated {
		t.Fatalf("bootstrap esperado 201, obteve %d: %s", recBoot.Code, recBoot.Body.String())
	}
	var bootResp struct {
		User User `json:"user"`
	}
	_ = json.Unmarshal(recBoot.Body.Bytes(), &bootResp)
	if bootResp.User.Role != RoleSuperAdmin {
		t.Fatalf("esperava papel superadmin, obteve %q", bootResp.User.Role)
	}
	adminCookies := recBoot.Result().Cookies()

	// 2. Segundo bootstrap deve falhar com 403
	reqBoot2 := httptest.NewRequest(http.MethodPost, "/api/auth/bootstrap", bytes.NewBufferString(`{"username":"invasor","email":"inv@exemplo.org","password":"SenhaSuperForte!123"}`))
	recBoot2 := httptest.NewRecorder()
	mux.ServeHTTP(recBoot2, reqBoot2)
	if recBoot2.Code != http.StatusForbidden {
		t.Fatalf("segundo bootstrap deve retornar 403, obteve %d", recBoot2.Code)
	}

	// 3. Cadastro de usuario comum e login por e-mail ou username
	reqReg := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewBufferString(`{"username":"alice","email":"alice@exemplo.org","password":"SenhaUsuario!456"}`))
	recReg := httptest.NewRecorder()
	mux.ServeHTTP(recReg, reqReg)
	if recReg.Code != http.StatusCreated {
		t.Fatalf("register esperado 201, obteve %d: %s", recReg.Code, recReg.Body.String())
	}
	var regResp struct {
		User User `json:"user"`
	}
	_ = json.Unmarshal(recReg.Body.Bytes(), &regResp)

	for _, id := range []string{"alice@exemplo.org", "ALICE"} {
		reqLog := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{"identifier":"`+id+`","password":"SenhaUsuario!456"}`))
		recLog := httptest.NewRecorder()
		mux.ServeHTTP(recLog, reqLog)
		if recLog.Code != http.StatusOK {
			t.Fatalf("login com %q esperado 200, obteve %d", id, recLog.Code)
		}
	}
	userCookies := recReg.Result().Cookies()

	// 4. Usuario gera token MCP pessoal e autentica via Bearer
	reqTok := httptest.NewRequest(http.MethodPost, "/api/auth/api-token", nil)
	for _, c := range userCookies {
		reqTok.AddCookie(c)
	}
	recTok := httptest.NewRecorder()
	mux.ServeHTTP(recTok, reqTok)
	if recTok.Code != http.StatusOK {
		t.Fatalf("api-token esperado 200, obteve %d", recTok.Code)
	}
	var tokResp struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(recTok.Body.Bytes(), &tokResp)
	if tokResp.Token == "" {
		t.Fatal("token MCP nao gerado")
	}

	reqBearer := httptest.NewRequest(http.MethodGet, "/api/protegido", nil)
	reqBearer.Header.Set("Authorization", "Bearer "+tokResp.Token)
	recBearer := httptest.NewRecorder()
	mux.ServeHTTP(recBearer, reqBearer)
	if recBearer.Code != http.StatusOK {
		t.Fatalf("Bearer esperado 200, obteve %d", recBearer.Code)
	}

	// 5. Superadmin nao pode se auto-bloquear
	reqSelfBlock := httptest.NewRequest(http.MethodPatch, "/api/admin/users/"+bootResp.User.ID+"/block", bytes.NewBufferString(`{"blocked":true}`))
	for _, c := range adminCookies {
		reqSelfBlock.AddCookie(c)
	}
	recSelfBlock := httptest.NewRecorder()
	mux.ServeHTTP(recSelfBlock, reqSelfBlock)
	if recSelfBlock.Code != http.StatusConflict {
		t.Fatalf("auto-bloqueio esperado 409, obteve %d", recSelfBlock.Code)
	}

	// 6. Superadmin bloqueia Alice e sessao ativa + Bearer param imediatamente (403)
	reqBlock := httptest.NewRequest(http.MethodPatch, "/api/admin/users/"+regResp.User.ID+"/block", bytes.NewBufferString(`{"blocked":true}`))
	for _, c := range adminCookies {
		reqBlock.AddCookie(c)
	}
	recBlock := httptest.NewRecorder()
	mux.ServeHTTP(recBlock, reqBlock)
	if recBlock.Code != http.StatusOK {
		t.Fatalf("bloqueio esperado 200, obteve %d", recBlock.Code)
	}

	reqBlockedSess := httptest.NewRequest(http.MethodGet, "/api/protegido", nil)
	for _, c := range userCookies {
		reqBlockedSess.AddCookie(c)
	}
	recBlockedSess := httptest.NewRecorder()
	mux.ServeHTTP(recBlockedSess, reqBlockedSess)
	if recBlockedSess.Code != http.StatusForbidden {
		t.Fatalf("sessao de usuario bloqueado esperada 403, obteve %d", recBlockedSess.Code)
	}

	reqBlockedTok := httptest.NewRequest(http.MethodGet, "/api/protegido", nil)
	reqBlockedTok.Header.Set("Authorization", "Bearer "+tokResp.Token)
	recBlockedTok := httptest.NewRecorder()
	mux.ServeHTTP(recBlockedTok, reqBlockedTok)
	if recBlockedTok.Code != http.StatusForbidden {
		t.Fatalf("token de usuario bloqueado esperado 403, obteve %d", recBlockedTok.Code)
	}
}
