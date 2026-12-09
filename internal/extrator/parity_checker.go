package extrator

import (
	"fmt"
	"strings"
)

// DimensaoParidade mede cobertura de um dominio tecnico entre o alvo estudado e a reconstrucao clean-room.
type DimensaoParidade struct {
	Nome         string   `json:"nome"`
	TotalAlvo    int      `json:"total_alvo"`
	Atendidos    int      `json:"atendidos"`
	CoberturaPct int      `json:"cobertura_pct"`
	Faltantes    []string `json:"faltantes,omitempty"`
}

// RelatorioParidade representa a etapa Check do loop Study -> Build -> Check.
type RelatorioParidade struct {
	AlvoJobID        string             `json:"alvo_job_id"`
	AlvoSlug         string             `json:"alvo_slug"`
	ReconstruidoID   string             `json:"reconstruido_job_id"`
	ReconstruidoSlug string             `json:"reconstruido_slug"`
	ScoreGlobalPct   int                `json:"score_global_pct"`
	Dimensoes        []DimensaoParidade `json:"dimensoes"`
	ResumoAcao       string             `json:"resumo_acao"`
}

// CompararParidade cruza dois SpecIRs e aponta exatamente o que falta para atingir 100% de paridade clean-room.
func CompararParidade(alvo, reconstruido SpecIR, alvoID, recID string) RelatorioParidade {
	dims := []DimensaoParidade{
		compararConjunto("Rotas e Endpoints", rotasKeys(alvo.RotasAPI), rotasKeys(reconstruido.RotasAPI)),
		compararConjunto("Tabelas SQL", tabelasKeys(alvo.Dados.Tabelas), tabelasKeys(reconstruido.Dados.Tabelas)),
		compararConjunto("Policies RLS", rlsKeys(alvo.Dados.PoliciesRLS), rlsKeys(reconstruido.Dados.PoliciesRLS)),
		compararConjunto("Regras de Negocio (Dominio:Tipo)", rnKeys(alvo.RegrasNegocio), rnKeys(reconstruido.RegrasNegocio)),
		compararConjunto("Simbolos e Componentes", simbolosKeys(alvo.Simbolos), simbolosKeys(reconstruido.Simbolos)),
		compararConjunto("Paleta Design System", alvo.DesignSystem.PaletaHex, reconstruido.DesignSystem.PaletaHex),
	}

	totalAlvo, totalAtend := 0, 0
	for _, d := range dims {
		totalAlvo += d.TotalAlvo
		totalAtend += d.Atendidos
	}
	score := 100
	if totalAlvo > 0 {
		score = (totalAtend * 100) / totalAlvo
	}

	resumo := "Paridade total alcancada; reconstrucao equivalente ao alvo."
	if score < 100 {
		resumo = fmt.Sprintf("Paridade %d%% (%d/%d itens). Implemente os itens faltantes e rode Check novamente.", score, totalAtend, totalAlvo)
	}

	return RelatorioParidade{
		AlvoJobID:        alvoID,
		AlvoSlug:         alvo.Meta.Slug,
		ReconstruidoID:   recID,
		ReconstruidoSlug: reconstruido.Meta.Slug,
		ScoreGlobalPct:   score,
		Dimensoes:        dims,
		ResumoAcao:       resumo,
	}
}

func compararConjunto(nome string, alvoItems, recItems []string) DimensaoParidade {
	alvoSet := make(map[string]struct{}, len(alvoItems))
	for _, it := range alvoItems {
		k := strings.TrimSpace(it)
		if k != "" {
			alvoSet[k] = struct{}{}
		}
	}
	recSet := make(map[string]struct{}, len(recItems))
	for _, it := range recItems {
		k := strings.TrimSpace(it)
		if k != "" {
			recSet[k] = struct{}{}
		}
	}

	if len(alvoSet) == 0 {
		return DimensaoParidade{Nome: nome, TotalAlvo: 0, Atendidos: 0, CoberturaPct: 100}
	}
	atendidos := 0
	var faltantes []string
	for k := range alvoSet {
		if _, ok := recSet[k]; ok {
			atendidos++
		} else if len(faltantes) < 25 {
			faltantes = append(faltantes, k)
		}
	}
	return DimensaoParidade{
		Nome:         nome,
		TotalAlvo:    len(alvoSet),
		Atendidos:    atendidos,
		CoberturaPct: (atendidos * 100) / len(alvoSet),
		Faltantes:    faltantes,
	}
}

func rotasKeys(in []SpecRota) []string {
	out := make([]string, 0, len(in))
	for _, r := range in {
		out = append(out, strings.ToUpper(r.Metodo)+" "+strings.TrimRight(r.Caminho, "/"))
	}
	return out
}

func tabelasKeys(in []SpecTabela) []string {
	out := make([]string, 0, len(in))
	for _, t := range in {
		out = append(out, strings.ToLower(t.Nome))
	}
	return out
}

func rlsKeys(in []SpecPolicyRLS) []string {
	out := make([]string, 0, len(in))
	for _, p := range in {
		out = append(out, strings.ToLower(p.Tabela+":"+p.Nome))
	}
	return out
}

func rnKeys(in []SpecRegraNegocio) []string {
	out := make([]string, 0, len(in))
	for _, rn := range in {
		out = append(out, strings.ToLower(rn.Dominio+":"+rn.Tipo+":"+rn.Descricao))
	}
	return out
}

func simbolosKeys(in []SpecSimbolo) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		out = append(out, strings.ToLower(s.Tipo+":"+s.Nome))
	}
	return out
}
