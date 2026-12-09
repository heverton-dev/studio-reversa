package capabilities

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Report descreve o modo de operacao e quais motores estao instalados no host/container.
type Report struct {
	Mode         string   `json:"mode"`
	PermiteLocal bool     `json:"permite_local"`
	TotalAtivos  int      `json:"total_ativos"`
	Engines      []Engine `json:"engines"`
}

// Engine representa um motor analisador disponivel ou ausente.
type Engine struct {
	ID         string `json:"id"`
	Nome       string `json:"nome"`
	Disponivel bool   `json:"disponivel"`
	Origem     string `json:"origem,omitempty"`
}

// Detect inspeciona o ambiente atual e retorna o inventario real dos motores forenses.
func Detect(mode, craftOverride string) Report {
	gitPath := lookAny("git", "git.exe")
	chromiumPath := resolveChromium()
	r2Path := lookAny("r2", "radare2", "rabin2", "r2.exe")
	ghidraPath := resolveGhidra()
	binutilsPath := lookAny("objdump", "readelf", "strings", "objdump.exe")
	pythonPath := lookAny("python3", "python", "python.exe")
	nodePath := lookAny("node", "node.exe")
	asarPath := lookAny("asar", "asar.cmd")
	jadxPath := lookAny("jadx", "jadx.bat")
	apktoolPath := lookAny("apktool", "apktool.bat")
	sqlitePath := lookAny("sqlite3", "sqlite3.exe")
	craftPath := resolveCraft(craftOverride)
	cdpOrigin := ""
	if nodePath != "" && chromiumPath != "" {
		cdpOrigin = nodePath + " + " + chromiumPath
	}

	engines := []Engine{
		{ID: "go_ast", Nome: "Parser AST Nativo Go", Disponivel: true, Origem: "stdlib go/parser"},
		{ID: "ts_js_multistack", Nome: "Extrator Multi-Stack TS • React • Next • Vue • Supabase", Disponivel: true, Origem: "motor forense Go"},
		{ID: "web_wcag", Nome: "Design System Pixel + Forense WCAG AAA", Disponivel: true, Origem: "motor matematico Go"},
		{ID: "sql_rls", Nome: "Extrator SQL • FKs • Triggers • RPCs • Policies RLS", Disponivel: true, Origem: combineOrigin("motor SQL Go", sqlitePath)},
		{ID: "sbom_security", Nome: "Auditor SBOM Multi-Linguagem • Auth • Superficie de Risco", Disponivel: true, Origem: "motor SBOM/Sec Go"},
		{ID: "binary_forensic", Nome: "Forense PE • ELF • Mach-O + Entropia Shannon", Disponivel: true, Origem: "stdlib debug/* + Shannon"},
		{ID: "chromium_dom", Nome: "Chromium Headless SPA • DOM & JS Bundle Scraper", Disponivel: chromiumPath != "", Origem: chromiumPath},
		{ID: "cdp_network_tracer", Nome: "Chromium CDP • Captura Rede/XHR/WS Runtime", Disponivel: cdpOrigin != "", Origem: cdpOrigin},
		{ID: "ghidra_headless", Nome: "Ghidra Headless Decompiler (C)", Disponivel: ghidraPath != "", Origem: ghidraPath},
		{ID: "radare2_disasm", Nome: "Radare2 Disassembler & Pseudocodigo (pdc)", Disponivel: r2Path != "", Origem: r2Path},
		{ID: "gnu_binutils", Nome: "GNU Binutils • Objdump • Symbols • Magic File", Disponivel: binutilsPath != "", Origem: binutilsPath},
		{ID: "python_ast_pe", Nome: "Python 3 AST • PEFile • OLETools Forensic", Disponivel: pythonPath != "", Origem: pythonPath},
		{ID: "electron_asar", Nome: "Desempacotador Electron ASAR & Node Runtime", Disponivel: asarPath != "" || nodePath != "", Origem: firstNonEmpty(asarPath, nodePath)},
		{ID: "jadx_dex", Nome: "JADX Descompilador Android DEX -> Java/Kotlin", Disponivel: jadxPath != "", Origem: jadxPath},
		{ID: "apktool_res", Nome: "APKTool Decodificador AndroidManifest & Resources", Disponivel: apktoolPath != "", Origem: apktoolPath},
		{ID: "git", Nome: "Ingestor Git Clone Profundo", Disponivel: gitPath != "", Origem: gitPath},
	}
	if craftPath != "" {
		engines = append(engines, Engine{ID: "craft_cli", Nome: "Craft Anything CLI", Disponivel: true, Origem: craftPath})
	}

	ativos := 0
	for _, e := range engines {
		if e.Disponivel {
			ativos++
		}
	}

	return Report{
		Mode:         mode,
		PermiteLocal: mode == "local",
		TotalAtivos:  ativos,
		Engines:      engines,
	}
}

func lookAny(names ...string) string {
	for _, n := range names {
		if p, err := exec.LookPath(n); err == nil {
			return p
		}
	}
	return ""
}

func resolveChromium() string {
	if env := strings.TrimSpace(os.Getenv("CHROME_BIN")); env != "" {
		if _, err := os.Stat(env); err == nil {
			return env
		}
	}
	if p := lookAny("chromium-browser", "chromium", "google-chrome", "chrome", "chrome.exe"); p != "" {
		return p
	}
	winChrome := filepath.Join("C:\\Program Files", "Google", "Chrome", "Application", "chrome.exe")
	if _, err := os.Stat(winChrome); err == nil {
		return winChrome
	}
	return ""
}

func resolveGhidra() string {
	if env := strings.TrimSpace(os.Getenv("GHIDRA_HEADLESS")); env != "" {
		if _, err := os.Stat(env); err == nil {
			return env
		}
	}
	if p := lookAny("analyzeHeadless", "analyzeHeadless.bat"); p != "" {
		return p
	}
	for _, cand := range []string{"/opt/ghidra/support/analyzeHeadless", "/usr/local/bin/analyzeHeadless"} {
		if _, err := os.Stat(cand); err == nil {
			return cand
		}
	}
	return ""
}

func resolveCraft(override string) string {
	if s := strings.TrimSpace(override); s != "" {
		if _, err := os.Stat(s); err == nil {
			return s
		}
	}
	if p := lookAny("craft-anything-cli.exe", "craft-anything-cli"); p != "" {
		return p
	}
	padrao := filepath.Join("C:\\Program Files", "Craft Anything", "craft-anything-cli.exe")
	if _, err := os.Stat(padrao); err == nil {
		return padrao
	}
	return ""
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func combineOrigin(base, extra string) string {
	if extra == "" {
		return base
	}
	return base + " + " + extra
}
