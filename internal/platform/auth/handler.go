package auth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"studio-reversa/internal/platform/errs"
	"studio-reversa/internal/platform/httpkit"
)

// Handler expoe os endpoints de autenticacao, bootstrap e gestao de usuarios.
type Handler struct {
	store       *Store
	sessions    *SessionManager
	launcherURL string
}

// NewHandler instancia o handler HTTP de autenticacao.
func NewHandler(store *Store, sessions *SessionManager, launcherURL string) *Handler {
	if strings.TrimSpace(launcherURL) == "" {
		launcherURL = "https://laucher.vpsconexao.org"
	}
	return &Handler{
		store:       store,
		sessions:    sessions,
		launcherURL: launcherURL,
	}
}

// RegisterRoutes registra todas as rotas publicas e administrativas de auth no ServeMux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux, mw *Middleware) {
	mux.HandleFunc("GET /api/auth/status", h.handleStatus(mw))
	mux.HandleFunc("GET /api/auth/sso-config", h.handleSSOConfig)
	mux.HandleFunc("POST /api/auth/bootstrap", h.handleBootstrap)
	mux.HandleFunc("POST /api/auth/login", h.handleLogin)
	mux.HandleFunc("POST /api/auth/register", h.handleRegister)
	mux.HandleFunc("POST /api/auth/logout", h.handleLogout)

	mux.HandleFunc("GET /api/auth/me", mw.RequireAuth(h.handleMe))
	mux.HandleFunc("POST /api/auth/api-token", mw.RequireAuth(h.handleRotateAPIToken))

	mux.HandleFunc("GET /api/admin/users", mw.RequireAuth(mw.RequireSuperAdmin(h.handleAdminListUsers)))
	mux.HandleFunc("POST /api/admin/users", mw.RequireAuth(mw.RequireSuperAdmin(h.handleAdminCreateUser)))
	mux.HandleFunc("PATCH /api/admin/users/{id}/block", mw.RequireAuth(mw.RequireSuperAdmin(h.handleAdminBlockUser)))
	mux.HandleFunc("POST /api/admin/users/{id}/reset-password", mw.RequireAuth(mw.RequireSuperAdmin(h.handleAdminResetPassword)))
}

func (h *Handler) handleSSOConfig(w http.ResponseWriter, _ *http.Request) {
	httpkit.WriteJSON(w, http.StatusOK, map[string]any{
		"ssoEnabled":  false,
		"app":         "studio-reversa",
		"launcherUrl": h.launcherURL,
	})
}

func (h *Handler) handleStatus(mw *Middleware) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		needsBootstrap := !h.store.HasAnySuperAdmin()
		actor, err := mw.ResolveActor(r)
		authenticated := err == nil
		resp := map[string]any{
			"mode":            mw.mode,
			"auth_required":   mw.AuthRequired(),
			"needs_bootstrap": needsBootstrap,
			"authenticated":   authenticated,
			"sso_enabled":     false,
			"launcher_url":    h.launcherURL,
		}
		if authenticated {
			resp["user"] = map[string]any{
				"id":       actor.UserID,
				"username": actor.Username,
				"email":    actor.Email,
				"role":     actor.Role,
				"blocked":  actor.Blocked,
			}
		} else if !mw.AuthRequired() {
			resp["user"] = map[string]any{
				"id":       "local",
				"username": "local",
				"email":    "local@desktop",
				"role":     RoleSuperAdmin,
				"blocked":  false,
			}
		}
		httpkit.WriteJSON(w, http.StatusOK, resp)
	}
}

func (h *Handler) handleBootstrap(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	var body struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpkit.WriteError(w, r, fmt.Errorf("json invalido: %w", errs.ErrValidation))
		return
	}
	u, err := h.store.BootstrapSuperAdmin(body.Username, body.Email, body.Password)
	if err != nil {
		httpkit.WriteError(w, r, err)
		return
	}
	h.sessions.Issue(w, r, u.ID)
	httpkit.WriteJSON(w, http.StatusCreated, map[string]any{"user": u})
}

