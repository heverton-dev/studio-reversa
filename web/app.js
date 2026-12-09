let origemAtual = 'url';
let sseAtivo = null;
let permiteLocal = true;
let previewDocsAtual = {};
let docAtivo = 'constituicao';
let modoPreviewMD = 'visual';
let textoPreviewAtual = '';
let acaoExclusaoPendente = null;
let histPagina = 1;
let histPageSizeAtual = 5;
let engPagina = 1;
let engPageSizeAtual = 8;
let historicoCache = [];
let enginesCache = [];
let modoViewportAtual = window.innerWidth <= 768 ? 'mobile' : 'desktop';
let jobInspecionadoAtual = null;
let resizeRafId = null;
let authStatusAtual = null;
let currentUser = null;
let resetTargetUser = null;
let tokenMCPGerado = '';

document.addEventListener('DOMContentLoaded', async () => {
  if ('serviceWorker' in navigator) {
    navigator.serviceWorker.register('/sw.js').catch(() => {});
  }
  const temaSalvo = localStorage.getItem('studio_reversa_theme');
  if (temaSalvo === 'dark') {
    document.documentElement.setAttribute('data-theme', 'dark');
  }

  document.querySelectorAll('[data-tab]').forEach((btn) => {
    btn.addEventListener('click', () => trocarAba(btn.getAttribute('data-tab')));
  });
  document.querySelectorAll('#origemTabs [data-origem]').forEach((btn) => {
    btn.addEventListener('click', () => selecionarOrigem(btn.getAttribute('data-origem'), btn));
  });
  document.querySelectorAll('#previewTabs [data-doc]').forEach((btn) => {
    btn.addEventListener('click', () => selecionarDocPreview(btn.getAttribute('data-doc')));
  });
  document.querySelectorAll('#mdModeToggle [data-md-mode]').forEach((btn) => {
    btn.addEventListener('click', () => selecionarModoPreviewMD(btn.getAttribute('data-md-mode')));
  });

  const bindClick = (id, fn) => {
    const el = document.getElementById(id);
    if (el) el.addEventListener('click', fn);
  };
  bindClick('btnTema', alternarTema);
  bindClick('btnTemaAuth', alternarTema);
  bindClick('btnLogout', fazerLogout);
  bindClick('btnMenuGaveta', abrirGaveta);
  bindClick('btnFecharGaveta', fecharGaveta);
  bindClick('btnFecharSSE', fecharModalSSE);
  bindClick('btnFecharSSEFooter', fecharModalSSE);
  bindClick('btnAtualizarHistorico', () => atualizarHistoricoComFeedback());
  bindClick('btnLimparFalhos', () => abrirConfirmacaoLimparFalhos());
  bindClick('btnFecharDel', fecharModalDelete);
  bindClick('btnCancelarDel', fecharModalDelete);
  bindClick('btnConfirmarDel', confirmarExclusaoPendente);
  bindClick('btnCheckParidade', executarCheckParidade);
  bindClick('btnCopiarMCP', copiarConfigMCP);
  bindClick('btnGerarTokenMCP', gerarTokenMCP);
  bindClick('btnCopiarTokenMCP', copiarTokenMCP);
  bindClick('btnAtualizarUsuarios', () => carregarUsuariosAdmin(true));
  bindClick('btnFecharReset', fecharModalResetPass);
  bindClick('btnCancelarReset', fecharModalResetPass);

  document.querySelectorAll('[data-toggle-pass]').forEach((btn) => {
    btn.addEventListener('click', () => alternarVisibilidadeSenha(btn.getAttribute('data-toggle-pass')));
  });
  document.querySelectorAll('#authModeTabs [data-auth-tab]').forEach((btn) => {
    btn.addEventListener('click', () => selecionarAbaAuth(btn.getAttribute('data-auth-tab')));
  });

  const formBoot = document.getElementById('formBootstrap');
  if (formBoot) formBoot.addEventListener('submit', enviarBootstrap);
  const formLog = document.getElementById('formLogin');
  if (formLog) formLog.addEventListener('submit', enviarLogin);
  const formReg = document.getElementById('formRegister');
  if (formReg) formReg.addEventListener('submit', enviarRegister);
  const formAdmCreate = document.getElementById('formAdminCreateUser');
  if (formAdmCreate) formAdmCreate.addEventListener('submit', enviarAdminCreateUser);
  const formReset = document.getElementById('formResetPass');
  if (formReset) formReset.addEventListener('submit', enviarResetPassword);

  const lnkDocsModal = document.getElementById('lnkDocsMiniSite');
  if (lnkDocsModal) {
    lnkDocsModal.addEventListener('click', () => {
      notificar('Abrindo Mini-Site', 'Documentacao interativa aberta em nova aba.', 'info');
    });
  }
  const bindDownloadLink = (id, nomePadrao, rotulo) => {
    const el = document.getElementById(id);
    if (!el) return;
    el.addEventListener('click', (ev) => {
      ev.preventDefault();
      if (!el.href) return;
      executarDownloadComFeedback(el, el.href, nomePadrao, rotulo);
    });
  };
  bindDownloadLink('lnkDownPDF', 'dossie_enterprise.pdf', 'Dossie PDF');
  bindDownloadLink('lnkDownConst', 'spec_constituicao.md', 'Constituicao .md');
  bindDownloadLink('lnkDownBundle', 'spec_suite.zip', 'Bundle .zip');

  const modalSSE = document.getElementById('modalSSE');
  if (modalSSE) {
    modalSSE.addEventListener('click', (ev) => {
      if (ev.target === modalSSE) fecharModalSSE();
    });
  }
  const modalDel = document.getElementById('modalConfirmDelete');
  if (modalDel) {
    modalDel.addEventListener('click', (ev) => {
      if (ev.target === modalDel) fecharModalDelete();
    });
  }
  const drawerOverlay = document.getElementById('drawerOverlay');
  if (drawerOverlay) {
    drawerOverlay.addEventListener('click', (ev) => {
      if (ev.target === drawerOverlay) fecharGaveta();
    });
  }
  const form = document.getElementById('formExtracao');
  if (form) {
    form.addEventListener('submit', enviarExtracao);
  }

  const authOk = await inicializarAuth();
  if (authOk) {
    await carregarDadosIniciais();
  }

  const agendarRecalculoListas = () => {
    if (resizeRafId) cancelAnimationFrame(resizeRafId);
    resizeRafId = requestAnimationFrame(() => {
      resizeRafId = null;
      const tabHist = document.getElementById('tab-historico');
      if (tabHist && tabHist.classList.contains('active')) {
        const novoHistSize = calcularPageSizeHistorico();
        if (novoHistSize !== histPageSizeAtual) {
          renderizarHistorico();
        }
      }
      const tabMot = document.getElementById('tab-motores');
      if (tabMot && tabMot.classList.contains('active')) {
        const novoEngSize = calcularPageSizeMotores();
        if (novoEngSize !== engPageSizeAtual) {
          renderizarCapacidades();
        }
      }
    });
  };

  window.addEventListener('resize', () => {
    const novoModo = window.innerWidth <= 768 ? 'mobile' : 'desktop';
    if (novoModo !== modoViewportAtual) {
      modoViewportAtual = novoModo;
      histPagina = 1;
      engPagina = 1;
      renderizarCapacidades();
      renderizarHistorico();
      return;
    }
    agendarRecalculoListas();
  });

  if (typeof ResizeObserver !== 'undefined') {
    const obs = new ResizeObserver(() => agendarRecalculoListas());
    const histWrap = document.querySelector('#tab-historico .table-wrap');
    if (histWrap) obs.observe(histWrap);
    const engGrid = document.getElementById('gridEngines');
    if (engGrid) obs.observe(engGrid);
  }
});

document.addEventListener('keydown', (e) => {
  if (e.key === 'Escape') {
    fecharModalSSE();
    fecharGaveta();
    fecharModalDelete();
    fecharModalResetPass();
  }
});

function alternarTema() {
  const cur = document.documentElement.getAttribute('data-theme');
  const next = cur === 'dark' ? 'light' : 'dark';
  if (next === 'dark') {
    document.documentElement.setAttribute('data-theme', 'dark');
  } else {
    document.documentElement.removeAttribute('data-theme');
  }
  localStorage.setItem('studio_reversa_theme', next);
  notificar('Tema atualizado', next === 'dark' ? 'Modo escuro ativado.' : 'Modo claro ativado.', 'info');
}

