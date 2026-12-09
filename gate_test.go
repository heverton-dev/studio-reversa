//go:build gate

package main_test

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode"
)

type strictManifest struct {
	Schema     string           `json:"schema"`
	Slug       string           `json:"slug"`
	Name       string           `json:"name"`
	Version    string           `json:"version"`
	Category   string           `json:"category"`
	Tags       []string         `json:"tags"`
	API        map[string]any   `json:"api"`
	Scopes     []map[string]any `json:"scopes"`
	Operations []map[string]any `json:"operations"`
	Schemas    map[string]any   `json:"schemas"`
	MCP        map[string]any   `json:"mcp"`
	Codemode   map[string]any   `json:"codemode"`
}

var (
	reHexCor     = regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b`)
	reBorderLeft = regexp.MustCompile(`border-left\s*:\s*([2-9]|[1-9]\d+)px`)
)

func TestStudioAppManifestStrict(t *testing.T) {
	raw, err := os.ReadFile("studio-app.json")
	if err != nil {
		t.Fatalf("ler studio-app.json: %v", err)
	}
	var m strictManifest
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		t.Fatalf("studio-app.json invalido: %v", err)
	}
	if m.Slug != "studio-reversa" || m.Name != "Studio Reversa" || strings.Contains(m.Category, " ") {
		t.Fatalf("taxonomia invalida: slug=%q name=%q category=%q", m.Slug, m.Name, m.Category)
	}
}

func TestDockerStackContractsV8(t *testing.T) {
	raw, err := os.ReadFile("docker-stack.yml")
	if err != nil {
		t.Fatalf("ler docker-stack.yml: %v", err)
	}
	s := string(raw)
	for _, req := range []string{
		"traefik.enable=true",
		"studio-reversa.hevertonperes.org",
		"tls=true",
		"letsencryptresolver",
		"loadbalancer.server.port=8080",
		"network_conexao",
		"node.role == manager",
	} {
		if !strings.Contains(s, req) {
			t.Errorf("docker-stack.yml sem diretiva obrigatoria: %s", req)
		}
	}
	for _, forbidden := range []string{"ADMIN_USER", "ADMIN_PASS"} {
		if strings.Contains(s, forbidden) {
			t.Errorf("docker-stack.yml nao deve conter credencial ou fallback exposto: %s", forbidden)
		}
	}
}

func TestWebQualityGatesV8(t *testing.T) {
	err := filepath.WalkDir("web", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		norm := filepath.ToSlash(path)
		if !strings.HasSuffix(norm, ".html") && !strings.HasSuffix(norm, ".js") && !strings.HasSuffix(norm, ".css") {
			return nil
		}
		raw, rErr := os.ReadFile(path)
		if rErr != nil {
			return rErr
		}
		s := string(raw)
		for _, bad := range []string{"alert(", "confirm(", "prompt(", "onclick=", "onsubmit="} {
			if strings.Contains(s, bad) {
				t.Errorf("padrao JS proibido %s em %s", bad, norm)
			}
		}
		if strings.Contains(s, "\u2014") {
			t.Errorf("travessao proibido (AC-SEP-001) em %s", norm)
		}
		for _, r := range s {
			if unicode.In(r, unicode.So) && r >= 0x2600 {
				t.Errorf("emoji ou simbolo proibido U+%04X em %s", r, norm)
			}
		}
		if norm != "web/tokens/tokens.css" && (strings.HasSuffix(norm, ".css") || strings.HasSuffix(norm, ".html")) {
			if m := reHexCor.FindString(s); m != "" {
				t.Errorf("hex literal proibido %s fora de web/tokens/tokens.css em %s", m, norm)
			}
			if reBorderLeft.MatchString(s) {
				t.Errorf("border-left espessa proibida (Lei 9) em %s", norm)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("varredura web/: %v", err)
	}

	idxRaw, err := os.ReadFile(filepath.Join("web", "index.html"))
	if err != nil {
		t.Fatalf("ler web/index.html: %v", err)
	}
	idx := string(idxRaw)
	for _, req := range []string{"widget.js", "data-app=\"studio-reversa\"", "app-botnav", "app-credits", "Licença MIT", "Heverton Eduardo Peres", "data-kf-launcher"} {
		if !strings.Contains(idx, req) {
			t.Errorf("contrato obrigatorio ausente em web/index.html: %s", req)
		}
	}
}

func TestVersionSyncUniversal(t *testing.T) {
	vRaw, err := os.ReadFile("VERSION")
	if err != nil {
		t.Fatalf("ler VERSION: %v", err)
	}
	ver := strings.TrimSpace(string(vRaw))
	if ver == "" {
		t.Fatal("VERSION vazia")
	}

	mRaw, err := os.ReadFile("studio-app.json")
	if err != nil {
		t.Fatalf("ler studio-app.json: %v", err)
	}
	var m strictManifest
	if err := json.Unmarshal(mRaw, &m); err != nil {
		t.Fatalf("parse studio-app.json: %v", err)
	}
	if m.Version != ver {
		t.Errorf("versao divergente em studio-app.json: %q != VERSION %q", m.Version, ver)
	}

	swRaw, err := os.ReadFile(filepath.Join("web", "sw.js"))
	if err != nil {
		t.Fatalf("ler web/sw.js: %v", err)
	}
	if !strings.Contains(string(swRaw), "studio-reversa-v"+ver) {
		t.Errorf("CACHE_NAME em web/sw.js nao contem studio-reversa-v%s", ver)
	}

	wrRaw, err := os.ReadFile(filepath.Join("cmd", "server", "winres", "winres.json"))
	if err != nil {
		t.Fatalf("ler winres.json: %v", err)
	}
	if !strings.Contains(string(wrRaw), `"`+ver+`.0"`) {
		t.Errorf("winres.json sem versao %s.0", ver)
	}
}

func TestPWAAssetsComplete(t *testing.T) {
	reqs := []string{
		"web/manifest.webmanifest",
		"web/sw.js",
		"web/icon-192.png",
		"web/icon-512.png",
		"web/apple-touch-icon.png",
		"web/favicon.svg",
		"web/icon.svg",
	}
	for _, p := range reqs {
		st, err := os.Stat(p)
		if err != nil || st.Size() == 0 {
			t.Errorf("asset PWA obrigatorio ausente ou vazio: %s", p)
		}
	}
}

func TestSpecCopyPresent(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("docs", "spec_suite_studio_apps_v8.md"))
	if err != nil {
		t.Fatalf("copia obrigatoria docs/spec_suite_studio_apps_v8.md ausente: %v", err)
	}
	s := string(raw)
	for _, ac := range []string{"AC-PKG-UNIVERSAL-001", "AC-VERSION-SYNC-001", "AC-SPEC-COPY-001", "AC-LICENSE-001"} {
		if !strings.Contains(s, ac) {
			t.Errorf("copia da spec V8 desatualizada (falta %s)", ac)
		}
	}
}

func TestLicensePresent(t *testing.T) {
	raw, err := os.ReadFile("LICENSE")
	if err != nil {
		t.Fatalf("arquivo obrigatorio LICENSE ausente na raiz: %v", err)
	}
	s := string(raw)
	for _, req := range []string{"MIT License", "Heverton Eduardo Peres"} {
		if !strings.Contains(s, req) {
			t.Errorf("LICENSE incompleto (esperado %q)", req)
		}
	}
}
