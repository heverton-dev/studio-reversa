package extrator

import (
	"bytes"
	"context"
	"fmt"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// renderEnterprisePDFHTML compila o Dossie Executivo e Tecnico Enterprise em HTML/CSS A4 pronto para Chromium Headless.
func renderEnterprisePDFHTML(ir SpecIR, pm MatrizParidade, j Job) string {
	esc := html.EscapeString
	var b strings.Builder

	const svgBrandMark = `<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 3l8 4.5v9L12 21l-8-4.5v-9L12 3z"></path><path d="M12 12l8-4.5"></path><path d="M12 12v9"></path><path d="M12 12L4 7.5"></path></svg>`

	refAlvo := strings.TrimSpace(j.Referencia)
	if refAlvo == "" {
		refAlvo = ir.Meta.Slug
	}
	baseLegal := strings.TrimSpace(j.BaseLegal)
	if baseLegal == "" {
		baseLegal = "software_proprio"
	}
	tipoOrigem := strings.TrimSpace(j.TipoOrigem)
	if tipoOrigem == "" {
		tipoOrigem = ir.Meta.ClasseAlvo
	}

	b.WriteString(`<!DOCTYPE html><html lang="pt-BR"><head><meta charset="UTF-8">`)
	fmt.Fprintf(&b, `<title>Dossie Enterprise • %s</title>`, esc(ir.Meta.Slug))
	b.WriteString(`<style>
@page {
  size: A4 portrait;
  margin: 18mm 14mm 18mm 14mm;
  @top-left {
    content: "STUDIO REVERSA • SPEC SUITE ENTERPRISE";
    font-family: Inter, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
    font-size: 7.5pt;
    font-weight: 700;
    color: #64748B;
    letter-spacing: 0.06em;
  }
  @top-right {
    content: "` + esc(ir.Meta.Slug) + `";
    font-family: Inter, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
    font-size: 7.5pt;
    font-weight: 600;
    color: #0B534C;
  }
  @bottom-left {
    content: "Engenharia Reversa Clean-Room • Rastreabilidade SHA-256";
    font-family: Inter, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
    font-size: 7.5pt;
    color: #64748B;
  }
  @bottom-right {
    content: "Pagina " counter(page) " de " counter(pages);
    font-family: Inter, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
    font-size: 7.5pt;
    font-weight: 700;
    color: #0F172A;
  }
}
@page :first {
  margin: 0;
  @top-left { content: none; }
  @top-right { content: none; }
  @bottom-left { content: none; }
  @bottom-right { content: none; }
}
* { box-sizing: border-box; margin: 0; padding: 0; -webkit-print-color-adjust: exact; print-color-adjust: exact; }
body { font-family: Inter, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; color: #0F172A; font-size: 9.2pt; line-height: 1.48; background: #FFFFFF; }
code { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; font-size: 7.8pt; background: #F1F5F9; color: #0F172A; padding: 1px 4px; border-radius: 4px; word-break: break-all; }

/* Capa Executiva */
.cover {
  height: 297mm;
  padding: 20mm 18mm 18mm 18mm;
  background: linear-gradient(155deg, #072F2B 0%, #0B534C 45%, #0F172A 100%);
  color: #FFFFFF;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  page-break-after: always;
}
.cover-top { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.brand-row { display: flex; align-items: center; gap: 12px; }
.squircle {
  width: 44px; height: 44px; border-radius: 12px;
  background: #FFFFFF; color: #0B534C;
  display: inline-flex; align-items: center; justify-content: center;
}
.squircle svg { width: 24px; height: 24px; stroke: currentColor; fill: none; stroke-width: 1.8; stroke-linecap: round; stroke-linejoin: round; }
.brand-txt { font-size: 14pt; letter-spacing: -0.02em; }
.brand-txt strong { font-weight: 900; }
.cover-pill {
  padding: 5px 12px; border-radius: 999px;
  border: 1px solid rgba(255,255,255,0.28);
  background: rgba(255,255,255,0.1);
  font-size: 7.5pt; font-weight: 700; letter-spacing: 0.08em; text-transform: uppercase;
}
.cover-hero { margin: 18mm 0 10mm 0; }
.cover-kicker { font-size: 8.5pt; text-transform: uppercase; letter-spacing: 0.14em; color: #99F6E4; font-weight: 700; margin-bottom: 8px; }
.cover-title { font-size: 30pt; font-weight: 900; line-height: 1.1; letter-spacing: -0.03em; margin-bottom: 10px; word-break: break-word; }
.cover-sub { font-size: 11pt; color: #CBD5E1; max-width: 155mm; line-height: 1.5; }
.cover-ref { margin-top: 10px; font-family: ui-monospace, monospace; font-size: 8.5pt; color: #E2E8F0; background: rgba(15,23,42,0.45); padding: 7px 11px; border-radius: 8px; border: 1px solid rgba(255,255,255,0.16); word-break: break-all; }
.cover-kpis { display: grid; grid-template-columns: repeat(3, 1fr); gap: 10px; margin: 8mm 0; }
.ckpi { background: rgba(255,255,255,0.08); border: 1px solid rgba(255,255,255,0.18); border-radius: 12px; padding: 12px 14px; }
.ckpi span { display: block; font-size: 7.2pt; text-transform: uppercase; letter-spacing: 0.07em; color: #99F6E4; font-weight: 700; margin-bottom: 4px; }
.ckpi b { font-size: 20pt; font-weight: 800; color: #FFFFFF; display: block; }
.ckpi small { font-size: 7.5pt; color: #CBD5E1; }
.cover-meta {
  display: grid; grid-template-columns: repeat(2, 1fr); gap: 8px 18px;
  border-top: 1px solid rgba(255,255,255,0.2); padding-top: 12px; font-size: 8pt; color: #CBD5E1;
}
.cover-meta b { color: #FFFFFF; font-weight: 700; }

/* Estrutura Editorial */
.sec { margin-bottom: 14px; }
.sec-break { page-break-before: always; }
.sec-num { font-size: 7.5pt; font-weight: 800; text-transform: uppercase; letter-spacing: 0.1em; color: #0B534C; margin-bottom: 2px; }
h1.sec-title { font-size: 14.5pt; font-weight: 800; color: #0F172A; letter-spacing: -0.02em; border-bottom: 1.5px solid #0B534C; padding-bottom: 5px; margin-bottom: 9px; }
h2.sub-title { font-size: 10.5pt; font-weight: 700; color: #0F172A; margin: 10px 0 5px 0; }
p.lead { font-size: 9pt; color: #334155; margin-bottom: 8px; }

.callout {
  background: #F0FDF9; border: 1px solid #99F6E4; border-radius: 10px; padding: 10px 12px; margin: 8px 0 10px 0; break-inside: avoid;
}
.callout strong { color: #0B534C; font-size: 9pt; display: block; margin-bottom: 3px; }
.callout p { font-size: 8.4pt; color: #1E293B; }

.grid-3 { display: grid; grid-template-columns: repeat(3, 1fr); gap: 9px; margin: 8px 0; }
.grid-2 { display: grid; grid-template-columns: repeat(2, 1fr); gap: 9px; margin: 8px 0; }
.card {
  background: #F8FAFC; border: 1px solid #E2E8F0; border-radius: 10px; padding: 10px 11px; break-inside: avoid;
}
.card-tag { font-size: 7pt; font-weight: 800; text-transform: uppercase; letter-spacing: 0.06em; color: #0B534C; margin-bottom: 3px; }
.card h3 { font-size: 9.4pt; font-weight: 700; color: #0F172A; margin-bottom: 4px; }
.card p { font-size: 8pt; color: #475569; line-height: 1.42; }
.sizing-card { background: #F8FAFC; border: 1px solid #CBD5E1; border-radius: 10px; padding: 10px 12px; break-inside: avoid; }
.sizing-card span { font-size: 7.2pt; font-weight: 700; text-transform: uppercase; color: #64748B; display: block; }
.sizing-card b { font-size: 16pt; font-weight: 800; color: #0B534C; display: block; margin: 2px 0; }
.sizing-card small { font-size: 7.6pt; color: #475569; }

.toc { display: grid; grid-template-columns: repeat(2, 1fr); gap: 6px 16px; margin: 8px 0 12px 0; }
.toc-item { display: flex; justify-content: space-between; gap: 8px; padding: 5px 8px; background: #F8FAFC; border: 1px solid #E2E8F0; border-radius: 7px; font-size: 8.2pt; }
.toc-item b { color: #0B534C; }

table { width: 100%; border-collapse: collapse; margin: 6px 0 10px 0; font-size: 7.9pt; }
thead { display: table-header-group; }
tr { break-inside: avoid; }
th, td { border: 1px solid #E2E8F0; padding: 4.5px 6.5px; text-align: left; vertical-align: top; }
th { background: #F1F5F9; color: #334155; font-size: 7pt; font-weight: 800; text-transform: uppercase; letter-spacing: 0.04em; white-space: nowrap; }
tbody tr:nth-child(even) { background: #F8FAFC; }
.nw { white-space: nowrap; }
.note-cap { font-size: 7.5pt; color: #64748B; font-style: italic; margin-top: -4px; margin-bottom: 8px; }
ul.clean { padding-left: 15px; margin: 4px 0 8px 0; }
ul.clean li { font-size: 8.2pt; color: #334155; margin-bottom: 3px; }
.badge { display: inline-block; padding: 1px 6px; border-radius: 999px; font-size: 7pt; font-weight: 700; background: #EAF4F2; color: #0B534C; border: 1px solid #99F6E4; white-space: nowrap; }
</style></head><body>`)

	// CAPA EXECUTIVA
	b.WriteString(`<section class="cover">`)
	b.WriteString(`<div class="cover-top"><div class="brand-row"><div class="squircle">` + svgBrandMark + `</div><div class="brand-txt"><strong>Studio</strong> Reversa</div></div>`)
	fmt.Fprintf(&b, `<div class="cover-pill">Dossie Enterprise • Contrato %s</div></div>`, esc(VersaoContrato))

	b.WriteString(`<div class="cover-hero">`)
	b.WriteString(`<div class="cover-kicker">Engenharia Reversa Deterministica &amp; Spec-Driven Development</div>`)
	fmt.Fprintf(&b, `<h1 class="cover-title">%s</h1>`, esc(ir.Meta.Slug))
	fmt.Fprintf(&b, `<p class="cover-sub">Relatorio executivo e arquitetural auditado por evidencias SHA-256. Origem: <strong>%s</strong> • Stack: <strong>%s</strong> • Classe: <strong>%s</strong>.</p>`,
		esc(tipoOrigem), esc(ir.Meta.StackPrincipal), esc(ir.Meta.ClasseAlvo))
	fmt.Fprintf(&b, `<div class="cover-ref">Alvo analisado: %s</div>`, esc(refAlvo))
	b.WriteString(`</div>`)

	b.WriteString(`<div class="cover-kpis">`)
	addCoverKPI := func(lbl string, val any, hint string) {
		fmt.Fprintf(&b, `<div class="ckpi"><span>%s</span><b>%v</b><small>%s</small></div>`, esc(lbl), esc(fmt.Sprint(val)), esc(hint))
	}
	addCoverKPI("Complexidade", fmt.Sprintf("%d/100", ir.Sizing.ComplexidadeScore), ir.Sizing.Nivel)
	addCoverKPI("Arquivos SHA-256", ir.Meta.ArquivosTotal, fmt.Sprintf("%d linhas de codigo", ir.Meta.LinhasCodigoTotal))
	addCoverKPI("Rotas & Operacoes", len(ir.RotasAPI), "HTTP, SPA, RPC & CDP")
	addCoverKPI("Regras de Negocio", len(ir.RegrasNegocio), fmt.Sprintf("%d ADRs retroativos", len(ir.ADRsRetroativos)))
	addCoverKPI("Simbolos & AST", len(ir.Simbolos), fmt.Sprintf("%d arestas de acoplamento", len(ir.GrafoModulos)))
	addCoverKPI("Dados & Paridade", fmt.Sprintf("%d / %d", len(ir.Dados.Tabelas), len(pm.Itens)), fmt.Sprintf("%d RLS • %d SBOM", len(ir.Dados.PoliciesRLS), len(ir.Dependencias)))
	b.WriteString(`</div>`)

	b.WriteString(`<div class="cover-meta">`)
	fmt.Fprintf(&b, `<div><b>Job ID:</b> %s</div>`, esc(ir.JobID))
	fmt.Fprintf(&b, `<div><b>Gerado em (UTC):</b> %s</div>`, esc(ir.GeradoEmUTC))
	fmt.Fprintf(&b, `<div><b>Base Legal (Gate 1):</b> %s</div>`, esc(baseLegal))
	fmt.Fprintf(&b, `<div><b>Schema IR:</b> %s • Aderencia %s</div>`, esc(ir.Schema), esc(ir.Meta.AderenciaStudioV8))
	b.WriteString(`</div></section>`)

	// SECAO 1: SUMARIO + PODER DO STUDIO REVERSA + SIZING
	b.WriteString(`<section class="sec">`)
	b.WriteString(`<div class="sec-num">Secao 01 • Visao Executiva</div>`)
	b.WriteString(`<h1 class="sec-title">Sumario Executivo &amp; O Poder do Studio Reversa</h1>`)
	b.WriteString(`<p class="lead">Este documento traduz o sistema analisado para linguagem executiva e tecnica auditavel. Todo numero, regra de negocio, rota e decisao arquitetural provem exclusivamente de artefatos verificados por checksum SHA-256, sem inferencias ou alucinacoes.</p>`)

	b.WriteString(`<div class="toc">`)
	b.WriteString(`<div class="toc-item"><span>01. Poder do Studio Reversa &amp; Sizing</span><b>Executivo</b></div>`)
	b.WriteString(`<div class="toc-item"><span>02. Artefatos CORE Entregues</span><b>Bundle .zip</b></div>`)
	b.WriteString(`<div class="toc-item"><span>03. Guia de Todas as Possibilidades de Uso</span><b>6 Fluxos</b></div>`)
	b.WriteString(`<div class="toc-item"><span>04. Arquitetura, ADRs &amp; Invariantes</span><b>Decisoes</b></div>`)
	b.WriteString(`<div class="toc-item"><span>05. Regras RN-*, Rotas &amp; Dados/Seguranca</span><b>Contratos</b></div>`)
	b.WriteString(`<div class="toc-item"><span>06. Grafo, SBOM, Rede CDP, Decomp &amp; Paridade</span><b>Forense</b></div>`)
	b.WriteString(`</div>`)

	b.WriteString(`<div class="callout"><strong>Como o Pipeline de 5 Fases e 16 Motores Forenses Funciona</strong><p>O Studio Reversa orquestra 5 estagios deterministicos: (1) Classificador &amp; Gate Legal, (2) Arqueologo de Ingestao (Git, ZIP, URL Web com Chromium CDP, APK/IPA e Binarios), (3) Detetive Poliglota (AST Go/TS/JS/Python, SQL/RLS, SBOM, Radare2, Ghidra Headless 12.2 e auditoria WCAG AAA), (4) Compilador Dual (Spec Suite SDD para IA + Dossie/Mini-Site para Humanos) e (5) Revisor Clean-Room com verificacao de paridade 1:1.</p></div>`)

	b.WriteString(`<h2 class="sub-title">Estimativa de Esforco &amp; Planejamento de Ondas (Sizing)</h2>`)
	b.WriteString(`<div class="grid-3">`)
	fmt.Fprintf(&b, `<div class="sizing-card"><span>Cenario MVP</span><b>%dh</b><small>Nucleo funcional minimo, rotas criticas e modelo de dados essencial.</small></div>`, ir.Sizing.HorasMVP)
	fmt.Fprintf(&b, `<div class="sizing-card"><span>Paridade Clean-Room 1:1</span><b>%dh</b><small>Reimplementacao fiel de todas as %d rotas e %d regras RN-*.</small></div>`, ir.Sizing.HorasParidade, len(ir.RotasAPI), len(ir.RegrasNegocio))
	fmt.Fprintf(&b, `<div class="sizing-card"><span>Enterprise Hardened</span><b>%dh</b><small>Executado em %d ondas com observabilidade, RLS e gates V8.</small></div>`, ir.Sizing.HorasEnterprise, ir.Sizing.OndasRecomendadas)
	b.WriteString(`</div></section>`)

	// SECAO 2: ARTEFATOS CORE ENTREGUES
	b.WriteString(`<section class="sec">`)
	b.WriteString(`<div class="sec-num">Secao 02 • Pacote Entregue</div>`)
	b.WriteString(`<h1 class="sec-title">Inventario dos Artefatos CORE da Extracao</h1>`)
	b.WriteString(`<p class="lead">Ao concluir a analise, o Studio Reversa disponibiliza os artefatos abaixo no Bundle <code>.zip</code>, prontos para leitura humana, automacao CI/CD ou consumo direto por agentes de engenharia de software.</p>`)
	b.WriteString(`<table><thead><tr><th>Artefato</th><th>Formato</th><th>Publico-Alvo</th><th>O Que Entrega &amp; Como Usar</th></tr></thead><tbody>`)
	artefatos := [][4]string{
		{fmt.Sprintf("spec_constituicao_%s.md", ir.Meta.Slug), "Markdown", "Humanos & Agentes IA", "Visao mestre consolidada com arquitetura, regras RN-*, invariantes e contratos centrais."},
		{"SPEC_IR.v1.json", "JSON Schema", "Automacao & MCP", "Representacao intermediaria completa e estruturada usada em comparacoes de paridade."},
		{"PARITY_MATRIX.json", "JSON", "Arquitetos & PMs", "Mapa completo de vendor-lock, capacidades atuais e alternativas clean-room."},
		{"AGENTS.md", "Markdown SDD", "Codex / Claude / Cursor", "Contrato operacional que instrui agentes IA a reconstruir o sistema sem improviso."},
		{fmt.Sprintf("docs_interativa_%s.html", ir.Meta.Slug), "HTML Standalone", "Times de Produto/QA", "Mini-Site interativo offline com busca instantanea, tema dark/light e paginacao."},
		{fmt.Sprintf("dossie_enterprise_%s.pdf", ir.Meta.Slug), "PDF Editorial A4", "Diretoria & Auditoria", "Este dossie diagramado para leitura executiva, homologacao e due diligence."},
		{"00_INDEX_MASTER.md .. 15_REDE_DINAMICA_E_DECOMPILACAO.md", "16 Shards Markdown", "Engenharia SDD", "Especificacao nanometrica fatiada por dominio (Dados, API, Tokens, Grafo, Binarios, CDP) para caber no contexto de qualquer LLM."},
	}
	for _, art := range artefatos {
		fmt.Fprintf(&b, `<tr><td><code>%s</code></td><td class="nw"><span class="badge">%s</span></td><td class="nw">%s</td><td>%s</td></tr>`,
			esc(art[0]), esc(art[1]), esc(art[2]), esc(art[3]))
	}
	b.WriteString(`</tbody></table></section>`)

	// SECAO 3: TODAS AS POSSIBILIDADES DE USO
	b.WriteString(`<section class="sec sec-break">`)
	b.WriteString(`<div class="sec-num">Secao 03 • Aplicacoes Praticas</div>`)
	b.WriteString(`<h1 class="sec-title">Todas as Possibilidades de Uso do Studio Reversa</h1>`)
	b.WriteString(`<p class="lead">Os artefatos extraidos permitem operar desde modernizacoes completas de sistemas legados ate auditorias continuas em esteiras de desenvolvimento.</p>`)
	b.WriteString(`<div class="grid-2">`)
	casos := [][3]string{
		{"Fluxo 01 • Modernizacao Clean-Room", "Reconstrucao Guiada por IA (SDD)", "Aponte um agente de codigo para AGENTS.md e a pasta spec_blueprint_*. O agente implementa o sistema do zero em qualquer stack moderna seguindo rigorosamente as regras RN-* e invariantes."},
		{"Fluxo 02 • Soberania Tecnologica", "Quebra Cirurgica de Vendor-Lock", "Consulte PARITY_MATRIX.json e o capitulo 06 para substituir BaaS proprietarios, SDKs fechados ou servicos SaaS caros por alternativas open-source equivalentes."},
		{"Fluxo 03 • Governanca & Compliance", "Auditoria de Dados, Seguranca & WCAG", "Inspecione imediatamente tabelas, chaves estrangeiras, policies RLS, papeis RBAC, vulnerabilidades no SBOM e contrastes abaixo de WCAG AAA para corrigir passivos antes de deploys."},
		{"Fluxo 04 • Qualidade Continua", "Verificacao Study -> Build -> Check", "Reextraia o sistema reconstruido e acione Comparar 1:1 (POST /check-parity ou MCP reversa_verify_parity) para medir objetivamente quantos % de rotas, tabelas, RLS e tokens foram atingidos."},
		{"Fluxo 05 • IDE & Orquestracao", "Integracao Nativa via Servidor MCP", "Conecte Antigravity, Cursor ou Claude Code ao endpoint /mcp para extrair repositorios, consultar simbolos e validar paridade sem sair do editor."},
		{"Fluxo 06 • Analise Avancada", "Web Runtime CDP & Forense Binaria", "Para aplicacoes sem codigo-fonte disponivel, o Chromium CDP captura XHR/Fetch/WebSockets/Storage em execucao, enquanto Radare2 e Ghidra 12.2 extraem funcoes e pseudocodigo C de binarios."},
	}
	for _, c := range casos {
		fmt.Fprintf(&b, `<div class="card"><div class="card-tag">%s</div><h3>%s</h3><p>%s</p></div>`,
			esc(c[0]), esc(c[1]), esc(c[2]))
	}
	b.WriteString(`</div></section>`)

	// SECAO 4: ARQUITETURA, ADRS & INVARIANTES
	b.WriteString(`<section class="sec">`)
	b.WriteString(`<div class="sec-num">Secao 04 • Engenharia &amp; Decisoes</div>`)
	b.WriteString(`<h1 class="sec-title">Arquitetura Detectada, ADRs Retroativos &amp; Invariantes</h1>`)
	b.WriteString(`<div class="grid-2">`)
	fmt.Fprintf(&b, `<div class="card"><div class="card-tag">Topologia &amp; Stack</div><h3>%s</h3><p><b>Linguagens:</b> %s<br><b>Frameworks:</b> %s<br><b>Entrypoints:</b> %d mapeados • <b>Modulos:</b> %d</p></div>`,
		esc(ir.Arquitetura.TopologiaDetectada), esc(joinOrDash(ir.Meta.Linguagens)), esc(joinOrDash(ir.Meta.Frameworks)), len(ir.Arquitetura.Entrypoints), len(ir.Arquitetura.ModulosDominio))
	fmt.Fprintf(&b, `<div class="card"><div class="card-tag">Infraestrutura &amp; Design System</div><h3>Containers &amp; Interface</h3><p><b>Dockerfile:</b> %t • <b>Swarm Stack:</b> %t • <b>Compose:</b> %t<br><b>Env Vars:</b> %d • <b>Cores Hex:</b> %d • <b>Alertas WCAG:</b> %d</p></div>`,
		ir.Infra.TemDockerfile, ir.Infra.TemDockerStack, ir.Infra.TemCompose, len(ir.Infra.EnvVars), len(ir.DesignSystem.PaletaHex), len(ir.DesignSystem.AlertasWCAGMenor7))
	b.WriteString(`</div>`)

	if len(ir.ADRsRetroativos) > 0 {
		b.WriteString(`<h2 class="sub-title">ADRs Retroativos Extraidos</h2>`)
		b.WriteString(`<table><thead><tr><th class="nw">ADR</th><th>Titulo</th><th>Decisao Arquitetural</th><th>Evidencia</th></tr></thead><tbody>`)
		for _, a := range ir.ADRsRetroativos {
			fmt.Fprintf(&b, `<tr><td class="nw"><code>%s</code></td><td><b>%s</b></td><td>%s</td><td><code>%s</code></td></tr>`,
				esc(a.ID), esc(a.Titulo), esc(truncPDF(a.Decisao, 140)), esc(truncPDF(a.Evidencia, 60)))
		}
		b.WriteString(`</tbody></table>`)
	}

	if len(ir.Invariantes) > 0 {
		b.WriteString(`<h2 class="sub-title">Invariantes Inviolaveis</h2><ul class="clean">`)
		for i, inv := range ir.Invariantes {
			if i >= 12 {
				break
			}
			fmt.Fprintf(&b, `<li><code>INV-%03d</code> %s</li>`, i+1, esc(inv))
		}
		b.WriteString(`</ul>`)
	}
	b.WriteString(`</section>`)

	// SECAO 5: NUCLEO DA EXTRACAO (RN, ROTAS, DADOS, SEGURANCA)
	b.WriteString(`<section class="sec sec-break">`)
	b.WriteString(`<div class="sec-num">Secao 05 • Nucleo Funcional &amp; Contratos</div>`)
	b.WriteString(`<h1 class="sec-title">Regras de Negocio, Rotas, Dados &amp; Seguranca</h1>`)

	b.WriteString(`<h2 class="sub-title">Regras de Negocio (RN-*)</h2>`)
	if len(ir.RegrasNegocio) == 0 {
		b.WriteString(`<p class="lead">Nenhuma regra de negocio explicita extraida neste alvo.</p>`)
	} else {
		const maxRN = 35
		b.WriteString(`<table><thead><tr><th class="nw">ID</th><th class="nw">Dominio</th><th class="nw">Tipo</th><th>Descricao</th><th>Origem</th></tr></thead><tbody>`)
		for i, rn := range ir.RegrasNegocio {
			if i >= maxRN {
				break
			}
			fmt.Fprintf(&b, `<tr><td class="nw"><code>%s</code></td><td class="nw">%s</td><td class="nw">%s</td><td>%s</td><td><code>%s</code></td></tr>`,
				esc(rn.ID), esc(rn.Dominio), esc(rn.Tipo), esc(truncPDF(rn.Descricao, 130)), esc(truncPDF(rn.OrigemRef, 48)))
		}
		b.WriteString(`</tbody></table>`)
		if len(ir.RegrasNegocio) > maxRN {
			fmt.Fprintf(&b, `<p class="note-cap">Exibindo %d de %d regras RN-* detectadas. Lista integral disponivel no Mini-Site HTML e em 12_REGRAS_NEGOCIO_E_ADRS.md.</p>`, maxRN, len(ir.RegrasNegocio))
		}
	}

	b.WriteString(`<h2 class="sub-title">Superficie de Rotas, Paginas &amp; Operacoes</h2>`)
	if len(ir.RotasAPI) == 0 {
		b.WriteString(`<p class="lead">Nenhuma rota HTTP/RPC ou pagina mapeada.</p>`)
	} else {
		const maxRotas = 40
		b.WriteString(`<table><thead><tr><th class="nw">Tipo</th><th class="nw">Metodo</th><th>Caminho / Operacao</th><th>Origem</th></tr></thead><tbody>`)
		for i, rt := range ir.RotasAPI {
			if i >= maxRotas {
				break
			}
			fmt.Fprintf(&b, `<tr><td class="nw"><code>%s</code></td><td class="nw"><code>%s</code></td><td><code>%s</code></td><td><code>%s</code></td></tr>`,
				esc(rt.Tipo), esc(rt.Metodo), esc(truncPDF(rt.Caminho, 85)), esc(truncPDF(rt.OrigemRef, 48)))
		}
		b.WriteString(`</tbody></table>`)
		if len(ir.RotasAPI) > maxRotas {
			fmt.Fprintf(&b, `<p class="note-cap">Exibindo %d de %d rotas/operacoes mapeadas. Catalogo completo em 04_API_PAGINAS_E_EVENTOS.md.</p>`, maxRotas, len(ir.RotasAPI))
		}
	}

	b.WriteString(`<h2 class="sub-title">Modelo de Dados, RLS &amp; Seguranca</h2>`)
	fmt.Fprintf(&b, `<p class="lead"><b>Bancos:</b> %s • <b>Tabelas:</b> %d • <b>Chaves Estrangeiras:</b> %d • <b>Policies RLS:</b> %d • <b>Auth:</b> %s</p>`,
		esc(joinOrDash(ir.Dados.MotoresBanco)), len(ir.Dados.Tabelas), len(ir.Dados.RelacoesFK), len(ir.Dados.PoliciesRLS), esc(joinOrDash(ir.Seguranca.MecanismosAuth)))
	if len(ir.Dados.Tabelas) > 0 {
		const maxTab = 20
		b.WriteString(`<table><thead><tr><th>Tabela</th><th>Colunas Identificadas</th><th>Origem</th></tr></thead><tbody>`)
		for i, tb := range ir.Dados.Tabelas {
			if i >= maxTab {
				break
			}
			fmt.Fprintf(&b, `<tr><td><b>%s</b></td><td><code>%s</code></td><td><code>%s</code></td></tr>`,
				esc(tb.Nome), esc(truncPDF(strings.Join(tb.Colunas, ", "), 120)), esc(truncPDF(tb.OrigemRef, 45)))
		}
		b.WriteString(`</tbody></table>`)
	}
	b.WriteString(`</section>`)

	// SECAO 6: FORENSE, GRAFO, SBOM, REDE CDP & LIMITACOES
	b.WriteString(`<section class="sec sec-break">`)
	b.WriteString(`<div class="sec-num">Secao 06 • Telemetria Tecnica &amp; Forense</div>`)
	b.WriteString(`<h1 class="sec-title">Grafo de Modulos, SBOM, Rede Dinamica, Paridade &amp; Limitacoes</h1>`)

	if len(ir.GrafoModulos) > 0 {
		const maxGrafo = 20
		b.WriteString(`<h2 class="sub-title">Principais Acoplamentos entre Modulos</h2>`)
		b.WriteString(`<table><thead><tr><th>Modulo Origem</th><th>Modulo Destino</th><th class="nw">Imports</th></tr></thead><tbody>`)
		for i, ed := range ir.GrafoModulos {
			if i >= maxGrafo {
				break
			}
			fmt.Fprintf(&b, `<tr><td><code>%s</code></td><td><code>%s</code></td><td class="nw">%d</td></tr>`, esc(ed.Origem), esc(ed.Destino), ed.Peso)
		}
		b.WriteString(`</tbody></table>`)
		if len(ir.GrafoModulos) > maxGrafo {
			fmt.Fprintf(&b, `<p class="note-cap">Exibindo %d de %d arestas de acoplamento. Grafo completo em 13_GRAFO_MODULOS_E_CONTRATOS.md.</p>`, maxGrafo, len(ir.GrafoModulos))
		}
	}

	if len(ir.Dependencias) > 0 {
		const maxSBOM = 25
		b.WriteString(`<h2 class="sub-title">SBOM &amp; Dependencias Principais</h2>`)
		b.WriteString(`<table><thead><tr><th class="nw">Ecossistema</th><th>Pacote</th><th class="nw">Versao</th></tr></thead><tbody>`)
		for i, dp := range ir.Dependencias {
			if i >= maxSBOM {
				break
			}
			fmt.Fprintf(&b, `<tr><td class="nw"><code>%s</code></td><td>%s</td><td class="nw"><code>%s</code></td></tr>`, esc(dp.Ecossistema), esc(dp.Nome), esc(dp.Versao))
		}
		b.WriteString(`</tbody></table>`)
		if len(ir.Dependencias) > maxSBOM {
			fmt.Fprintf(&b, `<p class="note-cap">Exibindo %d de %d dependencias SBOM registradas em 05_SEGURANCA_PRIVACIDADE_E_SBOM.md.</p>`, maxSBOM, len(ir.Dependencias))
		}
	}

	if ir.RedeDinamica != nil && len(ir.RedeDinamica.Requisicoes) > 0 {
		b.WriteString(`<h2 class="sub-title">Captura Dinamica Chromium CDP</h2>`)
		b.WriteString(`<table><thead><tr><th class="nw">Tipo</th><th class="nw">Metodo / Status</th><th>URL Capturada</th></tr></thead><tbody>`)
		for i, rq := range ir.RedeDinamica.Requisicoes {
			if i >= 20 {
				break
			}
			fmt.Fprintf(&b, `<tr><td class="nw"><code>%s</code></td><td class="nw"><code>%s %d</code></td><td><code>%s</code></td></tr>`, esc(rq.Tipo), esc(rq.Metodo), rq.Status, esc(truncPDF(rq.URL, 100)))
		}
		b.WriteString(`</tbody></table>`)
	}

	if len(ir.Arquitetura.Binarios) > 0 {
		b.WriteString(`<h2 class="sub-title">Forense Binaria &amp; Decompilacao</h2>`)
		b.WriteString(`<table><thead><tr><th>Arquivo</th><th class="nw">Formato</th><th class="nw">Entropia</th><th>Funcoes / Decompilacoes</th></tr></thead><tbody>`)
		for _, bi := range ir.Arquitetura.Binarios {
			fmt.Fprintf(&b, `<tr><td><code>%s</code></td><td class="nw">%s (%s)</td><td class="nw">%.2f bits/B</td><td>%d simbolos R2 • %d pseudocodigos C</td></tr>`,
				esc(bi.Caminho), esc(bi.Formato), esc(bi.Arquitetura), bi.EntropiaShannon, len(bi.FuncoesR2), len(bi.Decompilacoes))
		}
		b.WriteString(`</tbody></table>`)
	}

	if len(pm.Itens) > 0 {
		const maxPM = 20
		b.WriteString(`<h2 class="sub-title">Matriz de Paridade &amp; Quebra de Vendor-Lock</h2>`)
		b.WriteString(`<table><thead><tr><th class="nw">Evidencia</th><th class="nw">Tipo / Status</th><th>Funcionalidade Original</th><th>Alternativa / Destino</th></tr></thead><tbody>`)
		for i, it := range pm.Itens {
			if i >= maxPM {
				break
			}
			dest := strings.TrimSpace(it.DestinoProprietario)
			if dest == "" {
				dest = strings.TrimSpace(it.Motivo)
			}
			if dest == "" {
				dest = "Clean-Room nativo"
			}
			fmt.Fprintf(&b, `<tr><td class="nw"><code>%s</code></td><td class="nw">%s • %s</td><td>%s</td><td>%s</td></tr>`,
				esc(it.EvidenceID), esc(it.Tipo), esc(it.Status), esc(truncPDF(it.FuncionalidadeOriginal, 85)), esc(truncPDF(dest, 85)))
		}
		b.WriteString(`</tbody></table>`)
	}

	b.WriteString(`<h2 class="sub-title">Limitacoes Explicitas &amp; Governanca</h2>`)
	if len(ir.Limitacoes) == 0 {
		b.WriteString(`<p class="lead">Nenhuma limitacao bloqueante reportada durante a coleta forense.</p>`)
	} else {
		b.WriteString(`<ul class="clean">`)
		for _, l := range ir.Limitacoes {
			fmt.Fprintf(&b, `<li>%s</li>`, esc(l))
		}
		b.WriteString(`</ul>`)
	}
	b.WriteString(`<div class="callout"><strong>Licenca MIT • Studio Reversa v` + esc(VersaoContrato) + `</strong><p>Desenvolvido por Heverton Eduardo Peres • Documento gerado deterministicamente a partir do contrato SPEC_IR.v1.json do job ` + esc(ir.JobID) + `.</p></div>`)
	b.WriteString(`</section></body></html>`)

	return b.String()
}

func joinOrDash(vals []string) string {
	if len(vals) == 0 {
		return "Nenhum detectado"
	}
	return strings.Join(vals, ", ")
}

func truncPDF(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}

// renderPDFBytesWithChromium converte o HTML editorial A4 em bytes PDF reais usando Chromium Headless.
func renderPDFBytesWithChromium(ctx context.Context, htmlContent string) ([]byte, error) {
	chromeBin := resolveBinarioChromium()
	if chromeBin == "" {
		return nil, fmt.Errorf("chromium indisponivel para geracao PDF")
	}

	tmpDir, err := os.MkdirTemp("", "reversa-pdf-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	htmlPath := filepath.Join(tmpDir, "report.html")
	pdfPath := filepath.Join(tmpDir, "report.pdf")
	if err := os.WriteFile(htmlPath, []byte(htmlContent), 0o600); err != nil {
		return nil, err
	}

	slashHTML := filepath.ToSlash(htmlPath)
	fileURL := "file://" + slashHTML
	if !strings.HasPrefix(slashHTML, "/") {
		fileURL = "file:///" + slashHTML
	}

	cctx, cancel := context.WithTimeout(ctx, 40*time.Second)
	defer cancel()

	cmd := exec.CommandContext(
		cctx,
		chromeBin,
		"--headless=new",
		"--no-sandbox",
		"--disable-gpu",
		"--disable-dev-shm-usage",
		"--no-pdf-header-footer",
		"--print-to-pdf="+pdfPath,
		fileURL,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("falha ao gerar PDF via Chromium (%v): %s", err, strings.TrimSpace(string(out)))
	}

	pdfBytes, err := os.ReadFile(pdfPath)
	if err != nil {
		return nil, err
	}
	if !bytes.HasPrefix(pdfBytes, []byte("%PDF-")) {
		return nil, fmt.Errorf("arquivo gerado nao possui cabecalho PDF valido")
	}
	return pdfBytes, nil
}
