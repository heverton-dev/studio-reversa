package extrator

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"studio-reversa/internal/platform/errs"
	"studio-reversa/internal/platform/httpkit"
)

const (
	maxZipExtractBytes = 256 << 20 // 256 MiB limite contra zip bomb
	maxWebBodyBytes    = 8 << 20   // 8 MiB por pagina HTML/CSS/JS
)

type preparedSource struct {
	WorkDir     string
	CleanupFunc func()
	Amostra     []byte
	CraftJSON   []byte
}

func prepararFonte(ctx context.Context, mode, craftOverride string, p PedidoReversa, uploadPath string) (*preparedSource, error) {
	switch p.TipoOrigem {
	case "pasta":
		if mode != "local" {
			return nil, fmt.Errorf("leitura de pasta local desabilitada no modo vps: %w", errs.ErrForbidden)
		}
		info, err := os.Stat(p.Referencia)
		if err != nil || !info.IsDir() {
			return nil, fmt.Errorf("pasta nao encontrada %q: %w", p.Referencia, errs.ErrValidation)
		}
		craftOut := tentarCraftCLI(ctx, craftOverride, p.Referencia)
		return &preparedSource{
			WorkDir:     p.Referencia,
			CleanupFunc: func() {},
			CraftJSON:   craftOut,
		}, nil

	case "zip", "apk", "ipa", "electron", "tauri":
		srcFile := uploadPath
		if srcFile == "" {
			if mode != "local" {
				return nil, fmt.Errorf("arquivo de upload obrigatorio no modo vps: %w", errs.ErrValidation)
			}
			srcFile = p.Referencia
		}
		info, err := os.Stat(srcFile)
		if err != nil {
			return nil, fmt.Errorf("arquivo nao encontrado %q: %w", srcFile, errs.ErrValidation)
		}
		tmpDir, err := os.MkdirTemp("", "reversa-zip-*")
		if err != nil {
			return nil, err
		}
		cleanup := func() { _ = os.RemoveAll(tmpDir) }
		if info.IsDir() {
			cleanup()
			return &preparedSource{WorkDir: srcFile, CleanupFunc: func() {}, CraftJSON: tentarCraftCLI(ctx, craftOverride, srcFile)}, nil
		}

		ext := strings.ToLower(filepath.Ext(srcFile))
		if p.TipoOrigem == "apk" || ext == ".apk" {
			enriquecerAPK(ctx, srcFile, tmpDir)
		}

		if err := extrairZipSeguro(srcFile, tmpDir); err != nil {
			dst := filepath.Join(tmpDir, filepath.Base(srcFile))
			if cpErr := copiarArquivoLimitado(srcFile, dst, maxZipExtractBytes); cpErr != nil {
				cleanup()
				return nil, fmt.Errorf("falha ao ingerir pacote: %w", err)
			}
		}

		enriquecerASARRecursivo(ctx, tmpDir)

		amostra := lerAmostra(srcFile)
		return &preparedSource{
			WorkDir:     tmpDir,
			CleanupFunc: cleanup,
			Amostra:     amostra,
			CraftJSON:   tentarCraftCLI(ctx, craftOverride, tmpDir),
		}, nil

	case "binario":
		srcFile := uploadPath
		if srcFile == "" {
			if mode != "local" {
				return nil, fmt.Errorf("upload do binario obrigatorio no modo vps: %w", errs.ErrValidation)
			}
			srcFile = p.Referencia
		}
		if _, err := os.Stat(srcFile); err != nil {
			return nil, fmt.Errorf("binario nao localizado %q: %w", srcFile, errs.ErrValidation)
		}
		tmpDir, err := os.MkdirTemp("", "reversa-bin-*")
		if err != nil {
			return nil, err
		}
		cleanup := func() { _ = os.RemoveAll(tmpDir) }
		dst := filepath.Join(tmpDir, filepath.Base(srcFile))
		if err := copiarArquivoLimitado(srcFile, dst, maxZipExtractBytes); err != nil {
			cleanup()
			return nil, err
		}
		return &preparedSource{
			WorkDir:     tmpDir,
			CleanupFunc: cleanup,
			Amostra:     lerAmostra(dst),
			CraftJSON:   tentarCraftCLI(ctx, craftOverride, dst),
		}, nil

	case "github":
		if !strings.HasPrefix(strings.ToLower(p.Referencia), "https://") {
			return nil, fmt.Errorf("repositorio git deve usar https://: %w", errs.ErrValidation)
		}
		gitBin, err := exec.LookPath("git")
		if err != nil {
			return nil, fmt.Errorf("git nao instalado no ambiente: %w", errs.ErrPreconditionFailed)
		}
		tmpDir, err := os.MkdirTemp("", "reversa-git-*")
		if err != nil {
			return nil, err
		}
		cleanup := func() { _ = os.RemoveAll(tmpDir) }
		cctx, cancel := context.WithTimeout(ctx, 120*time.Second)
		defer cancel()
		cmd := exec.CommandContext(cctx, gitBin, "clone", "--depth", "1", p.Referencia, tmpDir)
		if out, err := cmd.CombinedOutput(); err != nil {
			cleanup()
			return nil, fmt.Errorf("git clone falhou: %v (%s)", err, strings.TrimSpace(string(out)))
		}
		return &preparedSource{
			WorkDir:     tmpDir,
			CleanupFunc: cleanup,
			CraftJSON:   tentarCraftCLI(ctx, craftOverride, tmpDir),
		}, nil

	case "url":
		if !strings.HasPrefix(strings.ToLower(p.Referencia), "http://") && !strings.HasPrefix(strings.ToLower(p.Referencia), "https://") {
			return nil, fmt.Errorf("url invalida: %w", errs.ErrValidation)
		}
		tmpDir, err := os.MkdirTemp("", "reversa-web-*")
		if err != nil {
			return nil, err
		}
		cleanup := func() { _ = os.RemoveAll(tmpDir) }
		if err := coletarSuperficieWeb(ctx, p.Referencia, tmpDir, mode == "local"); err != nil {
			cleanup()
			return nil, err
		}
		return &preparedSource{
			WorkDir:     tmpDir,
			CleanupFunc: cleanup,
		}, nil
	}

	return nil, fmt.Errorf("tipo de origem nao suportado: %w", errs.ErrValidation)
}

