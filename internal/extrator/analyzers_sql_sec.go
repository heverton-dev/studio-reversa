package extrator

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var (
	reFKRef         = regexp.MustCompile(`(?i)\b([a-zA-Z0-9_]+)\s+[^,\n]*\bREFERENCES\s+(?:[a-zA-Z0-9_]+\.)?([a-zA-Z0-9_]+)\s*\(\s*([a-zA-Z0-9_]+)\s*\)`)
	reRLSPolicy     = regexp.MustCompile(`(?is)CREATE\s+POLICY\s+"?([^"\n]+?)"?\s+ON\s+(?:[a-zA-Z0-9_]+\.)?([a-zA-Z0-9_]+)\s+(?:AS\s+\w+\s+)?FOR\s+([A-Z]+)`)
	reSQLFunction   = regexp.MustCompile(`(?im)CREATE\s+(?:OR\s+REPLACE\s+)?FUNCTION\s+(?:[a-zA-Z0-9_]+\.)?([a-zA-Z0-9_]+)\s*\(`)
	reSQLTrigger    = regexp.MustCompile(`(?im)CREATE\s+(?:CONSTRAINT\s+)?TRIGGER\s+([a-zA-Z0-9_]+)`)
	reMultiEnvVar   = regexp.MustCompile(`(?:os\.Getenv\(\s*"([A-Z0-9_]+)"|process\.env\.([A-Z0-9_]+)|import\.meta\.env\.([A-Z0-9_]+))`)
	reReqLine       = regexp.MustCompile(`(?m)^([a-zA-Z0-9_.-]+)\s*(?:==|>=|<=|~=|!=)?\s*([^\s;#]*)`)
	reGoModReq      = regexp.MustCompile(`(?m)^\s*([a-zA-Z0-9./_-]+)\s+(v[0-9][^\s]*)`)
)

func analisarSQLeBancos(rel, ext, fullPath, txt string, addEv func(tipo, dom, nome, det, ref, conf string) string, ir *SpecIR, bancoSet map[string]struct{}) {
	dom := inferirDominio(rel)

	// Se for banco SQLite fisico (.db/.sqlite), extrai DDL com sqlite3 -readonly
	if ext == ".db" || ext == ".sqlite" || ext == ".sqlite3" {
		if sqlBin, err := exec.LookPath("sqlite3"); err == nil {
			cctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			out, err := exec.CommandContext(cctx, sqlBin, "-readonly", fullPath, ".schema").Output()
			cancel()
			if err == nil && len(out) > 0 {
				bancoSet["SQLite Binary DB"] = struct{}{}
				txt = string(out)
				ext = ".sql"
			}
		}
	}

	if ext != ".sql" && ext != ".go" && ext != ".ts" {
		return
	}

	for _, loc := range reCreateTable.FindAllStringSubmatchIndex(txt, -1) {
		ln := lineOfOffset(txt, loc[0])
		tbl := strings.Trim(txt[loc[2]:loc[3]], "\"`")
		body := txt[loc[4]:loc[5]]
		cols := extrairColunasSQL(body)
		ref := fmt.Sprintf("%s:%d", rel, ln)
		ir.Dados.Tabelas = append(ir.Dados.Tabelas, SpecTabela{
			Nome:      tbl,
			Colunas:   cols,
			OrigemRef: ref,
		})
		addEv("entidade", dom, "Tabela "+tbl, strings.Join(cols, ", "), ref, "alta")

		for _, fk := range reFKRef.FindAllStringSubmatch(body, -1) {
			ir.Dados.RelacoesFK = append(ir.Dados.RelacoesFK, SpecRelacaoFK{
				TabelaOrigem:  tbl,
				ColunaOrigem:  fk[1],
				TabelaDestino: fk[2],
				ColunaDestino: fk[3],
			})
		}
	}

	for _, m := range reCreateIndex.FindAllStringSubmatch(txt, -1) {
		ir.Dados.Indices = append(ir.Dados.Indices, m[1])
	}

	for _, loc := range reRLSPolicy.FindAllStringSubmatchIndex(txt, -1) {
		ln := lineOfOffset(txt, loc[0])
		pol := strings.TrimSpace(txt[loc[2]:loc[3]])
		tbl := txt[loc[4]:loc[5]]
		acao := strings.ToUpper(txt[loc[6]:loc[7]])
		ref := fmt.Sprintf("%s:%d", rel, ln)
		ir.Dados.PoliciesRLS = append(ir.Dados.PoliciesRLS, SpecPolicyRLS{
			Nome:      pol,
			Tabela:    tbl,
			Acao:      acao,
			OrigemRef: ref,
		})
		addEv("rls", "seguranca", fmt.Sprintf("RLS %s (%s.%s)", pol, tbl, acao), "Row Level Security", ref, "alta")
	}

	for _, m := range reSQLFunction.FindAllStringSubmatch(txt, -1) {
		ir.Dados.FuncoesSQL = append(ir.Dados.FuncoesSQL, m[1])
	}
	for _, m := range reSQLTrigger.FindAllStringSubmatch(txt, -1) {
		ir.Dados.TriggersSQL = append(ir.Dados.TriggersSQL, m[1])
	}
}

