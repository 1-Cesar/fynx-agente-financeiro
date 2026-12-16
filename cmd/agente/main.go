// Comando agente (Fynx): lê a base, decide cada um dos 8.000 pedidos, mede o acerto
// nos 200 do gabarito e grava predicoes.csv e os relatórios em results/.
package main

import (
	"context"
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"fynx/internal/agente"
	"fynx/internal/agente/extracao"
	"fynx/internal/agente/llm"
	"fynx/internal/avaliacao"
	"fynx/internal/tratamento/cadastro"
	"fynx/internal/tratamento/comprovantes"
	"fynx/internal/tratamento/normaliza"
	"fynx/internal/tratamento/pedidos"
)

func main() {
	base := flag.String("base", "data/base_candidato", "pasta da base descompactada")
	saida := flag.String("saida", "results", "pasta de saída")
	semRaciocinio := flag.Bool("sem-raciocinio", false, "não aciona o LLM nem com a chave configurada: os pedidos difíceis também são resolvidos com esforço rápido (custo zero)")
	amostra := flag.Int("llm-amostra", 0, "investigação: compara a leitura do texto pelo esforço rápido e pelo LLM em N pedidos e grava comparacao_llm.md (precisa de ANTHROPIC_API_KEY)")
	agenteIDs := flag.String("agente-ids", "", "investigação: usa o esforço de raciocínio só nestes pedidos (ex.: PED-0590,PED-4466), mostra o rastro no terminal e grava investigacao_agente.md (precisa de ANTHROPIC_API_KEY)")
	agenteAmostra := flag.Int("agente-amostra", 0, "investigação: usa o esforço de raciocínio em N pedidos do gabarito e compara com o esforço rápido em comparacao_agente.md (precisa de ANTHROPIC_API_KEY)")
	flag.Parse()
	inicio := time.Now()

	// O esforço de raciocínio fica disponível sempre que houver chave de API; sem chave,
	// o Fynx continua atendendo todos os pedidos com esforço rápido.
	chave := os.Getenv("ANTHROPIC_API_KEY")
	investigacao := *amostra > 0 || *agenteAmostra > 0 || *agenteIDs != ""
	if investigacao && chave == "" {
		log.Fatal("as opções de investigação (-agente-ids, -agente-amostra, -llm-amostra) usam o LLM e exigem a variável de ambiente ANTHROPIC_API_KEY")
	}
	raciocinio := chave != "" && !*semRaciocinio && !investigacao

	q := comprovantes.NovaQualidade()
	regs, err := comprovantes.CarregarTodos(filepath.Join(*base, "comprovantes"), q)
	check(err)
	cad, err := cadastro.Carregar(filepath.Join(*base, "centros_de_custo.xlsx"))
	check(err)
	ps, err := pedidos.CarregarTodos(filepath.Join(*base, "pedidos"))
	check(err)
	b := agente.NovaBase(regs, cad, q)
	var cliente *llm.Cliente
	if raciocinio || investigacao {
		cliente = llm.Novo(chave, os.Getenv("LLM_MODELO"))
	}
	log.Printf("Fynx | comprovantes lidos: %d | pagamentos únicos: %d | pedidos: %d", len(regs), len(b.Pagamentos), len(ps))

	gab, err := avaliacao.LerGabarito(filepath.Join(*base, "treino", "respostas_treino.csv"))
	check(err)
	if investigacao {
		// investigação: o LLM roda só na amostra pedida; o fluxo completo não é executado
		check(os.MkdirAll(*saida, 0o755))
		if *amostra > 0 {
			check(compararLLM(cliente, ps, *amostra, filepath.Join(*saida, "comparacao_llm.md")))
		}
		if *agenteAmostra > 0 || *agenteIDs != "" {
			arquivo := "comparacao_agente.md"
			if *agenteIDs != "" {
				arquivo = "investigacao_agente.md"
			}
			check(compararAgente(b, cliente, ps, gab, *agenteAmostra, *agenteIDs, filepath.Join(*saida, arquivo)))
		}
		log.Printf("investigação concluída em %s; arquivos em %s", time.Since(inicio).Round(time.Millisecond), *saida)
		return
	}

	switch {
	case raciocinio:
		log.Printf("esforço de raciocínio disponível (ANTHROPIC_API_KEY definida): os pedidos difíceis usam o LLM " +
			"(na base do case: ~800 pedidos, ~US$ 0,86, ~12 min); use -sem-raciocinio para não acionar o LLM")
	case *semRaciocinio:
		log.Printf("-sem-raciocinio: o LLM não será acionado; os pedidos difíceis serão resolvidos com esforço rápido")
	default:
		log.Printf("ANTHROPIC_API_KEY não definida: o esforço de raciocínio fica indisponível; " +
			"os pedidos difíceis serão resolvidos com esforço rápido (custo zero)")
	}

	// Esforço adaptativo: o agente avalia cada pedido; os difíceis usam o raciocínio do LLM (se disponível).
	var conv agente.Conversador
	if raciocinio {
		conv = cliente
	}
	atend := atenderTodos(b, conv, ps)
	var todas, treino []agente.Decisao
	textos := map[string]string{}
	contagem := map[string]int{}
	for i, p := range ps {
		d := atend[i].Decisao
		todas = append(todas, d)
		textos[p.ID] = p.Texto
		if _, ok := gab[p.ID]; ok {
			treino = append(treino, d)
		} else {
			contagem[d.Acao]++
		}
	}
	check(os.MkdirAll(*saida, 0o755))
	check(gravarRoteamento(filepath.Join(*saida, "roteamento.csv"), ps, atend))

	// predicoes.csv: só os 7.800 pedidos sem gabarito, como pede o case
	var semGabarito []agente.Decisao
	for _, d := range todas {
		if _, ok := gab[d.IDPedido]; !ok {
			semGabarito = append(semGabarito, d)
		}
	}
	check(gravarCSV(filepath.Join(*saida, "predicoes.csv"), semGabarito))
	check(gravarCSV(filepath.Join(*saida, "predicoes_treino.csv"), treino))

	res := avaliacao.Avaliar(treino, gab, textos)
	check(os.WriteFile(filepath.Join(*saida, "metricas_treino.md"), []byte(res.Markdown()), 0o644))
	check(os.WriteFile(filepath.Join(*saida, "qualidade_dados_contagem.md"), []byte(relatorioQualidade(q, len(regs), len(b.Pagamentos))), 0o644))

	log.Printf("treino: %d/%d acertos (%.1f%%), envios indevidos: %d", res.Acertos, res.Total,
		100*float64(res.Acertos)/float64(max(res.Total, 1)), len(res.EnviosIndevidos))
	log.Printf("predições (%d): enviar=%d pedir_informacao=%d escalar=%d", len(semGabarito),
		contagem[agente.Enviar], contagem[agente.PedirInformacao], contagem[agente.Escalar])
	esf := map[string]int{}
	for _, a := range atend {
		esf[a.Rota+"/"+a.Esforco]++
	}
	log.Printf("esforço: rápido=%d | raciocínio (LLM)=%d | difíceis resolvidos com esforço rápido por falta do LLM=%d | falha da API=%d",
		esf["claro/"+agente.EsforcoRapido], esf["dificil/"+agente.EsforcoRaciocinio],
		esf["dificil/"+agente.EsforcoRapidoSemLLM], esf["dificil/"+agente.EsforcoRapidoFallback])
	if cliente != nil {
		custo := float64(cliente.Uso.TokensEntrada)*0.10/1e6 + float64(cliente.Uso.TokensSaida)*0.50/1e6
		log.Printf("LLM: %d chamadas (%d falhas), %d tokens de entrada, %d de saída, US$ %.4f", cliente.Uso.Chamadas,
			cliente.Uso.Falhas, cliente.Uso.TokensEntrada, cliente.Uso.TokensSaida, custo)
		if n := esf["dificil/"+agente.EsforcoRapidoFallback]; n > 0 {
			log.Printf("atenção: em %d pedidos a API falhou e o Fynx usou o esforço rápido (confira a chave e a conexão)", n)
		}
	} else {
		log.Printf("custo de API: US$ 0 (LLM não acionado)")
	}
	log.Printf("concluído em %s; arquivos em %s", time.Since(inicio).Round(time.Millisecond), *saida)
}

