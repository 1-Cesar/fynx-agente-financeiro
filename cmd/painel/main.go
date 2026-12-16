// Comando painel: tela de demonstração do Fynx no navegador.
//
// Sobe uma página só no próprio computador (127.0.0.1). Arraste a pasta base_candidato
// (ou o base_candidato.zip) e o Fynx atende os pedidos ali mesmo: triagem, esforço rápido,
// raciocínio do LLM nos casos difíceis (até o limite escolhido na tela) e conferência no
// gabarito. A chave de API fica só neste processo e nunca vai para o navegador.
package main

import (
	"archive/zip"
	_ "embed"
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"fynx/internal/agente"
	"fynx/internal/agente/llm"
	"fynx/internal/avaliacao"
	"fynx/internal/tratamento/cadastro"
	"fynx/internal/tratamento/comprovantes"
	"fynx/internal/tratamento/normaliza"
	"fynx/internal/tratamento/pedidos"
)

//go:embed index.html
var pagina []byte

//go:embed logo.png
var logo []byte

// esforço dos pedidos difíceis que ficaram fora do limite escolhido na tela
const (
	esforcoForaDoLimite = "rapido_fora_do_limite"
	esforcoLLMDesligado = "rapido_llm_desligado" // há chave, mas a execução foi pedida sem o LLM
)

func main() {
	porta := flag.Int("porta", 8080, "porta da tela (só no próprio computador)")
	baseLocal := flag.String("base", "data/base_candidato", "base já descompactada, oferecida na tela como alternativa a arrastar os arquivos")
	abrir := flag.Bool("abrir", true, "abre o navegador ao iniciar")
	flag.Parse()

	tmp, err := os.MkdirTemp("", "fynx-painel-")
	if err != nil {
		log.Fatal(err)
	}
	s := &servidor{tmp: tmp, chave: os.Getenv("ANTHROPIC_API_KEY"), modelo: os.Getenv("LLM_MODELO")}
	if ok, _ := baseValida(*baseLocal); ok {
		s.baseLocal, _ = filepath.Abs(*baseLocal)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", s.inicio)
	mux.HandleFunc("/logo.png", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Write(logo)
	})
	mux.HandleFunc("/api/estado", s.estado)
	mux.HandleFunc("/api/enviar", s.enviar)
	mux.HandleFunc("/api/usar-local", s.usarLocal)
	mux.HandleFunc("/api/executar", s.executar)
	mux.HandleFunc("/api/pedidos", s.listarPedidos)
	mux.HandleFunc("/api/predicoes.csv", s.baixarPredicoes)

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", *porta))
	if err != nil {
		log.Fatal(err)
	}
	url := fmt.Sprintf("http://localhost:%d", *porta)
	if s.chave != "" {
		log.Printf("Fynx | tela em %s | esforço de raciocínio disponível (ANTHROPIC_API_KEY definida)", url)
	} else {
		log.Printf("Fynx | tela em %s | ANTHROPIC_API_KEY não definida: os pedidos difíceis usam o esforço rápido", url)
	}
	log.Printf("Ctrl+C encerra e apaga os arquivos enviados para a tela")

	// Ctrl+C: apaga a cópia da base que foi enviada para a tela
	sinais := make(chan os.Signal, 1)
	signal.Notify(sinais, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sinais
		os.RemoveAll(tmp)
		os.Exit(0)
	}()
	if *abrir {
		go abrirNavegador(url)
	}
	log.Fatal(http.Serve(ln, mux))
}

type servidor struct {
	tmp, chave, modelo string
	baseLocal          string

	mu        sync.Mutex
	base      string // pasta da base em uso
	origem    string // como a base chegou (arquivos arrastados, zip ou pasta local)
	rodando   bool
	linhas    []linha
	gabarito  map[string]bool
	ultimaRun *resumo
}

func (s *servidor) inicio(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(pagina)
}

func (s *servidor) estado(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	modelo := s.modelo
	if modelo == "" {
		modelo = "claude-haiku-5-5"
	}
	responderJSON(w, map[string]any{
		"llm":        s.chave != "",
		"modelo":     modelo,
		"baseLocal":  s.baseLocal != "",
		"baseCarreg": s.base != "",
		"origem":     s.origem,
	})
}

