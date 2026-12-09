package extrator

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// BundleResult lista os caminhos principais gerados pela compilacao em disco.
type BundleResult struct {
	ConstituicaoPath string
	IndexMasterPath  string
	APIPath          string
	DadosPath        string
	SimbolosPath     string
	ForensePath      string
	RegrasADRsPath   string
	GrafoPath        string
	SizingPath       string
	RedePath         string
	AgentsMDPath     string
	MiniSitePath     string
	ZipPath          string
}

// CompilarESalvarArtefatos grava os 4 JSONs IR, Duas Macro-Camadas (14 capitulos), AGENTS.md, Mini-Site HTML e ZIP.
func CompilarESalvarArtefatos(outDir string, inv []ArquivoInventario, env EnvelopeEvidencia, ir SpecIR, pm MatrizParidade) (BundleResult, error) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return BundleResult{}, err
	}

	if err := writeJSONPretty(filepath.Join(outDir, "FILE_INVENTORY.json"), inv); err != nil {
		return BundleResult{}, err
	}
	if err := writeJSONPretty(filepath.Join(outDir, "EVIDENCE_ENVELOPE.json"), env); err != nil {
		return BundleResult{}, err
	}
	if err := writeJSONPretty(filepath.Join(outDir, "SPEC_IR.v1.json"), ir); err != nil {
		return BundleResult{}, err
	}
	if err := writeJSONPretty(filepath.Join(outDir, "PARITY_MATRIX.json"), pm); err != nil {
		return BundleResult{}, err
	}

	constName := fmt.Sprintf("spec_constituicao_%s.md", ir.Meta.Slug)
	constPath := filepath.Join(outDir, constName)
	if err := os.WriteFile(constPath, []byte(renderConstituicaoMD(ir, pm)), 0o600); err != nil {
		return BundleResult{}, err
	}

	agentsPath := filepath.Join(outDir, "AGENTS.md")
	if err := os.WriteFile(agentsPath, []byte(renderAgentsMD(ir)), 0o600); err != nil {
		return BundleResult{}, err
	}

	miniSitePath := filepath.Join(outDir, fmt.Sprintf("docs_interativa_%s.html", ir.Meta.Slug))
	if err := os.WriteFile(miniSitePath, []byte(renderMiniSiteHTML(ir, pm)), 0o600); err != nil {
		return BundleResult{}, err
	}

	bpDir := filepath.Join(outDir, fmt.Sprintf("spec_blueprint_%s", ir.Meta.Slug))
	domDir := filepath.Join(bpDir, "05_DOMINIOS")
	if err := os.MkdirAll(domDir, 0o755); err != nil {
		return BundleResult{}, err
	}

	idxPath := filepath.Join(bpDir, "00_INDEX_MASTER.md")
	apiPath := filepath.Join(bpDir, "04_API_PAGINAS_E_EVENTOS.md")
	dadosPath := filepath.Join(bpDir, "03_DADOS_RLS_E_ESTADOS.md")
	simbPath := filepath.Join(bpDir, "10_CATALOGO_SIMBOLOS_E_TIPOS.md")
	forPath := filepath.Join(bpDir, "11_FORENSE_BINARIA_E_MOBILE.md")
	rnPath := filepath.Join(bpDir, "12_REGRAS_NEGOCIO_E_ADRS.md")
	grafoPath := filepath.Join(bpDir, "13_GRAFO_MODULOS_E_CONTRATOS.md")
	sizingPath := filepath.Join(bpDir, "14_SIZING_E_LIMITACOES.md")
	redePath := filepath.Join(bpDir, "15_REDE_DINAMICA_E_DECOMPILACAO.md")

	filesToWrite := map[string]string{
		idxPath:                                                renderIndexMasterMD(ir, env, pm),
		filepath.Join(bpDir, "01_TOPOLOGIA.md"):                renderTopologiaMD(ir, env),
		filepath.Join(bpDir, "02_DESIGN_SYSTEM_PIXEL.md"):      renderDesignSystemMD(ir),
		dadosPath:                                              renderDadosMD(ir),
		apiPath:                                                renderAPIMD(ir),
		filepath.Join(bpDir, "06_VENDOR_LOCK_E_INTEGRACOES.md"): renderIntegracoesMD(ir, pm),
		filepath.Join(bpDir, "07_INFRA_ENV_E_GATES.md"):        renderInfraGatesMD(ir),
		filepath.Join(bpDir, "08_SBOM_DEPENDENCIAS.md"):         renderSBOMMD(ir),
		filepath.Join(bpDir, "09_SEGURANCA_E_AUTH.md"):         renderSegurancaMD(ir),
		simbPath:                                               renderSimbolosMD(ir),
		forPath:                                                renderForenseMD(ir),
		rnPath:                                                 renderRegrasADRsMD(ir),
		grafoPath:                                              renderGrafoModulosMD(ir),
		sizingPath:                                             renderSizingLimitacoesMD(ir),
		redePath:                                               renderRedeDecompMD(ir),
	}
	for p, content := range filesToWrite {
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			return BundleResult{}, err
		}
	}

	domNames := make([]string, 0, len(ir.Dominios))
	for d := range ir.Dominios {
		domNames = append(domNames, d)
	}
	sort.Strings(domNames)
	for _, dom := range domNames {
		dst := filepath.Join(domDir, safeDomainSlug(dom)+".md")
		if err := os.WriteFile(dst, []byte(renderDominioMD(ir.Meta.Slug, dom, ir.Dominios[dom])), 0o600); err != nil {
			return BundleResult{}, err
		}
	}

	zipName := fmt.Sprintf("spec_suite_%s.zip", ir.Meta.Slug)
	zipPath := filepath.Join(outDir, zipName)
	if err := empacotarPastaEmZip(outDir, zipPath, zipName); err != nil {
		return BundleResult{}, err
	}

	return BundleResult{
		ConstituicaoPath: constPath,
		IndexMasterPath:  idxPath,
		APIPath:          apiPath,
		DadosPath:        dadosPath,
		SimbolosPath:     simbPath,
		ForensePath:      forPath,
		RegrasADRsPath:   rnPath,
		GrafoPath:        grafoPath,
		SizingPath:       sizingPath,
		RedePath:         redePath,
		AgentsMDPath:     agentsPath,
		MiniSitePath:     miniSitePath,
		ZipPath:          zipPath,
	}, nil
}