function notificar(titulo, detalhe, tipo) {
  const stack = document.getElementById('toastStack');
  if (!stack) return;

  while (stack.children.length >= 4) {
    stack.removeChild(stack.firstChild);
  }

  const modo = tipo === 'ok' || tipo === 'err' || tipo === 'warn' ? tipo : 'info';
  const item = document.createElement('div');
  item.className = 'toast-item is-' + modo;

  const ico = document.createElement('div');
  ico.className = 'toast-ico';
  const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
  svg.setAttribute('viewBox', '0 0 24 24');
  if (modo === 'ok') {
    svg.innerHTML = '<polyline points="20 6 9 17 4 12"></polyline>';
  } else if (modo === 'err') {
    svg.innerHTML = '<line x1="18" y1="6" x2="6" y2="18"></line><line x1="6" y1="6" x2="18" y2="18"></line>';
  } else if (modo === 'warn') {
    svg.innerHTML = '<path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z"></path><line x1="12" y1="9" x2="12" y2="13"></line><line x1="12" y1="17" x2="12.01" y2="17"></line>';
  } else {
    svg.innerHTML = '<circle cx="12" cy="12" r="9"></circle><line x1="12" y1="16" x2="12" y2="12"></line><line x1="12" y1="8" x2="12.01" y2="8"></line>';
  }
  ico.appendChild(svg);

  const body = document.createElement('div');
  body.className = 'toast-body';
  const t = document.createElement('div');
  t.className = 'toast-title';
  t.textContent = titulo || 'Notificacao';
  body.appendChild(t);
  if (detalhe) {
    const d = document.createElement('div');
    d.className = 'toast-desc';
    d.textContent = detalhe;
    body.appendChild(d);
  }

  const closeBtn = document.createElement('button');
  closeBtn.type = 'button';
  closeBtn.className = 'toast-close';
  closeBtn.setAttribute('aria-label', 'Fechar notificacao');
  const closeSvg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
  closeSvg.setAttribute('viewBox', '0 0 24 24');
  closeSvg.innerHTML = '<line x1="18" y1="6" x2="6" y2="18"></line><line x1="6" y1="6" x2="18" y2="18"></line>';
  closeBtn.appendChild(closeSvg);

  const remover = () => {
    if (item.parentNode) item.parentNode.removeChild(item);
  };
  closeBtn.addEventListener('click', remover);

  item.append(ico, body, closeBtn);
  stack.appendChild(item);
  setTimeout(remover, 4200);
}

function formatarTamanhoBytes(bytes) {
  if (!bytes || bytes <= 0) return '0 B';
  if (bytes < 1024) return bytes + ' B';
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB';
  return (bytes / (1024 * 1024)).toFixed(2) + ' MB';
}

async function executarDownloadComFeedback(el, url, nomePadrao, rotuloAcao) {
  if (!el || el.classList.contains('is-busy')) return;
  const origTexto = el.textContent;
  el.classList.add('is-busy');
  el.textContent = rotuloAcao === 'Dossie PDF' ? 'Gerando...' : 'Baixando...';
  notificar('Preparando ' + (rotuloAcao || 'arquivo'), nomePadrao || 'Aguarde o download...', 'info');
  try {
    const resp = await fetch(url);
    if (!resp.ok) {
      let msgErro = 'HTTP ' + resp.status;
      try {
        const errJson = await resp.json();
        if (errJson && errJson.erro) msgErro = errJson.erro;
      } catch (_) { }
      throw new Error(msgErro);
    }
    const blob = await resp.blob();
    let nomeFinal = nomePadrao || 'arquivo';
    const cd = resp.headers.get('Content-Disposition') || '';
    const m = cd.match(/filename="?([^"]+)"?/i);
    if (m && m[1]) nomeFinal = m[1];

    const objUrl = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = objUrl;
    link.download = nomeFinal;
    document.body.appendChild(link);
    link.click();
    link.remove();
    setTimeout(() => URL.revokeObjectURL(objUrl), 2500);

    notificar('Download concluido', `${nomeFinal} (${formatarTamanhoBytes(blob.size)})`, 'ok');
  } catch (err) {
    notificar('Falha no download', (err && err.message) || 'Erro ao baixar artefato.', 'err');
  } finally {
    el.classList.remove('is-busy');
    el.textContent = origTexto;
  }
}

function trocarAba(nome) {
  document.querySelectorAll('.tab-pane').forEach((p) => p.classList.remove('active'));
  const alvo = document.getElementById('tab-' + nome);
  if (alvo) alvo.classList.add('active');

  document.querySelectorAll('[data-tab]').forEach((b) => {
    b.classList.toggle('active', b.getAttribute('data-tab') === nome);
  });
  if (nome === 'historico') {
    carregarHistorico();
    requestAnimationFrame(() => renderizarHistorico());
  }
  if (nome === 'motores') {
    carregarCapacidades();
    requestAnimationFrame(() => renderizarCapacidades());
  }
}

function selecionarOrigem(origem, btn) {
  origemAtual = origem;
  document.querySelectorAll('#origemTabs .seg-btn').forEach((b) => b.classList.remove('active'));
  if (btn) btn.classList.add('active');

  const grpTexto = document.getElementById('grupoRefTexto');
  const grpUpload = document.getElementById('grupoUpload');
  const lblRef = document.getElementById('lblRef');
  const inputRef = document.getElementById('inputRef');
  const selTipo = document.getElementById('selectTipoUpload');

  if (origem === 'zip') {
    grpTexto.style.display = 'none';
    grpUpload.style.display = 'block';
    selTipo.value = 'zip';
  } else {
    grpTexto.style.display = 'block';
    grpUpload.style.display = 'none';
    selTipo.value = origem;
    if (origem === 'url') {
      lblRef.textContent = 'URL da Aplicacao';
      inputRef.placeholder = 'https://sua-aplicacao.org';
    } else if (origem === 'github') {
      lblRef.textContent = 'URL do Repositorio HTTPS';
      inputRef.placeholder = 'https://github.com/organizacao/projeto';
    } else if (origem === 'pasta') {
      lblRef.textContent = 'Caminho Local (Pasta ou Binario)';
      inputRef.placeholder = 'C:\\Caminho\\Para\\Aplicacao';
    }
  }
}

function mostrarMsgForm(texto, tipo) {
  const el = document.getElementById('msgForm');
  el.textContent = texto;
  el.className = 'inline-msg show ' + (tipo === 'err' ? 'err' : 'ok');
}

function limparMsgForm() {
  const el = document.getElementById('msgForm');
  el.className = 'inline-msg';
  el.textContent = '';
}

async function enviarExtracao(ev) {
  ev.preventDefault();
  limparMsgForm();

  const slug = document.getElementById('inputSlug').value.trim().toLowerCase();
  const baseLegal = document.getElementById('selectBaseLegal').value;
  const quebrar = document.getElementById('chkVendorLock').checked;
  const tipoSelecionado = document.getElementById('selectTipoUpload').value;
  const refTexto = document.getElementById('inputRef').value.trim();
  const arqInput = document.getElementById('inputArquivo');

  if (!slug) {
    mostrarMsgForm('Informe o slug da especificacao (minusculas e hifen).', 'err');
    notificar('Campo obrigatorio', 'Informe o slug da especificacao.', 'warn');
    return;
  }

  const btn = document.getElementById('btnIniciar');
  const textoOrigBtn = btn.textContent;
  btn.disabled = true;
  btn.textContent = 'Iniciando...';

  try {
    let resp;
    if (origemAtual === 'zip') {
      const file = arqInput.files && arqInput.files[0];
      if (!file) {
        mostrarMsgForm('Selecione um arquivo .zip, .apk, .ipa ou binario.', 'err');
        notificar('Arquivo ausente', 'Selecione um arquivo para upload.', 'warn');
        btn.disabled = false;
        btn.textContent = textoOrigBtn;
        return;
      }
      const fd = new FormData();
      fd.append('tipo_origem', tipoSelecionado === 'url' || tipoSelecionado === 'github' || tipoSelecionado === 'pasta' ? 'zip' : tipoSelecionado);
      fd.append('slug_alvo', slug);
      fd.append('base_legal', baseLegal);
      fd.append('quebrar_vendor_lock', String(quebrar));
      fd.append('arquivo', file);
      resp = await fetch('/api/v1/jobs', { method: 'POST', body: fd });
    } else {
      if (!refTexto) {
        mostrarMsgForm('Informe a referencia do alvo.', 'err');
        notificar('Referencia ausente', 'Informe a URL ou caminho do alvo.', 'warn');
        btn.disabled = false;
        btn.textContent = textoOrigBtn;
        return;
      }
      resp = await fetch('/api/v1/jobs', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          tipo_origem: tipoSelecionado,
          referencia: refTexto,
          slug_alvo: slug,
          base_legal: baseLegal,
          quebrar_vendor_lock: quebrar
        })
      });
    }

    const dados = await resp.json();
    if (resp.status === 401 || resp.status === 403) {
      await tratarNaoAutorizado(resp);
      return;
    }
    if (!resp.ok) {
      const errTxt = dados.erro || 'Falha ao iniciar extracao.';
      mostrarMsgForm(errTxt, 'err');
      notificar('Erro ao iniciar', errTxt, 'err');
      return;
    }
    notificar('Extracao iniciada', `Pipeline em execucao para "${slug}".`, 'info');
    abrirModalSSE(dados);
    carregarHistorico();
  } catch (err) {
    mostrarMsgForm('Erro de comunicacao com o servidor.', 'err');
    notificar('Erro de comunicacao', 'Nao foi possivel conectar ao servidor.', 'err');
  } finally {
    btn.disabled = false;
    btn.textContent = textoOrigBtn;
  }
}

