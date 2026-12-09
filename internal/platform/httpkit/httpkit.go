package httpkit

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"studio-reversa/internal/platform/errs"
)

type ctxKey string

const requestIDKey ctxKey = "request_id"

// MiddlewareChain aplica observabilidade, recuperacao de panic, headers CSP e anti-CSRF.
func MiddlewareChain(next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := newRequestID()
		ctx := context.WithValue(r.Context(), requestIDKey, reqID)
		r = r.WithContext(ctx)

		w.Header().Set("X-Request-ID", reqID)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		if strings.HasSuffix(r.URL.Path, "/docs") {
			w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'")
		} else {
			w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' https://laucher.vpsconexao.org; style-src 'self' 'unsafe-inline'; img-src 'self' data: https://laucher.vpsconexao.org; connect-src 'self' https://laucher.vpsconexao.org")
		}

		defer func() {
			if rec := recover(); rec != nil {
				logger.Error("panic recuperado", "request_id", reqID, "panic", fmt.Sprint(rec))
				WriteError(w, r, fmt.Errorf("erro interno"))
			}
		}()

		if (r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch || r.Method == http.MethodDelete) && r.URL.Path != "/mcp" {
			if !sameOriginOK(r) {
				WriteError(w, r, fmt.Errorf("csrf origin invalida: %w", errs.ErrForbidden))
				return
			}
		}

		start := time.Now()
		next.ServeHTTP(w, r)
		logger.Info("http", "request_id", reqID, "method", r.Method, "path", r.URL.Path, "ms", time.Since(start).Milliseconds())
	})
}

func sameOriginOK(r *http.Request) bool {
	sfs := strings.TrimSpace(r.Header.Get("Sec-Fetch-Site"))
	if sfs != "" && sfs != "same-origin" && sfs != "none" {
		return false
	}
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	return strings.EqualFold(u.Host, r.Host)
}

func newRequestID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// WriteJSON serializa resposta JSON com status code explicito.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// WriteError traduz erros sentinela sem vazar detalhes internos para o cliente.
func WriteError(w http.ResponseWriter, _ *http.Request, err error) {
	status := http.StatusInternalServerError
	msg := "erro interno ao processar requisicao"
	switch {
	case errors.Is(err, errs.ErrValidation):
		status = http.StatusUnprocessableEntity
		msg = err.Error()
	case errors.Is(err, errs.ErrNotFound):
		status = http.StatusNotFound
		msg = err.Error()
	case errors.Is(err, errs.ErrConflict):
		status = http.StatusConflict
		msg = err.Error()
	case errors.Is(err, errs.ErrForbidden):
		status = http.StatusForbidden
		msg = err.Error()
	case errors.Is(err, errs.ErrUnauthorized):
		status = http.StatusUnauthorized
		msg = err.Error()
	case errors.Is(err, errs.ErrPreconditionFailed):
		status = http.StatusPreconditionFailed
		msg = err.Error()
	}
	WriteJSON(w, status, map[string]string{"erro": msg})
}

// NewSafeHTTPClient cria cliente HTTP com timeout e protecao anti-SSRF contra redes privadas.
func NewSafeHTTPClient(timeout time.Duration, permitirLocal bool) *http.Client {
	dialer := &net.Dialer{Timeout: 8 * time.Second}
	tr := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			if !permitirLocal {
				host, _, err := net.SplitHostPort(addr)
				if err != nil {
					host = addr
				}
				ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
				if err != nil {
					return nil, err
				}
				for _, ip := range ips {
					if isBlockedIP(ip.IP) {
						return nil, fmt.Errorf("destino privado ou loopback bloqueado: %w", errs.ErrForbidden)
					}
				}
			}
			return dialer.DialContext(ctx, network, addr)
		},
	}
	return &http.Client{
		Timeout:   timeout,
		Transport: tr,
	}
}

func isBlockedIP(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified()
}