func enriquecerAPK(ctx context.Context, apkFile, tmpDir string) {
	if apktool, err := exec.LookPath("apktool"); err == nil {
		cctx, cancel := context.WithTimeout(ctx, 75*time.Second)
		_ = exec.CommandContext(cctx, apktool, "d", "-f", "-s", "-o", filepath.Join(tmpDir, "_apktool_res"), apkFile).Run()
		cancel()
	}
	if jadx, err := exec.LookPath("jadx"); err == nil {
		cctx, cancel := context.WithTimeout(ctx, 90*time.Second)
		_ = exec.CommandContext(cctx, jadx, "--no-res", "-d", filepath.Join(tmpDir, "_jadx_src"), apkFile).Run()
		cancel()
	}
}

func enriquecerASARRecursivo(ctx context.Context, rootDir string) {
	asarBin, err := exec.LookPath("asar")
	if err != nil {
		return
	}
	var asars []string
	_ = filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr == nil && !d.IsDir() && strings.HasSuffix(strings.ToLower(d.Name()), ".asar") {
			asars = append(asars, path)
		}
		return nil
	})
	for i, a := range asars {
		if i >= 3 {
			break
		}
		cctx, cancel := context.WithTimeout(ctx, 45*time.Second)
		dst := filepath.Join(rootDir, fmt.Sprintf("_unpacked_asar_%02d", i+1))
		_ = exec.CommandContext(cctx, asarBin, "extract", a, dst).Run()
		cancel()
	}
}