func renderAgentsMD(ir SpecIR) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# AGENTS.md • %s (Spec Suite Studio Reversa v%s)\n\n", ir.Meta.Slug, VersaoContrato)
	b.WriteString("Este repositorio contem a especificacao forense e operacional extraida pelo Studio Reversa.\n\n")
	b.WriteString("## Regra de Carregamento (3 Caminhos AIDD)\n")
	fmt.Fprintf(&b, "1. **Novo App no Padrao:** leia `spec_constituicao_%s.md` + `spec_blueprint_%s/02_DESIGN_SYSTEM_PIXEL.md`.\n", ir.Meta.Slug, ir.Meta.Slug)
	fmt.Fprintf(&b, "2. **Refatorar Legado / Quebrar Vendor-Lock:** leia `spec_constituicao_%s.md` + `PARITY_MATRIX.json`.\n", ir.Meta.Slug)
	fmt.Fprintf(&b, "3. **Recriacao 1:1 Cirurgica:** leia `spec_blueprint_%s/00_INDEX_MASTER.md` e carregue uma fatia de `05_DOMINIOS/*.md` por onda.\n\n", ir.Meta.Slug)
	b.WriteString("## Invariantes Inviolaveis (Nunca Quebrar)\n")
	for _, inv := range ir.Invariantes {
		fmt.Fprintf(&b, "- %s\n", inv)
	}
	b.WriteString("\n## Sizing & Ondas\n")
	fmt.Fprintf(&b, "- Complexidade: **%d/100 (%s)** | Ondas recomendadas: **%d**\n", ir.Sizing.ComplexidadeScore, ir.Sizing.Nivel, ir.Sizing.OndasRecomendadas)
	fmt.Fprintf(&b, "- Cenarios: MVP **%dh** | Paridade 1:1 **%dh** | Enterprise **%dh**\n", ir.Sizing.HorasMVP, ir.Sizing.HorasParidade, ir.Sizing.HorasEnterprise)
	return b.String()
}