function escaparHTML(str) {
  return String(str || '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

function formatarInlineMD(str) {
  let out = escaparHTML(str);
  const codes = [];
  out = out.replace(/`([^`]+)`/g, (_, c) => {
    const idx = codes.length;
    codes.push('<code>' + c + '</code>');
    return '%%MDCODE_' + idx + '%%';
  });
  out = out.replace(/\[([^\]]+)\]\((https?:\/\/[^\s)]+|\/[^\s)]+)\)/g, '<a href="$2" target="_blank" rel="noopener">$1</a>');
  out = out.replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>');
  out = out.replace(/\*([^*]+)\*/g, '<em>$1</em>');
  out = out.replace(/%%MDCODE_(\d+)%%/g, (_, idx) => codes[Number(idx)] || '');
  return out;
}

function parseLinhaTabelaMD(linha) {
  let limpa = linha.trim();
  if (limpa.startsWith('|')) limpa = limpa.slice(1);
  if (limpa.endsWith('|')) limpa = limpa.slice(0, -1);
  return limpa.split('|').map((c) => c.trim());
}

function renderizarMarkdownSeguro(md) {
  const linhas = String(md || '').replace(/\r\n/g, '\n').split('\n');
  const html = [];
  let i = 0;

  while (i < linhas.length) {
    const linha = linhas[i];
    const trim = linha.trim();

    if (trim === '') {
      i++;
      continue;
    }

    if (trim.startsWith('```')) {
      const codeLines = [];
      i++;
      while (i < linhas.length && !linhas[i].trim().startsWith('```')) {
        codeLines.push(escaparHTML(linhas[i]));
        i++;
      }
      if (i < linhas.length) i++;
      html.push('<pre class="md-code"><code>' + codeLines.join('\n') + '</code></pre>');
      continue;
    }

    if (/^([-*_])\1{2,}$/.test(trim)) {
      html.push('<hr>');
      i++;
      continue;
    }

    const hMatch = trim.match(/^(#{1,4})\s+(.+)$/);
    if (hMatch) {
      const lvl = hMatch[1].length;
      html.push('<h' + lvl + '>' + formatarInlineMD(hMatch[2]) + '</h' + lvl + '>');
      i++;
      continue;
    }

    if (
      trim.includes('|') &&
      i + 1 < linhas.length &&
      /^\s*\|?\s*:?-{2,}:?(\s*\|\s*:?-{2,}:?)+\s*\|?\s*$/.test(linhas[i + 1])
    ) {
      const headers = parseLinhaTabelaMD(linhas[i]);
      i += 2;
      let tb = '<div class="md-table-wrap"><table><thead><tr>';
      headers.forEach((hd) => { tb += '<th>' + formatarInlineMD(hd) + '</th>'; });
      tb += '</tr></thead><tbody>';
      while (i < linhas.length && linhas[i].trim() !== '' && linhas[i].includes('|')) {
        const cols = parseLinhaTabelaMD(linhas[i]);
        tb += '<tr>';
        headers.forEach((_, ci) => { tb += '<td>' + formatarInlineMD(cols[ci] || '') + '</td>'; });
        tb += '</tr>';
        i++;
      }
      tb += '</tbody></table></div>';
      html.push(tb);
      continue;
    }

    if (trim.startsWith('>')) {
      const bq = [];
      while (i < linhas.length && linhas[i].trim().startsWith('>')) {
        bq.push(formatarInlineMD(linhas[i].trim().replace(/^>\s?/, '')));
        i++;
      }
      html.push('<blockquote>' + bq.join('<br>') + '</blockquote>');
      continue;
    }

    if (/^[-*]\s+/.test(trim)) {
      const itens = [];
      while (i < linhas.length && /^[-*]\s+/.test(linhas[i].trim())) {
        itens.push('<li>' + formatarInlineMD(linhas[i].trim().replace(/^[-*]\s+/, '')) + '</li>');
        i++;
      }
      html.push('<ul>' + itens.join('') + '</ul>');
      continue;
    }

    if (/^\d+\.\s+/.test(trim)) {
      const itens = [];
      while (i < linhas.length && /^\d+\.\s+/.test(linhas[i].trim())) {
        itens.push('<li>' + formatarInlineMD(linhas[i].trim().replace(/^\d+\.\s+/, '')) + '</li>');
        i++;
      }
      html.push('<ol>' + itens.join('') + '</ol>');
      continue;
    }

    const pLines = [];
    while (
      i < linhas.length &&
      linhas[i].trim() !== '' &&
      !linhas[i].trim().startsWith('#') &&
      !linhas[i].trim().startsWith('```') &&
      !linhas[i].trim().startsWith('>') &&
      !/^[-*]\s+/.test(linhas[i].trim()) &&
      !/^\d+\.\s+/.test(linhas[i].trim()) &&
      !/^([-*_])\1{2,}$/.test(linhas[i].trim())
    ) {
      pLines.push(formatarInlineMD(linhas[i].trim()));
      i++;
    }
    if (pLines.length > 0) {
      html.push('<p>' + pLines.join('<br>') + '</p>');
    } else {
      i++;
    }
  }

  return html.join('');
}

function atualizarVisualizacaoPreview(texto) {
  textoPreviewAtual = texto || 'Documento vazio.';
  const rich = document.getElementById('ssePreviewRich');
  const pre = document.getElementById('ssePreviewPre');
  if (pre) {
    pre.textContent = textoPreviewAtual;
    pre.style.display = modoPreviewMD === 'raw' ? 'block' : 'none';
  }
  if (rich) {
    rich.innerHTML = renderizarMarkdownSeguro(textoPreviewAtual);
    rich.style.display = modoPreviewMD === 'visual' ? 'block' : 'none';
    rich.scrollTop = 0;
  }
}

function selecionarModoPreviewMD(modo) {
  modoPreviewMD = modo === 'raw' ? 'raw' : 'visual';
  document.querySelectorAll('#mdModeToggle [data-md-mode]').forEach((b) => {
    const ativo = b.getAttribute('data-md-mode') === modoPreviewMD;
    b.className = ativo ? 'btn-tbl-primary' : 'btn-tbl';
  });
  atualizarVisualizacaoPreview(textoPreviewAtual);
  notificar('Modo de leitura', modoPreviewMD === 'raw' ? 'Exibindo fonte Markdown.' : 'Exibindo documento visual.', 'info');
}

function selecionarDocPreview(chave) {
  docAtivo = chave;
  document.querySelectorAll('#previewTabs [data-doc]').forEach((b) => {
    b.classList.toggle('active', b.getAttribute('data-doc') === chave);
  });
  atualizarVisualizacaoPreview(previewDocsAtual[chave] || 'Documento vazio.');
}

async function carregarPreviewJob(jobId) {
  jobInspecionadoAtual = jobId;
  atualizarSeletorParidade(jobId);
  try {
    const prev = await fetch('/api/v1/jobs/' + encodeURIComponent(jobId) + '/preview/index');
    if (prev.ok) {
      previewDocsAtual = await prev.json();
      selecionarDocPreview('constituicao');
      document.getElementById('ssePreviewBox').style.display = 'flex';
    }
  } catch (_) { }
}

function atualizarSeletorParidade(jobAtualId) {
  const bar = document.getElementById('parityBar');
  const sel = document.getElementById('selParidadeComparar');
  if (!bar || !sel) return;
  sel.innerHTML = '';
  const outros = historicoCache.filter((it) => it.status === 'completed');
  if (outros.length === 0) {
    bar.style.display = 'none';
    return;
  }
  outros.forEach((it) => {
    const opt = document.createElement('option');
    opt.value = it.id;
    opt.textContent = it.slug + (it.id === jobAtualId ? ' (mesmo)' : '');
    sel.appendChild(opt);
  });
  bar.style.display = 'flex';
}

async function executarCheckParidade() {
  if (!jobInspecionadoAtual) return;
  const sel = document.getElementById('selParidadeComparar');
  if (!sel || !sel.value) return;
  const btn = document.getElementById('btnCheckParidade');
  const origTxt = btn ? btn.textContent : '';
  if (btn) {
    btn.disabled = true;
    btn.textContent = 'Comparando...';
  }
  atualizarVisualizacaoPreview('**Comparando SpecIR 1:1 (Study -> Build -> Check)...**');
  try {
    const resp = await fetch('/api/v1/jobs/' + encodeURIComponent(jobInspecionadoAtual) + '/check-parity', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ rebuilt_job_id: sel.value }),
    });
    const d = await resp.json();
    if (!resp.ok) {
      const msg = d.erro || ('HTTP ' + resp.status);
      atualizarVisualizacaoPreview('Falha ao comparar paridade: ' + msg);
      notificar('Falha na comparacao', msg, 'err');
      return;
    }
    let out = `# CHECK PARIDADE CLEAN-ROOM: ${d.score_global_pct}%\n\n`;
    out += `**Alvo:** \`${d.alvo_slug}\` vs **Reconstruido:** \`${d.reconstruido_slug}\`\n\n`;
    out += `> ${d.resumo_acao}\n\n`;
    out += `| Dimensao | Cobertura | Atendidos | Faltantes |\n| --- | --- | --- | --- |\n`;
    (d.dimensoes || []).forEach((dim) => {
      const falt = dim.faltantes && dim.faltantes.length > 0 ? dim.faltantes.join(', ') : 'Nenhum';
      out += `| ${dim.nome} | ${dim.cobertura_pct}% | ${dim.atendidos}/${dim.total_alvo} | ${falt} |\n`;
    });
    atualizarVisualizacaoPreview(out);
    notificar('Paridade verificada', `Cobertura global: ${d.score_global_pct}%`, 'ok');
  } catch (_) {
    atualizarVisualizacaoPreview('Erro ao consultar verificador de paridade.');
    notificar('Erro na comparacao', 'Falha de comunicacao com o verificador.', 'err');
  } finally {
    if (btn) {
      btn.disabled = false;
      btn.textContent = origTxt;
    }
  }
}

