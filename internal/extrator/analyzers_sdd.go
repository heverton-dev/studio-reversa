package extrator

import (
	"bytes"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var (
	reImportInternalTS = regexp.MustCompile(`from\s+['"](@/[^'"]+|\.\.?/[^'"]+)['"]`)
	reImportInternalGo = regexp.MustCompile(`"[^"]+/internal/([^"/"]+)`)
	reImportPyLocal    = regexp.MustCompile(`(?m)^from\s+(?:app|src|internal)\.([a-zA-Z0-9_]+)`)

	reRuleThrowErr   = regexp.MustCompile(`if\s*\(([^)\n]{4,90})\)\s*(?:\{\s*)?(?:throw\s+new\s+\w+\(([^)\n]{3,90})\)|return\s+(?:null|false|fmt\.Errorf\(([^)\n]{3,90})\)))`)
	reRuleZodCheck   = regexp.MustCompile(`(?i)\b(z\.object\([^)]{3,80}\)|CHECK\s*\([^)]{3,90}\))`)
	reRuleStatusCase = regexp.MustCompile(`(?i)\b(?:status\s*===?\s*['"]([a-zA-Z0-9_-]+)['"]|case\s+Status([A-Za-z0-9_]+)\s*:)`)
	reRulePermCheck  = regexp.MustCompile(`(?i)\b(IsSuperAdmin|isAdmin|hasRole\([^)]+\)|auth\.uid\(\))`)
)

func extrairGrafoModulos(rel, ext, txt string, edgeCount map[string]int) {
	origem := inferirDominio(rel)
	addEdge := func(dest string) {
		dest = safeDomainSlug(dest)
		if dest == "" || dest == origem || dest == "core" {
			return
		}
		edgeCount[origem+"->"+dest]++
	}

	switch ext {
	case ".go":
		for _, m := range reImportInternalGo.FindAllStringSubmatch(txt, -1) {
			addEdge(m[1])
		}
	case ".ts", ".tsx", ".js", ".jsx", ".mjs":
		for _, m := range reImportInternalTS.FindAllStringSubmatch(txt, -1) {
			imp := m[1]
			if strings.HasPrefix(imp, "@/") {
				parts := strings.Split(strings.TrimPrefix(imp, "@/"), "/")
				if len(parts) >= 2 && (parts[0] == "components" || parts[0] == "pages" || parts[0] == "hooks" || parts[0] == "lib") {
					addEdge(parts[0])
				} else if len(parts) >= 1 {
					addEdge(parts[0])
				}
			} else {
				base := filepath.Base(filepath.Dir(imp))
				if base != "." && base != ".." && base != "" {
					addEdge(base)
				}
			}
		}
	case ".py":
		for _, m := range reImportPyLocal.FindAllStringSubmatch(txt, -1) {
			addEdge(m[1])
		}
	}
}

func extrairRegrasNegocio(rel, ext, txt string, ir *SpecIR, addEv func(tipo, dom, nome, det, ref, conf string) string) {
	if len(ir.RegrasNegocio) >= 120 {
		return
	}
	dom := inferirDominio(rel)
	nextID := func() string {
		return fmt.Sprintf("RN-%03d", len(ir.RegrasNegocio)+1)
	}
	addRN := func(tipo, desc string, offset int, conf string) {
		if len(ir.RegrasNegocio) >= 120 {
			return
		}
		desc = strings.Join(strings.Fields(desc), " ")
		if len(desc) > 140 {
			desc = desc[:137] + "..."
		}
		ref := fmt.Sprintf("%s:%d", rel, lineOfOffset(txt, offset))
		id := nextID()
		ir.RegrasNegocio = append(ir.RegrasNegocio, SpecRegraNegocio{
			ID:        id,
			Dominio:   dom,
			Tipo:      tipo,
			Descricao: desc,
			OrigemRef: ref,
			Confianca: conf,
		})
		addEv("fluxo", dom, id+": "+desc, tipo, ref, conf)
	}

	if ext == ".go" || ext == ".ts" || ext == ".tsx" || ext == ".js" {
		for _, loc := range reRuleThrowErr.FindAllStringSubmatchIndex(txt, 6) {
			cond := txt[loc[2]:loc[3]]
			msg := cond
			if loc[4] >= 0 {
				msg = cond + " => " + txt[loc[4]:loc[5]]
			} else if loc[6] >= 0 {
				msg = cond + " => " + txt[loc[6]:loc[7]]
			}
			addRN("validacao", msg, loc[0], "alta")
		}
		for _, loc := range reRuleStatusCase.FindAllStringSubmatchIndex(txt, 6) {
			st := ""
			if loc[2] >= 0 {
				st = txt[loc[2]:loc[3]]
			} else if loc[4] >= 0 {
				st = txt[loc[4]:loc[5]]
			}
			if st != "" {
				addRN("estado", "Transicao ou verificacao de estado: "+st, loc[0], "alta")
			}
		}
		for _, loc := range reRulePermCheck.FindAllStringSubmatchIndex(txt, 4) {
			addRN("permissao", "Controle de acesso: "+txt[loc[2]:loc[3]], loc[0], "alta")
		}
	}

	if ext == ".sql" || ext == ".ts" {
		for _, loc := range reRuleZodCheck.FindAllStringSubmatchIndex(txt, 6) {
			addRN("validacao", "Contrato schema: "+txt[loc[2]:loc[3]], loc[0], "alta")
		}
	}
}

func detectarFormatosEspeciais(rel, ext string, raw []byte, set map[string]struct{}) {
	lower := strings.ToLower(rel)
	if ext == ".wasm" || (len(raw) >= 4 && raw[0] == 0x00 && raw[1] == 'a' && raw[2] == 's' && raw[3] == 'm') {
		set["WebAssembly (.wasm)"] = struct{}{}
	}
	if strings.HasSuffix(lower, ".js.map") || strings.HasSuffix(lower, ".css.map") {
		set["Source Maps (.map)"] = struct{}{}
	}
	switch ext {
	case ".onnx", ".gguf", ".pt", ".safetensors":
		set["Modelo IA/ML ("+ext+")"] = struct{}{}
	case ".unity3d", ".uasset", ".pck":
		set["Game Engine Asset ("+ext+")"] = struct{}{}
	}
	if strings.Contains(lower, "assembly-csharp") {
		set["Unity .NET Assembly"] = struct{}{}
	}
	if len(raw) > 0 && (bytes.Contains(raw, []byte("mscoree.dll")) || bytes.Contains(raw, []byte("BSJB"))) {
		set[".NET CLR Metadata"] = struct{}{}
	}
}

func finalizarGrafoESinteseSDD(edgeCount map[string]int, oversizes []string, ir *SpecIR) {
	// 1. Consolidar Grafo de Modulos
	for k, w := range edgeCount {
		parts := strings.SplitN(k, "->", 2)
		if len(parts) == 2 {
			ir.GrafoModulos = append(ir.GrafoModulos, SpecArestaModulo{
				Origem:  parts[0],
				Destino: parts[1],
				Peso:    w,
			})
		}
	}
	sort.Slice(ir.GrafoModulos, func(i, j int) bool {
		if ir.GrafoModulos[i].Peso != ir.GrafoModulos[j].Peso {
			return ir.GrafoModulos[i].Peso > ir.GrafoModulos[j].Peso
		}
		return ir.GrafoModulos[i].Origem < ir.GrafoModulos[j].Origem
	})

	// 2. Sintetizar ADRs Retroativos (estilo sandeco/reversa)
	addADR := func(titulo, decisao, ev, impacto string) {
		id := fmt.Sprintf("ADR-%03d", len(ir.ADRsRetroativos)+1)
		ir.ADRsRetroativos = append(ir.ADRsRetroativos, SpecADR{
			ID:        id,
			Titulo:    titulo,
			Decisao:   decisao,
			Evidencia: ev,
			Impacto:   impacto,
		})
	}

	addADR(
		"Stack e Topologia Principal",
		fmt.Sprintf("%s estruturada como %s", ir.Meta.StackPrincipal, ir.Arquitetura.TopologiaDetectada),
		fmt.Sprintf("%d arquivos • %d linhas • frameworks: %s", ir.Meta.ArquivosTotal, ir.Meta.LinhasCodigoTotal, strings.Join(ir.Meta.Frameworks, ", ")),
		"Define linguagem, runtime alvo e isolamento de modulos na reconstrucao.",
	)
	if len(ir.Dados.Tabelas) > 0 || len(ir.Dados.MotoresBanco) > 0 {
		motoresTxt := strings.Join(ir.Dados.MotoresBanco, ", ")
		if motoresTxt == "" {
			motoresTxt = "SQL / Relacional"
		}
		addADR(
			"Estrategia de Persistencia & Governanca de Dados",
			fmt.Sprintf("Bancos [%s] com %d tabelas, %d FKs e %d policies RLS", motoresTxt, len(ir.Dados.Tabelas), len(ir.Dados.RelacoesFK), len(ir.Dados.PoliciesRLS)),
			fmt.Sprintf("%d funcoes SQL e %d triggers", len(ir.Dados.FuncoesSQL), len(ir.Dados.TriggersSQL)),
			"Exige migracao integral do schema e preservacao das politicas RLS/FK.",
		)
	}
	if len(ir.Seguranca.MecanismosAuth) > 0 || len(ir.Dados.PoliciesRLS) > 0 {
		addADR(
			"Controle de Acesso e Autorizacao",
			fmt.Sprintf("Autenticacao via [%s] com roles [%s]", strings.Join(ir.Seguranca.MecanismosAuth, ", "), strings.Join(ir.Seguranca.PapeisRBAC, ", ")),
			fmt.Sprintf("%d regras de permissao e %d policies RLS", len(ir.Dados.PoliciesRLS), len(ir.RegrasNegocio)),
			"Qualquer refatoracao deve manter isolamento por tenant/usuario equivalente.",
		)
	}
	if len(ir.DesignSystem.TokensCSS) > 0 || len(ir.DesignSystem.TelasArquivos) > 0 || ir.DesignSystem.TemTailwind {
		addADR(
			"Sistema Visual e Acessibilidade",
			fmt.Sprintf("%d tokens CSS, Tailwind=%t, %d alertas WCAG < 7.0:1", len(ir.DesignSystem.TokensCSS), ir.DesignSystem.TemTailwind, len(ir.DesignSystem.AlertasWCAGMenor7)),
			fmt.Sprintf("OverflowGuard=%t • NoWrapBadges=%t", ir.DesignSystem.TemOverflowGuard, ir.DesignSystem.TemNowrapBadges),
			"Permite clonar a identidade visual pixel-a-pixel ou corrigir contraste para AAA.",
		)
	}
	if len(ir.Integracoes) > 0 {
		vlCount := 0
		for _, it := range ir.Integracoes {
			if it.VendorLock {
				vlCount++
			}
		}
		addADR(
			"Fronteira Externa e Substituicao de Vendor-Lock",
			fmt.Sprintf("%d hosts externos (%d marcados com potencial vendor-lock)", len(ir.Integracoes), vlCount),
			"PARITY_MATRIX.json",
			"Isolar integracoes proprietarias atras de interfaces no pacote de infraestrutura.",
		)
	}

	// 3. Sintetizar Invariantes Inviolaveis ("O que o agente NAO pode quebrar")
	if len(ir.Dados.Tabelas) > 0 {
		ir.Invariantes = append(ir.Invariantes, fmt.Sprintf("Preservar integridade das %d tabelas e %d chaves estrangeiras extraidas em 03_DADOS_RLS_E_ESTADOS.md.", len(ir.Dados.Tabelas), len(ir.Dados.RelacoesFK)))
	}
	if len(ir.Dados.PoliciesRLS) > 0 {
		ir.Invariantes = append(ir.Invariantes, fmt.Sprintf("Manter todas as %d politicas RLS / autorizacoes de acesso ativas sem abrir leitura anonima indevida.", len(ir.Dados.PoliciesRLS)))
	}
	if len(ir.RotasAPI) > 0 {
		ir.Invariantes = append(ir.Invariantes, fmt.Sprintf("Garantir contrato das %d rotas/paginas/RPCs documentadas em 04_API_PAGINAS_E_EVENTOS.md.", len(ir.RotasAPI)))
	}
	ir.Invariantes = append(ir.Invariantes, "Exigir contraste WCAG >= 7.0:1, travamento overflow-x mobile e zero handlers inline bloqueados por CSP.")

	// 4. Limitacoes Explicitas (estilo morluto/rea)
	ir.Limitacoes = append(ir.Limitacoes, "Analise executada por engenharia reversa estatica e extracao de superficie sem credenciais autenticadas de producao do alvo.")
	if len(oversizes) > 0 {
		ir.Limitacoes = append(ir.Limitacoes, fmt.Sprintf("%d arquivo(s) acima de 4 MiB tiveram SHA-256 validado sem parsing textual integral: %s.", len(oversizes), strings.Join(oversizes, ", ")))
	}
	for _, bi := range ir.Arquitetura.Binarios {
		if bi.PossivelPacker {
			ir.Limitacoes = append(ir.Limitacoes, fmt.Sprintf("Binario %s apresenta entropia %.2f bits/B (possivel empacotamento/criptografia limitando strings estaticas).", bi.Caminho, bi.EntropiaShannon))
		}
	}
	if len(ir.RotasAPI) == 0 && len(ir.Simbolos) == 0 && len(ir.Arquitetura.Binarios) == 0 {
		ir.Limitacoes = append(ir.Limitacoes, "Superficie web estatica ou bundle ofuscado pode exigir inspecao autenticada adicional para rotas privadas.")
	}

	// 5. Sizing & Complexidade em 3 Cenarios (estilo sandeco/reversa)
	score := 10 +
		minInt(20, len(ir.RotasAPI)/3) +
		minInt(20, len(ir.Dados.Tabelas)*2) +
		minInt(15, len(ir.Dados.PoliciesRLS)/6) +
		minInt(15, len(ir.Simbolos)/12) +
		minInt(10, len(ir.RegrasNegocio)/8) +
		minInt(10, len(ir.Integracoes)/2)
	if score > 100 {
		score = 100
	}
	nivel := "Baixa (Micro App)"
	if score >= 70 {
		nivel = "Extrema / Enterprise"
	} else if score >= 45 {
		nivel = "Alta (Macro App)"
	} else if score >= 25 {
		nivel = "Media"
	}

	hParidade := maxInt(16, (ir.Meta.LinhasCodigoTotal/650)+len(ir.RotasAPI)*2+len(ir.Dados.Tabelas)*4+len(ir.Dados.PoliciesRLS)/2)
	hMVP := maxInt(8, hParidade/3)
	hEnt := hParidade*2 + len(ir.Integracoes)*2
	ondas := maxInt(2, minInt(12, 1+len(ir.Arquitetura.ModulosDominio)/2))

	ir.Sizing = SpecSizing{
		ComplexidadeScore: score,
		Nivel:             nivel,
		HorasMVP:          hMVP,
		HorasParidade:     hParidade,
		HorasEnterprise:   hEnt,
		OndasRecomendadas: ondas,
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
