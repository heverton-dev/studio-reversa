package extrator

import (
	"fmt"
	"html"
	"strings"
)

// renderMiniSiteHTML gera um portal tecnico interativo em abas com sidebar fixa, favicon, logo e paginacao em todas as listas.
func renderMiniSiteHTML(ir SpecIR, pm MatrizParidade) string {
	esc := html.EscapeString
	var b strings.Builder

	const svgFaviconData = `data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 36 36'%3E%3Crect width='36' height='36' rx='10' fill='%230B534C'/%3E%3Cpath d='M18 8l8 4.5v11L18 28l-8-4.5v-11L18 8z' stroke='%23FFFFFF' stroke-width='2' fill='none' stroke-linejoin='round'/%3E%3Cpath d='M18 18l8-4.5M18 18v10M18 18l-8-4.5' stroke='%23FFFFFF' stroke-width='2' fill='none'/%3E%3C/svg%3E`
	const svgLogoMark = `<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 3l8 4.5v9L12 21l-8-4.5v-9L12 3z"></path><path d="M12 12l8-4.5"></path><path d="M12 12v9"></path><path d="M12 12L4 7.5"></path></svg>`

	b.WriteString(`<!DOCTYPE html><html lang="pt-BR"><head><meta charset="UTF-8"><meta name="viewport" content="width=device-width, initial-scale=1.0">`)
	fmt.Fprintf(&b, `<title>Spec Explorer • %s</title>`, esc(ir.Meta.Slug))
	b.WriteString(`<link rel="icon" type="image/svg+xml" href="/favicon.svg">`)
	fmt.Fprintf(&b, `<link rel="alternate icon" type="image/svg+xml" href="%s">`, svgFaviconData)
	b.WriteString(`<style>
:root{--bg:#F8F9FA;--card:#FFFFFF;--sub:#F0F2F5;--ink:#111827;--sec:#374151;--bd:#D1D5DB;--acc:#0B534C;--accw:#EAF4F2;--inkw:#FFFFFF}
[data-theme="dark"]{--bg:#09090B;--card:#18181B;--sub:#111114;--ink:#FAFAFA;--sec:#D4D4D8;--bd:#27272A;--acc:#0B534C;--accw:#113430;--inkw:#FFFFFF}
*{box-sizing:border-box;margin:0;padding:0;font-family:Inter,-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,sans-serif;scrollbar-width:thin;scrollbar-color:var(--bd) transparent}
html,body{max-width:100%;overflow-x:hidden;background:var(--bg);color:var(--ink);line-height:1.45;-webkit-font-smoothing:antialiased}
.ms-shell{min-height:100dvh;display:flex;flex-direction:column}
.top{height:56px;background:var(--card);border-bottom:1px solid var(--bd);padding:0 1.2rem;display:flex;align-items:center;justify-content:space-between;gap:12px;flex-shrink:0;z-index:20}
.brand-box{display:flex;align-items:center;gap:10px;min-width:0}
.squircle{width:34px;height:34px;border-radius:10px;background:var(--acc);color:var(--inkw);display:inline-flex;align-items:center;justify-content:center;flex-shrink:0}
.squircle svg{width:18px;height:18px;stroke:currentColor;fill:none;stroke-width:1.7;stroke-linecap:round;stroke-linejoin:round}
.brand{font-size:0.94rem;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.brand strong{font-weight:900}
.search{flex:1;max-width:340px;height:32px;padding:0 0.75rem;border:1px solid var(--bd);border-radius:999px;background:var(--sub);color:var(--ink);font-size:0.81rem}
.btn{height:28px;padding:0 0.75rem;border:1px solid var(--bd);border-radius:999px;background:var(--card);color:var(--ink);font-size:0.76rem;font-weight:600;cursor:pointer;white-space:nowrap;flex-shrink:0}
.btn:hover{background:var(--sub)}
.btn:disabled{opacity:0.45;cursor:not-allowed}
.wrap{flex:1;width:100%;max-width:1320px;margin:0 auto;padding:0.9rem 1.2rem;display:grid;grid-template-columns:236px minmax(0,1fr);gap:1rem;min-height:0}
.nav{background:var(--card);border:1px solid var(--bd);border-radius:14px;padding:0.65rem;display:flex;flex-direction:column;gap:4px;align-self:stretch;overflow-y:auto}
.nav-btn{width:100%;text-align:left;padding:0.48rem 0.7rem;border:1px solid transparent;border-radius:8px;background:transparent;color:var(--sec);font-size:0.8rem;font-weight:600;cursor:pointer;display:flex;align-items:center;justify-content:space-between;gap:6px;white-space:nowrap}
.nav-btn span.cnt{font-size:0.71rem;padding:1px 7px;border-radius:999px;background:var(--sub);color:var(--sec);flex-shrink:0}
.nav-btn:hover{background:var(--sub);color:var(--ink)}
.nav-btn.active{background:var(--accw);color:var(--acc);border-color:var(--bd)}
.nav-btn.active span.cnt{background:var(--acc);color:var(--inkw)}
.main{min-width:0;min-height:0;display:flex;flex-direction:column}
.sec-pane{display:none;background:var(--card);border:1px solid var(--bd);border-radius:14px;padding:1rem;min-width:0;flex-direction:column;gap:0.75rem}
.sec-pane.active{display:flex}
.sec-head{display:flex;align-items:center;justify-content:space-between;gap:8px;flex-wrap:wrap;flex-shrink:0}
h2{font-size:0.98rem;color:var(--ink)}
.kpis{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:0.65rem}
.kpi{background:var(--sub);border:1px solid var(--bd);border-radius:10px;padding:0.7rem}
.kpi b{font-size:1.25rem;display:block;color:var(--acc)}
.kpi span{font-size:0.71rem;color:var(--sec);text-transform:uppercase;font-weight:700}
.tw{overflow:auto;border:1px solid var(--bd);border-radius:10px}
table{width:100%;border-collapse:collapse;font-size:0.78rem;text-align:left}
th,td{padding:0.44rem 0.65rem;border-bottom:1px solid var(--bd);vertical-align:top}
th{background:var(--sub);color:var(--sec);font-size:0.7rem;text-transform:uppercase;white-space:nowrap}
tr:last-child td{border-bottom:none}
.nw{white-space:nowrap}
.list-ul{padding-left:1.15rem;display:flex;flex-direction:column;gap:5px;font-size:0.82rem;color:var(--sec)}
code{font-family:ui-monospace,monospace;font-size:0.75rem;background:var(--sub);padding:1px 5px;border-radius:5px}
.pg-bar{display:flex;align-items:center;justify-content:space-between;gap:8px;padding-top:0.55rem;border-top:1px solid var(--bd);font-size:0.74rem;color:var(--sec);flex-wrap:wrap;flex-shrink:0}
.pg-btns{display:inline-flex;align-items:center;gap:6px}
.foot{padding:0.55rem 1.2rem;border-top:1px solid var(--bd);background:var(--card);font-size:0.73rem;color:var(--sec);display:flex;justify-content:space-between;flex-wrap:wrap;gap:8px;flex-shrink:0}
.ms-toast-stack{position:fixed;right:1rem;bottom:2.8rem;z-index:200;display:flex;flex-direction:column;gap:6px;pointer-events:none}
.ms-toast{pointer-events:auto;background:var(--card);color:var(--ink);border:1px solid var(--bd);border-radius:10px;padding:0.55rem 0.8rem;font-size:0.76rem;font-weight:600;max-width:320px}
.ms-toast.is-ok{border-color:var(--acc);color:var(--acc)}
@media(min-width:861px){.ms-shell{height:100dvh;overflow:hidden}.wrap{overflow:hidden}.sec-pane.active{height:100%;overflow:hidden}.tw{flex:1;min-height:0;overflow:auto}.list-ul{flex:1;overflow-y:auto}}
@media(max-width:860px){.top{flex-wrap:wrap;height:auto;padding:0.6rem 0.9rem}.wrap{grid-template-columns:1fr;padding:0.75rem}.nav{flex-direction:row;flex-wrap:nowrap;overflow-x:auto}.nav-btn{width:auto;flex-shrink:0}.kpis{grid-template-columns:repeat(2,minmax(0,1fr))}}
@media print{*{color:#000000!important;background:#FFFFFF!important}.top,.nav,.pg-bar,.ms-toast-stack{display:none!important}.ms-shell{height:auto;overflow:visible}.wrap{grid-template-columns:1fr;overflow:visible}.sec-pane{display:flex!important}}
</style></head><body><div class="ms-shell">`)

	b.WriteString(`<header class="top"><div class="brand-box"><div class="squircle">` + svgLogoMark + `</div><div class="brand"><strong>Studio</strong> Reversa • `)
	b.WriteString(esc(ir.Meta.Slug))
	b.WriteString(`</div></div><input id="q" class="search" type="search" placeholder="Filtrar rotas, regras, tabelas, simbolos..."><div style="display:flex;gap:6px;"><button id="bTheme" class="btn" type="button">Tema</button><button id="bPrint" class="btn" type="button">PDF</button></div></header>`)

	cntRede := 0
	if ir.RedeDinamica != nil {
		cntRede += len(ir.RedeDinamica.Requisicoes)
	}
	for _, bi := range ir.Arquitetura.Binarios {
		cntRede += len(bi.Decompilacoes)
	}

	b.WriteString(`<div class="wrap"><nav class="nav" aria-label="Secoes do Spec Explorer">
<button type="button" class="nav-btn active" data-sec="sec-resumo"><span>Resumo & Sizing</span><span class="cnt">` + fmt.Sprintf("%d/100", ir.Sizing.ComplexidadeScore) + `</span></button>
<button type="button" class="nav-btn" data-sec="sec-adrs"><span>ADRs & Invariantes</span><span class="cnt">` + fmt.Sprint(len(ir.ADRsRetroativos)+len(ir.Invariantes)) + `</span></button>
<button type="button" class="nav-btn" data-sec="sec-regras"><span>Regras de Negocio</span><span class="cnt">` + fmt.Sprint(len(ir.RegrasNegocio)) + `</span></button>
<button type="button" class="nav-btn" data-sec="sec-grafo"><span>Grafo de Modulos</span><span class="cnt">` + fmt.Sprint(len(ir.GrafoModulos)) + `</span></button>
<button type="button" class="nav-btn" data-sec="sec-rotas"><span>Rotas & RPCs</span><span class="cnt">` + fmt.Sprint(len(ir.RotasAPI)) + `</span></button>
<button type="button" class="nav-btn" data-sec="sec-dados"><span>Tabelas & RLS</span><span class="cnt">` + fmt.Sprint(len(ir.Dados.Tabelas)+len(ir.Dados.PoliciesRLS)) + `</span></button>
<button type="button" class="nav-btn" data-sec="sec-simbolos"><span>Simbolos</span><span class="cnt">` + fmt.Sprint(len(ir.Simbolos)) + `</span></button>
<button type="button" class="nav-btn" data-sec="sec-sbom"><span>SBOM & Seguranca</span><span class="cnt">` + fmt.Sprint(len(ir.Dependencias)) + `</span></button>
<button type="button" class="nav-btn" data-sec="sec-rede"><span>Rede & Decomp</span><span class="cnt">` + fmt.Sprint(cntRede) + `</span></button>
<button type="button" class="nav-btn" data-sec="sec-limit"><span>Limitacoes & Forense</span><span class="cnt">` + fmt.Sprint(len(ir.Limitacoes)+len(ir.Arquitetura.Binarios)) + `</span></button>
</nav><main class="main">`)

	// Secao Resumo & Sizing
	b.WriteString(`<section id="sec-resumo" class="sec-pane active"><div class="sec-head"><h2>Sumario Forense & Sizing</h2></div><div class="kpis">`)
	addKPI := func(lbl string, val any) {
		fmt.Fprintf(&b, `<div class="kpi"><span>%s</span><b>%v</b></div>`, esc(lbl), esc(fmt.Sprint(val)))
	}
	addKPI("Arquivos SHA-256", ir.Meta.ArquivosTotal)
	addKPI("Linhas Codigo", ir.Meta.LinhasCodigoTotal)
	addKPI("Complexidade", fmt.Sprintf("%d/100", ir.Sizing.ComplexidadeScore))
	addKPI("Regras RN", len(ir.RegrasNegocio))
	addKPI("Rotas e Ops", len(ir.RotasAPI))
	addKPI("Tabelas / RLS", fmt.Sprintf("%d / %d", len(ir.Dados.Tabelas), len(ir.Dados.PoliciesRLS)))
	addKPI("Simbolos", len(ir.Simbolos))
	addKPI("SBOM Pacotes", len(ir.Dependencias))
	fmt.Fprintf(&b, `</div><p style="font-size:0.83rem;color:var(--sec);">Cenarios estimados: <strong>MVP %dh</strong> • <strong>Paridade 1:1 %dh</strong> • <strong>Enterprise %dh</strong> (%d ondas) • WCAG alertas: %d</p></section>`,
		ir.Sizing.HorasMVP, ir.Sizing.HorasParidade, ir.Sizing.HorasEnterprise, ir.Sizing.OndasRecomendadas, len(ir.DesignSystem.AlertasWCAGMenor7))

	// Secao ADRs & Invariantes (lista paginavel)
	b.WriteString(`<section id="sec-adrs" class="sec-pane"><div class="sec-head"><h2>ADRs Retroativos & Invariantes Inviolaveis</h2></div><div class="tw"><table class="pg"><thead><tr><th class="nw">Codigo</th><th>Titulo / Escopo</th><th>Decisao</th><th>Evidencia</th></tr></thead><tbody>`)
	for _, a := range ir.ADRsRetroativos {
		fmt.Fprintf(&b, `<tr class="flt"><td class="nw"><code>%s</code></td><td><strong>%s</strong></td><td>%s</td><td><code>%s</code></td></tr>`,
			esc(a.ID), esc(a.Titulo), esc(a.Decisao), esc(a.Evidencia))
	}
	for i, inv := range ir.Invariantes {
		fmt.Fprintf(&b, `<tr class="flt"><td class="nw"><code>INV-%03d</code></td><td>Invariante</td><td>%s</td><td><code>Constituicao</code></td></tr>`, i+1, esc(inv))
	}
	b.WriteString(`</tbody></table></div><div class="pg-bar"></div></section>`)

	// Regras de Negocio
	b.WriteString(`<section id="sec-regras" class="sec-pane"><div class="sec-head"><h2>Regras de Negocio (RN-*)</h2></div><div class="tw"><table class="pg"><thead><tr><th class="nw">ID</th><th>Dominio</th><th>Tipo</th><th>Descricao</th><th>Origem</th></tr></thead><tbody>`)
	for _, rn := range ir.RegrasNegocio {
		fmt.Fprintf(&b, `<tr class="flt"><td class="nw"><code>%s</code></td><td class="nw">%s</td><td class="nw">%s</td><td>%s</td><td><code>%s</code></td></tr>`,
			esc(rn.ID), esc(rn.Dominio), esc(rn.Tipo), esc(rn.Descricao), esc(rn.OrigemRef))
	}
	b.WriteString(`</tbody></table></div><div class="pg-bar"></div></section>`)

	// Grafo de Modulos
	b.WriteString(`<section id="sec-grafo" class="sec-pane"><div class="sec-head"><h2>Grafo de Acoplamento entre Modulos</h2></div><div class="tw"><table class="pg"><thead><tr><th>Origem</th><th>Destino</th><th class="nw">Imports</th></tr></thead><tbody>`)
	for _, e := range ir.GrafoModulos {
		fmt.Fprintf(&b, `<tr class="flt"><td><code>%s</code></td><td><code>%s</code></td><td class="nw">%d</td></tr>`, esc(e.Origem), esc(e.Destino), e.Peso)
	}
	b.WriteString(`</tbody></table></div><div class="pg-bar"></div></section>`)

	// Rotas
	b.WriteString(`<section id="sec-rotas" class="sec-pane"><div class="sec-head"><h2>Rotas, Paginas SPA, RPCs & Edge Functions</h2></div><div class="tw"><table class="pg"><thead><tr><th class="nw">Tipo</th><th class="nw">Metodo</th><th>Caminho</th><th>Origem</th></tr></thead><tbody>`)
	for _, r := range ir.RotasAPI {
		fmt.Fprintf(&b, `<tr class="flt"><td class="nw"><code>%s</code></td><td class="nw"><code>%s</code></td><td><code>%s</code></td><td><code>%s</code></td></tr>`,
			esc(r.Tipo), esc(r.Metodo), esc(r.Caminho), esc(r.OrigemRef))
	}
	b.WriteString(`</tbody></table></div><div class="pg-bar"></div></section>`)

	// Dados & RLS
	b.WriteString(`<section id="sec-dados" class="sec-pane"><div class="sec-head"><h2>Tabelas & Policies RLS</h2></div><div class="tw"><table class="pg"><thead><tr><th>Objeto</th><th>Detalhe</th><th>Origem</th></tr></thead><tbody>`)
	for _, t := range ir.Dados.Tabelas {
		fmt.Fprintf(&b, `<tr class="flt"><td><strong>Tabela %s</strong></td><td><code>%s</code></td><td><code>%s</code></td></tr>`,
			esc(t.Nome), esc(strings.Join(t.Colunas, ", ")), esc(t.OrigemRef))
	}
	for _, p := range ir.Dados.PoliciesRLS {
		fmt.Fprintf(&b, `<tr class="flt"><td>RLS: %s</td><td><code>%s (%s)</code></td><td><code>%s</code></td></tr>`,
			esc(p.Nome), esc(p.Tabela), esc(p.Acao), esc(p.OrigemRef))
	}
	b.WriteString(`</tbody></table></div><div class="pg-bar"></div></section>`)

	// Simbolos
	b.WriteString(`<section id="sec-simbolos" class="sec-pane"><div class="sec-head"><h2>Catalogo de Simbolos, Componentes & Tipos</h2></div><div class="tw"><table class="pg"><thead><tr><th class="nw">Tipo</th><th>Simbolo</th><th class="nw">Dominio</th><th>Origem</th></tr></thead><tbody>`)
	for _, s := range ir.Simbolos {
		fmt.Fprintf(&b, `<tr class="flt"><td class="nw"><code>%s</code></td><td><strong>%s</strong></td><td class="nw">%s</td><td><code>%s</code></td></tr>`,
			esc(s.Tipo), esc(s.Nome), esc(s.Dominio), esc(s.OrigemRef))
	}
	b.WriteString(`</tbody></table></div><div class="pg-bar"></div></section>`)

	// SBOM & Paridade
	b.WriteString(`<section id="sec-sbom" class="sec-pane"><div class="sec-head"><h2>SBOM & Matriz de Vendor-Lock</h2></div><div class="tw"><table class="pg"><thead><tr><th class="nw">Ecossistema</th><th>Pacote</th><th class="nw">Versao</th></tr></thead><tbody>`)
	for _, d := range ir.Dependencias {
		fmt.Fprintf(&b, `<tr class="flt"><td class="nw"><code>%s</code></td><td>%s</td><td class="nw"><code>%s</code></td></tr>`, esc(d.Ecossistema), esc(d.Nome), esc(d.Versao))
	}
	b.WriteString(`</tbody></table></div><div class="pg-bar"></div></section>`)

	// Rede Dinamica CDP & Decompilacao C
	b.WriteString(`<section id="sec-rede" class="sec-pane"><div class="sec-head"><h2>Rede Dinamica CDP &amp; Decompilacao C</h2></div><div class="tw"><table class="pg"><thead><tr><th class="nw">Origem / Motor</th><th class="nw">Alvo / Funcao</th><th>Detalhe / Pseudocodigo</th></tr></thead><tbody>`)
	if ir.RedeDinamica != nil {
		for _, req := range ir.RedeDinamica.Requisicoes {
			fmt.Fprintf(&b, `<tr class="flt"><td class="nw"><code>CDP %s</code></td><td class="nw"><code>%s %d</code></td><td><code>%s</code></td></tr>`,
				esc(req.Tipo), esc(req.Metodo), req.Status, esc(req.URL))
		}
		for _, ws := range ir.RedeDinamica.WebSockets {
			fmt.Fprintf(&b, `<tr class="flt"><td class="nw"><code>WebSocket</code></td><td class="nw"><code>WS</code></td><td><code>%s</code></td></tr>`, esc(ws))
		}
	}
	for _, bi := range ir.Arquitetura.Binarios {
		for _, fn := range bi.Decompilacoes {
			fmt.Fprintf(&b, `<tr class="flt"><td class="nw"><code>%s</code></td><td class="nw"><code>%s (%s)</code></td><td><code>%s</code></td></tr>`,
				esc(fn.Motor), esc(fn.Funcao), esc(fn.Endereco), esc(fn.Pseudocodigo))
		}
	}
	b.WriteString(`</tbody></table></div><div class="pg-bar"></div></section>`)

	// Limitacoes & Forense
	b.WriteString(`<section id="sec-limit" class="sec-pane"><div class="sec-head"><h2>Limitacoes Explicitas & Forense Binaria</h2></div><div class="tw"><table class="pg"><thead><tr><th class="nw">Tipo</th><th>Detalhe / Evidencia</th></tr></thead><tbody>`)
	for _, l := range ir.Limitacoes {
		fmt.Fprintf(&b, `<tr class="flt"><td class="nw"><code>Limitacao</code></td><td>%s</td></tr>`, esc(l))
	}
	for _, bi := range ir.Arquitetura.Binarios {
		fmt.Fprintf(&b, `<tr class="flt"><td class="nw"><code>Binario</code></td><td><code>%s</code>: %s (%s) • Entropia %.2f bits/B • Packer=%t • R2=%d funcoes</td></tr>`,
			esc(bi.Caminho), esc(bi.Formato), esc(bi.Arquitetura), bi.EntropiaShannon, bi.PossivelPacker, len(bi.FuncoesR2))
	}
	fmt.Fprintf(&b, `<tr class="flt"><td class="nw"><code>Paridade</code></td><td>Paridade total registrada: %d itens em PARITY_MATRIX.json</td></tr></tbody></table></div><div class="pg-bar"></div></section>`, len(pm.Itens))

	b.WriteString(`</main></div><footer class="foot"><span>Licença MIT • Studio Reversa v` + VersaoContrato + `</span><span>© 2026 Desenvolvido por Heverton Eduardo Peres</span></footer></div><div id="msToastStack" class="ms-toast-stack" role="status" aria-live="polite"></div>`)
	b.WriteString(`<script>
(function(){
  var qVal='';
  var estadoPag={};
  var rafResize=null;
  function calcularPageSize(sec,vis){
    var tw=sec.querySelector('.tw');
    var thead=sec.querySelector('thead');
    var hWrap=tw?tw.clientHeight:0;
    if(hWrap<=0){hWrap=Math.max(180,window.innerHeight-245);}
    var hHead=thead?thead.getBoundingClientRect().height:32;
    if(hHead<20){hHead=32;}
    var hRow=36,soma=0,qtd=0;
    for(var i=0;i<vis.length&&qtd<10;i++){
      var rc=vis[i].getBoundingClientRect();
      if(rc.height>=24){soma+=rc.height;qtd++;}
    }
    if(qtd>0){hRow=soma/qtd;}
    var disp=Math.max(0,hWrap-hHead-4);
    return Math.max(3,Math.floor(disp/hRow));
  }
  function ativarSec(id){
    document.querySelectorAll('.nav-btn').forEach(function(b){
      b.classList.toggle('active',b.getAttribute('data-sec')===id);
    });
    document.querySelectorAll('.sec-pane').forEach(function(p){
      p.classList.toggle('active',p.id===id);
    });
  }
  function paginarSecao(sec){
    var tbl=sec.querySelector('table.pg');
    var bar=sec.querySelector('.pg-bar');
    if(!tbl||!bar)return;
    var rows=Array.prototype.slice.call(tbl.querySelectorAll('tbody tr.flt'));
    var vis=[];
    rows.forEach(function(r){
      var ok=!qVal||r.textContent.toLowerCase().indexOf(qVal)>=0;
      if(ok){vis.push(r);}else{r.style.display='none';}
    });
    var sz=calcularPageSize(sec,vis);
    var tot=vis.length;
    var totPags=Math.max(1,Math.ceil(tot/sz));
    var pag=estadoPag[sec.id]||1;
    if(pag>totPags)pag=totPags;
    if(pag<1)pag=1;
    estadoPag[sec.id]=pag;
    var ini=(pag-1)*sz;
    var fim=ini+sz;
    vis.forEach(function(r,idx){
      r.style.display=(idx>=ini&&idx<fim)?'':'none';
    });
    bar.innerHTML='';
    if(tot===0){
      var vazio=document.createElement('span');
      vazio.textContent=qVal?'Nenhum resultado para o filtro atual.':'Nenhum registro encontrado.';
      bar.appendChild(vazio);
      return;
    }
    var info=document.createElement('span');
    info.textContent='Mostrando '+(ini+1)+'-'+Math.min(tot,fim)+' de '+tot+' • Pagina '+pag+' de '+totPags;
    var btns=document.createElement('div');
    btns.className='pg-btns';
    var bAnt=document.createElement('button');
    bAnt.type='button';bAnt.className='btn';bAnt.textContent='Anterior';bAnt.disabled=pag<=1;
    bAnt.addEventListener('click',function(){estadoPag[sec.id]=pag-1;paginarSecao(sec);});
    var bProx=document.createElement('button');
    bProx.type='button';bProx.className='btn';bProx.textContent='Proxima';bProx.disabled=pag>=totPags;
    bProx.addEventListener('click',function(){estadoPag[sec.id]=pag+1;paginarSecao(sec);});
    btns.appendChild(bAnt);btns.appendChild(bProx);
    bar.appendChild(info);bar.appendChild(btns);
    var navBtn=document.querySelector('.nav-btn[data-sec="'+sec.id+'"] .cnt');
    if(navBtn&&qVal){navBtn.textContent=String(tot);}
  }
  function atualizarTudo(){
    document.querySelectorAll('.sec-pane').forEach(paginarSecao);
  }
  document.querySelectorAll('.nav-btn').forEach(function(btn){
    btn.addEventListener('click',function(){
      var id=btn.getAttribute('data-sec');
      ativarSec(id);
      var sec=document.getElementById(id);
      if(sec){requestAnimationFrame(function(){paginarSecao(sec);});}
    });
  });
  function msToast(msg,ok){
    var st=document.getElementById('msToastStack');
    if(!st)return;
    var el=document.createElement('div');
    el.className='ms-toast'+(ok?' is-ok':'');
    el.textContent=msg;
    st.appendChild(el);
    setTimeout(function(){if(el.parentNode)el.parentNode.removeChild(el);},3600);
  }
  document.getElementById('bTheme').addEventListener('click',function(){
    var r=document.documentElement;
    var escuro=r.getAttribute('data-theme')!=='dark';
    if(escuro){r.setAttribute('data-theme','dark');}else{r.removeAttribute('data-theme');}
    msToast(escuro?'Tema escuro ativado.':'Tema claro ativado.',true);
  });
  document.getElementById('bPrint').addEventListener('click',function(){
    var btn=this;
    var jid='` + esc(ir.JobID) + `';
    if(window.location.protocol==='file:'||!jid){window.print();return;}
    btn.disabled=true;
    var origTxt=btn.textContent;
    btn.textContent='Gerando PDF...';
    msToast('Gerando Dossie PDF Enterprise...',false);
    fetch('/api/v1/jobs/'+encodeURIComponent(jid)+'/download/pdf')
      .then(function(r){if(!r.ok)throw new Error('pdf');return r.blob();})
      .then(function(blob){
        var u=URL.createObjectURL(blob);
        var a=document.createElement('a');
        a.href=u;a.download='dossie_enterprise_` + esc(ir.Meta.Slug) + `.pdf';
        document.body.appendChild(a);a.click();a.remove();
        setTimeout(function(){URL.revokeObjectURL(u);},2000);
        msToast('Dossie PDF Enterprise baixado.',true);
      })
      .catch(function(){msToast('Usando impressao local do navegador.',false);window.print();})
      .finally(function(){btn.disabled=false;btn.textContent=origTxt;});
  });
  var contOrig={};
  document.querySelectorAll('.nav-btn').forEach(function(b){
    var c=b.querySelector('.cnt');
    if(c)contOrig[b.getAttribute('data-sec')]=c.textContent;
  });
  document.getElementById('q').addEventListener('input',function(e){
    qVal=e.target.value.toLowerCase().trim();
    Object.keys(estadoPag).forEach(function(k){estadoPag[k]=1;});
    if(!qVal){
      Object.keys(contOrig).forEach(function(k){
        var c=document.querySelector('.nav-btn[data-sec="'+k+'"] .cnt');
        if(c)c.textContent=contOrig[k];
      });
    }
    atualizarTudo();
  });
  function agendarResize(){
    if(rafResize)cancelAnimationFrame(rafResize);
    rafResize=requestAnimationFrame(function(){rafResize=null;atualizarTudo();});
  }
  window.addEventListener('resize',agendarResize);
  if(typeof ResizeObserver!=='undefined'){
    var mainEl=document.querySelector('.main');
    if(mainEl){new ResizeObserver(agendarResize).observe(mainEl);}
  }
  atualizarTudo();
})();
</script></body></html>`)
	return b.String()
}
