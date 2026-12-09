package extrator

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	reExpressRoute   = regexp.MustCompile(`(?i)\b(?:app|router|server|fastify)\.(get|post|put|delete|patch)\(\s*['"\x60]([^'"\x60]+)['"\x60]`)
	reNestDecorator  = regexp.MustCompile(`@(Get|Post|Put|Delete|Patch)\(\s*['"]?([^'")\s]*)['"]?\s*\)`)
	reReactRouteJSX  = regexp.MustCompile(`<Route\b[^>]*\bpath\s*=\s*["']([^"']+)["']`)
	reRouteObjPath   = regexp.MustCompile(`\bpath\s*:\s*['"](/[^'"\s]*)['"]`)
	reClientFetch    = regexp.MustCompile(`\b(?:fetch|axios\.(?:get|post|put|delete|patch))\(\s*['"\x60](/[^'"\x60]+|https?://[^'"\x60]+)['"\x60]`)
	reSupaFrom       = regexp.MustCompile(`supabase\.from\(\s*['"]([^'"]+)['"]\s*\)`)
	reSupaRPC        = regexp.MustCompile(`supabase\.rpc\(\s*['"]([^'"]+)['"]`)
	reSupaFuncInvoke = regexp.MustCompile(`supabase\.functions\.invoke\(\s*['"]([^'"]+)['"]`)
	rePyRoute        = regexp.MustCompile(`@(?:app|router|bp)\.(?:get|post|put|delete|patch|route)\(\s*['"]([^'"]+)['"]`)
	reProtoRPC       = regexp.MustCompile(`(?m)^\s*rpc\s+([A-Za-z0-9_]+)\s*\(([^)]+)\)\s*returns\s*\(([^)]+)\)`)
	reGraphQLOp      = regexp.MustCompile(`(?m)^\s*([a-zA-Z0-9_]+)\s*\([^)]*\)\s*:\s*([A-Za-z0-9_\[\]!]+)`)

	reTSExportSymbol = regexp.MustCompile(`(?m)^export\s+(?:default\s+)?(?:async\s+)?(function|const|class|interface|type|enum)\s+([A-Za-z0-9_]+)`)
	rePyDefClass     = regexp.MustCompile(`(?m)^(?:async\s+)?(def|class)\s+([A-Za-z0-9_]+)`)
	reJavaClass      = regexp.MustCompile(`(?m)^\s*(?:public|private|protected)?\s*(?:class|interface|enum|object)\s+([A-Za-z0-9_]+)`)
)

func lineOfOffset(txt string, offset int) int {
	if offset <= 0 {
		return 1
	}
	if offset > len(txt) {
		offset = len(txt)
	}
	return 1 + strings.Count(txt[:offset], "\n")
}

func detectarFrameworks(rel, txt string, set map[string]struct{}) {
	lower := strings.ToLower(rel)
	if strings.Contains(txt, "from 'react'") || strings.Contains(txt, `from "react"`) || strings.HasSuffix(lower, ".tsx") || strings.HasSuffix(lower, ".jsx") {
		set["React"] = struct{}{}
	}
	if strings.Contains(txt, "next/") || strings.Contains(lower, "next.config") {
		set["Next.js"] = struct{}{}
	}
	if strings.Contains(lower, "vite.config") {
		set["Vite"] = struct{}{}
	}
	if strings.Contains(lower, "tailwind.config") || strings.Contains(txt, "@tailwind") || strings.Contains(txt, "tailwindcss") {
		set["Tailwind CSS"] = struct{}{}
	}
	if strings.Contains(txt, "@supabase/supabase-js") || strings.Contains(txt, "supabase.from(") || strings.Contains(txt, "ENABLE ROW LEVEL SECURITY") {
		set["Supabase"] = struct{}{}
	}
	if strings.Contains(txt, "express(") || strings.Contains(txt, "from 'express'") {
		set["Express"] = struct{}{}
	}
	if strings.Contains(txt, "FastAPI(") || strings.Contains(txt, "from fastapi") {
		set["FastAPI"] = struct{}{}
	}
	if strings.Contains(txt, "electron") && (strings.Contains(lower, "package.json") || strings.Contains(lower, "main.")) {
		set["Electron"] = struct{}{}
	}
	if strings.Contains(lower, "tauri.conf.json") {
		set["Tauri"] = struct{}{}
	}
}