func analisarSBOM(rel, txt string, ir *SpecIR) {
	base := filepath.Base(rel)
	switch base {
	case "package.json":
		var pkg struct {
			Dependencies    map[string]string `json:"dependencies"`
			DevDependencies map[string]string `json:"devDependencies"`
		}
		if err := json.Unmarshal([]byte(txt), &pkg); err == nil {
			for k, v := range pkg.Dependencies {
				ir.Dependencias = append(ir.Dependencias, SpecDependencia{Ecossistema: "npm", Nome: k, Versao: v, OrigemRef: rel})
			}
			for k, v := range pkg.DevDependencies {
				ir.Dependencias = append(ir.Dependencias, SpecDependencia{Ecossistema: "npm-dev", Nome: k, Versao: v, OrigemRef: rel})
			}
		}
	case "go.mod":
		for _, m := range reGoModReq.FindAllStringSubmatch(txt, -1) {
			if strings.Contains(m[1], ".") {
				ir.Dependencias = append(ir.Dependencias, SpecDependencia{Ecossistema: "go", Nome: m[1], Versao: m[2], OrigemRef: rel})
			}
		}
	case "requirements.txt":
		for _, m := range reReqLine.FindAllStringSubmatch(txt, -1) {
			nome := strings.TrimSpace(m[1])
			if nome != "" && !strings.HasPrefix(nome, "#") && !strings.HasPrefix(nome, "-") {
				ver := strings.TrimSpace(m[2])
				if ver == "" {
					ver = "*"
				}
				ir.Dependencias = append(ir.Dependencias, SpecDependencia{Ecossistema: "python", Nome: nome, Versao: ver, OrigemRef: rel})
			}
		}
	}
}

func analisarSegurancaEEnv(rel, txt string, envSet, authSet, roleSet map[string]struct{}, ir *SpecIR) {
	for _, m := range reMultiEnvVar.FindAllStringSubmatch(txt, -1) {
		for _, g := range m[1:] {
			if g != "" {
				envSet[g] = struct{}{}
			}
		}
	}
	if strings.HasSuffix(rel, ".env.example") {
		for _, line := range strings.Split(txt, "\n") {
			if idx := strings.Index(line, "="); idx > 0 {
				k := strings.TrimSpace(line[:idx])
				if k != "" && !strings.HasPrefix(k, "#") {
					envSet[k] = struct{}{}
				}
			}
		}
	}

	if strings.Contains(txt, "supabase.auth.") {
		authSet["Supabase Auth"] = struct{}{}
	}
	if strings.Contains(txt, "Bearer ") || strings.Contains(txt, "jsonwebtoken") || strings.Contains(txt, "jwt.") {
		authSet["JWT Bearer"] = struct{}{}
	}
	if strings.Contains(txt, "HttpOnly") || strings.Contains(txt, "http.Cookie") {
		authSet["Session Cookie HttpOnly"] = struct{}{}
	}
	if strings.Contains(txt, "oauth2") || strings.Contains(txt, "OAuth") {
		authSet["OAuth 2.0"] = struct{}{}
	}
	if strings.Contains(txt, "ENABLE ROW LEVEL SECURITY") {
		authSet["PostgreSQL RLS"] = struct{}{}
	}

	for _, role := range []string{"superadmin", "admin", "gestor", "manager", "authenticated", "service_role", "anon"} {
		if strings.Contains(txt, "'"+role+"'") || strings.Contains(txt, `"`+role+`"`) {
			roleSet[role] = struct{}{}
		}
	}

	checkRisk := func(substr, cat, det string) {
		if idx := strings.Index(txt, substr); idx >= 0 {
			ir.Seguranca.RiscosEstaticos = append(ir.Seguranca.RiscosEstaticos, SpecRiscoSeg{
				Categoria: cat,
				Detalhe:   det,
				OrigemRef: fmt.Sprintf("%s:%d", rel, lineOfOffset(txt, idx)),
			})
		}
	}
	checkRisk("dangerouslySetInnerHTML", "XSS", "Uso de dangerouslySetInnerHTML exige sanitizacao")
	checkRisk(".innerHTML =", "XSS", "Atribuicao direta a innerHTML detectada")
	checkRisk("eval(", "CodeInjection", "Uso de eval() detectado")
	checkRisk("Access-Control-Allow-Origin: *", "CORS", "CORS wildcard (*) detectado")
}