// enviar recebe os arquivos arrastados: vários arquivos (pasta) com o caminho de cada um,
// ou um único .zip. Guarda tudo numa pasta temporária e procura a raiz da base.
func (s *servidor) enviar(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "use POST", http.StatusMethodNotAllowed)
		return
	}
	s.mu.Lock()
	if s.rodando {
		s.mu.Unlock()
		responderErro(w, "O Fynx ainda está atendendo a base anterior. Aguarde terminar.")
		return
	}
	s.mu.Unlock()

	destino, err := os.MkdirTemp(s.tmp, "base-")
	if err != nil {
		responderErro(w, err.Error())
		return
	}
	// lê as partes em sequência: cada arquivo vem logo depois do seu caminho relativo
	mr, err := r.MultipartReader()
	if err != nil {
		responderErro(w, "Não foi possível receber os arquivos: "+err.Error())
		return
	}
	var caminho, zipSalvo, nomeZip string
	var total int64
	n := 0
	for {
		parte, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			os.RemoveAll(destino)
			responderErro(w, "Não foi possível receber os arquivos: "+err.Error())
			return
		}
		switch parte.FormName() {
		case "caminho":
			b, _ := io.ReadAll(io.LimitReader(parte, 4096))
			caminho = string(b)
		case "arquivos":
			nome := caminho
			if nome == "" {
				nome = parte.FileName()
			}
			caminho = ""
			alvo, ok := caminhoSeguro(destino, nome)
			if !ok {
				break
			}
			escritos, err := salvarParte(parte, alvo, limiteEnvio-total)
			total += escritos
			if err != nil {
				os.RemoveAll(destino)
				responderErro(w, "Falha ao gravar "+nome+": "+err.Error())
				return
			}
			n++
			if strings.HasSuffix(strings.ToLower(nome), ".zip") {
				zipSalvo, nomeZip = alvo, filepath.Base(nome)
			}
		}
		parte.Close()
	}
	if n == 0 {
		os.RemoveAll(destino)
		responderErro(w, "Nenhum arquivo recebido.")
		return
	}
	origem := fmt.Sprintf("%d arquivos arrastados", n)
	if n == 1 && zipSalvo != "" {
		if err := extrairZipDeArquivo(zipSalvo, filepath.Join(destino, "zip")); err != nil {
			os.RemoveAll(destino)
			responderErro(w, "Não foi possível abrir o .zip: "+err.Error())
			return
		}
		os.Remove(zipSalvo)
		origem = nomeZip
	}

	raiz, motivo := acharBase(destino)
	if raiz == "" {
		os.RemoveAll(destino)
		responderErro(w, motivo)
		return
	}
	s.trocarBase(raiz, origem)
	responderJSON(w, map[string]any{"ok": true, "origem": origem})
}

func (s *servidor) usarLocal(w http.ResponseWriter, r *http.Request) {
	if s.baseLocal == "" {
		responderErro(w, "Não há base em data/base_candidato.")
		return
	}
	s.trocarBase(s.baseLocal, "pasta data/base_candidato")
	responderJSON(w, map[string]any{"ok": true, "origem": "pasta data/base_candidato"})
}

func (s *servidor) trocarBase(raiz, origem string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// apaga a cópia anterior enviada pela tela (nunca a pasta local do usuário)
	if s.base != "" && strings.HasPrefix(s.base, s.tmp) {
		if rel, err := filepath.Rel(s.tmp, s.base); err == nil {
			os.RemoveAll(filepath.Join(s.tmp, strings.Split(filepath.ToSlash(rel), "/")[0]))
		}
	}
	s.base, s.origem, s.linhas, s.ultimaRun = raiz, origem, nil, nil
}

// ---------- execução ----------

type linha struct {
	ID            string       `json:"id"`
	Canal         string       `json:"canal"`
	Solicitante   string       `json:"solicitante"`
	Area          string       `json:"area"`
	Texto         string       `json:"texto"`
	Acao          string       `json:"acao"`
	Esforco       string       `json:"esforco"`
	Motivo        string       `json:"motivo"`
	Protocolo     string       `json:"protocolo"`
	Arquivo       string       `json:"arquivo"`
	Justificativa string       `json:"justificativa"`
	Resposta      string       `json:"resposta"`
	Regra         string       `json:"regra"`
	Fornecedor    string       `json:"fornecedor"`
	ComoAchou     string       `json:"comoAchou"`
	Passos        []string     `json:"passos,omitempty"`
	Saidas        []string     `json:"saidas,omitempty"`
	AcaoDoLLM     string       `json:"acaoDoLLM,omitempty"`
	Vetado        bool         `json:"vetado,omitempty"`
	MotivoVeto    string       `json:"motivoVeto,omitempty"`
	Ajustes       []string     `json:"ajustes,omitempty"`
	Gabarito      string       `json:"gabarito,omitempty"`
	Segundos      float64      `json:"segundos,omitempty"`
	Comprovante   *comprovante `json:"comprovante,omitempty"`
}

