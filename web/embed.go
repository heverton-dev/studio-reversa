package webassets

import "embed"

//go:embed tokens/tokens.css index.html app.css app.js favicon.svg icon.svg manifest.webmanifest
var FS embed.FS
