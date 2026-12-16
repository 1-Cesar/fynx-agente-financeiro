// Package avaliacao compara as decisões do agente com o gabarito de treino.
package avaliacao

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"fynx/internal/agente"
)

type Gabarito struct {
	IDPedido, Acao, Protocolo, Arquivo, Motivo string
}

func LerGabarito(caminho string) (map[string]Gabarito, error) {
	f, err := os.Open(caminho)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	cab, err := r.Read()
	if err != nil {
		return nil, err
	}
	col := map[string]int{}
	for i, h := range cab {
		col[strings.TrimPrefix(strings.ToLower(strings.TrimSpace(h)), "\ufeff")] = i
	}
	out := map[string]Gabarito{}
	for {
		l, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		g := Gabarito{IDPedido: l[col["id_pedido"]], Acao: l[col["acao"]], Protocolo: l[col["protocolo"]], Arquivo: l[col["arquivo"]]}
		if i, ok := col["motivo"]; ok {
			g.Motivo = l[i]
		}
		out[g.IDPedido] = g
	}
	return out, nil
}

type Resultado struct {
	Total, Acertos            int
	PorAcao                   map[string][2]int // acertos, total
	Matriz                    map[string]map[string]int
	EnviosIndevidos           []string // previu enviar quando não devia (erro grave)
	ProtocoloOK, ProtocoloTot int
	ArquivoOK, ArquivoTot     int
	Erros                     []string
}

var acoes = []string{agente.Enviar, agente.PedirInformacao, agente.Escalar}

func Avaliar(dec []agente.Decisao, gab map[string]Gabarito, textos map[string]string) Resultado {
	r := Resultado{PorAcao: map[string][2]int{}, Matriz: map[string]map[string]int{}}
	for _, a := range acoes {
		r.Matriz[a] = map[string]int{}
	}
	for _, d := range dec {
		g, ok := gab[d.IDPedido]
		if !ok {
			continue
		}
		r.Total++
		pa := r.PorAcao[g.Acao]
		pa[1]++
		r.Matriz[g.Acao][d.Acao]++
		if d.Acao == g.Acao {
			r.Acertos++
			pa[0]++
		} else {
			r.Erros = append(r.Erros, fmt.Sprintf("%s esperado=%s previsto=%s | gabarito: %s | agente: %s | texto: %s",
				d.IDPedido, g.Acao, d.Acao, g.Motivo, d.Justificativa, textos[d.IDPedido]))
		}
		r.PorAcao[g.Acao] = pa
		if d.Acao == agente.Enviar && g.Acao != agente.Enviar {
			r.EnviosIndevidos = append(r.EnviosIndevidos, d.IDPedido)
		}
		if g.Acao == agente.Enviar && d.Acao == agente.Enviar {
			r.ProtocoloTot++
			if d.Protocolo == g.Protocolo {
				r.ProtocoloOK++
			} else {
				r.Erros = append(r.Erros, fmt.Sprintf("%s PROTOCOLO esperado=%s previsto=%s", d.IDPedido, g.Protocolo, d.Protocolo))
			}
			r.ArquivoTot++
			if d.Arquivo == g.Arquivo {
				r.ArquivoOK++
			} else {
				r.Erros = append(r.Erros, fmt.Sprintf("%s ARQUIVO esperado=%s previsto=%s", d.IDPedido, g.Arquivo, d.Arquivo))
			}
		}
	}
	sort.Strings(r.Erros)
	return r
}

func pct(a, b int) string {
	if b == 0 {
		return "-"
	}
	return fmt.Sprintf("%.1f%%", 100*float64(a)/float64(b))
}

// Markdown gera o relatório de métricas.
func (r Resultado) Markdown() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Métricas no conjunto de treino (%d pedidos com gabarito)\n\n", r.Total)
	fmt.Fprintf(&b, "- **Acurácia da ação:** %d/%d (%s)\n", r.Acertos, r.Total, pct(r.Acertos, r.Total))
	fmt.Fprintf(&b, "- **Envios indevidos (erro grave):** %d\n", len(r.EnviosIndevidos))
	fmt.Fprintf(&b, "- **Protocolo correto nos envios:** %d/%d (%s)\n", r.ProtocoloOK, r.ProtocoloTot, pct(r.ProtocoloOK, r.ProtocoloTot))
	fmt.Fprintf(&b, "- **Arquivo correto nos envios:** %d/%d (%s)\n\n", r.ArquivoOK, r.ArquivoTot, pct(r.ArquivoOK, r.ArquivoTot))
	b.WriteString("## Acerto por ação\n\n| Ação esperada | Acertos | Total | % |\n|---|---|---|---|\n")
	for _, a := range acoes {
		x := r.PorAcao[a]
		fmt.Fprintf(&b, "| %s | %d | %d | %s |\n", a, x[0], x[1], pct(x[0], x[1]))
	}
	b.WriteString("\n## Matriz de confusão (linhas = esperado, colunas = previsto)\n\n| | enviar | pedir_informacao | escalar |\n|---|---|---|---|\n")
	for _, a := range acoes {
		fmt.Fprintf(&b, "| **%s** | %d | %d | %d |\n", a, r.Matriz[a][agente.Enviar], r.Matriz[a][agente.PedirInformacao], r.Matriz[a][agente.Escalar])
	}
	if len(r.Erros) > 0 {
		b.WriteString("\n## Divergências\n\n")
		for _, e := range r.Erros {
			b.WriteString("- " + e + "\n")
		}
	}
	return b.String()
}