func renderConstituicaoMD(ir SpecIR, pm MatrizParidade) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Spec Suite & Constituicao Tecnologica Forense • %s\n\n", ir.Meta.Slug)
	fmt.Fprintf(&b, "**Gerado por:** Studio Reversa v%s (UTC: %s)  \n", VersaoContrato, ir.GeradoEmUTC)
	fmt.Fprintf(&b, "**Classe do Alvo:** `%s` | **Tier Estimado:** %s | **Complexidade:** %d/100 (%s)  \n", ir.Meta.ClasseAlvo, ir.Meta.TierEstimado, ir.Sizing.ComplexidadeScore, ir.Sizing.Nivel)
	fmt.Fprintf(&b, "**Stack Principal:** %s | **Aderencia Studio Apps V8:** %s\n\n---\n\n", ir.Meta.StackPrincipal, ir.Meta.AderenciaStudioV8)

	b.WriteString("## 0. Sumario Forense, Sizing & Invariantes (3 Caminhos AIDD)\n\n")
	b.WriteString("| Metrica Extraida | Quantidade |\n| :--- | ---: |\n")
	fmt.Fprintf(&b, "| Arquivos Auditados (SHA-256 100%%) | %d |\n", ir.Meta.ArquivosTotal)
	fmt.Fprintf(&b, "| Linhas de Codigo Inspecionadas | %d |\n", ir.Meta.LinhasCodigoTotal)
	fmt.Fprintf(&b, "| Evidencias Rastreaveis (`EV-*`) | %d |\n", ir.Meta.TotalEvidencias)
	fmt.Fprintf(&b, "| Rotas HTTP • Paginas • RPCs • Edge | %d |\n", len(ir.RotasAPI))
	fmt.Fprintf(&b, "| Regras de Negocio (`RN-*`) • ADRs | %d / %d |\n", len(ir.RegrasNegocio), len(ir.ADRsRetroativos))
	fmt.Fprintf(&b, "| Simbolos • Componentes • Hooks • Tipos | %d |\n", len(ir.Simbolos))
	fmt.Fprintf(&b, "| Tabelas • FKs • Policies RLS | %d / %d / %d |\n", len(ir.Dados.Tabelas), len(ir.Dados.RelacoesFK), len(ir.Dados.PoliciesRLS))
	fmt.Fprintf(&b, "| Dependencias (SBOM) • Arestas Grafo | %d / %d |\n", len(ir.Dependencias), len(ir.GrafoModulos))
	fmt.Fprintf(&b, "| Alertas WCAG < 7.0:1 | %d |\n\n", len(ir.DesignSystem.AlertasWCAGMenor7))

	fmt.Fprintf(&b, "**Sizing (3 Cenarios):** MVP **%dh** • Paridade 1:1 **%dh** • Enterprise Hardening **%dh** (%d ondas recomendadas).\n\n",
		ir.Sizing.HorasMVP, ir.Sizing.HorasParidade, ir.Sizing.HorasEnterprise, ir.Sizing.OndasRecomendadas)

	b.WriteString("### O que o Agente NAO Pode Quebrar (Invariantes)\n\n")
	for _, inv := range ir.Invariantes {
		fmt.Fprintf(&b, "- %s\n", inv)
	}
	b.WriteString("\n")

	b.WriteString("## 1. Stack, Frameworks & Grafo de Acoplamento entre Modulos\n\n")
	fmt.Fprintf(&b, "- **Linguagens:** `%s`\n", strings.Join(ir.Meta.Linguagens, "`, `"))
	if len(ir.Meta.Frameworks) > 0 {
		fmt.Fprintf(&b, "- **Frameworks:** `%s`\n", strings.Join(ir.Meta.Frameworks, "`, `"))
	}
	if len(ir.FormatosEspeciais) > 0 {
		fmt.Fprintf(&b, "- **Formatos Especiais:** `%s`\n", strings.Join(ir.FormatosEspeciais, "`, `"))
	}
	fmt.Fprintf(&b, "- **Topologia:** %s\n\n", ir.Arquitetura.TopologiaDetectada)

	b.WriteString("```mermaid\nflowchart LR\n")
	if len(ir.GrafoModulos) > 0 {
		for i, e := range ir.GrafoModulos {
			if i >= 24 {
				break
			}
			fmt.Fprintf(&b, "  MOD_%s[\"%s\"] -->|%dx| MOD_%s[\"%s\"]\n", safeDomainSlug(e.Origem), e.Origem, e.Peso, safeDomainSlug(e.Destino), e.Destino)
		}
	} else {
		b.WriteString("  ENTRY[\"Entrada\"] --> CORE[\"" + ir.Meta.Slug + "\"]\n")
		for i, dom := range ir.Arquitetura.ModulosDominio {
			if i >= 12 {
				break
			}
			fmt.Fprintf(&b, "  CORE --> DOM_%s[\"%s\"]\n", safeDomainSlug(dom), dom)
		}
	}
	b.WriteString("```\n\n")

	b.WriteString("## 2. Regras de Negocio (`RN-*`) & ADRs Retroativos (`ADR-*`)\n\n")
	for _, a := range ir.ADRsRetroativos {
		fmt.Fprintf(&b, "- **%s • %s:** %s _(Evidencia: %s)_\n", a.ID, a.Titulo, a.Decisao, a.Evidencia)
	}
	b.WriteString("\n")
	if len(ir.RegrasNegocio) > 0 {
		b.WriteString("| ID | Dominio | Tipo | Regra Extraida | Origem |\n| :--- | :--- | :--- | :--- | :--- |\n")
		for i, rn := range ir.RegrasNegocio {
			if i >= 35 {
				fmt.Fprintf(&b, "\n*(+%d regras em `12_REGRAS_NEGOCIO_E_ADRS.md`)*\n", len(ir.RegrasNegocio)-35)
				break
			}
			fmt.Fprintf(&b, "| `%s` | `%s` | `%s` | %s | `%s` |\n", rn.ID, rn.Dominio, rn.Tipo, rn.Descricao, rn.OrigemRef)
		}
		b.WriteString("\n")
	}

	b.WriteString("## 3. Superficie Completa de Rotas, Paginas, RPCs & Operacoes BaaS\n\n")
	if len(ir.RotasAPI) == 0 {
		b.WriteString("- Nenhuma rota declarada.\n\n")
	} else {
		b.WriteString("| Tipo | Metodo | Caminho / Alvo | Handler | Origem (`arquivo:linha`) |\n| :--- | :--- | :--- | :--- | :--- |\n")
		for i, r := range ir.RotasAPI {
			if i >= 45 {
				fmt.Fprintf(&b, "\n*(+%d rotas adicionais em `04_API_PAGINAS_E_EVENTOS.md`)*\n", len(ir.RotasAPI)-45)
				break
			}
			fmt.Fprintf(&b, "| `%s` | `%s` | `%s` | `%s` | `%s` |\n", r.Tipo, r.Metodo, r.Caminho, r.Handler, r.OrigemRef)
		}
		b.WriteString("\n")
	}

	b.WriteString("## 4. Catalogo Cirurgico de Simbolos, Componentes & Tipos\n\n")
	if len(ir.Simbolos) == 0 {
		b.WriteString("- Nenhum simbolo exportado detectado.\n\n")
	} else {
		b.WriteString("| Tipo | Simbolo | Dominio | Origem (`arquivo:linha`) |\n| :--- | :--- | :--- | :--- |\n")
		for i, s := range ir.Simbolos {
			if i >= 45 {
				fmt.Fprintf(&b, "\n*(+%d simbolos em `10_CATALOGO_SIMBOLOS_E_TIPOS.md`)*\n", len(ir.Simbolos)-45)
				break
			}
			fmt.Fprintf(&b, "| `%s` | `%s` | `%s` | `%s` |\n", s.Tipo, s.Nome, s.Dominio, s.OrigemRef)
		}
		b.WriteString("\n")
	}

	b.WriteString("## 5. Modelo de Dados, Foreign Keys & Policies RLS\n\n")
	fmt.Fprintf(&b, "- **Tabelas:** %d | **FKs:** %d | **Policies RLS:** %d | **Funcoes SQL:** %d | **Triggers:** %d\n\n",
		len(ir.Dados.Tabelas), len(ir.Dados.RelacoesFK), len(ir.Dados.PoliciesRLS), len(ir.Dados.FuncoesSQL), len(ir.Dados.TriggersSQL))
	if len(ir.Dados.Tabelas) > 0 {
		b.WriteString("```mermaid\nerDiagram\n")
		for i, t := range ir.Dados.Tabelas {
			if i >= 24 {
				break
			}
			fmt.Fprintf(&b, "  %s {\n    string id\n  }\n", safeDomainSlug(t.Nome))
		}
		for _, fk := range ir.Dados.RelacoesFK {
			fmt.Fprintf(&b, "  %s ||--o{ %s : \"%s\"\n", safeDomainSlug(fk.TabelaDestino), safeDomainSlug(fk.TabelaOrigem), fk.ColunaOrigem)
		}
		b.WriteString("```\n\n")
	}

	b.WriteString("## 6. Design System, SBOM, Seguranca & Forense\n\n")
	fmt.Fprintf(&b, "- **Tokens CSS:** %d | **Tailwind:** %t | **OverflowGuard:** %t | **WCAG < 7:1:** %d\n",
		len(ir.DesignSystem.TokensCSS), ir.DesignSystem.TemTailwind, ir.DesignSystem.TemOverflowGuard, len(ir.DesignSystem.AlertasWCAGMenor7))
	fmt.Fprintf(&b, "- **SBOM:** %d pacotes | **Auth:** `%s` | **Env Vars:** %d\n", len(ir.Dependencias), strings.Join(ir.Seguranca.MecanismosAuth, "`, `"), len(ir.Infra.EnvVars))
	fmt.Fprintf(&b, "- **Hosts Externos:** %d | **Paridade:** %d itens\n\n", len(ir.Integracoes), len(pm.Itens))

	b.WriteString("## 7. Limitacoes & Pontos Cegos Explicitos\n\n")
	for _, l := range ir.Limitacoes {
		fmt.Fprintf(&b, "- %s\n", l)
	}
	b.WriteString("\n## 8. Anticorpos & Prompt-Mestre AIDD\n\n")
	for _, ac := range ir.Anticorpos {
		fmt.Fprintf(&b, "- **[%s] (%s):** %s (`%s`)\n", ac.Codigo, ac.Severidade, ac.Descricao, ac.OrigemRef)
	}
	b.WriteString("\n```text\n")
	fmt.Fprintf(&b, "Leia AGENTS.md, spec_constituicao_%s.md e spec_blueprint_%s/00_INDEX_MASTER.md.\n", ir.Meta.Slug, ir.Meta.Slug)
	b.WriteString("Respeite todas as RNs, ADRs e Invariantes. Execute em ondas com testes e gate de contraste >= 7:1.\n```\n")
	return b.String()
}