async function carregarManifestoMCP() {
  const pre = document.getElementById('mcpConfigPre');
  if (!pre) return;
  try {
    const resp = await fetch('/api/v1/mcp/manifest');
    if (resp.ok) {
      const d = await resp.json();
      pre.textContent = JSON.stringify({ mcpServers: d.mcpServers }, null, 2);
    }
  } catch (_) { }
}

async function copiarConfigMCP() {
  const pre = document.getElementById('mcpConfigPre');
  const st = document.getElementById('mcpCopyStatus');
  if (!pre || !navigator.clipboard) return;
  try {
    await navigator.clipboard.writeText(pre.textContent);
    if (st) st.textContent = 'Configuracao MCP copiada.';
    notificar('MCP copiado', 'Configuracao JSON enviada para a area de transferencia.', 'ok');
  } catch (_) {
    if (st) st.textContent = 'Copie manualmente o bloco JSON.';
    notificar('Falha ao copiar', 'Copie manualmente o bloco JSON do servidor MCP.', 'warn');
  }
}

function resolverIndiceEtapaSSE(status, pct) {
  if (status === 'completed') return 6;
  if (status === 'compiling' || pct >= 85) return 4;
  if (status === 'extracting' || pct >= 65) return 3;
  if (status === 'inventorying' || pct >= 45) return 2;
  return 1;
}

function atualizarStepperSSE(status, pct, etapaLabel) {
  const numPct = Math.max(0, Math.min(100, Number(pct) || 0));
  const bar = document.getElementById('sseProgressBar');
  const pctEl = document.getElementById('sseProgressPct');
  const titleEl = document.getElementById('sseStageTitle');
  const badgeEl = document.getElementById('sseStageBadge');

  if (bar) bar.style.width = numPct + '%';
  if (pctEl) pctEl.textContent = numPct + '%';
  if (titleEl && etapaLabel) titleEl.textContent = etapaLabel;
  if (badgeEl) {
    badgeEl.textContent = status || 'queued';
    badgeEl.className = 'pill ' + (status === 'completed' ? 'pill-ok' : (status === 'failed' ? 'pill-crit' : 'pill-warn'));
  }

  const ativo = resolverIndiceEtapaSSE(status, numPct);
  document.querySelectorAll('#ssePipelineSteps .sse-step').forEach((el) => {
    const idx = Number(el.getAttribute('data-step'));
    el.classList.remove('is-active', 'is-done', 'is-error');
    if (status === 'failed') {
      if (idx < ativo) el.classList.add('is-done');
      else if (idx === ativo) el.classList.add('is-error');
    } else if (status === 'completed') {
      el.classList.add('is-done');
    } else if (idx < ativo) {
      el.classList.add('is-done');
    } else if (idx === ativo) {
      el.classList.add('is-active');
    }
  });
}

function definirModoCompactoSSE(compacto) {
  const steps = document.getElementById('ssePipelineSteps');
  const logs = document.getElementById('sseLogs');
  if (steps) steps.classList.toggle('is-compact', !!compacto);
  if (logs) logs.classList.toggle('is-compact', !!compacto);
}

function adicionarEventoTimelineSSE(etapa, mensagem, status, timestamp) {
  const logs = document.getElementById('sseLogs');
  if (!logs) return;

  const row = document.createElement('div');
  row.className = 'sse-event-row';

  const left = document.createElement('div');
  left.className = 'sse-event-left';

  const badge = document.createElement('span');
  badge.className = 'sse-event-badge' + (status === 'completed' ? ' is-ok' : (status === 'failed' ? ' is-crit' : ''));
  badge.textContent = etapa || status || 'Pipeline';

  const msg = document.createElement('span');
  msg.className = 'sse-event-msg';
  msg.textContent = mensagem || '';

  left.append(badge, msg);

  const timeEl = document.createElement('span');
  timeEl.className = 'sse-event-time';
  let hora = '';
  if (timestamp) {
    const dt = new Date(timestamp);
    if (!Number.isNaN(dt.getTime())) {
      hora = dt.toLocaleTimeString('pt-BR', { hour12: false });
    }
  }
  timeEl.textContent = hora || new Date().toLocaleTimeString('pt-BR', { hour12: false });

  row.append(left, timeEl);
  logs.appendChild(row);
  logs.scrollTop = logs.scrollHeight;
}

function abrirModalSSE(job) {
  if (sseAtivo) {
    sseAtivo.close();
    sseAtivo = null;
  }
  previewDocsAtual = {};
  document.getElementById('modalSSETitulo').textContent = 'Extracao • ' + job.slug;
  document.getElementById('modalSSESub').textContent = 'Job ' + job.id + ' • ' + job.tipo_origem;
  document.getElementById('sseLogs').innerHTML = '';
  definirModoCompactoSSE(false);
  atualizarStepperSSE(job.status || 'queued', job.progresso_pct || 5, 'Iniciando pipeline forense');
  document.getElementById('ssePreviewBox').style.display = 'none';
  document.getElementById('lnkDocsMiniSite').style.display = 'none';
  document.getElementById('lnkDownPDF').style.display = 'none';
  document.getElementById('lnkDownConst').style.display = 'none';
  document.getElementById('lnkDownBundle').style.display = 'none';
  document.getElementById('modalSSE').classList.add('open');

  sseAtivo = new EventSource('/api/v1/jobs/' + encodeURIComponent(job.id) + '/events');
  sseAtivo.onmessage = async (ev) => {
    const data = JSON.parse(ev.data);
    atualizarStepperSSE(data.status, data.progresso || 0, data.etapa || 'Executando');
    adicionarEventoTimelineSSE(data.etapa, data.mensagem, data.status, data.timestamp);

    if (data.status === 'completed') {
      sseAtivo.close();
      sseAtivo = null;
      const m = document.getElementById('lnkDocsMiniSite');
      const p = document.getElementById('lnkDownPDF');
      const c = document.getElementById('lnkDownConst');
      const b = document.getElementById('lnkDownBundle');
      m.href = '/api/v1/jobs/' + encodeURIComponent(job.id) + '/docs';
      p.href = '/api/v1/jobs/' + encodeURIComponent(job.id) + '/download/pdf';
      c.href = '/api/v1/jobs/' + encodeURIComponent(job.id) + '/download/constituicao';
      b.href = '/api/v1/jobs/' + encodeURIComponent(job.id) + '/download/bundle';
      m.style.display = 'inline-flex';
      p.style.display = 'inline-flex';
      c.style.display = 'inline-flex';
      b.style.display = 'inline-flex';
      definirModoCompactoSSE(true);
      notificar('Extracao concluida', `Spec Suite de "${job.slug}" pronta para download.`, 'ok');
      carregarHistorico();
      await carregarPreviewJob(job.id);
    } else if (data.status === 'failed') {
      sseAtivo.close();
      sseAtivo = null;
      notificar('Extracao falhou', data.mensagem || 'Verifique os detalhes no modal.', 'err');
      carregarHistorico();
    }
  };
}

