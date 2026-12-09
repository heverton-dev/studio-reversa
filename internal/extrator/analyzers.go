package extrator

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var (
	reCSSVar       = regexp.MustCompile(`(--[a-zA-Z0-9_-]+)\s*:\s*([^;}\n]+)`)
	reHexLiteral   = regexp.MustCompile(`#[0-9a-fA-F]{6}\b`)
	reMediaQuery   = regexp.MustCompile(`@media\s*\(([^)]+)\)`)
	reKeyframes    = regexp.MustCompile(`@keyframes\s+([a-zA-Z0-9_-]+)`)
	reFontFamily   = regexp.MustCompile(`font-family\s*:\s*([^;}\n]+)`)
	reHandleRoute  = regexp.MustCompile(`\.(?:HandleFunc|Handle|Get|Post|Put|Delete|Patch)\(\s*"([^"]+)"\s*,\s*([a-zA-Z0-9_.]+)`)
	reCreateTable  = regexp.MustCompile(`(?is)CREATE\s+TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?([a-zA-Z0-9_."` + "`" + `]+)\s*\(([^;]+)\)`)
	reCreateIndex  = regexp.MustCompile(`(?im)CREATE\s+(?:UNIQUE\s+)?INDEX\s+(?:IF\s+NOT\s+EXISTS\s+)?([a-zA-Z0-9_]+)`)
	reExposePort   = regexp.MustCompile(`(?im)^\s*EXPOSE\s+(\d+)`)
	reVendorDomain = regexp.MustCompile(`https?://[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}(?:/[^\s"'<>]*)?`)
)