func renderIndexMasterMD(ir SpecIR, env EnvelopeEvidencia, pm MatrizParidade) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Blueprint Nanometrico Master • %s (v%s)\n\n", ir.Meta.Slug, VersaoContrato)
	fmt.Fprintf(&b, "- **Job ID:** `%s` | **Arquivos:** %d/%d (SHA-256 100%%) | **Linhas:** %d | **Score:** %d/100\n",
		env.JobID, env.ArquivosLidos, env.ArquivosTotal, ir.Meta.LinhasCodigoTotal, ir.Sizing.ComplexidadeScore)
	fmt.Fprintf(&b, "- **Evidencias:** %d | **Regras RN:** %d | **ADRs:** %d | **Rotas:** %d | **Tabelas/RLS:** %d/%d | **Simbolos:** %d | **SBOM:** %d\n\n",
		len(env.Funcionalidades), len(ir.RegrasNegocio), len(ir.ADRsRetroativos), len(ir.RotasAPI), len(ir.Dados.Tabelas), len(ir.Dados.PoliciesRLS), len(ir.Simbolos), len(ir.Dependencias))

	b.WriteString("## Mapa de Carregamento Modular (14 Capitulos + Dominios)\n\n")
	b.WriteString("| Arquivo | Conteudo |\n| :--- | :--- |\n")
	b.WriteString("| `01_TOPOLOGIA.md` | Inventario SHA-256 completo |\n")
	b.WriteString("| `02_DESIGN_SYSTEM_PIXEL.md` | Tokens CSS, fontes, keyframes, WCAG AAA |\n")
	b.WriteString("| `03_DADOS_RLS_E_ESTADOS.md` | Tabelas, FKs, Policies RLS, Triggers, Funcoes |\n")
	b.WriteString("| `04_API_PAGINAS_E_EVENTOS.md` | Rotas HTTP, paginas SPA, RPCs, Edge Functions |\n")
	b.WriteString("| `06_VENDOR_LOCK_E_INTEGRACOES.md` | Integracoes externas e matriz de paridade |\n")
	b.WriteString("| `07_INFRA_ENV_E_GATES.md` | Docker, Swarm, Env Vars e portas |\n")
	b.WriteString("| `08_SBOM_DEPENDENCIAS.md` | SBOM multi-linguagem completo |\n")
	b.WriteString("| `09_SEGURANCA_E_AUTH.md` | Auth, RBAC e riscos estaticos |\n")
	b.WriteString("| `10_CATALOGO_SIMBOLOS_E_TIPOS.md` | Componentes, hooks, structs, tipos e classes |\n")
	b.WriteString("| `11_FORENSE_BINARIA_E_MOBILE.md` | Entropia Shannon, R2, imports e Manifest mobile |\n")
	b.WriteString("| `12_REGRAS_NEGOCIO_E_ADRS.md` | Regras RN-* e ADRs retroativos ADR-* |\n")
	b.WriteString("| `13_GRAFO_MODULOS_E_CONTRATOS.md` | Acoplamento interno e invariantes |\n")
	b.WriteString("| `14_SIZING_E_LIMITACOES.md` | Complexidade 3 cenarios e pontos cegos |\n\n")

	b.WriteString("## Fatias de Dominio (`05_DOMINIOS/`)\n\n")
	doms := make([]string, 0, len(ir.Dominios))
	for d := range ir.Dominios {
		doms = append(doms, d)
	}
	sort.Strings(doms)
	for _, d := range doms {
		fmt.Fprintf(&b, "- [`05_DOMINIOS/%s.md`](05_DOMINIOS/%s.md) (%d evidencias)\n", safeDomainSlug(d), safeDomainSlug(d), len(ir.Dominios[d]))
	}
	return b.String()
}