async function inspecionarJobConcluido(job) {
  previewDocsAtual = {};
  document.getElementById('modalSSETitulo').textContent = 'Spec Suite • ' + job.slug;
  document.getElementById('modalSSESub').textContent = `Job ${job.id} • Score ${job.complexidade_score || 0}/100 • ${job.regras_total || 0} RN • ${job.adrs_total || 0} ADRs • ${job.rotas_total} rotas`;
  document.getElementById('sseLogs').innerHTML = '';
  definirModoCompactoSSE(true);
  atualizarStepperSSE('completed', 100, 'Extracao concluida');
  adicionarEventoTimelineSSE(
    'Reviewer (5/5)',
    `${job.evidencias_total} evidencias • ${job.dependencias_total || 0} SBOM • ${job.policies_rls_total || 0} RLS • ${job.tabelas_total || 0} tabelas • ${job.simbolos_total || 0} simbolos`,
    'completed',
    job.atualizado_em_utc
  );
  const m = document.getElementById('lnkDocsMiniSite');
  const p = document.getElementById('lnkDownPDF');
  const c = document.getElementById('lnkDownConst');
  const b = document.getElementById('lnkDownBundle');
  m.href = '/api/v1/jobs/' + encodeURIComponent(job.id) + '/docs';
  p.href = '/api/v1/jobs/' + encodeURIComponent(job.id) + '/download/pdf';
  c.href = '/api/v1/jobs/' + encodeURIComponent(job.id) + '/download/constituicao';
  b.href = '/api/v1/jobs/' + encodeURIComponent(job.id) + '/download/bundle';
  m.style.display = 'inline-flex';
  p.style.display = 'inline-flex';
  c.style.display = 'inline-flex';
  b.style.display = 'inline-flex';
  document.getElementById('modalSSE').classList.add('open');
  await carregarPreviewJob(job.id);
}

function fecharModalSSE() {
  document.getElementById('modalSSE').classList.remove('open');
  if (sseAtivo) {
    sseAtivo.close();
    sseAtivo = null;
  }
}

function abrirConfirmacaoDeleteJob(job) {
  acaoExclusaoPendente = async () => {
    const res = await fetch('/api/v1/jobs/' + encodeURIComponent(job.id), { method: 'DELETE' });
    if (!res.ok) {
      notificar('Falha ao excluir', `Nao foi possivel excluir "${job.slug}".`, 'err');
      return;
    }
    await carregarHistorico();
    notificar('Projeto excluido', `"${job.slug}" e seus artefatos foram removidos.`, 'ok');
  };
  document.getElementById('modalDelTitulo').textContent = 'Excluir Projeto';
  document.getElementById('modalDelTexto').textContent = `Deseja remover permanentemente a extracao "${job.slug}" (${job.status}) e seus artefatos do servidor?`;
  document.getElementById('modalConfirmDelete').classList.add('open');
}

function abrirConfirmacaoLimparFalhos() {
  acaoExclusaoPendente = async () => {
    const res = await fetch('/api/v1/jobs/prune-failed', { method: 'POST' });
    if (!res.ok) {
      notificar('Falha na limpeza', 'Nao foi possivel limpar os registros falhos.', 'err');
      return;
    }
    const d = await res.json();
    await carregarHistorico();
    notificar('Registros falhos limpos', `${d.deleted_count || 0} projeto(s) removido(s).`, 'ok');
  };
  document.getElementById('modalDelTitulo').textContent = 'Limpar Projetos Falhos';
  document.getElementById('modalDelTexto').textContent = 'Todos os registros com status failed e seus arquivos temporarios serao excluidos permanentemente.';
  document.getElementById('modalConfirmDelete').classList.add('open');
}

function fecharModalDelete() {
  document.getElementById('modalConfirmDelete').classList.remove('open');
  acaoExclusaoPendente = null;
}

async function confirmarExclusaoPendente() {
  const btn = document.getElementById('btnConfirmarDel');
  const origTxt = btn.textContent;
  btn.disabled = true;
  btn.textContent = 'Excluindo...';
  try {
    if (acaoExclusaoPendente) await acaoExclusaoPendente();
  } catch (_) {
    notificar('Erro na exclusao', 'Falha de comunicacao ao excluir registro.', 'err');
  } finally {
    btn.disabled = false;
    btn.textContent = origTxt;
    fecharModalDelete();
  }
}

function abrirGaveta() {
  document.getElementById('drawerOverlay').classList.add('open');
}

function fecharGaveta() {
  document.getElementById('drawerOverlay').classList.remove('open');
}

function renderizarPaginador(containerId, paginaAtual, totalItens, tamanhoPag, onMudar) {
  const el = document.getElementById(containerId);
  if (!el) return;
  el.innerHTML = '';
  if (totalItens === 0) {
    el.style.display = 'none';
    return;
  }
  const totalPags = Math.max(1, Math.ceil(totalItens / tamanhoPag));
  const pag = Math.min(Math.max(1, paginaAtual), totalPags);
  el.style.display = 'flex';

  const info = document.createElement('span');
  const ini = (pag - 1) * tamanhoPag + 1;
  const fim = Math.min(totalItens, pag * tamanhoPag);
  info.textContent = `Mostrando ${ini}-${fim} de ${totalItens} • Pagina ${pag} de ${totalPags}`;

  const acoes = document.createElement('div');
  acoes.className = 'pager-actions';

  const btnAnt = document.createElement('button');
  btnAnt.type = 'button';
  btnAnt.className = 'btn-tbl';
  btnAnt.textContent = 'Anterior';
  btnAnt.disabled = pag <= 1;
  btnAnt.addEventListener('click', () => onMudar(pag - 1));

  const btnProx = document.createElement('button');
  btnProx.type = 'button';
  btnProx.className = 'btn-tbl';
  btnProx.textContent = 'Proxima';
  btnProx.disabled = pag >= totalPags;
  btnProx.addEventListener('click', () => onMudar(pag + 1));

  acoes.append(btnAnt, btnProx);
  el.append(info, acoes);
}

function calcularPageSizeMotores() {
  const grid = document.getElementById('gridEngines');
  const primeiroCard = grid ? grid.querySelector('.engine-card') : null;

  let colunas = window.innerWidth <= 768 ? 1 : 4;
  let gap = 11;
  if (grid && grid.clientWidth > 0) {
    const cs = getComputedStyle(grid);
    const cols = cs.gridTemplateColumns ? cs.gridTemplateColumns.trim().split(/\s+/).filter(Boolean).length : 0;
    if (cols >= 1) colunas = cols;
    const rg = parseFloat(cs.rowGap);
    if (!Number.isNaN(rg) && rg >= 0) gap = rg;
  }

  let alturaGrid = grid ? grid.clientHeight : 0;
  if (alturaGrid <= 0) {
    alturaGrid = Math.max(180, window.innerHeight - 235);
  }

  let alturaCard = 148;
  if (grid) {
    const ar = parseFloat(getComputedStyle(grid).gridAutoRows);
    if (!Number.isNaN(ar) && ar >= 48) alturaCard = ar;
  } else if (primeiroCard) {
    const rectCard = primeiroCard.getBoundingClientRect();
    if (rectCard.height >= 48) {
      alturaCard = rectCard.height;
    }
  }

  const linhas = Math.max(1, Math.floor((alturaGrid + gap) / (alturaCard + gap)));
  return Math.max(colunas, colunas * linhas);
}