// ExecutarAnaliseCompleta varre 100% dos arquivos da fonte e constroi EnvelopeEvidencia + SpecIR v2.0.
func ExecutarAnaliseCompleta(p PedidoReversa, clas Classificacao, workDir string) (EnvelopeEvidencia, SpecIR, error) {
	inv, err := coletarInventarioIntegral(workDir)
	if err != nil {
		return EnvelopeEvidencia{}, SpecIR{}, err
	}

	env := EnvelopeEvidencia{
		Schema:        SchemaEnvelope,
		JobID:         p.JobID,
		ClasseAlvo:    clas.ClasseAlvo,
		ArquivosTotal: len(inv),
		ArquivosLidos: 0,
		Inventario:    inv,
	}

	ir := SpecIR{
		Schema:      SchemaSpecIR,
		JobID:       p.JobID,
		GeradoEmUTC: nowUTC(),
		Meta: SpecMeta{
			Slug:          p.SlugAlvo,
			ClasseAlvo:    clas.ClasseAlvo,
			ArquivosTotal: len(inv),
		},
		DesignSystem: SpecDesignSystem{
			TokensCSS: make(map[string]string),
		},
		Dominios: make(map[string][]SpecFato),
	}

	langSet := make(map[string]struct{})
	fwSet := make(map[string]struct{})
	pkgSet := make(map[string]struct{})
	modSet := make(map[string]struct{})
	paletaSet := make(map[string]struct{})
	fontSet := make(map[string]struct{})
	mediaSet := make(map[string]struct{})
	kfSet := make(map[string]struct{})
	envSet := make(map[string]struct{})
	portSet := make(map[string]struct{})
	bancoSet := make(map[string]struct{})
	structSet := make(map[string]struct{})
	authSet := make(map[string]struct{})
	roleSet := make(map[string]struct{})
	vendorSeen := make(map[string]struct{})
	fmtEspSet := make(map[string]struct{})
	edgeCount := make(map[string]int)
	var oversizes []string

	evCounter := 0
	addEv := func(tipo, dominio, nome, detalhe, ref, conf string) string {
		evCounter++
		id := fmt.Sprintf("EV-%04d", evCounter)
		if dominio == "" {
			dominio = "core"
		}
		env.Funcionalidades = append(env.Funcionalidades, Funcionalidade{
			EvidenceID: id,
			Tipo:       tipo,
			Dominio:    dominio,
			Nome:       nome,
			Detalhe:    detalhe,
			OrigemRef:  ref,
			Confianca:  conf,
		})
		ir.Dominios[dominio] = append(ir.Dominios[dominio], SpecFato{
			EvidenceID: id,
			Tipo:       tipo,
			Nome:       nome,
			Detalhe:    detalhe,
			OrigemRef:  ref,
		})
		return id
	}

	fset := token.NewFileSet()
	for _, item := range inv {
		full := filepath.Join(workDir, filepath.FromSlash(item.Caminho))
		ext := strings.ToLower(item.Ext)
		dom := inferirDominio(item.Caminho)

		registrarLinguagem(ext, item.Caminho, langSet)

		// Binario nativo ou ASAR
		if ehExtensaoBinaria(ext) || strings.HasSuffix(strings.ToLower(item.Caminho), ".asar") {
			if bi, ok := analisarBinarioProfundo(full, item.Caminho); ok {
				ir.Arquitetura.Binarios = append(ir.Arquitetura.Binarios, bi)
				addEv("formato", "binario", fmt.Sprintf("Binario %s (%s • %.2f bits/B)", bi.Formato, bi.Arquitetura, bi.EntropiaShannon), strings.Join(bi.Imports, ", "), item.Caminho, "alta")
			}
			env.ArquivosLidos++
			continue
		}

		var content []byte
		if item.Tamanho <= 4<<20 {
			content, err = os.ReadFile(full)
			if err != nil {
				return EnvelopeEvidencia{}, SpecIR{}, err
			}
		} else {
			oversizes = append(oversizes, item.Caminho)
		}
		env.ArquivosLidos++
		txt := string(content)
		if txt != "" {
			ir.Meta.LinhasCodigoTotal += 1 + strings.Count(txt, "\n")
		}

		detectarFormatosEspeciais(item.Caminho, ext, content, fmtEspSet)
		detectarFrameworks(item.Caminho, txt, fwSet)
		analisarSBOM(item.Caminho, txt, &ir)
		analisarSegurancaEEnv(item.Caminho, txt, envSet, authSet, roleSet, &ir)
		analisarSQLeBancos(item.Caminho, ext, full, txt, addEv, &ir, bancoSet)
		extrairGrafoModulos(item.Caminho, ext, txt, edgeCount)
		extrairRegrasNegocio(item.Caminho, ext, txt, &ir, addEv)

		if m := analisarManifestMobile(item.Caminho, txt); m != nil {
			ir.Mobile = m
			addEv("formato", "mobile", fmt.Sprintf("Manifest %s (%s)", m.Plataforma, m.PacoteID), fmt.Sprintf("%d permissoes", len(m.Permissoes)), item.Caminho, "alta")
		}

		baseName := filepath.Base(item.Caminho)
		switch {
		case baseName == "Dockerfile":
			ir.Infra.TemDockerfile = true
			for _, m := range reExposePort.FindAllStringSubmatch(txt, -1) {
				portSet[m[1]] = struct{}{}
			}
			addEv("infra", "infra", "Dockerfile containerizacao", "Build e runtime container", item.Caminho, "alta")
		case strings.HasPrefix(baseName, "docker-stack"):
			ir.Infra.TemDockerStack = true
			fwSet["Docker Swarm"] = struct{}{}
			addEv("infra", "infra", "Docker Swarm Stack", "Deploy Swarm e Traefik", item.Caminho, "alta")
		case strings.HasPrefix(baseName, "docker-compose"):
			ir.Infra.TemCompose = true
			addEv("infra", "infra", "Docker Compose", "Orquestracao compose", item.Caminho, "alta")
		}

		if ext == ".go" {
			modSet[dom] = struct{}{}
			fwSet["Go stdlib"] = struct{}{}
			if strings.HasPrefix(item.Caminho, "cmd/") && strings.HasSuffix(item.Caminho, "main.go") {
				ir.Arquitetura.Entrypoints = append(ir.Arquitetura.Entrypoints, item.Caminho)
			}
			if strings.Contains(txt, "modernc.org/sqlite") || strings.Contains(txt, "mattn/go-sqlite3") || strings.Contains(txt, "PRAGMA journal_mode") {
				bancoSet["SQLite"] = struct{}{}
			}
			if strings.Contains(txt, "jackc/pgx") || strings.Contains(txt, "postgres") {
				bancoSet["PostgreSQL"] = struct{}{}
			}
			if strings.Contains(txt, "alert(") || strings.Contains(txt, "confirm(") {
				ir.Anticorpos = append(ir.Anticorpos, SpecAnticorpo{
					Codigo:     "AC-MODAL-001",
					Severidade: "aviso",
					Descricao:  "Dialogo nativo bloqueante em template embutido Go",
					OrigemRef:  item.Caminho,
				})
			}

			if f, pErr := parser.ParseFile(fset, full, content, parser.ParseComments); pErr == nil {
				pkgSet[f.Name.Name] = struct{}{}
				ast.Inspect(f, func(n ast.Node) bool {
					switch x := n.(type) {
					case *ast.TypeSpec:
						pos := fset.Position(x.Pos())
						if _, isSt := x.Type.(*ast.StructType); isSt {
							structSet[fmt.Sprintf("%s.%s", f.Name.Name, x.Name.Name)] = struct{}{}
							ir.Simbolos = append(ir.Simbolos, SpecSimbolo{
								Tipo:      "struct",
								Nome:      x.Name.Name,
								Dominio:   dom,
								OrigemRef: fmt.Sprintf("%s:%d", item.Caminho, pos.Line),
							})
						}
					case *ast.FuncDecl:
						if x.Name.IsExported() {
							pos := fset.Position(x.Pos())
							ir.Simbolos = append(ir.Simbolos, SpecSimbolo{
								Tipo:      "function",
								Nome:      x.Name.Name,
								Dominio:   dom,
								OrigemRef: fmt.Sprintf("%s:%d", item.Caminho, pos.Line),
							})
						}
					}
					return true
				})
			}

			for _, loc := range reHandleRoute.FindAllStringSubmatchIndex(txt, -1) {
				ln := lineOfOffset(txt, loc[0])
				pat := txt[loc[2]:loc[3]]
				hdl := txt[loc[4]:loc[5]]
				metodo, rota := splitRoutePattern(pat)
				ref := fmt.Sprintf("%s:%d", item.Caminho, ln)
				ir.RotasAPI = append(ir.RotasAPI, SpecRota{
					Tipo:      "http",
					Metodo:    metodo,
					Caminho:   rota,
					Handler:   hdl,
					OrigemRef: ref,
				})
				addEv("rota", dom, metodo+" "+rota, "Handler "+hdl, ref, "alta")
			}
		}

		analisarCodigoMultiStack(item.Caminho, ext, txt, addEv, &ir, modSet)

		if ext == ".html" || ext == ".css" || ext == ".htm" || ext == ".tsx" || ext == ".jsx" || ext == ".vue" || ext == ".go" {
			if ext == ".html" || ext == ".htm" {
				ir.DesignSystem.TelasArquivos = append(ir.DesignSystem.TelasArquivos, item.Caminho)
				addEv("tela", "ui", "Interface "+baseName, "Template web", item.Caminho, "alta")
			}
			if strings.Contains(txt, "tailwind") || strings.Contains(txt, "className=") {
				ir.DesignSystem.TemTailwind = true
			}
			if strings.Contains(txt, "overflow-x: hidden") || strings.Contains(txt, "overflow-x:hidden") || strings.Contains(txt, "overflow-x-hidden") {
				ir.DesignSystem.TemOverflowGuard = true
			}
			if strings.Contains(txt, "white-space: nowrap") || strings.Contains(txt, "white-space:nowrap") || strings.Contains(txt, "whitespace-nowrap") {
				ir.DesignSystem.TemNowrapBadges = true
			}
			for _, m := range reCSSVar.FindAllStringSubmatch(txt, -1) {
				k, v := strings.TrimSpace(m[1]), strings.TrimSpace(m[2])
				if len(k) < 48 && len(v) < 80 {
					ir.DesignSystem.TokensCSS[k] = v
				}
			}
			for _, h := range reHexLiteral.FindAllString(txt, -1) {
				paletaSet[strings.ToUpper(h)] = struct{}{}
			}
			for _, mq := range reMediaQuery.FindAllStringSubmatch(txt, -1) {
				mediaSet[strings.TrimSpace(mq[1])] = struct{}{}
			}
			for _, kf := range reKeyframes.FindAllStringSubmatch(txt, -1) {
				kfSet[kf[1]] = struct{}{}
			}
			for _, ff := range reFontFamily.FindAllStringSubmatch(txt, -1) {
				v := strings.TrimSpace(ff[1])
				if len(v) < 80 && !strings.Contains(v, "var(") {
					fontSet[v] = struct{}{}
				}
			}
			if ext == ".html" || ext == ".css" {
				achados := auditarWCAGBloco(item.Caminho, txt, ir.DesignSystem.TokensCSS)
				ir.DesignSystem.AlertasWCAGMenor7 = append(ir.DesignSystem.AlertasWCAGMenor7, achados...)
			}
		}

		if ext == ".go" || ext == ".js" || ext == ".ts" || ext == ".tsx" || ext == ".py" || ext == ".yml" || ext == ".yaml" || ext == ".json" {
			for _, u := range reVendorDomain.FindAllString(txt, -1) {
				if isIgnoreURL(u) {
					continue
				}
				host := extractHostOnly(u)
				if host == "" {
					continue
				}
				if _, ok := vendorSeen[host]; !ok {
					vendorSeen[host] = struct{}{}
					vl := ehProvavelVendorLock(host)
					tipo := "integracao"
					if vl {
						tipo = "vendor_lock"
					}
					evID := addEv(tipo, "integracoes", "Integracao externa "+host, u, item.Caminho, "media")
					ir.Integracoes = append(ir.Integracoes, SpecIntegracao{
						EvidenceID: evID,
						Nome:       host,
						VendorLock: vl,
						OrigemRef:  item.Caminho,
					})
				}
			}
		}
	}

	if len(env.Funcionalidades) == 0 && len(inv) > 0 {
		addEv("formato", "core", "Artefato raiz "+inv[0].Caminho, "Arquivo principal inventariado", inv[0].Caminho, "alta")
	}

	ir.Meta.Linguagens = sortedKeys(langSet)
	ir.Meta.Frameworks = sortedKeys(fwSet)
	ir.Meta.StackPrincipal = inferirStackPrincipal(ir.Meta.Linguagens, ir.Arquitetura.Binarios)
	ir.Meta.TotalEvidencias = len(env.Funcionalidades)
	ir.Arquitetura.Pacotes = sortedKeys(pkgSet)
	ir.Arquitetura.ModulosDominio = sortedKeys(modSet)
	ir.Arquitetura.TopologiaDetectada = inferirTopologia(inv, ir.Arquitetura.ModulosDominio)
	ir.Meta.TierEstimado = inferirTier(len(inv), len(ir.RotasAPI), len(ir.Dados.Tabelas))
	ir.Meta.AderenciaStudioV8 = avaliarAderenciaV8(inv, ir.DesignSystem.TokensCSS)
	ir.DesignSystem.PaletaHex = sortedKeys(paletaSet)
	ir.DesignSystem.Fontes = sortedKeys(fontSet)
	ir.DesignSystem.Breakpoints = sortedKeys(mediaSet)
	ir.DesignSystem.Keyframes = sortedKeys(kfSet)
	ir.Dados.MotoresBanco = sortedKeys(bancoSet)
	ir.Dados.StructsGo = sortedKeys(structSet)
	ir.Infra.EnvVars = sortedKeys(envSet)
	ir.Infra.Portas = sortedKeys(portSet)
	ir.Seguranca.MecanismosAuth = sortedKeys(authSet)
	ir.Seguranca.PapeisRBAC = sortedKeys(roleSet)
	ir.FormatosEspeciais = sortedKeys(fmtEspSet)
	if trace := carregarTraceRede(workDir); trace != nil {
		ir.RedeDinamica = trace
		for _, ep := range trace.EndpointsAPI {
			parts := strings.SplitN(ep, " ", 2)
			met, fullURL := "GET", ep
			if len(parts) == 2 {
				met, fullURL = parts[0], parts[1]
			}
			evID := addEv("rota", "runtime_cdp", met+" "+fullURL, "Captura dinamica Chromium CDP", runtimeTraceFilename, "alta")
			ir.RotasAPI = append(ir.RotasAPI, SpecRota{
				Metodo:    met,
				Caminho:   normalizarCaminhoEndpointCDP(fullURL),
				Tipo:      "runtime_cdp_api",
				Handler:   evID,
				OrigemRef: runtimeTraceFilename,
			})
		}
	}
	finalizarGrafoESinteseSDD(edgeCount, oversizes, &ir)

	if len(ir.DesignSystem.AlertasWCAGMenor7) > 0 {
		ir.Anticorpos = append(ir.Anticorpos, SpecAnticorpo{
			Codigo:     "AC-A11Y-WCAG-AAA",
			Severidade: "critico",
			Descricao:  fmt.Sprintf("%d combinacao(oes) CSS com contraste abaixo de 7.0:1", len(ir.DesignSystem.AlertasWCAGMenor7)),
			OrigemRef:  ir.DesignSystem.AlertasWCAGMenor7[0].Arquivo,
		})
	}
	if !ir.DesignSystem.TemOverflowGuard && len(ir.DesignSystem.TelasArquivos) > 0 {
		ir.Anticorpos = append(ir.Anticorpos, SpecAnticorpo{
			Codigo:     "AC-UI-OVERFLOW",
			Severidade: "aviso",
			Descricao:  "Telas web sem trava explicita overflow-x: hidden contra transbordo mobile",
			OrigemRef:  ir.DesignSystem.TelasArquivos[0],
		})
	}
	for _, bi := range ir.Arquitetura.Binarios {
		if bi.PossivelPacker {
			ir.Anticorpos = append(ir.Anticorpos, SpecAnticorpo{
				Codigo:     "AC-BIN-ENTROPY",
				Severidade: "critico",
				Descricao:  fmt.Sprintf("Entropia Shannon elevada (%.2f bits/B) indica possivel packing/ofuscacao", bi.EntropiaShannon),
				OrigemRef:  bi.Caminho,
			})
		}
	}

	return env, ir, nil
}

