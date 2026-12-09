# 02 • Design System Pixel & WCAG (nps-conexao)

- **Telas HTML:** 4 (`web/templates/admin.html`, `web/templates/dashboard.html`, `web/templates/login.html`, `web/templates/survey.html`)
- **Overflow Guard Mobile:** true | **No-Wrap Badges:** true

## Tokens CSS Extraidos

| Token | Valor |
| :--- | :--- |
| `--bar-h` | `{{.Tema.BarraAlturaPx` |
| `--blob-blur` | `{{.Tema.BlobsBlurPx` |
| `--blob-opacity` | `calc({{.Tema.BlobsOpacidade` |
| `--brand` | `{{.Tema.CorPrimaria` |
| `--brand-deep` | `{{.Tema.CorPrimariaEscura` |
| `--brand-light` | `#508bbf` |
| `--brand-night` | `{{.Tema.CorPrimariaEscura` |
| `--brand-wash` | `color-mix(in srgb, var(--brand) 9%, #ffffff)` |
| `--card-bg` | `{{.Tema.CorCard` |
| `--control-gray` | `rgba(15, 23, 42, 0.08)` |
| `--danger` | `#7f1d1d` |
| `--danger-bg` | `#fef2f2` |
| `--danger-border` | `#fecaca` |
| `--ease-out` | `cubic-bezier(0.22, 1, 0.36, 1)` |
| `--font` | `"{{.Tema.FonteFamilia` |
| `--gold` | `{{.Tema.CorDestaque` |
| `--gold-deep` | `#6b5314` |
| `--hairline` | `rgba(15, 23, 42, 0.11)` |
| `--ink` | `{{.Tema.CorTexto` |
| `--logo-h` | `{{.Tema.LogoAlturaPx` |
| `--ok` | `#0b534c` |
| `--ok-bg` | `#f0fdfa` |
| `--ok-border` | `#99f6e4` |
| `--paper-frost` | `color-mix(in srgb, var(--card-bg) 96%, var(--brand))` |
| `--r-btn` | `{{.Tema.RaioBotaoPx` |
| `--r-card` | `{{.Tema.RaioCardPx` |
| `--r-pill` | `980px` |
| `--slate` | `{{.Tema.CorTextoSecundario` |
| `--star-color` | `{{.Tema.CorEstrela` |
| `--steel` | `{{.Tema.CorTextoSecundario` |
| `--studio-mist` | `{{.Tema.CorFundo` |
| `--title-tracking` | `{{.Tema.TrackingTitulos` |
| `--title-weight` | `{{.Tema.PesoTitulos` |
| `--trans-dur` | `0.01s` |
| `--warn` | `#71320b` |
| `--warn-bg` | `#fffbeb` |
| `--warn-border` | `#fde68a` |

## Auditoria WCAG AAA (< 7.0:1)

- Nenhuma violacao < 7.0:1 detectada contra canvas claro.