func analisarCodigoMultiStack(rel, ext, txt string, addEv func(tipo, dom, nome, det, ref, conf string) string, ir *SpecIR, modSet map[string]struct{}) {
	dom := inferirDominio(rel)
	norm := filepath.ToSlash(rel)

	// Next.js App Router / Pages Router convencoes de arquivo
	if strings.Contains(norm, "/app/") && (strings.HasSuffix(norm, "/page.tsx") || strings.HasSuffix(norm, "/page.jsx") || strings.HasSuffix(norm, "/page.ts")) {
		rota := "/" + strings.TrimSuffix(strings.SplitN(norm, "/app/", 2)[1], filepath.Base(norm))
		rota = strings.TrimSuffix(rota, "/")
		if rota == "" {
			rota = "/"
		}
		ir.RotasAPI = append(ir.RotasAPI, SpecRota{Tipo: "page", Metodo: "PAGE", Caminho: rota, Handler: filepath.Base(norm), OrigemRef: rel + ":1"})
		addEv("pagina", "ui", "Pagina Next "+rota, norm, rel+":1", "alta")
	}
	if strings.Contains(norm, "/app/api/") && (strings.HasSuffix(norm, "/route.ts") || strings.HasSuffix(norm, "/route.js")) {
		rota := "/api/" + strings.TrimSuffix(strings.SplitN(norm, "/app/api/", 2)[1], "/"+filepath.Base(norm))
		ir.RotasAPI = append(ir.RotasAPI, SpecRota{Tipo: "http", Metodo: "HTTP", Caminho: rota, Handler: "route.ts", OrigemRef: rel + ":1"})
		addEv("rota", "api", "API Next "+rota, norm, rel+":1", "alta")
	}
	if strings.Contains(norm, "supabase/functions/") && strings.HasSuffix(norm, "/index.ts") {
		fn := strings.TrimSuffix(strings.SplitN(norm, "supabase/functions/", 2)[1], "/index.ts")
		ir.RotasAPI = append(ir.RotasAPI, SpecRota{Tipo: "edge_function", Metodo: "EDGE", Caminho: "/functions/v1/" + fn, Handler: fn, OrigemRef: rel + ":1"})
		addEv("rpc", "edge_functions", "Edge Function "+fn, norm, rel+":1", "alta")
	}

	if ext == ".js" || ext == ".jsx" || ext == ".ts" || ext == ".tsx" || ext == ".mjs" || ext == ".vue" || ext == ".html" {
		modSet[dom] = struct{}{}

		for _, loc := range reExpressRoute.FindAllStringSubmatchIndex(txt, -1) {
			ln := lineOfOffset(txt, loc[0])
			met := strings.ToUpper(txt[loc[2]:loc[3]])
			path := txt[loc[4]:loc[5]]
			ref := fmt.Sprintf("%s:%d", rel, ln)
			ir.RotasAPI = append(ir.RotasAPI, SpecRota{Tipo: "http", Metodo: met, Caminho: path, Handler: "js-handler", OrigemRef: ref})
			addEv("rota", dom, met+" "+path, "Rota Node/JS", ref, "alta")
		}
		for _, loc := range reNestDecorator.FindAllStringSubmatchIndex(txt, -1) {
			ln := lineOfOffset(txt, loc[0])
			met := strings.ToUpper(txt[loc[2]:loc[3]])
			path := txt[loc[4]:loc[5]]
			if path == "" {
				path = "/"
			}
			ref := fmt.Sprintf("%s:%d", rel, ln)
			ir.RotasAPI = append(ir.RotasAPI, SpecRota{Tipo: "http", Metodo: met, Caminho: path, Handler: "NestJS", OrigemRef: ref})
			addEv("rota", dom, met+" "+path, "Decorator NestJS", ref, "alta")
		}
		for _, loc := range reReactRouteJSX.FindAllStringSubmatchIndex(txt, -1) {
			ln := lineOfOffset(txt, loc[0])
			path := txt[loc[2]:loc[3]]
			ref := fmt.Sprintf("%s:%d", rel, ln)
			ir.RotasAPI = append(ir.RotasAPI, SpecRota{Tipo: "page", Metodo: "PAGE", Caminho: path, Handler: "ReactRoute", OrigemRef: ref})
			addEv("pagina", "ui", "Rota SPA "+path, "JSX <Route>", ref, "alta")
		}
		for _, loc := range reRouteObjPath.FindAllStringSubmatchIndex(txt, -1) {
			ln := lineOfOffset(txt, loc[0])
			path := txt[loc[2]:loc[3]]
			ref := fmt.Sprintf("%s:%d", rel, ln)
			ir.RotasAPI = append(ir.RotasAPI, SpecRota{Tipo: "page", Metodo: "PAGE", Caminho: path, Handler: "RouterConfig", OrigemRef: ref})
			addEv("pagina", "ui", "Rota Router "+path, "Config route object", ref, "media")
		}
		for _, loc := range reClientFetch.FindAllStringSubmatchIndex(txt, -1) {
			ln := lineOfOffset(txt, loc[0])
			target := txt[loc[2]:loc[3]]
			ref := fmt.Sprintf("%s:%d", rel, ln)
			ir.RotasAPI = append(ir.RotasAPI, SpecRota{Tipo: "http", Metodo: "CALL", Caminho: target, Handler: "client-call", OrigemRef: ref})
			addEv("rota", dom, "CALL "+target, "Chamada fetch/axios", ref, "media")
		}
		for _, loc := range reSupaFrom.FindAllStringSubmatchIndex(txt, -1) {
			ln := lineOfOffset(txt, loc[0])
			tbl := txt[loc[2]:loc[3]]
			ref := fmt.Sprintf("%s:%d", rel, ln)
			ir.RotasAPI = append(ir.RotasAPI, SpecRota{Tipo: "baas", Metodo: "TABLE", Caminho: "supabase.from(" + tbl + ")", Handler: dom, OrigemRef: ref})
			addEv("entidade", "supabase", "Supabase table "+tbl, "Acesso direto BaaS", ref, "alta")
		}
		for _, loc := range reSupaRPC.FindAllStringSubmatchIndex(txt, -1) {
			ln := lineOfOffset(txt, loc[0])
			fn := txt[loc[2]:loc[3]]
			ref := fmt.Sprintf("%s:%d", rel, ln)
			ir.RotasAPI = append(ir.RotasAPI, SpecRota{Tipo: "rpc", Metodo: "RPC", Caminho: "rpc/" + fn, Handler: "PostgreSQL RPC", OrigemRef: ref})
			addEv("rpc", "supabase", "Supabase RPC "+fn, "Chamada stored procedure", ref, "alta")
		}
		for _, loc := range reSupaFuncInvoke.FindAllStringSubmatchIndex(txt, -1) {
			ln := lineOfOffset(txt, loc[0])
			fn := txt[loc[2]:loc[3]]
			ref := fmt.Sprintf("%s:%d", rel, ln)
			ir.RotasAPI = append(ir.RotasAPI, SpecRota{Tipo: "edge_function", Metodo: "INVOKE", Caminho: "functions/" + fn, Handler: "EdgeFunction", OrigemRef: ref})
			addEv("rpc", "edge_functions", "Invoke Edge "+fn, "Chamada Edge Function", ref, "alta")
		}

		// Catalogo de simbolos exportados TS/JS/React
		if ext != ".html" {
			for _, loc := range reTSExportSymbol.FindAllStringSubmatchIndex(txt, -1) {
				ln := lineOfOffset(txt, loc[0])
				kind := txt[loc[2]:loc[3]]
				name := txt[loc[4]:loc[5]]
				symType := kind
				if kind == "const" || kind == "function" {
					if strings.HasPrefix(name, "use") && len(name) > 3 {
						symType = "hook"
					} else if len(name) > 0 && name[0] >= 'A' && name[0] <= 'Z' {
						symType = "component"
					}
				}
				ir.Simbolos = append(ir.Simbolos, SpecSimbolo{
					Tipo:      symType,
					Nome:      name,
					Dominio:   dom,
					OrigemRef: fmt.Sprintf("%s:%d", rel, ln),
				})
			}
		}
	}

	if ext == ".py" {
		modSet[dom] = struct{}{}
		for _, loc := range rePyRoute.FindAllStringSubmatchIndex(txt, -1) {
			ln := lineOfOffset(txt, loc[0])
			path := txt[loc[2]:loc[3]]
			ref := fmt.Sprintf("%s:%d", rel, ln)
			ir.RotasAPI = append(ir.RotasAPI, SpecRota{Tipo: "http", Metodo: "PY-HTTP", Caminho: path, Handler: dom, OrigemRef: ref})
			addEv("rota", dom, "PY-HTTP "+path, "Rota FastAPI/Flask", ref, "alta")
		}
		for _, loc := range rePyDefClass.FindAllStringSubmatchIndex(txt, -1) {
			ln := lineOfOffset(txt, loc[0])
			kind := txt[loc[2]:loc[3]]
			name := txt[loc[4]:loc[5]]
			if kind == "def" {
				kind = "function"
			}
			ir.Simbolos = append(ir.Simbolos, SpecSimbolo{
				Tipo:      kind,
				Nome:      name,
				Dominio:   dom,
				OrigemRef: fmt.Sprintf("%s:%d", rel, ln),
			})
		}
	}

	if ext == ".java" || ext == ".kt" {
		modSet[dom] = struct{}{}
		for _, loc := range reJavaClass.FindAllStringSubmatchIndex(txt, -1) {
			ln := lineOfOffset(txt, loc[0])
			name := txt[loc[2]:loc[3]]
			ir.Simbolos = append(ir.Simbolos, SpecSimbolo{
				Tipo:      "class",
				Nome:      name,
				Dominio:   dom,
				OrigemRef: fmt.Sprintf("%s:%d", rel, ln),
			})
		}
	}

	if ext == ".proto" {
		for _, loc := range reProtoRPC.FindAllStringSubmatchIndex(txt, -1) {
			ln := lineOfOffset(txt, loc[0])
			rpcName := txt[loc[2]:loc[3]]
			ref := fmt.Sprintf("%s:%d", rel, ln)
			ir.RotasAPI = append(ir.RotasAPI, SpecRota{Tipo: "grpc", Metodo: "GRPC", Caminho: rpcName, Handler: rel, OrigemRef: ref})
			addEv("rpc", "grpc", "gRPC "+rpcName, "Contrato protobuf", ref, "alta")
		}
	}

	if ext == ".graphql" || ext == ".gql" {
		for _, loc := range reGraphQLOp.FindAllStringSubmatchIndex(txt, -1) {
			ln := lineOfOffset(txt, loc[0])
			op := txt[loc[2]:loc[3]]
			ref := fmt.Sprintf("%s:%d", rel, ln)
			ir.RotasAPI = append(ir.RotasAPI, SpecRota{Tipo: "graphql", Metodo: "GQL", Caminho: op, Handler: rel, OrigemRef: ref})
			addEv("rpc", "graphql", "GraphQL "+op, "Schema GraphQL", ref, "alta")
		}
	}
}