func renderRegrasADRsMD(ir SpecIR) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 12 • Regras de Negocio (RN-*) & ADRs Retroativos (%s)\n\n", ir.Meta.Slug)
	b.WriteString("## Decisoes Arquiteturais Retroativas (ADRs)\n\n")
	for _, a := range ir.ADRsRetroativos {
		fmt.Fprintf(&b, "### %s • %s\n- **Decisao:** %s\n- **Evidencia:** %s\n- **Impacto:** %s\n\n", a.ID, a.Titulo, a.Decisao, a.Evidencia, a.Impacto)
	}
	b.WriteString("## Regras de Negocio Extraidas\n\n")
	if len(ir.RegrasNegocio) == 0 {
		return b.String() + "- Nenhuma regra condicional explicita catalogada.\n"
	}
	b.WriteString("| ID | Dominio | Tipo | Descricao | Origem |\n| :--- | :--- | :--- | :--- | :--- |\n")
	for _, rn := range ir.RegrasNegocio {
		fmt.Fprintf(&b, "| `%s` | `%s` | `%s` | %s | `%s` |\n", rn.ID, rn.Dominio, rn.Tipo, rn.Descricao, rn.OrigemRef)
	}
	return b.String()
}

func renderGrafoModulosMD(ir SpecIR) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 13 • Grafo de Dependencias Internas & Invariantes (%s)\n\n", ir.Meta.Slug)
	b.WriteString("## Invariantes Inviolaveis\n\n")
	for _, inv := range ir.Invariantes {
		fmt.Fprintf(&b, "- %s\n", inv)
	}
	b.WriteString("\n## Arestas de Acoplamento entre Modulos\n\n")
	if len(ir.GrafoModulos) == 0 {
		return b.String() + "- Sem acoplamento interno detectado.\n"
	}
	b.WriteString("| Modulo Origem | Modulo Destino | Imports |\n| :--- | :--- | ---: |\n")
	for _, e := range ir.GrafoModulos {
		fmt.Fprintf(&b, "| `%s` | `%s` | %d |\n", e.Origem, e.Destino, e.Peso)
	}
	return b.String()
}

func renderSizingLimitacoesMD(ir SpecIR) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 14 • Sizing (3 Cenarios) & Limitacoes Explicitas (%s)\n\n", ir.Meta.Slug)
	fmt.Fprintf(&b, "- **Score de Complexidade:** %d/100 (%s)\n", ir.Sizing.ComplexidadeScore, ir.Sizing.Nivel)
	fmt.Fprintf(&b, "- **Cenario 1 • MVP Enxuto:** ~%d horas\n", ir.Sizing.HorasMVP)
	fmt.Fprintf(&b, "- **Cenario 2 • Paridade Funcional 1:1:** ~%d horas\n", ir.Sizing.HorasParidade)
	fmt.Fprintf(&b, "- **Cenario 3 • Enterprise Hardening:** ~%d horas\n", ir.Sizing.HorasEnterprise)
	fmt.Fprintf(&b, "- **Ondas Recomendadas:** %d ondas\n\n", ir.Sizing.OndasRecomendadas)

	b.WriteString("## Pontos Cegos & Limitacoes Explicitas\n\n")
	for _, l := range ir.Limitacoes {
		fmt.Fprintf(&b, "- %s\n", l)
	}
	return b.String()
}

func renderTopologiaMD(ir SpecIR, env EnvelopeEvidencia) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 01 • Topologia e Inventario SHA-256 (%s)\n\n", ir.Meta.Slug)
	fmt.Fprintf(&b, "**Topologia:** %s | **Linhas:** %d\n\n", ir.Arquitetura.TopologiaDetectada, ir.Meta.LinhasCodigoTotal)
	b.WriteString("| Caminho | Tamanho (B) | SHA-256 (prefixo) |\n| :--- | ---: | :--- |\n")
	for _, it := range env.Inventario {
		fmt.Fprintf(&b, "| `%s` | %d | `%s` |\n", it.Caminho, it.Tamanho, it.SHA256[:16])
	}
	return b.String()
}

