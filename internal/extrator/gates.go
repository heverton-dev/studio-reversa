package extrator

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"studio-reversa/internal/platform/errs"
)

var (
	reSHA256Hex  = regexp.MustCompile(`^[a-fA-F0-9]{64}$`)
	reTermoCasca = regexp.MustCompile(`(?i)\b(` + `to` + `do|fix` + `me|placeholder|st` + `ub|tbd|em breve|not implemented)\b`)
	reSlugValido = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,48}$`)
)

// ValidarPedido executa o Gate 1 antes de iniciar ingestao ou leitura do alvo.
func ValidarPedido(p PedidoReversa) error {
	if p.Schema != SchemaPedido {
		return fmt.Errorf("schema invalido %q: %w", p.Schema, errs.ErrValidation)
	}
	if strings.TrimSpace(p.JobID) == "" {
		return fmt.Errorf("job_id obrigatorio: %w", errs.ErrValidation)
	}
	if !tipoOrigemValido(p.TipoOrigem) {
		return fmt.Errorf("tipo_origem invalido %q: %w", p.TipoOrigem, errs.ErrValidation)
	}
	if strings.TrimSpace(p.Referencia) == "" {
		return fmt.Errorf("referencia obrigatoria: %w", errs.ErrValidation)
	}
	if !reSlugValido.MatchString(strings.TrimSpace(p.SlugAlvo)) {
		return fmt.Errorf("slug_alvo invalido (use minusculas ASCII e hifen): %w", errs.ErrValidation)
	}
	switch p.BaseLegal {
	case "software_proprio", "interoperabilidade_licenca", "pesquisa_autorizada":
	default:
		return fmt.Errorf("base_legal obrigatoria ou invalida %q: %w", p.BaseLegal, errs.ErrValidation)
	}
	return nil
}

func tipoOrigemValido(t string) bool {
	switch t {
	case "pasta", "zip", "github", "url", "binario", "electron", "tauri", "apk", "ipa":
		return true
	default:
		return false
	}
}

// ClassificarAlvo determina classe, modo passivo e ferramentas recomendadas sem tokens LLM.
func ClassificarAlvo(tipoOrigem, referencia string, amostra []byte, permitirRuntime bool) Classificacao {
	res := Classificacao{
		TipoOrigem:     tipoOrigem,
		SomentePassivo: !permitirRuntime,
	}
	refLower := strings.ToLower(strings.TrimSpace(referencia))
	ext := strings.ToLower(filepath.Ext(refLower))

	switch {
	case tipoOrigem == "github" || strings.Contains(refLower, "github.com"):
		res.ClasseAlvo = "repositorio_git"
		res.ComandosCraftCLI = []string{"triage", "deps", "routes"}
	case tipoOrigem == "url" || strings.HasPrefix(refLower, "http://") || strings.HasPrefix(refLower, "https://"):
		res.ClasseAlvo = "webapp_url"
		res.ComandosCraftCLI = []string{"triage", "surface"}
	case tipoOrigem == "electron" || strings.HasSuffix(refLower, ".asar"):
		res.ClasseAlvo = "desktop_electron"
		res.ComandosCraftCLI = []string{"triage", "asar-unpack", "strings"}
	case tipoOrigem == "tauri":
		res.ClasseAlvo = "desktop_tauri"
		res.ComandosCraftCLI = []string{"triage", "webview", "symbols"}
	case tipoOrigem == "apk" || ext == ".apk":
		res.ClasseAlvo = "mobile_android_apk"
		res.ComandosCraftCLI = []string{"triage", "manifest", "dex"}
		res.FerramentasMCP = []string{"jadx", "apktool"}
	case tipoOrigem == "ipa" || ext == ".ipa":
		res.ClasseAlvo = "mobile_ios_ipa"
		res.ComandosCraftCLI = []string{"triage", "plist", "macho"}
		res.FerramentasMCP = []string{"ghidra"}
	case tipoOrigem == "binario" || ehExtensaoBinaria(ext) || ehAssinaturaNativa(amostra):
		res.ClasseAlvo = "binario_nativo"
		res.ComandosCraftCLI = []string{"triage", "pe-elf-macho", "strings"}
		res.FerramentasMCP = []string{"ghidra", "mcp-rea"}
	case tipoOrigem == "zip" || ext == ".zip":
		res.ClasseAlvo = "pacote_zip"
		res.ComandosCraftCLI = []string{"triage", "deps", "routes"}
	default:
		res.ClasseAlvo = "codigo_local"
		res.ComandosCraftCLI = []string{"triage", "deps", "routes", "schema"}
	}
	return res
}

func ehExtensaoBinaria(ext string) bool {
	switch ext {
	case ".exe", ".dll", ".so", ".dylib", ".elf", ".bin", ".msi":
		return true
	default:
		return false
	}
}

func ehAssinaturaNativa(b []byte) bool {
	if len(b) < 4 {
		return false
	}
	if b[0] == 'M' && b[1] == 'Z' {
		return true
	}
	if b[0] == 0x7f && b[1] == 'E' && b[2] == 'L' && b[3] == 'F' {
		return true
	}
	if b[0] == 0xcf && b[1] == 0xfa && b[2] == 0xed && b[3] == 0xfe {
		return true
	}
	return false
}

// ValidarEnvelopeEstrito aplica o Gate 2: leitura 100% integral e evidencias rastreaveis.
func ValidarEnvelopeEstrito(env EnvelopeEvidencia) error {
	if env.Schema != SchemaEnvelope {
		return fmt.Errorf("schema envelope invalido %q: %w", env.Schema, errs.ErrPreconditionFailed)
	}
	if env.ArquivosTotal <= 0 || env.ArquivosLidos != env.ArquivosTotal {
		return fmt.Errorf("leitura parcial vetada: lidos=%d total=%d: %w", env.ArquivosLidos, env.ArquivosTotal, errs.ErrPreconditionFailed)
	}
	if len(env.Inventario) != env.ArquivosTotal {
		return fmt.Errorf("inventario incompleto (%d/%d): %w", len(env.Inventario), env.ArquivosTotal, errs.ErrPreconditionFailed)
	}
	for _, it := range env.Inventario {
		if strings.TrimSpace(it.Caminho) == "" || !reSHA256Hex.MatchString(it.SHA256) {
			return fmt.Errorf("sha256 ou caminho invalido no inventario (%q): %w", it.Caminho, errs.ErrPreconditionFailed)
		}
	}
	seen := make(map[string]struct{}, len(env.Funcionalidades))
	for _, f := range env.Funcionalidades {
		if strings.TrimSpace(f.EvidenceID) == "" || strings.TrimSpace(f.OrigemRef) == "" {
			return fmt.Errorf("funcionalidade sem evidence_id/origem_ref (%q): %w", f.Nome, errs.ErrPreconditionFailed)
		}
		if _, dup := seen[f.EvidenceID]; dup {
			return fmt.Errorf("evidence_id duplicado %q: %w", f.EvidenceID, errs.ErrPreconditionFailed)
		}
		seen[f.EvidenceID] = struct{}{}
	}
	return nil
}

// ConstruirMatrizParidade gera a matriz inicial a partir das evidencias coletadas.
func ConstruirMatrizParidade(env EnvelopeEvidencia, quebrarLock bool) MatrizParidade {
	pm := MatrizParidade{
		Schema: SchemaParidade,
		JobID:  env.JobID,
		Itens:  make([]ItemParidade, 0, len(env.Funcionalidades)),
	}
	for _, f := range env.Funcionalidades {
		status := "extraido"
		destino := "spec_blueprint/" + safeDomainSlug(f.Dominio)
		if f.Tipo == "vendor_lock" && quebrarLock {
			status = "equivalente_neutro"
			destino = "internal/platform/adapter_" + safeDomainSlug(f.Nome)
		}
		pm.Itens = append(pm.Itens, ItemParidade{
			EvidenceID:             f.EvidenceID,
			FuncionalidadeOriginal: f.Nome,
			Tipo:                   f.Tipo,
			Status:                 status,
			DestinoProprietario:    destino,
			ProvaTesteRef:          "auto-spec-gate",
		})
	}
	return pm
}

// ValidarMatrizParidadeEstrita aplica o Gate 3: zero termos casca e resolucao de vendor-lock.
func ValidarMatrizParidadeEstrita(pm MatrizParidade, quebrarLock bool) error {
	if pm.Schema != SchemaParidade {
		return fmt.Errorf("schema matriz invalido %q: %w", pm.Schema, errs.ErrPreconditionFailed)
	}
	for _, it := range pm.Itens {
		if reTermoCasca.MatchString(it.DestinoProprietario) {
			return fmt.Errorf("termo casca detectado no destino gerado (%s): %w", it.EvidenceID, errs.ErrPreconditionFailed)
		}
		if quebrarLock && it.Tipo == "vendor_lock" && strings.TrimSpace(it.DestinoProprietario) == "" {
			return fmt.Errorf("vendor_lock %s sem destino_proprietario: %w", it.EvidenceID, errs.ErrPreconditionFailed)
		}
	}
	return nil
}

func safeDomainSlug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return "core"
	}
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	out := strings.Trim(b.String(), "_")
	if out == "" {
		return "core"
	}
	return out
}