// comprovante é a prévia do documento que seria anexado num envio, já com a regra 4
// aplicada: conta só com os 4 últimos dígitos e código de barras omitido.
type comprovante struct {
	Protocolo   string `json:"protocolo"`
	Favorecido  string `json:"favorecido"`
	CNPJ        string `json:"cnpj"`
	Valor       string `json:"valor"`
	Data        string `json:"data"`
	Forma       string `json:"forma"`
	Destino     string `json:"destino"`
	CentroCusto string `json:"centroCusto"`
	Area        string `json:"area"`
	Via         int    `json:"via"`
	Arquivo     string `json:"arquivo"`
}

type resumo struct {
	Pedidos      int            `json:"pedidos"`
	Acoes        map[string]int `json:"acoes"`
	Esforco      map[string]int `json:"esforco"`
	Gabarito     map[string]any `json:"gabarito,omitempty"`
	LLM          map[string]any `json:"llm,omitempty"`
	Segundos     float64        `json:"segundos"`
	SemGabarito  int            `json:"semGabarito"`
	AcoesEntrega map[string]int `json:"acoesEntrega"`
}

// emissor envia eventos ao navegador (Server-Sent Events), um de cada vez.
type emissor struct {
	mu sync.Mutex
	w  http.ResponseWriter
	f  http.Flusher
}

func (e *emissor) envia(evento string, dado any) {
	b, _ := json.Marshal(dado)
	e.mu.Lock()
	defer e.mu.Unlock()
	fmt.Fprintf(e.w, "event: %s\ndata: %s\n\n", evento, b)
	e.f.Flush()
}

