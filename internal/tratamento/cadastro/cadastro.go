// Package cadastro lê centros_de_custo.xlsx: centros de custo e área dona,
// fornecedores (com centro de custo padrão) e solicitantes.
package cadastro

import (
	"fmt"
	"strings"

	"fynx/internal/tratamento/normaliza"
	"fynx/internal/tratamento/xlsx"
)

type CentroCusto struct {
	Codigo, Descricao, AreaDona string
	Restrito                    bool
}

type Fornecedor struct {
	RazaoSocial, CNPJ, CCPadrao, Chave string // Chave = nome normalizado
}

type Solicitante struct {
	Nome, Email, Area, SlackID string
}

type Cadastro struct {
	Centros        map[string]CentroCusto
	Fornecedores   []Fornecedor
	PorCNPJ        map[string]*Fornecedor
	PorChave       map[string]*Fornecedor
	PorEmail       map[string]Solicitante
	PorSlack       map[string]Solicitante
	PorNome        map[string]Solicitante
	CCFolha        string
	AreasFolha     map[string]bool
	ChavesAmbiguas map[string]bool // mesmo nome normalizado para fornecedores diferentes
}

// CCFolha é o centro de custo da folha de pagamento (regra 1).
const CCFolha = "CC-RH-02"

func Carregar(caminho string) (*Cadastro, error) {
	abas, err := xlsx.Ler(caminho)
	if err != nil {
		return nil, err
	}
	c := &Cadastro{
		Centros: map[string]CentroCusto{}, PorCNPJ: map[string]*Fornecedor{}, PorChave: map[string]*Fornecedor{},
		PorEmail: map[string]Solicitante{}, PorSlack: map[string]Solicitante{}, PorNome: map[string]Solicitante{},
		CCFolha: CCFolha, AreasFolha: map[string]bool{"RH": true, "Finanças": true}, ChavesAmbiguas: map[string]bool{},
	}
	for _, aba := range abas {
		if len(aba.Linhas) < 2 {
			continue
		}
		col := map[string]int{}
		for j, h := range aba.Linhas[0] {
			col[strings.ToLower(strings.TrimSpace(h))] = j
		}
		get := func(l []string, k string) string {
			j, ok := col[k]
			if !ok || j >= len(l) {
				return ""
			}
			return strings.TrimSpace(l[j])
		}
		for _, l := range aba.Linhas[1:] {
			switch aba.Nome {
			case "centros_de_custo":
				cc := CentroCusto{Codigo: get(l, "codigo"), Descricao: get(l, "descricao"), AreaDona: get(l, "area_dona"),
					Restrito: strings.HasPrefix(strings.ToLower(get(l, "restrito")), "sim")}
				if cc.Codigo != "" {
					c.Centros[cc.Codigo] = cc
				}
			case "fornecedores":
				f := Fornecedor{RazaoSocial: get(l, "razao_social"), CNPJ: normaliza.CNPJ(get(l, "cnpj")), CCPadrao: get(l, "centro_custo_padrao")}
				if f.RazaoSocial != "" {
					f.Chave = normaliza.Nome(f.RazaoSocial)
					c.Fornecedores = append(c.Fornecedores, f)
				}
			case "solicitantes":
				s := Solicitante{Nome: get(l, "nome"), Email: strings.ToLower(get(l, "email")), Area: get(l, "area"), SlackID: get(l, "id_slack")}
				c.PorEmail[s.Email] = s
				c.PorSlack[s.SlackID] = s
				c.PorNome[normaliza.Nome(s.Nome)] = s
			}
		}
	}
	for i := range c.Fornecedores {
		f := &c.Fornecedores[i]
		c.PorCNPJ[f.CNPJ] = f
		if _, existe := c.PorChave[f.Chave]; existe {
			c.ChavesAmbiguas[f.Chave] = true
		}
		c.PorChave[f.Chave] = f
	}
	if len(c.Centros) == 0 || len(c.Fornecedores) == 0 || len(c.PorEmail) == 0 {
		return nil, fmt.Errorf("cadastro incompleto em %s", caminho)
	}
	return c, nil
}

// AreaDona devolve a área dona do centro de custo.
func (c *Cadastro) AreaDona(cc string) (string, bool) {
	x, ok := c.Centros[cc]
	return x.AreaDona, ok
}

// BuscarAproximado procura o fornecedor cujo nome normalizado está a no máximo
// maxDist letras de distância. Só devolve se o melhor for único.
func (c *Cadastro) BuscarAproximado(chave string, maxDist int) (*Fornecedor, int) {
	var melhor *Fornecedor
	md, empate := maxDist+1, false
	n := len([]rune(chave))
	for i := range c.Fornecedores {
		f := &c.Fornecedores[i]
		m := len([]rune(f.Chave))
		if m-n > maxDist || n-m > maxDist {
			continue
		}
		d := normaliza.Levenshtein(chave, f.Chave)
		if d < md {
			melhor, md, empate = f, d, false
		} else if d == md {
			empate = true
		}
	}
	if melhor == nil || empate {
		return nil, md
	}
	return melhor, md
}