function renderizarCapacidades() {
  const grid = document.getElementById('gridEngines');
  if (!grid) return;
  const pageSize = calcularPageSizeMotores();
  engPageSizeAtual = pageSize;
  grid.innerHTML = '';
  const totalPags = Math.max(1, Math.ceil(enginesCache.length / pageSize));
  if (engPagina > totalPags) engPagina = totalPags;
  if (engPagina < 1) engPagina = 1;
  const inicio = (engPagina - 1) * pageSize;
  const fatia = enginesCache.slice(inicio, inicio + pageSize);

  fatia.forEach((eng) => {
    const card = document.createElement('div');
    card.className = 'engine-card';
    const title = document.createElement('strong');
    title.style.fontSize = '0.84rem';
    title.textContent = eng.nome;
    const pill = document.createElement('span');
    pill.className = 'pill ' + (eng.disponivel ? 'pill-ok' : 'pill-warn');
    pill.textContent = eng.disponivel ? 'Ativo' : 'Opcional ausente';
    const orig = document.createElement('div');
    orig.className = 'engine-origem';
    orig.textContent = eng.origem || 'Nao detectado no PATH';
    orig.title = orig.textContent;
    card.append(title, pill, orig);
    grid.appendChild(card);
  });

  renderizarPaginador('engPager', engPagina, enginesCache.length, pageSize, (novaPag) => {
    engPagina = novaPag;
    renderizarCapacidades();
  });
}

async function carregarCapacidades() {
  try {
    const res = await fetch('/api/v1/capabilities');
    const d = await res.json();
    permiteLocal = !!d.permite_local;
    const btnPasta = document.getElementById('btnOrigemPasta');
    if (btnPasta) btnPasta.style.display = permiteLocal ? 'inline-flex' : 'none';

    enginesCache = d.engines || [];
    const ativos = d.total_ativos || enginesCache.filter((e) => e.disponivel).length;
    document.getElementById('descModo').textContent =
      `Modo ativo: ${String(d.mode || '').toUpperCase()} • ${ativos}/${enginesCache.length} motores forenses ativos`;
    renderizarCapacidades();
  } catch (_) { }
}

function criarBotaoExcluir(onClick) {
  const btn = document.createElement('button');
  btn.type = 'button';
  btn.className = 'btn-tbl-danger';
  btn.setAttribute('aria-label', 'Excluir projeto');
  const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
  svg.setAttribute('viewBox', '0 0 24 24');
  svg.innerHTML = '<polyline points="3 6 5 6 21 6"></polyline><path d="M19 6l-1 14H6L5 6"></path><path d="M10 11v6"></path><path d="M14 11v6"></path><path d="M9 6V4h6v2"></path>';
  const lbl = document.createElement('span');
  lbl.textContent = 'Excluir';
  btn.append(svg, lbl);
  btn.addEventListener('click', onClick);
  return btn;
}

function calcularPageSizeHistorico() {
  const wrap = document.querySelector('#tab-historico .table-wrap');
  const thead = wrap ? wrap.querySelector('thead') : null;
  const primeiraLinha = document.querySelector('#tbodyHistorico tr');

  let alturaWrap = wrap ? wrap.clientHeight : 0;
  if (alturaWrap <= 0) {
    alturaWrap = Math.max(160, window.innerHeight - 230);
  }

  const alturaThead = thead ? thead.getBoundingClientRect().height : 34;
  let alturaLinha = 43;
  if (primeiraLinha) {
    const rectLinha = primeiraLinha.getBoundingClientRect();
    if (rectLinha.height >= 28) {
      alturaLinha = rectLinha.height;
    }
  }

  const disponivel = Math.max(0, alturaWrap - alturaThead - 2);
  return Math.max(3, Math.floor(disponivel / alturaLinha));
}

function renderizarHistorico() {
  const tb = document.getElementById('tbodyHistorico');
  if (!tb) return;

  const qtdFalhos = historicoCache.filter((it) => it.status === 'failed').length;
  const btnLimpar = document.getElementById('btnLimparFalhos');
  if (btnLimpar) {
    btnLimpar.style.display = qtdFalhos > 0 ? 'inline-flex' : 'none';
    btnLimpar.textContent = `Limpar Falhos (${qtdFalhos})`;
  }

  if (historicoCache.length === 0) {
    tb.innerHTML = '';
    const tr = document.createElement('tr');
    const td = document.createElement('td');
    td.colSpan = 7;
    td.textContent = 'Nenhuma especificacao extraida ainda.';
    tr.appendChild(td);
    tb.appendChild(tr);
    renderizarPaginador('histPager', 1, 0, 5, () => { });
    return;
  }

  const pageSize = calcularPageSizeHistorico();
  histPageSizeAtual = pageSize;
  tb.innerHTML = '';
  const totalPags = Math.max(1, Math.ceil(historicoCache.length / pageSize));
  if (histPagina > totalPags) histPagina = totalPags;
  if (histPagina < 1) histPagina = 1;
  const inicio = (histPagina - 1) * pageSize;
  const fatia = historicoCache.slice(inicio, inicio + pageSize);

  fatia.forEach((j) => {
    const tr = document.createElement('tr');
    const addCell = (txt, noWrap) => {
      const td = document.createElement('td');
      td.textContent = txt;
      if (noWrap) td.style.whiteSpace = 'nowrap';
      tr.appendChild(td);
    };
    const tdSlug = document.createElement('td');
    const spSlug = document.createElement('span');
    spSlug.textContent = j.slug;
    tdSlug.appendChild(spSlug);
    if (currentUser && currentUser.role === 'superadmin' && j.owner_email && j.owner_email !== 'local@desktop') {
      const subOwner = document.createElement('span');
      subOwner.className = 'owner-subtag';
      subOwner.textContent = j.owner_email;
      tdSlug.appendChild(subOwner);
    }
    tr.appendChild(tdSlug);
    addCell(j.tipo_origem, true);

    const tdSt = document.createElement('td');
    const sp = document.createElement('span');
    sp.className = 'pill ' + (j.status === 'completed' ? 'pill-ok' : (j.status === 'failed' ? 'pill-crit' : 'pill-warn'));
    sp.textContent = j.status;
    tdSt.appendChild(sp);
    tr.appendChild(tdSt);

    addCell(String(j.arquivos_total || 0), true);
    addCell(String(j.rotas_total || 0), true);
    addCell(`${j.tabelas_total || 0} • ${j.simbolos_total || 0}`, true);

    const tdAct = document.createElement('td');
    const wrap = document.createElement('div');
    wrap.className = 'action-cell';

    if (j.status === 'completed') {
      const bPrev = document.createElement('button');
      bPrev.type = 'button';
      bPrev.className = 'btn-tbl';
      bPrev.textContent = 'Inspecionar';
      bPrev.addEventListener('click', () => inspecionarJobConcluido(j));

      const aDocs = document.createElement('a');
      aDocs.className = 'btn-tbl';
      aDocs.href = '/api/v1/jobs/' + encodeURIComponent(j.id) + '/docs';
      aDocs.target = '_blank';
      aDocs.rel = 'noopener';
      aDocs.textContent = 'Docs';
      aDocs.addEventListener('click', () => {
        notificar('Abrindo Mini-Site', `Documentacao de "${j.slug}" aberta em nova aba.`, 'info');
      });

      const aPdf = document.createElement('a');
      aPdf.className = 'btn-tbl';
      aPdf.href = '/api/v1/jobs/' + encodeURIComponent(j.id) + '/download/pdf';
      aPdf.textContent = 'PDF';
      aPdf.addEventListener('click', (ev) => {
        ev.preventDefault();
        executarDownloadComFeedback(aPdf, aPdf.href, `dossie_enterprise_${j.slug}.pdf`, 'Dossie PDF');
      });

      const a1 = document.createElement('a');
      a1.className = 'btn-tbl';
      a1.href = '/api/v1/jobs/' + encodeURIComponent(j.id) + '/download/constituicao';
      a1.textContent = '.md';
      a1.addEventListener('click', (ev) => {
        ev.preventDefault();
        executarDownloadComFeedback(a1, a1.href, `spec_constituicao_${j.slug}.md`, 'Constituicao .md');
      });

      const a2 = document.createElement('a');
      a2.className = 'btn-tbl-primary';
      a2.href = '/api/v1/jobs/' + encodeURIComponent(j.id) + '/download/bundle';
      a2.textContent = '.zip';
      a2.addEventListener('click', (ev) => {
        ev.preventDefault();
        executarDownloadComFeedback(a2, a2.href, `spec_suite_${j.slug}.zip`, 'Bundle .zip');
      });

      wrap.append(bPrev, aDocs, aPdf, a1, a2, criarBotaoExcluir(() => abrirConfirmacaoDeleteJob(j)));
    } else if (j.status === 'failed') {
      const errSpan = document.createElement('span');
      errSpan.style.fontSize = '0.74rem';
      errSpan.style.color = 'var(--kf-status-crit)';
      errSpan.textContent = j.etapa_atual || 'Falhou';
      wrap.append(errSpan, criarBotaoExcluir(() => abrirConfirmacaoDeleteJob(j)));
    } else {
      wrap.textContent = j.etapa_atual || 'Em andamento';
    }

    tdAct.appendChild(wrap);
    tr.appendChild(tdAct);
    tb.appendChild(tr);
  });

  renderizarPaginador('histPager', histPagina, historicoCache.length, pageSize, (novaPag) => {
    histPagina = novaPag;
    renderizarHistorico();
  });
}