func (s *servidor) executar(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming não suportado", http.StatusInternalServerError)
		return
	}
	s.mu.Lock()
	if s.base == "" {
		s.mu.Unlock()
		http.Error(w, "nenhuma base carregada", http.StatusBadRequest)
		return
	}
	if s.rodando {
		s.mu.Unlock()
		http.Error(w, "execução em andamento", http.StatusConflict)
		return
	}
	s.rodando = true
	base := s.base
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		s.rodando = false
		s.mu.Unlock()
	}()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	e := &emissor{w: w, f: fl}
	ctx := r.Context()
	inicio := time.Now()

	limite := -1 // -1 = todos os difíceis
	if v := r.URL.Query().Get("limite"); v != "" && v != "todos" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			limite = n
		}
	}

	falha := func(msg string, err error) {
		e.envia("erro", map[string]string{"mensagem": msg + ": " + err.Error()})
	}

	// 1. leitura
	e.envia("etapa", map[string]any{"n": 1})
	q := comprovantes.NovaQualidade()
	regs, err := comprovantes.CarregarTodos(filepath.Join(base, "comprovantes"), q)
	if err != nil {
		falha("Falha ao ler os comprovantes", err)
		return
	}
	cad, err := cadastro.Carregar(filepath.Join(base, "centros_de_custo.xlsx"))
	if err != nil {
		falha("Falha ao ler o cadastro (centros_de_custo.xlsx)", err)
		return
	}
	ps, err := pedidos.CarregarTodos(filepath.Join(base, "pedidos"))
	if err != nil {
		falha("Falha ao ler os pedidos", err)
		return
	}
	b := agente.NovaBase(regs, cad, q)
	canais := map[string]int{}
	for _, p := range ps {
		canais[p.Origem]++
	}
	var defeitos []map[string]any
	for i, d := range q.Ordenados() {
		if i == 6 {
			break
		}
		defeitos = append(defeitos, map[string]any{"nome": nomeDefeito(d), "qtd": q.Contagem[d]})
	}
	e.envia("leitura", map[string]any{
		"registros": len(regs), "pagamentos": len(b.Pagamentos), "pedidos": len(ps),
		"canais": canais, "tiposDefeito": len(q.Contagem), "defeitos": defeitos,
		"fornecedores": len(cad.Fornecedores),
	})
	gab := map[string]avaliacao.Gabarito{}
	if g, err := avaliacao.LerGabarito(filepath.Join(base, "treino", "respostas_treino.csv")); err == nil {
		gab = g
	}

	// 2. triagem
	e.envia("etapa", map[string]any{"n": 2})
	rotas := make([]string, len(ps))
	motivos := make([]string, len(ps))
	contMotivo := map[string]int{}
	var dificeis []int
	for i, p := range ps {
		rotas[i], motivos[i] = b.Triagem(p)
		contMotivo[motivos[i]]++
		if rotas[i] == agente.RotaDificil {
			dificeis = append(dificeis, i)
		}
	}
	e.envia("triagem", map[string]any{"claros": len(ps) - len(dificeis), "dificeis": len(dificeis), "motivos": contMotivo})

	// escolhe os difíceis que vão ao LLM: intercala os motivos para a demonstração mostrar variedade
	var cliente *llm.Cliente
	if s.chave != "" && limite != 0 {
		cliente = llm.Novo(s.chave, s.modelo)
	}
	escolhidos := map[int]bool{}
	if cliente != nil {
		porMotivo := map[string][]int{}
		var ordem []string
		for _, i := range dificeis {
			if _, ok := porMotivo[motivos[i]]; !ok {
				ordem = append(ordem, motivos[i])
			}
			porMotivo[motivos[i]] = append(porMotivo[motivos[i]], i)
		}
		sort.Strings(ordem)
		teto := len(dificeis)
		if limite >= 0 && limite < teto {
			teto = limite
		}
		for len(escolhidos) < teto {
			for _, m := range ordem {
				if len(porMotivo[m]) > 0 && len(escolhidos) < teto {
					escolhidos[porMotivo[m][0]] = true
					porMotivo[m] = porMotivo[m][1:]
				}
			}
		}
	}

	// 3. esforço rápido (claros e difíceis que não vão ao LLM)
	e.envia("etapa", map[string]any{"n": 3})
	at := make([]agente.Atendimento, len(ps))
	acoes := map[string]int{}
	for i, p := range ps {
		if escolhidos[i] {
			continue
		}
		at[i] = b.Atender(ctx, nil, p)
		if rotas[i] == agente.RotaDificil {
			switch {
			case cliente != nil:
				at[i].Esforco = esforcoForaDoLimite
			case s.chave != "":
				at[i].Esforco = esforcoLLMDesligado
			}
		}
		acoes[at[i].Decisao.Acao]++
	}
	e.envia("rapido", map[string]any{"atendidos": len(ps) - len(escolhidos), "acoes": acoes})

	// 4. raciocínio do LLM nos difíceis escolhidos, 4 conversas em paralelo
	e.envia("etapa", map[string]any{"n": 4, "total": len(escolhidos), "llm": cliente != nil})
	if len(escolhidos) > 0 {
		fila := make(chan int)
		var wg sync.WaitGroup
		var mu sync.Mutex
		feitos := 0
		for k := 0; k < 4; k++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := range fila {
					t0 := time.Now()
					at[i] = b.Atender(ctx, cliente, ps[i])
					l := montarLinha(b, ps[i], at[i], gab)
					l.Segundos = time.Since(t0).Seconds()
					mu.Lock()
					feitos++
					n := feitos
					mu.Unlock()
					if ctx.Err() == nil {
						custo := float64(cliente.Uso.TokensEntrada)*0.10/1e6 + float64(cliente.Uso.TokensSaida)*0.50/1e6
						e.envia("raciocinio", map[string]any{"linha": l, "feitos": n, "total": len(escolhidos),
							"custo": custo, "chamadas": cliente.Uso.Chamadas})
					}
				}
			}()
		}
		for i := range escolhidos {
			if ctx.Err() != nil {
				break
			}
			fila <- i
		}
		close(fila)
		wg.Wait()
	}
	if ctx.Err() != nil {
		return // o navegador fechou a conexão
	}

	// 5. conferência no gabarito e resumo
	e.envia("etapa", map[string]any{"n": 5})
	linhas := make([]linha, len(ps))
	var treino []agente.Decisao
	textos := map[string]string{}
	res := &resumo{Acoes: map[string]int{}, Esforco: map[string]int{}, AcoesEntrega: map[string]int{}, Pedidos: len(ps)}
	ehGab := map[string]bool{}
	for i, p := range ps {
		linhas[i] = montarLinha(b, p, at[i], gab)
		d := at[i].Decisao
		res.Acoes[d.Acao]++
		res.Esforco[at[i].Esforco]++
		textos[p.ID] = p.Texto
		if _, ok := gab[p.ID]; ok {
			treino = append(treino, d)
			ehGab[p.ID] = true
		} else {
			res.AcoesEntrega[d.Acao]++
			res.SemGabarito++
		}
	}
	if len(treino) > 0 {
		av := avaliacao.Avaliar(treino, gab, textos)
		res.Gabarito = map[string]any{"total": av.Total, "acertos": av.Acertos, "enviosIndevidos": len(av.EnviosIndevidos),
			"protocoloOK": av.ProtocoloOK, "protocoloTot": av.ProtocoloTot, "arquivoOK": av.ArquivoOK, "arquivoTot": av.ArquivoTot}
	}
	if cliente != nil {
		res.LLM = map[string]any{"chamadas": cliente.Uso.Chamadas, "falhas": cliente.Uso.Falhas,
			"custo": float64(cliente.Uso.TokensEntrada)*0.10/1e6 + float64(cliente.Uso.TokensSaida)*0.50/1e6}
	}
	res.Segundos = time.Since(inicio).Seconds()
	s.mu.Lock()
	s.linhas, s.gabarito, s.ultimaRun = linhas, ehGab, res
	s.mu.Unlock()
	e.envia("fim", res)
}