func renderDesignSystemMD(ir SpecIR) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 02 • Design System Pixel & WCAG AAA (%s)\n\n", ir.Meta.Slug)
	fmt.Fprintf(&b, "- **Telas:** %d (`%s`)\n", len(ir.DesignSystem.TelasArquivos), strings.Join(ir.DesignSystem.TelasArquivos, "`, `"))
	fmt.Fprintf(&b, "- **Tailwind:** %t | **Overflow Guard:** %t | **No-Wrap Badges:** %t\n", ir.DesignSystem.TemTailwind, ir.DesignSystem.TemOverflowGuard, ir.DesignSystem.TemNowrapBadges)
	if len(ir.DesignSystem.Fontes) > 0 {
		fmt.Fprintf(&b, "- **Fontes:** `%s`\n", strings.Join(ir.DesignSystem.Fontes, "`, `"))
	}
	if len(ir.DesignSystem.Breakpoints) > 0 {
		fmt.Fprintf(&b, "- **Breakpoints:** `%s`\n", strings.Join(ir.DesignSystem.Breakpoints, "`, `"))
	}
	if len(ir.DesignSystem.Keyframes) > 0 {
		fmt.Fprintf(&b, "- **Keyframes:** `%s`\n", strings.Join(ir.DesignSystem.Keyframes, "`, `"))
	}
	b.WriteString("\n## Tokens CSS Extraidos\n\n| Token | Valor |\n| :--- | :--- |\n")
	keys := make([]string, 0, len(ir.DesignSystem.TokensCSS))
	for k := range ir.DesignSystem.TokensCSS {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(&b, "| `%s` | `%s` |\n", k, ir.DesignSystem.TokensCSS[k])
	}
	b.WriteString("\n## Auditoria WCAG AAA (< 7.0:1)\n\n")
	if len(ir.DesignSystem.AlertasWCAGMenor7) == 0 {
		b.WriteString("- Nenhuma violacao < 7.0:1 detectada contra canvas claro.\n")
	} else {
		b.WriteString("| Arquivo | Cor | Fundo | Razao |\n| :--- | :--- | :--- | ---: |\n")
		for _, a := range ir.DesignSystem.AlertasWCAGMenor7 {
			fmt.Fprintf(&b, "| `%s` | `%s` | `%s` | %.2f:1 |\n", a.Arquivo, a.Cor, a.Fundo, a.Razao)
		}
	}
	return b.String()
}

func renderDadosMD(ir SpecIR) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 03 • Modelo de Dados, FKs, Policies RLS & Estados (%s)\n\n", ir.Meta.Slug)
	if len(ir.Dados.RelacoesFK) > 0 {
		b.WriteString("## Foreign Keys\n\n| Origem | Coluna | Destino | Ref |\n| :--- | :--- | :--- | :--- |\n")
		for _, fk := range ir.Dados.RelacoesFK {
			fmt.Fprintf(&b, "| `%s` | `%s` | `%s` | `%s` |\n", fk.TabelaOrigem, fk.ColunaOrigem, fk.TabelaDestino, fk.ColunaDestino)
		}
		b.WriteString("\n")
	}
	if len(ir.Dados.PoliciesRLS) > 0 {
		b.WriteString("## Policies RLS (Row-Level Security)\n\n| Policy | Tabela | Acao | Origem |\n| :--- | :--- | :--- | :--- |\n")
		for _, p := range ir.Dados.PoliciesRLS {
			fmt.Fprintf(&b, "| %s | `%s` | `%s` | `%s` |\n", p.Nome, p.Tabela, p.Acao, p.OrigemRef)
		}
		b.WriteString("\n")
	}
	b.WriteString("## Tabelas\n\n")
	for _, t := range ir.Dados.Tabelas {
		fmt.Fprintf(&b, "### `%s` (`%s`)\n- Colunas: `%s`\n\n", t.Nome, t.OrigemRef, strings.Join(t.Colunas, "`, `"))
	}
	if len(ir.Dados.FuncoesSQL) > 0 {
		fmt.Fprintf(&b, "## Funcoes / RPCs SQL\n- `%s`\n\n", strings.Join(ir.Dados.FuncoesSQL, "`, `"))
	}
	if len(ir.Dados.TriggersSQL) > 0 {
		fmt.Fprintf(&b, "## Triggers SQL\n- `%s`\n\n", strings.Join(ir.Dados.TriggersSQL, "`, `"))
	}
	if len(ir.Dados.Indices) > 0 {
		fmt.Fprintf(&b, "## Indices SQL\n- `%s`\n\n", strings.Join(ir.Dados.Indices, "`, `"))
	}
	if len(ir.Dados.StructsGo) > 0 {
		fmt.Fprintf(&b, "## Structs Go\n- `%s`\n", strings.Join(ir.Dados.StructsGo, "`, `"))
	}
	return b.String()
}

func renderAPIMD(ir SpecIR) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 04 • Rotas API, Paginas SPA, RPCs & Edge Functions (%s)\n\n", ir.Meta.Slug)
	if len(ir.RotasAPI) == 0 {
		return b.String() + "Nenhuma rota ou chamada de endpoint detectada.\n"
	}
	b.WriteString("| Tipo | Metodo | Caminho / Operacao | Handler | Origem |\n| :--- | :--- | :--- | :--- | :--- |\n")
	for _, r := range ir.RotasAPI {
		fmt.Fprintf(&b, "| `%s` | `%s` | `%s` | `%s` | `%s` |\n", r.Tipo, r.Metodo, r.Caminho, r.Handler, r.OrigemRef)
	}
	return b.String()
}

