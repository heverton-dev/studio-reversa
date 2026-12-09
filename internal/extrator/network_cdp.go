package extrator

import (
	"context"
	"encoding/json"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const runtimeTraceFilename = "runtime_network_trace.json"

const cdpRunnerScript = `
const { spawn } = require('child_process');
const http = require('http');

const [chromeBin, targetUrl] = process.argv.slice(1);
if (!chromeBin || !targetUrl) { process.exit(1); }

function getJson(u) {
  return new Promise((resolve, reject) => {
    http.get(u, (res) => {
      let d = '';
      res.on('data', (c) => d += c);
      res.on('end', () => { try { resolve(JSON.parse(d)); } catch (e) { reject(e); } });
    }).on('error', reject);
  });
}

(async () => {
  const args = [
    '--headless=new', '--no-sandbox', '--disable-gpu', '--disable-dev-shm-usage',
    '--remote-debugging-port=0', 'about:blank'
  ];
  const proc = spawn(chromeBin, args, { stdio: ['ignore', 'ignore', 'pipe'] });
  let stderrBuf = '';
  let port = null;
  const finishChrome = () => { try { proc.kill('SIGKILL'); } catch (_) {} };

  const portPromise = new Promise((resolve, reject) => {
    const t = setTimeout(() => reject(new Error('cdp timeout')), 9000);
    proc.stderr.on('data', (chunk) => {
      stderrBuf += chunk.toString();
      const m = stderrBuf.match(/DevTools listening on ws:\/\/127\.0\.0\.1:(\d+)\//);
      if (m) {
        clearTimeout(t);
        port = m[1];
        resolve(port);
      }
    });
  });

  try {
    await portPromise;
    await new Promise(r => setTimeout(r, 300));
    const list = await getJson('http://127.0.0.1:' + port + '/json/list');
    const page = list.find(t => t.type === 'page' && t.webSocketDebuggerUrl);
    if (!page) throw new Error('sem target page');

    const ws = new WebSocket(page.webSocketDebuggerUrl);
    let nextId = 1;
    const pending = new Map();
    const reqs = new Map();
    const wsUrls = new Set();
    const consoleErrors = [];
    let loadFired = false;

    const send = (method, params = {}) => new Promise((res, rej) => {
      const id = nextId++;
      pending.set(id, { res, rej });
      ws.send(JSON.stringify({ id, method, params }));
    });

    await new Promise((res, rej) => {
      ws.addEventListener('open', res, { once: true });
      ws.addEventListener('error', rej, { once: true });
    });

    ws.addEventListener('message', (ev) => {
      let msg;
      try { msg = JSON.parse(ev.data); } catch (_) { return; }
      if (msg.id && pending.has(msg.id)) {
        const p = pending.get(msg.id);
        pending.delete(msg.id);
        if (msg.error) p.rej(new Error(msg.error.message)); else p.res(msg.result);
        return;
      }
      if (msg.method === 'Network.requestWillBeSent') {
        const p = msg.params;
        const r = p.request || {};
        const hdrs = r.headers || {};
        const sens = [];
        for (const k of Object.keys(hdrs)) {
          const lk = k.toLowerCase();
          if (lk === 'authorization' || lk === 'cookie' || lk === 'x-api-key' || lk === 'apikey') {
            sens.push(k + '=[REDACTED]');
          }
        }
        reqs.set(p.requestId, {
          metodo: r.method || 'GET',
          url: String(r.url || '').slice(0, 500),
          tipo: p.type || 'Other',
          auth_header: sens.join(', ')
        });
      } else if (msg.method === 'Network.responseReceived') {
        const p = msg.params;
        const item = reqs.get(p.requestId);
        if (item && p.response) {
          item.status = p.response.status || 0;
          item.mime_type = p.response.mimeType || '';
        }
      } else if (msg.method === 'Network.webSocketCreated') {
        if (msg.params && msg.params.url) wsUrls.add(String(msg.params.url).slice(0, 300));
      } else if (msg.method === 'Runtime.consoleAPICalled') {
        if (msg.params && msg.params.type === 'error' && Array.isArray(msg.params.args)) {
          const txt = msg.params.args.map(a => a.value || a.description || '').join(' ').trim();
          if (txt && consoleErrors.length < 30) consoleErrors.push(txt.slice(0, 260));
        }
      } else if (msg.method === 'Page.loadEventFired') {
        loadFired = true;
      }
    });

    await send('Network.enable');
    await send('Page.enable');
    await send('Runtime.enable');
    await send('Page.navigate', { url: targetUrl });

    const deadline = Date.now() + 8500;
    while (Date.now() < deadline) {
      if (loadFired) {
        await new Promise(r => setTimeout(r, 2500));
        break;
      }
      await new Promise(r => setTimeout(r, 250));
    }

    let storageKeys = [];
    try {
      const ev = await send('Runtime.evaluate', {
        expression: 'JSON.stringify([...Object.keys(localStorage).map(k=>"local:"+k), ...Object.keys(sessionStorage).map(k=>"session:"+k)].slice(0,60))',
        returnByValue: true
      });
      if (ev && ev.result && ev.result.value) storageKeys = JSON.parse(ev.result.value);
    } catch (_) {}

    const listReqs = Array.from(reqs.values()).filter(x => x.url && !x.url.startsWith('data:'));
    const endpointsSet = new Set();
    for (const r of listReqs) {
      const t = (r.tipo || '').toLowerCase();
      if (t === 'xhr' || t === 'fetch' || r.url.includes('/api/') || r.url.includes('/rest/v1/') || r.url.includes('/graphql')) {
        endpointsSet.add(r.metodo + ' ' + r.url);
      }
    }

    process.stdout.write(JSON.stringify({
      url_alvo: targetUrl,
      requisicoes: listReqs.slice(0, 120),
      endpoints_api: Array.from(endpointsSet).slice(0, 80),
      websockets: Array.from(wsUrls).slice(0, 30),
      storage_keys: storageKeys,
      console_erros: consoleErrors
    }));
    ws.close();
  } catch (e) {
    process.stderr.write(String(e));
    process.exitCode = 1;
  } finally {
    finishChrome();
  }
})();
`

func resolveBinarioChromium() string {
	if bin := strings.TrimSpace(os.Getenv("CHROME_BIN")); bin != "" {
		if _, err := os.Stat(bin); err == nil {
			return bin
		}
	}
	for _, cand := range []string{"chromium-browser", "chromium", "google-chrome", "chrome", "chrome.exe"} {
		if p, err := exec.LookPath(cand); err == nil {
			return p
		}
	}
	return ""
}

// capturarRedeDinamicaCDP executa Chromium via CDP para capturar XHR, Fetch, WebSockets e Storage em runtime.
func capturarRedeDinamicaCDP(ctx context.Context, rawURL, workDir string) (*SpecRedeDinamica, error) {
	nodeBin, err := exec.LookPath("node")
	if err != nil {
		return nil, err
	}
	chromeBin := resolveBinarioChromium()
	if chromeBin == "" {
		return nil, os.ErrNotExist
	}

	cctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()

	cmd := exec.CommandContext(cctx, nodeBin, "-e", cdpRunnerScript, chromeBin, rawURL)
	out, err := cmd.Output()
	if err != nil || len(out) < 2 {
		return nil, err
	}

	var trace SpecRedeDinamica
	if err := json.Unmarshal(out, &trace); err != nil {
		return nil, err
	}
	if err := writeJSONPretty(filepath.Join(workDir, runtimeTraceFilename), trace); err != nil {
		return nil, err
	}
	return &trace, nil
}

// carregarTraceRede le o trace dinamico gerado na ingestao Web/CDP, quando existir.
func carregarTraceRede(workDir string) *SpecRedeDinamica {
	raw, err := os.ReadFile(filepath.Join(workDir, runtimeTraceFilename))
	if err != nil || len(raw) == 0 {
		return nil
	}
	var trace SpecRedeDinamica
	if json.Unmarshal(raw, &trace) != nil {
		return nil
	}
	return &trace
}

func normalizarCaminhoEndpointCDP(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	if u.Path == "" {
		return "/"
	}
	return u.Path
}