// atenderTodos aplica o esforço adaptativo: pedidos de esforço rápido em sequência
// (instantâneo) e pedidos de raciocínio em paralelo, com 4 conversas simultâneas com o LLM.
func atenderTodos(b *agente.Base, c agente.Conversador, ps []pedidos.Pedido) []agente.Atendimento {
	out := make([]agente.Atendimento, len(ps))
	var dificeis []int
	for i, p := range ps {
		if rota, _ := b.Triagem(p); rota == agente.RotaDificil && c != nil {
			dificeis = append(dificeis, i)
			continue
		}
		out[i] = b.Atender(context.Background(), nil, p)
	}
	if len(dificeis) == 0 {
		return out
	}
	log.Printf("Fynx: %d pedidos exigem esforço de raciocínio (LLM)...", len(dificeis))
	fila := make(chan int)
	var wg sync.WaitGroup
	var feitos int64
	var mu sync.Mutex
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range fila {
				out[i] = b.Atender(context.Background(), c, ps[i])
				mu.Lock()
				feitos++
				if feitos%100 == 0 {
					log.Printf("  %d/%d pedidos com raciocínio concluídos", feitos, len(dificeis))
				}
				mu.Unlock()
			}
		}()
	}
	for _, i := range dificeis {
		fila <- i
	}
	close(fila)
	wg.Wait()
	return out
}