func extrairZipSeguro(srcZip, destDir string) error {
	r, err := zip.OpenReader(srcZip)
	if err != nil {
		return err
	}
	defer r.Close()

	root, err := os.OpenRoot(destDir)
	if err != nil {
		return err
	}
	defer root.Close()

	var totalLido int64
	for _, f := range r.File {
		rel := filepath.ToSlash(filepath.Clean(f.Name))
		rel = strings.TrimPrefix(rel, "/")
		if rel == "." || rel == "" || strings.HasPrefix(rel, "../") || strings.Contains(rel, "/../") {
			return fmt.Errorf("entrada zip suspeita (ZipSlip bloqueado): %s", f.Name)
		}
		if f.FileInfo().IsDir() {
			_ = mkdirAllRoot(root, rel)
			continue
		}
		if dir := filepath.ToSlash(filepath.Dir(rel)); dir != "." {
			if err := mkdirAllRoot(root, dir); err != nil {
				return err
			}
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		outFile, err := root.Create(rel)
		if err != nil {
			_ = rc.Close()
			return err
		}
		n, err := io.Copy(outFile, io.LimitReader(rc, maxZipExtractBytes-totalLido+1))
		_ = rc.Close()
		_ = outFile.Close()
		totalLido += n
		if totalLido > maxZipExtractBytes {
			return fmt.Errorf("limite de extracao excedido (%d bytes)", maxZipExtractBytes)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func mkdirAllRoot(root *os.Root, rel string) error {
	parts := strings.Split(filepath.ToSlash(rel), "/")
	cur := ""
	for _, p := range parts {
		if p == "" || p == "." {
			continue
		}
		if cur == "" {
			cur = p
		} else {
			cur = cur + "/" + p
		}
		if err := root.Mkdir(cur, 0o755); err != nil && !os.IsExist(err) {
			return err
		}
	}
	return nil
}

func coletarSuperficieWeb(ctx context.Context, rawURL, outDir string, permitirLocal bool) error {
	client := httpkit.NewSafeHTTPClient(25*time.Second, permitirLocal)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "StudioReversa/2.0 (+ExtremeSpecExtractor)")
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("falha ao acessar %s: %w", rawURL, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxWebBodyBytes))
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(outDir, "index.html"), body, 0o600); err != nil {
		return err
	}

	htmlColetado := string(body)
	if domRendered := tentarDumpDOMChromium(ctx, rawURL); len(domRendered) > 0 {
		_ = os.WriteFile(filepath.Join(outDir, "rendered_dom.html"), domRendered, 0o600)
		htmlColetado = htmlColetado + "\n" + string(domRendered)
	}
	_, _ = capturarRedeDinamicaCDP(ctx, rawURL, outDir)

	baseURL := req.URL
	hrefs := extrairLinksCSS(htmlColetado)
	for i, href := range hrefs {
		if i >= 10 {
			break
		}
		u, err := baseURL.Parse(href)
		if err != nil || !strings.EqualFold(u.Host, baseURL.Host) {
			continue
		}
		if data := fetchAssetSameHost(ctx, client, u.String(), 3<<20); len(data) > 0 {
			_ = os.WriteFile(filepath.Join(outDir, fmt.Sprintf("style_%02d.css", i+1)), data, 0o600)
		}
	}

	scripts := extrairLinksJS(htmlColetado)
	for i, src := range scripts {
		if i >= 8 {
			break
		}
		u, err := baseURL.Parse(src)
		if err != nil || !strings.EqualFold(u.Host, baseURL.Host) {
			continue
		}
		if data := fetchAssetSameHost(ctx, client, u.String(), 3<<20); len(data) > 0 {
			_ = os.WriteFile(filepath.Join(outDir, fmt.Sprintf("bundle_%02d.js", i+1)), data, 0o600)
		}
	}

	for _, metaPath := range []string{"/manifest.webmanifest", "/manifest.json", "/robots.txt", "/openapi.json", "/swagger.json"} {
		if u, err := baseURL.Parse(metaPath); err == nil {
			if data := fetchAssetSameHost(ctx, client, u.String(), 1<<20); len(data) > 0 {
				trimmed := strings.TrimSpace(string(data))
				if !strings.HasPrefix(trimmed, "<!DOCTYPE") && !strings.HasPrefix(trimmed, "<html") {
					_ = os.WriteFile(filepath.Join(outDir, strings.TrimPrefix(metaPath, "/")), data, 0o600)
				}
			}
		}
	}
	return nil
}

func tentarDumpDOMChromium(ctx context.Context, rawURL string) []byte {
	bin := strings.TrimSpace(os.Getenv("CHROME_BIN"))
	if bin == "" {
		for _, cand := range []string{"chromium-browser", "chromium", "google-chrome"} {
			if p, err := exec.LookPath(cand); err == nil {
				bin = p
				break
			}
		}
	}
	if bin == "" {
		return nil
	}
	cctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(cctx, bin,
		"--headless=new",
		"--no-sandbox",
		"--disable-gpu",
		"--disable-dev-shm-usage",
		"--virtual-time-budget=6000",
		"--dump-dom",
		rawURL,
	)
	out, err := cmd.Output()
	if err != nil || len(out) < 64 {
		return nil
	}
	if len(out) > maxWebBodyBytes {
		return out[:maxWebBodyBytes]
	}
	return out
}

func fetchAssetSameHost(ctx context.Context, client *http.Client, targetURL string, maxBytes int64) []byte {
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil
	}
	resp, err := client.Do(r)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil
	}
	data, _ := io.ReadAll(io.LimitReader(resp.Body, maxBytes))
	return data
}