func (h *Handler) handleLogin(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	var body struct {
		Identifier string `json:"identifier"`
		Email      string `json:"email"`
		Username   string `json:"username"`
		Password   string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpkit.WriteError(w, r, fmt.Errorf("json invalido: %w", errs.ErrValidation))
		return
	}
	id := strings.TrimSpace(body.Identifier)
	if id == "" {
		id = strings.TrimSpace(body.Email)
	}
	if id == "" {
		id = strings.TrimSpace(body.Username)
	}
	u, err := h.store.Authenticate(id, body.Password)
	if err != nil {
		httpkit.WriteError(w, r, err)
		return
	}
	h.sessions.Issue(w, r, u.ID)
	httpkit.WriteJSON(w, http.StatusOK, map[string]any{"user": u})
}

func (h *Handler) handleRegister(w http.ResponseWriter, r *http.Request) {
	if !h.store.HasAnySuperAdmin() {
		httpkit.WriteError(w, r, fmt.Errorf("configure o superadmin inicial antes de cadastrar usuarios: %w", errs.ErrForbidden))
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	var body struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpkit.WriteError(w, r, fmt.Errorf("json invalido: %w", errs.ErrValidation))
		return
	}
	u, err := h.store.CreateUser(body.Username, body.Email, body.Password, RoleUser)
	if err != nil {
		httpkit.WriteError(w, r, err)
		return
	}
	h.sessions.Issue(w, r, u.ID)
	httpkit.WriteJSON(w, http.StatusCreated, map[string]any{"user": u})
}

func (h *Handler) handleLogout(w http.ResponseWriter, r *http.Request) {
	h.sessions.Clear(w, r)
	httpkit.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) handleMe(w http.ResponseWriter, r *http.Request) {
	actor, ok := ActorFromContext(r.Context())
	if !ok {
		httpkit.WriteError(w, r, errs.ErrUnauthorized)
		return
	}
	httpkit.WriteJSON(w, http.StatusOK, map[string]any{"user": actor})
}

func (h *Handler) handleRotateAPIToken(w http.ResponseWriter, r *http.Request) {
	actor, ok := ActorFromContext(r.Context())
	if !ok || actor.LocalMode {
		httpkit.WriteError(w, r, fmt.Errorf("faca login com uma conta cadastrada para gerar token MCP: %w", errs.ErrValidation))
		return
	}
	token, err := h.store.RotateAPIToken(actor.UserID)
	if err != nil {
		httpkit.WriteError(w, r, err)
		return
	}
	httpkit.WriteJSON(w, http.StatusOK, map[string]string{"token": token})
}

func (h *Handler) handleAdminListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.store.ListUsers()
	if err != nil {
		httpkit.WriteError(w, r, err)
		return
	}
	httpkit.WriteJSON(w, http.StatusOK, map[string]any{"items": users})
}

func (h *Handler) handleAdminCreateUser(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	var body struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpkit.WriteError(w, r, fmt.Errorf("json invalido: %w", errs.ErrValidation))
		return
	}
	role := strings.TrimSpace(body.Role)
	if role == "" {
		role = RoleUser
	}
	u, err := h.store.CreateUser(body.Username, body.Email, body.Password, role)
	if err != nil {
		httpkit.WriteError(w, r, err)
		return
	}
	httpkit.WriteJSON(w, http.StatusCreated, map[string]any{"user": u})
}

func (h *Handler) handleAdminBlockUser(w http.ResponseWriter, r *http.Request) {
	actor, _ := ActorFromContext(r.Context())
	targetID := r.PathValue("id")
	r.Body = http.MaxBytesReader(w, r.Body, 1<<12)
	var body struct {
		Blocked bool `json:"blocked"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpkit.WriteError(w, r, fmt.Errorf("json invalido: %w", errs.ErrValidation))
		return
	}
	u, err := h.store.SetBlocked(actor.UserID, targetID, body.Blocked)
	if err != nil {
		httpkit.WriteError(w, r, err)
		return
	}
	httpkit.WriteJSON(w, http.StatusOK, map[string]any{"user": u})
}

func (h *Handler) handleAdminResetPassword(w http.ResponseWriter, r *http.Request) {
	targetID := r.PathValue("id")
	r.Body = http.MaxBytesReader(w, r.Body, 1<<12)
	var body struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpkit.WriteError(w, r, fmt.Errorf("json invalido: %w", errs.ErrValidation))
		return
	}
	if err := h.store.ResetPassword(targetID, body.Password); err != nil {
		httpkit.WriteError(w, r, err)
		return
	}
	httpkit.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