// gravarRoteamento registra, para auditoria, o esforço escolhido e o rastro de cada pedido.
func gravarRoteamento(caminho string, ps []pedidos.Pedido, at []agente.Atendimento) error {
	f, err := os.Create(caminho)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	w.Write([]string{"id_pedido", "esforco", "motivo", "acao", "vetado_pelo_guardrail", "ferramentas_chamadas_pelo_llm"})
	for i, a := range at {
		vetado, passos := "", ""
		if a.Agente != nil {
			if a.Agente.Vetado {
				vetado = a.Agente.MotivoVeto
			}
			passos = strings.Join(a.Agente.Passos, " > ")
		}
		w.Write([]string{ps[i].ID, a.Esforco, a.Motivo, a.Decisao.Acao, vetado, passos})
	}
	w.Flush()
	return w.Error()
}

// compararLLM mede se o LLM lê o texto do pedido igual ao esforço rápido numa amostra
// espalhada pelos pedidos, e quanto isso custa em tokens.
func compararLLM(c *llm.Cliente, ps []pedidos.Pedido, n int, caminho string) error {
	passo := max(len(ps)/n, 1)
	var linhas []string
	iguais, total := 0, 0
	for i := 0; i < len(ps) && total < n; i += passo {
		p := ps[i]
		r := extracao.Extrair(p.Texto, p.Quando)
		x, err := c.Extrair(context.Background(), p.Texto)
		total++
		if err != nil {
			linhas = append(linhas, fmt.Sprintf("| %s | erro: %v | | |", p.ID, err))
			continue
		}
		mesmoNome := r.Folha && x.Folha || normaliza.Nome(r.Fornecedor) == normaliza.Nome(x.Fornecedor)
		mesmoValor := (!r.TemValor && x.Valor == 0) || (r.TemValor && int64(x.Valor*100+0.5) == r.Centavos) ||
			(r.Aproximado && x.Valor > 0)
		ok := mesmoNome && mesmoValor
		if ok {
			iguais++
		}
		linhas = append(linhas, fmt.Sprintf("| %s | %v | %q / %q | %v |", p.ID, ok, r.Fornecedor, x.Fornecedor, mesmoValor))
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# Leitura do texto: esforço rápido x LLM (%s) em %d pedidos\n\n", c.Modelo, total)
	fmt.Fprintf(&b, "- Concordância (fornecedor e valor): %d/%d\n", iguais, total)
	fmt.Fprintf(&b, "- Chamadas: %d (falhas: %d) | tokens entrada: %d | tokens saída: %d\n\n", c.Uso.Chamadas, c.Uso.Falhas, c.Uso.TokensEntrada, c.Uso.TokensSaida)
	b.WriteString("| Pedido | Igual | Fornecedor esforço rápido / LLM | Valor igual |\n|---|---|---|---|\n")
	b.WriteString(strings.Join(linhas, "\n") + "\n")
	log.Printf("comparação LLM: %d/%d iguais; tokens %d/%d", iguais, total, c.Uso.TokensEntrada, c.Uso.TokensSaida)
	return os.WriteFile(caminho, []byte(b.String()), 0o644)
}

// compararAgente força o esforço de raciocínio em N pedidos do gabarito (espalhados) e
// compara com o gabarito e com o esforço rápido: acerto, guardrail, tokens, custo e tempo.
func compararAgente(b *agente.Base, c *llm.Cliente, ps []pedidos.Pedido, gab map[string]avaliacao.Gabarito, n int, ids string, caminho string) error {
	var sel []pedidos.Pedido
	if ids != "" {
		quero := map[string]bool{}
		for _, id := range strings.Split(ids, ",") {
			quero[strings.TrimSpace(id)] = true
		}
		for _, p := range ps {
			if quero[p.ID] {
				sel = append(sel, p)
			}
		}
	} else {
		var amostra []pedidos.Pedido
		for _, p := range ps {
			if _, ok := gab[p.ID]; ok {
				amostra = append(amostra, p)
			}
		}
		passo := max(len(amostra)/n, 1)
		for i := 0; i < len(amostra) && len(sel) < n; i += passo {
			sel = append(sel, amostra[i])
		}
	}
	in0, out0 := c.Uso.TokensEntrada, c.Uso.TokensSaida
	res := make([]agente.ResultadoAgente, len(sel))
	inicio := time.Now()
	fila := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < 3; w++ { // 3 em paralelo, para respeitar o limite de taxa da API
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range fila {
				res[i] = b.DecidirComAgente(context.Background(), c, sel[i])
			}
		}()
	}
	for i := range sel {
		fila <- i
	}
	close(fila)
	wg.Wait()
	total := time.Since(inicio)

	acertoAg, acertoLLM, acertoReg, vetos, indevLLM, indevAg, indevReg, rodadas, ajustes := 0, 0, 0, 0, 0, 0, 0, 0, 0
	var linhas []string
	for i, p := range sel {
		g := gab[p.ID]
		r := res[i]
		reg := b.Decidir(p)
		if r.Decisao.Acao == g.Acao {
			acertoAg++
		}
		if r.AcaoDoLLM == g.Acao {
			acertoLLM++
		}
		if reg.Acao == g.Acao {
			acertoReg++
		}
		if r.Vetado {
			vetos++
		}
		if r.AcaoDoLLM == agente.Enviar && g.Acao != agente.Enviar {
			indevLLM++
		}
		if r.Decisao.Acao == agente.Enviar && g.Acao != agente.Enviar {
			indevAg++
		}
		if reg.Acao == agente.Enviar && g.Acao != agente.Enviar {
			indevReg++
		}
		rodadas += r.Rodadas
		veto := r.MotivoVeto
		if len(r.Ajustes) > 0 {
			ajustes++
			veto = strings.TrimPrefix(veto+"; "+strings.Join(r.Ajustes, "; "), "; ")
		}
		linhas = append(linhas, fmt.Sprintf("| %s | %s | %s | %s | %s | %s | %d |", p.ID, g.Acao, reg.Acao, r.AcaoDoLLM, r.Decisao.Acao,
			strings.ReplaceAll(veto, "|", "/"), len(r.Passos)))
	}
	tin, tout := c.Uso.TokensEntrada-in0, c.Uso.TokensSaida-out0
	// preço do Claude Haiku 5.5 (US$ por milhão de tokens, prompts até 100 mil tokens)
	custo := float64(tin)*0.10/1e6 + float64(tout)*0.50/1e6
	nSel := max(len(sel), 1)
	var sb strings.Builder
	fmt.Fprintf(&sb, "# Esforço de raciocínio (LLM com ferramentas + guardrail) x esforço rápido\n\n")
	fmt.Fprintf(&sb, "Amostra: %d pedidos do gabarito, espalhados. Modelo: %s.\n\n", len(sel), c.Modelo)
	sb.WriteString("| Indicador | Esforço rápido | Raciocínio do LLM (antes do guardrail) | Raciocínio com guardrail |\n|---|---|---|---|\n")
	fmt.Fprintf(&sb, "| Acerto da ação | %d/%d | %d/%d | %d/%d |\n", acertoReg, len(sel), acertoLLM, len(sel), acertoAg, len(sel))
	fmt.Fprintf(&sb, "| Envios indevidos (erro grave) | %d | %d | %d |\n", indevReg, indevLLM, indevAg)
	fmt.Fprintf(&sb, "| Envios bloqueados pelo guardrail | - | - | %d |\n", vetos)
	fmt.Fprintf(&sb, "| Respostas corrigidas pelo guardrail | - | - | %d |\n", ajustes)
	fmt.Fprintf(&sb, "| Tokens (entrada / saída) | 0 / 0 | %d / %d | %d / %d |\n", tin, tout, tin, tout)
	fmt.Fprintf(&sb, "| Custo da amostra (Haiku 5.5) | US$ 0 | US$ %.4f | US$ %.4f |\n", custo, custo)
	fmt.Fprintf(&sb, "| Custo projetado para 8.000 pedidos | US$ 0 | US$ %.2f | US$ %.2f |\n", custo/float64(nSel)*8000, custo/float64(nSel)*8000)
	fmt.Fprintf(&sb, "| Rodadas de conversa por pedido (média) | - | %.1f | %.1f |\n", float64(rodadas)/float64(nSel), float64(rodadas)/float64(nSel))
	fmt.Fprintf(&sb, "| Tempo total da amostra (3 em paralelo) | segundos para os 8.000 | %s | %s |\n\n", total.Round(time.Second), total.Round(time.Second))
	sb.WriteString("## Pedido a pedido\n\n| Pedido | Gabarito | Esforço rápido | LLM | Final | Guardrail | Ferramentas chamadas |\n|---|---|---|---|---|---|---|\n")
	sb.WriteString(strings.Join(linhas, "\n") + "\n\n## Exemplos de rastro (auditoria)\n\n")
	for i := 0; i < len(sel); i++ {
		r := res[i]
		g, temGab := gab[sel[i].ID]
		divergiu := temGab && r.Decisao.Acao != g.Acao
		if i >= 3 && !divergiu && ids == "" {
			continue // rastro dos 3 primeiros e de todo pedido em que o agente divergiu do gabarito
		}
		if divergiu {
			fmt.Fprintf(&sb, "⚠️ Divergência — gabarito: **%s** (%s)\n\n", g.Acao, g.Motivo)
		}
		fmt.Fprintf(&sb, "**%s** — %q\n\n", sel[i].ID, sel[i].Texto)
		for j, ps := range r.Passos {
			fmt.Fprintf(&sb, "%d. `%s`\n", j+1, ps)
			if j < len(r.Saidas) {
				fmt.Fprintf(&sb, "   - resposta da ferramenta: `%s`\n", r.Saidas[j])
			}
		}
		fmt.Fprintf(&sb, "\nDecisão final: **%s** — %s\n\nResposta: %s\n\n", r.Decisao.Acao, r.Decisao.Justificativa, r.Decisao.Resposta)
		if r.Erro != nil {
			fmt.Fprintf(&sb, "Erro: %v\n\n", r.Erro)
		}
	}
	log.Printf("raciocínio: acerto %d/%d (LLM antes do guardrail: %d/%d; esforço rápido: %d/%d) | envios indevidos LLM=%d final=%d | bloqueados pelo guardrail=%d | respostas corrigidas=%d | tokens %d/%d | US$ %.4f | %s",
		acertoAg, len(sel), acertoLLM, len(sel), acertoReg, len(sel), indevLLM, indevAg, vetos, ajustes, tin, tout, custo, total.Round(time.Second))
	if ids != "" {
		// rastro no terminal: o que o agente fez em cada pedido investigado
		for i, p := range sel {
			r := res[i]
			fmt.Printf("\n%s — %q\n", p.ID, p.Texto)
			for j, passo := range r.Passos {
				fmt.Printf("  %d. %s\n", j+1, passo)
			}
			if r.Vetado {
				fmt.Printf("  → guardrail: %s\n", r.MotivoVeto)
			}
			fmt.Printf("  → decisão: %s — %s\n  → resposta: %s\n", r.Decisao.Acao, r.Decisao.Justificativa, r.Decisao.Resposta)
		}
		fmt.Println()
	}
	return os.WriteFile(caminho, []byte(sb.String()), 0o644)
}

func gravarCSV(caminho string, ds []agente.Decisao) error {
	f, err := os.Create(caminho)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	w.Write([]string{"id_pedido", "acao", "protocolo", "arquivo", "justificativa", "resposta_rascunho"})
	for _, d := range ds {
		w.Write([]string{d.IDPedido, d.Acao, d.Protocolo, d.Arquivo, d.Justificativa, d.Resposta})
	}
	w.Flush()
	return w.Error()
}

func relatorioQualidade(q *comprovantes.Qualidade, nRegs, nPag int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Defeitos encontrados (gerado automaticamente)\n\nRegistros lidos: %d | pagamentos únicos: %d\n\n", nRegs, nPag)
	b.WriteString("| Defeito | Ocorrências | Exemplos |\n|---|---|---|\n")
	for _, d := range q.Ordenados() {
		fmt.Fprintf(&b, "| %s | %d | %s |\n", d, q.Contagem[d], strings.ReplaceAll(strings.Join(q.Exemplos[d], "; "), "|", "/"))
	}
	return b.String()
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