func extrairLinksCSS(html string) []string {
	var out []string
	seen := make(map[string]struct{})
	lower := strings.ToLower(html)
	pos := 0
	for {
		idx := strings.Index(lower[pos:], "<link")
		if idx < 0 {
			break
		}
		end := strings.Index(lower[pos+idx:], ">")
		if end < 0 {
			break
		}
		tag := html[pos+idx : pos+idx+end]
		if strings.Contains(strings.ToLower(tag), "stylesheet") {
			if h := extractAttr(tag, "href"); h != "" {
				if _, ok := seen[h]; !ok {
					seen[h] = struct{}{}
					out = append(out, h)
				}
			}
		}
		pos += idx + end + 1
	}
	return out
}

func extrairLinksJS(html string) []string {
	var out []string
	seen := make(map[string]struct{})
	lower := strings.ToLower(html)
	pos := 0
	for {
		idx := strings.Index(lower[pos:], "<script")
		if idx < 0 {
			break
		}
		end := strings.Index(lower[pos+idx:], ">")
		if end < 0 {
			break
		}
		tag := html[pos+idx : pos+idx+end]
		if src := extractAttr(tag, "src"); src != "" {
			if _, ok := seen[src]; !ok {
				seen[src] = struct{}{}
				out = append(out, src)
			}
		}
		pos += idx + end + 1
	}
	return out
}

func extractAttr(tag, attr string) string {
	lower := strings.ToLower(tag)
	key := attr + "="
	idx := strings.Index(lower, key)
	if idx < 0 {
		return ""
	}
	rest := strings.TrimSpace(tag[idx+len(key):])
	if len(rest) == 0 {
		return ""
	}
	q := rest[0]
	if q == '"' || q == '\'' {
		end := strings.IndexByte(rest[1:], q)
		if end >= 0 {
			return rest[1 : 1+end]
		}
	}
	return ""
}

func tentarCraftCLI(ctx context.Context, override, alvo string) []byte {
	bin := strings.TrimSpace(override)
	if bin == "" {
		if p, err := exec.LookPath("craft-anything-cli.exe"); err == nil {
			bin = p
		} else if p, err := exec.LookPath("craft-anything-cli"); err == nil {
			bin = p
		}
	}
	if bin == "" {
		return nil
	}
	cctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, bin, "--deep", "--json", "triage", "--target", alvo).CombinedOutput()
	if err != nil {
		return nil
	}
	return out
}

func lerAmostra(path string) []byte {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	buf := make([]byte, 512)
	n, _ := f.Read(buf)
	return buf[:n]
}

func copiarArquivoLimitado(src, dst string, limit int64) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer out.Close()
	n, err := io.Copy(out, io.LimitReader(in, limit+1))
	if n > limit {
		return fmt.Errorf("arquivo excede o limite de %d bytes", limit)
	}
	return err
}

func isIgnoredDir(name string, st fs.DirEntry) bool {
	if !st.IsDir() {
		return false
	}
	switch name {
	case ".git", "node_modules", ".backups", ".worktrees", "dist", "build", ".venv", "__pycache__", "out", ".next":
		return true
	default:
		return false
	}
}