func renderIntegracoesMD(ir SpecIR, pm MatrizParidade) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 06 • Integracoes Externas & Quebra de Vendor-Lock (%s)\n\n", ir.Meta.Slug)
	b.WriteString("| EvidenceID | Servico/Host | Vendor-Lock | Origem |\n| :--- | :--- | :---: | :--- |\n")
	for _, it := range ir.Integracoes {
		fmt.Fprintf(&b, "| `%s` | `%s` | %t | `%s` |\n", it.EvidenceID, it.Nome, it.VendorLock, it.OrigemRef)
	}
	b.WriteString("\n## Matriz de Paridade & Destino Proprietario\n\n")
	b.WriteString("| EvidenceID | Item | Status | Destino |\n| :--- | :--- | :--- | :--- |\n")
	for _, p := range pm.Itens {
		fmt.Fprintf(&b, "| `%s` | %s | `%s` | `%s` |\n", p.EvidenceID, p.FuncionalidadeOriginal, p.Status, p.DestinoProprietario)
	}
	return b.String()
}

func renderInfraGatesMD(ir SpecIR) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 07 • Infraestrutura, Env Vars & Gates (%s)\n\n", ir.Meta.Slug)
	fmt.Fprintf(&b, "- Dockerfile: %t | Docker Stack: %t | Compose: %t\n", ir.Infra.TemDockerfile, ir.Infra.TemDockerStack, ir.Infra.TemCompose)
	if len(ir.Infra.Portas) > 0 {
		fmt.Fprintf(&b, "- Portas: `%s`\n", strings.Join(ir.Infra.Portas, "`, `"))
	}
	if len(ir.Infra.EnvVars) > 0 {
		fmt.Fprintf(&b, "\n## Variaveis de Ambiente Detectadas (%d)\n\n- `%s`\n", len(ir.Infra.EnvVars), strings.Join(ir.Infra.EnvVars, "`, `"))
	}
	return b.String()
}

func renderSBOMMD(ir SpecIR) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 08 • SBOM Completo de Dependencias (%s)\n\n", ir.Meta.Slug)
	if len(ir.Dependencias) == 0 {
		return b.String() + "Nenhum manifesto de dependencia detectado.\n"
	}
	b.WriteString("| Ecossistema | Pacote | Versao | Origem |\n| :--- | :--- | :--- | :--- |\n")
	for _, d := range ir.Dependencias {
		fmt.Fprintf(&b, "| `%s` | `%s` | `%s` | `%s` |\n", d.Ecossistema, d.Nome, d.Versao, d.OrigemRef)
	}
	return b.String()
}

func renderSegurancaMD(ir SpecIR) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 09 • Arquitetura de Autenticacao, RBAC & Superficie de Risco (%s)\n\n", ir.Meta.Slug)
	fmt.Fprintf(&b, "- **Auth:** `%s`\n", strings.Join(ir.Seguranca.MecanismosAuth, "`, `"))
	fmt.Fprintf(&b, "- **Roles:** `%s`\n\n", strings.Join(ir.Seguranca.PapeisRBAC, "`, `"))
	if len(ir.Seguranca.RiscosEstaticos) == 0 {
		b.WriteString("- Nenhum padrao inseguro (XSS/eval/CORS wildcard) encontrado.\n")
	} else {
		b.WriteString("| Categoria | Detalhe | Origem |\n| :--- | :--- | :--- |\n")
		for _, r := range ir.Seguranca.RiscosEstaticos {
			fmt.Fprintf(&b, "| `%s` | %s | `%s` |\n", r.Categoria, r.Detalhe, r.OrigemRef)
		}
	}
	return b.String()
}

func renderSimbolosMD(ir SpecIR) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 10 • Catalogo Completo de Simbolos, Componentes & Tipos (%s)\n\n", ir.Meta.Slug)
	if len(ir.Simbolos) == 0 {
		return b.String() + "Nenhum simbolo exportado encontrado.\n"
	}
	b.WriteString("| Tipo | Nome | Dominio | Origem |\n| :--- | :--- | :--- | :--- |\n")
	for _, s := range ir.Simbolos {
		fmt.Fprintf(&b, "| `%s` | `%s` | `%s` | `%s` |\n", s.Tipo, s.Nome, s.Dominio, s.OrigemRef)
	}
	return b.String()
}