func coletarInventarioIntegral(rootDir string) ([]ArquivoInventario, error) {
	var lista []ArquivoInventario
	err := filepath.WalkDir(rootDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			if path != rootDir && isIgnoredDir(d.Name(), d) {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(rootDir, path)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		sum, err := sha256File(path)
		if err != nil {
			return err
		}
		lista = append(lista, ArquivoInventario{
			Caminho: filepath.ToSlash(rel),
			Tamanho: info.Size(),
			Ext:     strings.ToLower(filepath.Ext(rel)),
			SHA256:  sum,
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].Caminho < lista[j].Caminho })
	return lista, nil
}

func sha256File(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func auditarWCAGBloco(arquivo, txt string, tokens map[string]string) []SpecWCAGAchados {
	var achados []SpecWCAGAchados
	reColor := regexp.MustCompile(`color\s*:\s*(#[0-9a-fA-F]{6}|var\((--[a-zA-Z0-9_-]+)\))`)
	seen := make(map[string]struct{})
	for _, m := range reColor.FindAllStringSubmatch(txt, -1) {
		hexVal := m[1]
		if m[2] != "" {
			if v, ok := tokens[m[2]]; ok && strings.HasPrefix(strings.TrimSpace(v), "#") && len(strings.TrimSpace(v)) == 7 {
				hexVal = strings.TrimSpace(v)
			} else {
				continue
			}
		}
		if !strings.HasPrefix(hexVal, "#") || len(hexVal) != 7 {
			continue
		}
		if strings.EqualFold(hexVal, "#FFFFFF") {
			continue
		}
		ratio := contrasteWCAG(hexVal, "#FFFFFF")
		if ratio > 2.2 && ratio < 7.0 {
			key := arquivo + ":" + strings.ToUpper(hexVal)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			achados = append(achados, SpecWCAGAchados{
				Arquivo:  arquivo,
				Cor:      strings.ToUpper(hexVal),
				Fundo:    "#FFFFFF",
				Razao:    math.Round(ratio*100) / 100,
				Contexto: "Texto declarado sobre canvas claro abaixo de WCAG AAA 7.0:1",
			})
		}
	}
	return achados
}

func contrasteWCAG(h1, h2 string) float64 {
	l1 := luminanciaRelativa(h1)
	l2 := luminanciaRelativa(h2)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

func luminanciaRelativa(h string) float64 {
	h = strings.TrimPrefix(h, "#")
	if len(h) != 6 {
		return 0
	}
	parseByte := func(s string) float64 {
		var v int
		_, _ = fmt.Sscanf(s, "%x", &v)
		c := float64(v) / 255.0
		if c <= 0.03928 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*parseByte(h[0:2]) + 0.7152*parseByte(h[2:4]) + 0.0722*parseByte(h[4:6])
}

func inferirDominio(rel string) string {
	parts := strings.Split(filepath.ToSlash(rel), "/")
	if len(parts) >= 3 && (parts[0] == "src" || parts[0] == "internal" || parts[0] == "app") {
		return parts[1]
	}
	if len(parts) >= 2 && (parts[0] == "internal" || parts[0] == "src" || parts[0] == "app") {
		return parts[1]
	}
	if len(parts) >= 2 {
		return parts[0]
	}
	return "core"
}

func splitRoutePattern(pat string) (string, string) {
	fields := strings.Fields(pat)
	if len(fields) == 2 {
		return strings.ToUpper(fields[0]), fields[1]
	}
	return "ANY", pat
}

func extrairColunasSQL(body string) []string {
	var cols []string
	for _, line := range strings.Split(body, "\n") {
		s := strings.TrimSpace(line)
		upper := strings.ToUpper(s)
		if s == "" || strings.HasPrefix(upper, "PRIMARY KEY") || strings.HasPrefix(upper, "FOREIGN KEY") || strings.HasPrefix(upper, "CONSTRAINT") || strings.HasPrefix(upper, "UNIQUE") || strings.HasPrefix(upper, "CHECK") {
			continue
		}
		fields := strings.Fields(s)
		if len(fields) >= 2 {
			cols = append(cols, strings.Trim(fields[0], "\"`")+" ("+strings.TrimSuffix(fields[1], ",")+")")
		}
		if len(cols) >= 20 {
			break
		}
	}
	return cols
}

func registrarLinguagem(ext, path string, set map[string]struct{}) {
	switch ext {
	case ".go":
		set["Go"] = struct{}{}
	case ".js", ".mjs", ".cjs":
		set["JavaScript"] = struct{}{}
	case ".ts", ".tsx":
		set["TypeScript"] = struct{}{}
	case ".jsx":
		set["JSX"] = struct{}{}
	case ".py":
		set["Python"] = struct{}{}
	case ".sql":
		set["SQL"] = struct{}{}
	case ".html", ".htm":
		set["HTML"] = struct{}{}
	case ".css":
		set["CSS"] = struct{}{}
	case ".rs":
		set["Rust"] = struct{}{}
	case ".java":
		set["Java"] = struct{}{}
	case ".kt":
		set["Kotlin"] = struct{}{}
	case ".proto":
		set["Protobuf"] = struct{}{}
	case ".graphql", ".gql":
		set["GraphQL"] = struct{}{}
	}
	if strings.HasSuffix(path, "Dockerfile") {
		set["Docker"] = struct{}{}
	}
}

func inferirStackPrincipal(langs []string, bins []SpecBinarioInfo) string {
	if len(bins) > 0 && len(langs) == 0 {
		return "Binario Nativo (" + bins[0].Formato + ")"
	}
	has := func(l string) bool {
		for _, x := range langs {
			if x == l {
				return true
			}
		}
		return false
	}
	if has("Go") {
		return "Go Backend + Web SSR/PWA"
	}
	if has("TypeScript") || has("JavaScript") {
		return "TypeScript / React / Web Full-Stack"
	}
	if has("Python") {
		return "Python Backend / Automation"
	}
	if has("Java") || has("Kotlin") {
		return "Android / JVM"
	}
	if len(langs) > 0 {
		return strings.Join(langs, " + ")
	}
	return "Generico"
}

func inferirTopologia(inv []ArquivoInventario, modulos []string) string {
	temPlatform := false
	temArchTest := false
	for _, it := range inv {
		if strings.HasPrefix(it.Caminho, "internal/platform/") {
			temPlatform = true
		}
		if it.Caminho == "arch_test.go" {
			temArchTest = true
		}
	}
	if temPlatform && temArchTest {
		return fmt.Sprintf("Monolito Modular VSA Estrito (%d modulos)", len(modulos))
	}
	if len(modulos) > 0 {
		return fmt.Sprintf("Arquitetura Modular Multi-Dominio (%d modulos)", len(modulos))
	}
	return "Estrutura Simples / Single-Package"
}

func inferirTier(arquivos, rotas, tabelas int) string {
	if rotas >= 25 || tabelas >= 8 || arquivos >= 80 {
		return "Tier 3 • Macro App / Enterprise"
	}
	if rotas >= 6 || tabelas >= 3 || arquivos >= 25 {
		return "Tier 2 • App Medio"
	}
	return "Tier 1 • Micro App"
}

func avaliarAderenciaV8(inv []ArquivoInventario, tokens map[string]string) string {
	score := 0
	for _, it := range inv {
		if it.Caminho == "studio-app.json" || it.Caminho == "arch_test.go" || it.Caminho == "gate_test.go" {
			score++
		}
	}
	if _, ok := tokens["--kf-surface-canvas"]; ok {
		score++
	}
	switch {
	case score >= 4:
		return "Alta (Studio Apps V8)"
	case score >= 2:
		return "Parcial (Design System / Estrutura propria)"
	default:
		return "Legado / Stack Propria (requer adaptador ou migracao V8)"
	}
}

func isIgnoreURL(u string) bool {
	lower := strings.ToLower(u)
	return strings.Contains(lower, "localhost") ||
		strings.Contains(lower, "127.0.0.1") ||
		strings.Contains(lower, "w3.org") ||
		strings.Contains(lower, "schemas.") ||
		strings.Contains(lower, "fonts.googleapis") ||
		strings.Contains(lower, "fonts.gstatic")
}

func extractHostOnly(raw string) string {
	s := strings.TrimPrefix(strings.TrimPrefix(raw, "https://"), "http://")
	if idx := strings.IndexAny(s, "/:?#\"'"); idx >= 0 {
		s = s[:idx]
	}
	return strings.ToLower(strings.TrimSpace(s))
}

func ehProvavelVendorLock(host string) bool {
	for _, kw := range []string{"firebase", "supabase", "auth0", "amazonaws", "azure", "evolution", "twilio", "stripe", "mercadopago", "openai", "anthropic", "googleapis"} {
		if strings.Contains(host, kw) {
			return true
		}
	}
	return false
}

func sortedKeys(m map[string]struct{}) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		if k != "" {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}
