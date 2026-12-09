package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"studio-reversa/internal/platform/errs"
	"studio-reversa/internal/platform/httpkit"
)

type actorCtxKey string

const actorKey actorCtxKey = "auth_actor"

// ContextWithActor anexa o ator ao contexto da requisicao ou execucao.
func ContextWithActor(ctx context.Context, actor Actor) context.Context {
	return context.WithValue(ctx, actorKey, actor)
}

// ActorFromContext extrai o ator autenticado do contexto.
func ActorFromContext(ctx context.Context) (Actor, bool) {
	if ctx == nil {
		return Actor{}, false
	}
	a, ok := ctx.Value(actorKey).(Actor)
	return a, ok
}

// Middleware aplica autenticacao por cookie/token e autorizacao RBAC.
type Middleware struct {
	store            *Store
	sessions         *SessionManager
	mode             string
	requireAuthLocal bool
}

// NewMiddleware instancia o middleware de autenticacao para modo local ou VPS.
func NewMiddleware(store *Store, sessions *SessionManager, mode string, requireAuthLocal bool) *Middleware {
	return &Middleware{
		store:            store,
		sessions:         sessions,
		mode:             mode,
		requireAuthLocal: requireAuthLocal,
	}
}

// AuthRequired informa se o ambiente exige login obrigatorio nas rotas protegidas.
func (m *Middleware) AuthRequired() bool {
	return m.mode == "vps" || m.requireAuthLocal
}

// ResolveActor identifica o usuario via cookie de sessao ou Bearer token em tempo real.
func (m *Middleware) ResolveActor(r *http.Request) (Actor, error) {
	if uid, ok := m.sessions.Verify(r); ok {
		u, err := m.store.GetByID(uid)
		if err != nil {
			return Actor{}, fmt.Errorf("sessao invalida: %w", errs.ErrUnauthorized)
		}
		if u.Blocked {
			return Actor{}, fmt.Errorf("conta bloqueada pelo administrador: %w", errs.ErrForbidden)
		}
		return Actor{
			UserID:   u.ID,
			Username: u.Username,
			Email:    u.Email,
			Role:     u.Role,
			Blocked:  u.Blocked,
		}, nil
	}

	authHdr := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(authHdr), "bearer ") {
		rawToken := strings.TrimSpace(authHdr[7:])
		u, err := m.store.AuthenticateAPIToken(rawToken)
		if err != nil {
			return Actor{}, err
		}
		return Actor{
			UserID:   u.ID,
			Username: u.Username,
			Email:    u.Email,
			Role:     u.Role,
			Blocked:  u.Blocked,
		}, nil
	}

	return Actor{}, fmt.Errorf("autenticacao obrigatoria: %w", errs.ErrUnauthorized)
}

// RequireAuth exige usuario autenticado em VPS/requireAuthLocal e injeta ator local no desktop.
func (m *Middleware) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor, err := m.ResolveActor(r)
		if err == nil {
			next(w, r.WithContext(ContextWithActor(r.Context(), actor)))
			return
		}
		if !m.AuthRequired() {
			localActor := Actor{
				UserID:    "local",
				Username:  "local",
				Email:     "local@desktop",
				Role:      RoleSuperAdmin,
				LocalMode: true,
			}
			next(w, r.WithContext(ContextWithActor(r.Context(), localActor)))
			return
		}
		if errors.Is(err, errs.ErrForbidden) {
			m.sessions.Clear(w, r)
		}
		httpkit.WriteError(w, r, err)
	}
}

// RequireSuperAdmin restringe a rota exclusivamente ao superadmin ativo.
func (m *Middleware) RequireSuperAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor, ok := ActorFromContext(r.Context())
		if !ok || !actor.IsSuperAdmin() || actor.Blocked {
			httpkit.WriteError(w, r, fmt.Errorf("acesso restrito ao superadmin: %w", errs.ErrForbidden))
			return
		}
		next(w, r)
	}
}