async function carregarHistorico() {
  try {
    const res = await fetch('/api/v1/jobs');
    if (res.status === 401 || res.status === 403) {
      await tratarNaoAutorizado(res);
      return false;
    }
    const d = await res.json();
    historicoCache = d.items || [];
    renderizarHistorico();
    return true;
  } catch (_) {
    return false;
  }
}

async function carregarDadosIniciais() {
  await Promise.all([carregarCapacidades(), carregarHistorico()]);
  carregarManifestoMCP();
  if (currentUser && currentUser.role === 'superadmin') {
    carregarUsuariosAdmin(false);
  }
}

function alternarVisibilidadeSenha(inputId) {
  const el = document.getElementById(inputId);
  if (!el) return;
  el.type = el.type === 'password' ? 'text' : 'password';
}

function mostrarMsgAuth(texto, tipo) {
  const el = document.getElementById('authMsg');
  if (!el) return;
  el.textContent = texto;
  el.className = 'inline-msg show ' + (tipo === 'err' ? 'err' : 'ok');
}

function limparMsgAuth() {
  const el = document.getElementById('authMsg');
  if (!el) return;
  el.className = 'inline-msg';
  el.textContent = '';
}

function selecionarAbaAuth(aba) {
  limparMsgAuth();
  document.querySelectorAll('#authModeTabs [data-auth-tab]').forEach((b) => {
    b.classList.toggle('active', b.getAttribute('data-auth-tab') === aba);
  });
  const formLog = document.getElementById('formLogin');
  const formReg = document.getElementById('formRegister');
  if (formLog) formLog.style.display = aba === 'login' ? 'block' : 'none';
  if (formReg) formReg.style.display = aba === 'register' ? 'block' : 'none';
}

function aplicarEstadoUsuarioUI() {
  const badge = document.getElementById('userBadge');
  const btnLogout = document.getElementById('btnLogout');
  const cardToken = document.getElementById('cardTokenMCP');
  const cardAdmin = document.getElementById('cardAdminUsers');
  const isVpsOrLogged = !!(authStatusAtual && authStatusAtual.authenticated && currentUser);

  if (badge) {
    if (currentUser && (authStatusAtual.authenticated || authStatusAtual.auth_required)) {
      badge.textContent = currentUser.role === 'superadmin'
        ? `${currentUser.username} • Admin`
        : currentUser.username;
      badge.style.display = 'inline-flex';
    } else {
      badge.style.display = 'none';
    }
  }
  if (btnLogout) {
    btnLogout.style.display = isVpsOrLogged ? 'inline-flex' : 'none';
  }
  if (cardToken) {
    cardToken.style.display = isVpsOrLogged ? 'block' : 'none';
  }
  if (cardAdmin) {
    const isAdmin = !!(currentUser && currentUser.role === 'superadmin' && authStatusAtual && authStatusAtual.authenticated);
    cardAdmin.style.display = isAdmin ? 'block' : 'none';
  }
}

function exibirOverlayAuth(needsBootstrap) {
  const overlay = document.getElementById('authOverlay');
  const formBoot = document.getElementById('formBootstrap');
  const tabsBox = document.getElementById('authTabsBox');
  const titulo = document.getElementById('authTitulo');
  const sub = document.getElementById('authSub');
  limparMsgAuth();
  if (formBoot) formBoot.style.display = needsBootstrap ? 'block' : 'none';
  if (tabsBox) tabsBox.style.display = needsBootstrap ? 'none' : 'block';
  if (titulo) titulo.textContent = needsBootstrap ? 'Configuracao Inicial Superadmin' : 'Entrar no Studio Reversa';
  if (sub) sub.textContent = needsBootstrap ? 'Defina o administrador principal da instancia' : 'Acesse seus arquivos de engenharia reversa';
  if (overlay) overlay.classList.add('open');
}

function fecharOverlayAuth() {
  const overlay = document.getElementById('authOverlay');
  if (overlay) overlay.classList.remove('open');
}

async function inicializarAuth() {
  try {
    const resp = await fetch('/api/auth/status');
    const st = await resp.json();
    authStatusAtual = st;
    currentUser = st.user || null;
    aplicarEstadoUsuarioUI();
    if (st.auth_required && (st.needs_bootstrap || !st.authenticated)) {
      exibirOverlayAuth(!!st.needs_bootstrap);
      return false;
    }
    fecharOverlayAuth();
    return true;
  } catch (_) {
    return true;
  }
}

async function tratarNaoAutorizado(resp) {
  let msg = 'Sessao expirada ou acesso restrito.';
  try {
    const d = await resp.clone().json();
    if (d && d.erro) msg = d.erro;
  } catch (_) { }
  notificar('Autenticacao necessaria', msg, 'warn');
  await inicializarAuth();
}

async function enviarBootstrap(ev) {
  ev.preventDefault();
  limparMsgAuth();
  const username = document.getElementById('bootUsername').value.trim();
  const email = document.getElementById('bootEmail').value.trim();
  const password = document.getElementById('bootPassword').value;
  const confirmPass = document.getElementById('bootPasswordConfirm').value;
  if (password !== confirmPass) {
    mostrarMsgAuth('As senhas digitadas nao conferem.', 'err');
    return;
  }
  const btn = document.getElementById('btnBootstrapSubmit');
  btn.disabled = true;
  try {
    const resp = await fetch('/api/auth/bootstrap', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username, email, password })
    });
    const d = await resp.json();
    if (!resp.ok) {
      mostrarMsgAuth(d.erro || 'Falha ao criar superadmin.', 'err');
      return;
    }
    notificar('Superadmin configurado', 'Acesso mestre criado com seguranca.', 'ok');
    await inicializarAuth();
    await carregarDadosIniciais();
  } catch (_) {
    mostrarMsgAuth('Erro de comunicacao ao configurar superadmin.', 'err');
  } finally {
    btn.disabled = false;
  }
}

async function enviarLogin(ev) {
  ev.preventDefault();
  limparMsgAuth();
  const identifier = document.getElementById('loginIdentifier').value.trim();
  const password = document.getElementById('loginPassword').value;
  const btn = document.getElementById('btnLoginSubmit');
  btn.disabled = true;
  try {
    const resp = await fetch('/api/auth/login', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ identifier, password })
    });
    const d = await resp.json();
    if (!resp.ok) {
      mostrarMsgAuth(d.erro || 'Usuario ou senha invalidos.', 'err');
      return;
    }
    document.getElementById('loginPassword').value = '';
    notificar('Sessao iniciada', `Bem-vindo, ${d.user.username}.`, 'ok');
    await inicializarAuth();
    await carregarDadosIniciais();
  } catch (_) {
    mostrarMsgAuth('Erro de comunicacao ao autenticar.', 'err');
  } finally {
    btn.disabled = false;
  }
}

async function enviarRegister(ev) {
  ev.preventDefault();
  limparMsgAuth();
  const username = document.getElementById('regUsername').value.trim();
  const email = document.getElementById('regEmail').value.trim();
  const password = document.getElementById('regPassword').value;
  const btn = document.getElementById('btnRegisterSubmit');
  btn.disabled = true;
  try {
    const resp = await fetch('/api/auth/register', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username, email, password })
    });
    const d = await resp.json();
    if (!resp.ok) {
      mostrarMsgAuth(d.erro || 'Falha ao cadastrar usuario.', 'err');
      return;
    }
    document.getElementById('regPassword').value = '';
    notificar('Conta criada', `Usuario ${d.user.username} autenticado.`, 'ok');
    await inicializarAuth();
    await carregarDadosIniciais();
  } catch (_) {
    mostrarMsgAuth('Erro de comunicacao ao registrar conta.', 'err');
  } finally {
    btn.disabled = false;
  }
}

