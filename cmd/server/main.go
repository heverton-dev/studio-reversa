package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
	_ "time/tzdata"

	"studio-reversa/internal/extrator"
	"studio-reversa/internal/platform/auth"
	"studio-reversa/internal/platform/config"
	"studio-reversa/internal/platform/httpkit"
	webassets "studio-reversa/web"
)

var version = "1.0.0"

func main() {
	extractTarget := flag.String("extract", "", "Executa extracao direta de pasta, zip, binario, git ou url e encerra")
	extractSlug := flag.String("slug", "app-alvo", "Slug para o pacote gerado pelo modo --extract")
	extractTipo := flag.String("tipo", "pasta", "Tipo de origem: pasta|zip|github|url|binario|electron|tauri|apk|ipa")
	extractOut := flag.String("out", "./out/spec-gerada", "Diretorio de saida no modo --extract")
	noBrowser := flag.Bool("no-browser", false, "Nao abrir janela do navegador automaticamente no modo desktop")
	flag.Parse()

	cfg := config.Load()
	var logOut io.Writer = os.Stdout
	if isWindowsDesktopMode() && *extractTarget == "" {
		_ = os.MkdirAll(cfg.DataDir, 0o700)
		if lf, lerr := os.OpenFile(filepath.Join(cfg.DataDir, "studio-reversa.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600); lerr == nil {
			defer lf.Close()
			logOut = lf
		}
	}
	logger := slog.New(slog.NewJSONHandler(logOut, &slog.HandlerOptions{Level: slog.LevelInfo}))

	if *extractTarget == "" && isWindowsDesktopMode() && instanciaLocalAtiva(cfg.Port) {
		if !*noBrowser {
			abrirJanelaAppLocal("http://127.0.0.1:" + cfg.Port)
		}
		return
	}

	repo, err := extrator.NewRepository(cfg.DataDir)
	if err != nil {
		logger.Error("falha ao inicializar DATA_DIR", "erro", err)
		os.Exit(1)
	}
	svc := extrator.NewService(cfg, repo, logger)

	if *extractTarget != "" {
		job, res, err := svc.ExecutarDireto(context.Background(), extrator.PedidoReversa{
			Schema:            extrator.SchemaPedido,
			TipoOrigem:        *extractTipo,
			Referencia:        *extractTarget,
			SlugAlvo:          *extractSlug,
			BaseLegal:         "software_proprio",
			QuebrarVendorLock: true,
		}, *extractOut)
		if err != nil {
			logger.Error("extracao CLI falhou", "erro", err)
			os.Exit(1)
		}
		fmt.Printf("OK | slug=%s | arquivos=%d | rotas=%d | evidencias=%d | alertas_wcag=%d | constituicao=%s | zip=%s\n",
			job.Slug, job.ArquivosTotal, job.RotasTotal, job.EvidenciasTotal, job.AlertasWCAG, res.ConstituicaoPath, res.ZipPath)
		return
	}

	authStore, err := auth.NewStore(cfg.DataDir)
	if err != nil {
		logger.Error("falha ao inicializar store de autenticacao", "erro", err)
		os.Exit(1)
	}
	sessions, err := auth.NewSessionManager(cfg.DataDir, cfg.SessionSecret)
	if err != nil {
		logger.Error("falha ao inicializar gerenciador de sessoes", "erro", err)
		os.Exit(1)
	}
	authMW := auth.NewMiddleware(authStore, sessions, cfg.Mode, cfg.RequireAuthLocal)
	authHandler := auth.NewHandler(authStore, sessions, cfg.LauncherURL)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		httpkit.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "version": version})
	})
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, _ *http.Request) {
		httpkit.WriteJSON(w, http.StatusOK, map[string]string{"ready": "true", "mode": cfg.Mode})
	})
	authHandler.RegisterRoutes(mux, authMW)

	h := extrator.NewHandler(svc)
	h.RegisterRoutes(mux, authMW)

	fileServer := http.FileServer(http.FS(webassets.FS))
	mux.Handle("/", fileServer)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpkit.MiddlewareChain(mux, logger),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("Studio Reversa iniciado", "port", cfg.Port, "mode", cfg.Mode, "version", version)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("erro no servidor HTTP", "erro", err)
			stop()
		}
	}()

	if isWindowsDesktopMode() && !*noBrowser {
		go func() {
			for i := 0; i < 30; i++ {
				if instanciaLocalAtiva(cfg.Port) {
					abrirJanelaAppLocal("http://127.0.0.1:" + cfg.Port)
					return
				}
				time.Sleep(100 * time.Millisecond)
			}
		}()
	}

	<-ctx.Done()
	shCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shCtx)
	svc.Wait()
	logger.Info("Studio Reversa encerrado com seguranca")
}