func montarLinha(b *agente.Base, p pedidos.Pedido, a agente.Atendimento, gab map[string]avaliacao.Gabarito) linha {
	d := a.Decisao
	l := linha{ID: p.ID, Canal: p.Origem, Solicitante: d.Solicitante.Nome, Area: d.Solicitante.Area, Texto: p.Texto,
		Acao: d.Acao, Esforco: a.Esforco, Motivo: a.Motivo, Protocolo: d.Protocolo, Arquivo: d.Arquivo,
		Justificativa: d.Justificativa, Resposta: d.Resposta, Regra: d.Regra, Fornecedor: d.Fornecedor, ComoAchou: d.ComoAchou}
	if l.Solicitante == "" {
		l.Solicitante = p.Nome
	}
	if a.Agente != nil {
		l.Passos, l.Saidas, l.AcaoDoLLM = a.Agente.Passos, a.Agente.Saidas, a.Agente.AcaoDoLLM
		l.Vetado, l.MotivoVeto, l.Ajustes = a.Agente.Vetado, a.Agente.MotivoVeto, a.Agente.Ajustes
	}
	if g, ok := gab[p.ID]; ok {
		l.Gabarito = g.Acao
	}
	if pg, ok := b.Pagamentos[d.Protocolo]; ok && d.Acao == agente.Enviar {
		l.Comprovante = montarComprovante(b, pg)
	}
	return l
}

func montarComprovante(b *agente.Base, pg *agente.Pagamento) *comprovante {
	r := pg.Principal
	c := &comprovante{Protocolo: pg.Protocolo, Favorecido: r.Favorecido, Forma: r.Forma, CentroCusto: pg.CC,
		Via: r.Via, Arquivo: r.Arquivo, Destino: agente.MascararDestino(r.Conta, r.Forma)}
	if pg.Fornecedor != nil {
		c.Favorecido, c.CNPJ = pg.Fornecedor.RazaoSocial, formatarCNPJ(pg.Fornecedor.CNPJ)
	}
	if r.TemValor {
		c.Valor = normaliza.FormataReais(r.Centavos)
	}
	if r.TemData {
		c.Data = r.Data.Format("02/01/2006")
	}
	if cc, ok := b.Cad.Centros[pg.CC]; ok {
		c.Area = cc.AreaDona
	}
	if c.Via < 1 {
		c.Via = 1
	}
	return c
}

func formatarCNPJ(d string) string {
	if len(d) != 14 {
		return d
	}
	return d[:2] + "." + d[2:5] + "." + d[5:8] + "/" + d[8:12] + "-" + d[12:]
}

func (s *servidor) listarPedidos(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	linhas := s.linhas
	s.mu.Unlock()
	if linhas == nil {
		responderErro(w, "Nenhum resultado ainda.")
		return
	}
	responderJSON(w, linhas)
}