async function fazerLogout() {
  try {
    await fetch('/api/auth/logout', { method: 'POST' });
  } catch (_) { }
  fecharGaveta();
  historicoCache = [];
  renderizarHistorico();
  notificar('Sessao encerrada', 'Voce saiu da sua conta.', 'info');
  await inicializarAuth();
}

async function gerarTokenMCP() {
  const btn = document.getElementById('btnGerarTokenMCP');
  if (btn) btn.disabled = true;
  try {
    const resp = await fetch('/api/auth/api-token', { method: 'POST' });
    const d = await resp.json();
    if (!resp.ok) {
      notificar('Falha ao gerar token', d.erro || 'Nao foi possivel gerar o token MCP.', 'err');
      return;
    }
    tokenMCPGerado = d.token || '';
    const pre = document.getElementById('preTokenMCP');
    const btnCopy = document.getElementById('btnCopiarTokenMCP');
    if (pre) {
      pre.textContent = `Authorization: Bearer ${tokenMCPGerado}`;
      pre.style.display = 'block';
    }
    if (btnCopy) btnCopy.style.display = 'inline-flex';
    notificar('Token MCP gerado', 'Copie agora: ele nao sera exibido novamente.', 'ok');
  } catch (_) {
    notificar('Erro ao gerar token', 'Falha de comunicacao.', 'err');
  } finally {
    if (btn) btn.disabled = false;
  }
}

async function copiarTokenMCP() {
  if (!tokenMCPGerado) return;
  try {
    await navigator.clipboard.writeText(tokenMCPGerado);
    notificar('Token copiado', 'Token Bearer copiado para a area de transferencia.', 'ok');
  } catch (_) {
    notificar('Falha ao copiar', 'Selecione manualmente o token exibido.', 'warn');
  }
}

async function carregarUsuariosAdmin(comToast) {
  const container = document.getElementById('adminUsersList');
  if (!container) return;
  try {
    const resp = await fetch('/api/admin/users');
    if (!resp.ok) {
      if (resp.status === 401 || resp.status === 403) await tratarNaoAutorizado(resp);
      return;
    }
    const d = await resp.json();
    const lista = d.items || [];
    renderizarListaUsuariosAdmin(lista);
    if (comToast) {
      notificar('Usuarios atualizados', `${lista.length} conta(s) carregada(s).`, 'ok');
    }
  } catch (_) { }
}

function renderizarListaUsuariosAdmin(lista) {
  const container = document.getElementById('adminUsersList');
  if (!container) return;
  container.innerHTML = '';
  if (lista.length === 0) {
    const p = document.createElement('p');
    p.className = 'card-desc';
    p.textContent = 'Nenhum usuario cadastrado.';
    container.appendChild(p);
    return;
  }
  lista.forEach((u) => {
    const row = document.createElement('div');
    row.className = 'admin-user-row';

    const head = document.createElement('div');
    head.className = 'admin-user-head';
    const nome = document.createElement('strong');
    nome.style.fontSize = '0.84rem';
    nome.textContent = u.username;

    const badges = document.createElement('div');
    badges.style.display = 'flex';
    badges.style.gap = '6px';
    const pillRole = document.createElement('span');
    pillRole.className = 'pill ' + (u.role === 'superadmin' ? 'pill-ok' : 'pill-warn');
    pillRole.textContent = u.role === 'superadmin' ? 'Superadmin' : 'Usuario';
    const pillStatus = document.createElement('span');
    pillStatus.className = 'pill ' + (u.blocked ? 'pill-crit' : 'pill-ok');
    pillStatus.textContent = u.blocked ? 'Bloqueado' : 'Ativo';
    badges.append(pillRole, pillStatus);
    head.append(nome, badges);

    const meta = document.createElement('div');
    meta.className = 'admin-user-meta';
    meta.textContent = u.email;

    const actions = document.createElement('div');
    actions.className = 'admin-user-actions';

    const isSelf = currentUser && currentUser.id === u.id;
    if (!isSelf) {
      const btnBlock = document.createElement('button');
      btnBlock.type = 'button';
      btnBlock.className = u.blocked ? 'btn-tbl-primary' : 'btn-tbl-danger';
      btnBlock.textContent = u.blocked ? 'Desbloquear' : 'Bloquear';
      btnBlock.addEventListener('click', () => alternarBloqueioUsuario(u));
      actions.appendChild(btnBlock);
    }

    const btnReset = document.createElement('button');
    btnReset.type = 'button';
    btnReset.className = 'btn-tbl';
    btnReset.textContent = 'Redefinir Senha';
    btnReset.addEventListener('click', () => abrirModalResetPass(u));
    actions.appendChild(btnReset);

    row.append(head, meta, actions);
    container.appendChild(row);
  });
}

async function enviarAdminCreateUser(ev) {
  ev.preventDefault();
  const username = document.getElementById('admNewUser').value.trim();
  const email = document.getElementById('admNewEmail').value.trim();
  const password = document.getElementById('admNewPass').value;
  const role = document.getElementById('admNewRole').value;
  try {
    const resp = await fetch('/api/admin/users', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username, email, password, role })
    });
    const d = await resp.json();
    if (!resp.ok) {
      notificar('Erro ao criar usuario', d.erro || 'Falha na criacao.', 'err');
      return;
    }
    ev.target.reset();
    notificar('Usuario criado', `Conta ${d.user.username} pronta para acesso.`, 'ok');
    await carregarUsuariosAdmin(false);
  } catch (_) {
    notificar('Erro ao criar usuario', 'Falha de comunicacao.', 'err');
  }
}

async function alternarBloqueioUsuario(u) {
  try {
    const resp = await fetch('/api/admin/users/' + encodeURIComponent(u.id) + '/block', {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ blocked: !u.blocked })
    });
    const d = await resp.json();
    if (!resp.ok) {
      notificar('Operacao negada', d.erro || 'Nao foi possivel atualizar status.', 'err');
      return;
    }
    notificar(
      d.user.blocked ? 'Usuario bloqueado' : 'Usuario desbloqueado',
      `${d.user.username} esta agora ${d.user.blocked ? 'bloqueado' : 'ativo'}.`,
      'ok'
    );
    await carregarUsuariosAdmin(false);
  } catch (_) {
    notificar('Erro ao atualizar usuario', 'Falha de comunicacao.', 'err');
  }
}

function abrirModalResetPass(u) {
  resetTargetUser = u;
  document.getElementById('modalResetTexto').textContent = `Defina uma nova senha para "${u.username}" (${u.email}).`;
  document.getElementById('resetNewPass').value = '';
  document.getElementById('modalResetPass').classList.add('open');
}

function fecharModalResetPass() {
  resetTargetUser = null;
  document.getElementById('modalResetPass').classList.remove('open');
}

async function enviarResetPassword(ev) {
  ev.preventDefault();
  if (!resetTargetUser) return;
  const password = document.getElementById('resetNewPass').value;
  try {
    const resp = await fetch('/api/admin/users/' + encodeURIComponent(resetTargetUser.id) + '/reset-password', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ password })
    });
    const d = await resp.json();
    if (!resp.ok) {
      notificar('Erro ao redefinir senha', d.erro || 'Falha na operacao.', 'err');
      return;
    }
    const alvoNome = resetTargetUser.username;
    fecharModalResetPass();
    notificar('Senha redefinida', `Nova senha aplicada para ${alvoNome}.`, 'ok');
  } catch (_) {
    notificar('Erro ao redefinir senha', 'Falha de comunicacao.', 'err');
  }
}

async function atualizarHistoricoComFeedback() {
  const btn = document.getElementById('btnAtualizarHistorico');
  const orig = btn ? btn.textContent : '';
  if (btn) {
    btn.disabled = true;
    btn.textContent = 'Atualizando...';
  }
  const ok = await carregarHistorico();
  if (btn) {
    btn.disabled = false;
    btn.textContent = orig;
  }
  if (ok) {
    notificar('Historico atualizado', `${historicoCache.length} registro(s) carregado(s).`, 'ok');
  } else {
    notificar('Erro ao atualizar', 'Falha ao consultar lista de especificacoes.', 'err');
  }
}