func renderForenseMD(ir SpecIR) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 11 • Forense Binaria, Radare2, Entropia & Mobile (%s)\n\n", ir.Meta.Slug)
	if len(ir.Arquitetura.Binarios) == 0 && ir.Mobile == nil {
		return b.String() + "Alvo composto exclusivamente por codigo-fonte ou superficie web (sem executaveis binarios/APK/IPA).\n"
	}
	for _, bi := range ir.Arquitetura.Binarios {
		fmt.Fprintf(&b, "## `%s`\n", bi.Caminho)
		fmt.Fprintf(&b, "- Formato: **%s** | Arquitetura: **%s** | Magic: `%s`\n", bi.Formato, bi.Arquitetura, bi.MagicFile)
		fmt.Fprintf(&b, "- Entropia Shannon: `%.2f bits/B` | Possivel Packer/Ofuscacao: **%t**\n", bi.EntropiaShannon, bi.PossivelPacker)
		if len(bi.Secoes) > 0 {
			fmt.Fprintf(&b, "- Secoes (%d): `%s`\n", len(bi.Secoes), strings.Join(bi.Secoes, "`, `"))
		}
		if len(bi.Imports) > 0 {
			fmt.Fprintf(&b, "- Imports/DLLs (%d): `%s`\n", len(bi.Imports), strings.Join(bi.Imports, "`, `"))
		}
		if len(bi.FuncoesR2) > 0 {
			b.WriteString("\n### Funcoes Desmontadas (Radare2)\n| Funcao | Endereco | Tamanho |\n| :--- | :--- | ---: |\n")
			for _, fn := range bi.FuncoesR2 {
				fmt.Fprintf(&b, "| `%s` | `%s` | %d |\n", fn.Nome, fn.Endereco, fn.Tamanho)
			}
		}
		if len(bi.StringsCriticas) > 0 {
			fmt.Fprintf(&b, "\n### Strings Criticas Extraidas\n```\n%s\n```\n", strings.Join(bi.StringsCriticas, "\n"))
		}
		b.WriteString("\n")
	}
	if ir.Mobile != nil {
		fmt.Fprintf(&b, "## Manifest Mobile (%s)\n", ir.Mobile.Plataforma)
		fmt.Fprintf(&b, "- Package / Bundle ID: `%s` (`%s`)\n", ir.Mobile.PacoteID, ir.Mobile.OrigemRef)
		if len(ir.Mobile.Permissoes) > 0 {
			fmt.Fprintf(&b, "- Permissoes (%d): `%s`\n", len(ir.Mobile.Permissoes), strings.Join(ir.Mobile.Permissoes, "`, `"))
		}
	}
	return b.String()
}

func renderDominioMD(slug, dominio string, fatos []SpecFato) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 05 • Dominio `%s` (%s)\n\n", dominio, slug)
	b.WriteString("| EvidenceID | Tipo | Elemento | Detalhe | Origem |\n| :--- | :--- | :--- | :--- | :--- |\n")
	for _, f := range fatos {
		fmt.Fprintf(&b, "| `%s` | `%s` | %s | %s | `%s` |\n", f.EvidenceID, f.Tipo, f.Nome, f.Detalhe, f.OrigemRef)
	}
	return b.String()
}

func renderRedeDecompMD(ir SpecIR) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# 15 • Rede Dinamica (Chromium CDP) & Decompilacao C (%s)\n\n", ir.Meta.Slug)

	b.WriteString("## 1. Captura Dinamica de Rede, WebSockets & Storage\n")
	if ir.RedeDinamica == nil {
		b.WriteString("- Nenhum trace CDP dinamico disponivel (alvo estatico ou modo nao-URL).\n\n")
	} else {
		fmt.Fprintf(&b, "- **URL Alvo:** `%s`\n", ir.RedeDinamica.URLAlvo)
		fmt.Fprintf(&b, "- **Requisicoes Capturadas:** %d | **Endpoints API:** %d | **WebSockets:** %d | **Storage Keys:** %d\n\n",
			len(ir.RedeDinamica.Requisicoes), len(ir.RedeDinamica.EndpointsAPI), len(ir.RedeDinamica.WebSockets), len(ir.RedeDinamica.StorageKeys))
		if len(ir.RedeDinamica.Requisicoes) > 0 {
			b.WriteString("| Metodo | Tipo | Status | URL | Auth |\n| :--- | :--- | :--- | :--- | :--- |\n")
			for _, req := range ir.RedeDinamica.Requisicoes {
				fmt.Fprintf(&b, "| `%s` | `%s` | `%d` | `%s` | `%s` |\n", req.Metodo, req.Tipo, req.Status, req.URL, req.AuthHeader)
			}
			b.WriteString("\n")
		}
		if len(ir.RedeDinamica.StorageKeys) > 0 {
			fmt.Fprintf(&b, "- **Chaves Storage:** `%s`\n", strings.Join(ir.RedeDinamica.StorageKeys, "`, `"))
		}
		if len(ir.RedeDinamica.ConsoleErros) > 0 {
			fmt.Fprintf(&b, "- **Console Errors (%d):** %s\n", len(ir.RedeDinamica.ConsoleErros), strings.Join(ir.RedeDinamica.ConsoleErros, " ; "))
		}
		b.WriteString("\n")
	}

	b.WriteString("## 2. Pseudocodigo C Decompilado (Ghidra Headless & Radare2 pdc)\n")
	totalDecomp := 0
	for _, bi := range ir.Arquitetura.Binarios {
		if len(bi.Decompilacoes) == 0 {
			continue
		}
		fmt.Fprintf(&b, "### Binario `%s`\n\n", bi.Caminho)
		for _, fn := range bi.Decompilacoes {
			totalDecomp++
			fmt.Fprintf(&b, "#### `%s` @ `%s` (Motor: %s)\n```c\n%s\n```\n\n", fn.Funcao, fn.Endereco, fn.Motor, fn.Pseudocodigo)
		}
	}
	if totalDecomp == 0 {
		b.WriteString("- Nenhuma funcao nativa decompilada neste workspace.\n")
	}
	return b.String()
}

func writeJSONPretty(path string, v any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o600)
}

func empacotarPastaEmZip(srcDir, dstZip, skipFileName string) error {
	out, err := os.Create(dstZip)
	if err != nil {
		return err
	}
	defer out.Close()

	zw := zip.NewWriter(out)
	defer zw.Close()

	return filepath.WalkDir(srcDir, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() {
			return walkErr
		}
		if filepath.Base(path) == skipFileName {
			return nil
		}
		rel, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}
		w, err := zw.Create(filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	})
}