// baixarPredicoes gera o predicoes.csv (pedidos sem gabarito), no formato do case.
func (s *servidor) baixarPredicoes(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	linhas, gab := s.linhas, s.gabarito
	s.mu.Unlock()
	if linhas == nil {
		http.Error(w, "nenhum resultado ainda", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="predicoes.csv"`)
	cw := csv.NewWriter(w)
	cw.Write([]string{"id_pedido", "acao", "protocolo", "arquivo", "justificativa", "resposta_rascunho"})
	for _, l := range linhas {
		if gab[l.ID] {
			continue
		}
		cw.Write([]string{l.ID, l.Acao, l.Protocolo, l.Arquivo, l.Justificativa, l.Resposta})
	}
	cw.Flush()
}

// ---------- arquivos ----------

// caminhoSeguro junta o caminho enviado à pasta de destino, recusando caminhos absolutos
// ou que tentem sair dela.
func caminhoSeguro(destino, nome string) (string, bool) {
	nome = strings.ReplaceAll(nome, "\\", "/")
	if nome == "" || strings.HasPrefix(nome, "/") || strings.Contains(nome, ":") {
		return "", false
	}
	limpo := filepath.Clean(filepath.FromSlash(nome))
	if limpo == "." || strings.HasPrefix(limpo, "..") {
		return "", false
	}
	alvo := filepath.Join(destino, limpo)
	if rel, err := filepath.Rel(destino, alvo); err != nil || strings.HasPrefix(rel, "..") {
		return "", false
	}
	return alvo, true
}

// limite de tudo o que a tela aceita receber de uma vez (a base do case tem ~40 MB)
const limiteEnvio = 2 << 30

func salvarParte(in io.Reader, alvo string, resta int64) (int64, error) {
	if err := os.MkdirAll(filepath.Dir(alvo), 0o755); err != nil {
		return 0, err
	}
	out, err := os.Create(alvo)
	if err != nil {
		return 0, err
	}
	n, err := io.Copy(out, io.LimitReader(in, resta+1))
	if err == nil && n > resta {
		err = errors.New("envio grande demais")
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	return n, err
}

func extrairZipDeArquivo(caminho, destino string) error {
	f, err := os.Open(caminho)
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	return extrairZip(f, info.Size(), destino)
}

func extrairZip(r io.ReaderAt, tamanho int64, destino string) error {
	z, err := zip.NewReader(r, tamanho)
	if err != nil {
		return err
	}
	var total int64
	for _, f := range z.File {
		if f.FileInfo().IsDir() {
			continue
		}
		alvo, ok := caminhoSeguro(destino, f.Name)
		if !ok {
			continue
		}
		total += int64(f.UncompressedSize64)
		if total > 2<<30 {
			return errors.New("conteúdo descompactado grande demais")
		}
		if err := os.MkdirAll(filepath.Dir(alvo), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.Create(alvo)
		if err != nil {
			rc.Close()
			return err
		}
		_, err = io.Copy(out, rc)
		rc.Close()
		out.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// acharBase procura, dentro do que foi enviado, a pasta que tem comprovantes/, pedidos/
// e centros_de_custo.xlsx (a raiz pode estar um ou mais níveis abaixo).
func acharBase(dir string) (string, string) {
	var achada string
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || achada != "" || !d.IsDir() {
			return nil
		}
		if ok, _ := baseValida(p); ok {
			achada = p
			return filepath.SkipAll
		}
		return nil
	})
	if achada != "" {
		return achada, ""
	}
	return "", "Não encontrei a base do case nos arquivos enviados. Arraste a pasta base_candidato inteira (com comprovantes, pedidos e centros_de_custo.xlsx) ou o base_candidato.zip."
}

func baseValida(p string) (bool, string) {
	for _, item := range []string{"comprovantes", "pedidos", "centros_de_custo.xlsx"} {
		if _, err := os.Stat(filepath.Join(p, item)); err != nil {
			return false, item
		}
	}
	return true, ""
}

// ---------- utilidades ----------

func responderJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(v)
}

func responderErro(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(map[string]any{"ok": false, "erro": msg})
}

func abrirNavegador(url string) {
	time.Sleep(300 * time.Millisecond)
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	cmd.Start()
}

// nomeDefeito deixa o nome técnico do defeito legível na tela.
func nomeDefeito(d string) string {
	t := " " + strings.ReplaceAll(d, "_", " ") + " "
	for _, r := range [][2]string{
		{"centro custo", "centro de custo"}, {" padrao ", " padrão "}, {" cnpj ", " CNPJ "}, {" xml ", " XML "},
		{" txt ", " TXT "}, {" crlf", " CRLF"}, {" invalido", " inválido"}, {" invalida", " inválida"},
		{" cabecalho", " cabeçalho"}, {" codificacao", " codificação"}, {" iso 8859 1", " ISO-8859-1"},
		{" dia mes ", " dia e mês "}, {" nao ", " não "}, {" copia", " cópia"}, {" ilegivel", " ilegível"},
	} {
		t = strings.ReplaceAll(t, r[0], r[1])
	}
	t = strings.TrimSpace(t)
	if t != "" {
		t = strings.ToUpper(t[:1]) + t[1:]
	}
	return t
}
