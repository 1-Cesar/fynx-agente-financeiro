package comprovantes

import (
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"fynx/internal/tratamento/normaliza"
	"fynx/internal/tratamento/xlsx"
)

// ---------- XML ----------

type xmlV1 struct {
	SegundaVia *struct {
		EmitidoEm string `xml:"emitidoEm,attr"`
	} `xml:"segundaVia"`
	Protocolo  string `xml:"protocolo"`
	Data       string `xml:"dataPagamento"`
	Valor      string `xml:"valor"`
	Tipo       string `xml:"tipo"`
	Favorecido struct {
		Nome string `xml:"nome"`
		CNPJ string `xml:"cnpj"`
	} `xml:"favorecido"`
	Conta *struct {
		Banco   string `xml:"banco,attr"`
		Agencia string `xml:"agencia,attr"`
		Conta   string `xml:"conta,attr"`
	} `xml:"contaDestino"`
	CodigoBarras string `xml:"codigoBarras"`
	CC           string `xml:"centroCusto"`
}

type xmlV2 struct {
	Protocolo string `xml:"protocolo,attr"`
	Data      string `xml:"data,attr"`
	Valor     string `xml:"vlr,attr"`
	Forma     string `xml:"forma,attr"`
	Via       string `xml:"via,attr"`
	Emitido   string `xml:"emitido,attr"`
	Fav       struct {
		CNPJ string `xml:"cnpj,attr"`
		Nome string `xml:",chardata"`
	} `xml:"Fav"`
	CC    string `xml:"CC"`
	Conta *struct {
		B string `xml:"b,attr"`
		A string `xml:"a,attr"`
		C string `xml:"c,attr"`
	} `xml:"Conta"`
	CodBarras string `xml:"CodBarras"`
}

var (
	reDeclEncoding = regexp.MustCompile(`encoding="[^"]*"`)
	reTagAberta    = regexp.MustCompile(`<(CC|centroCusto)>([^<]*)<([A-Za-z])`)
	reRegistroXML  = regexp.MustCompile(`(?s)<pagamento>.*?</pagamento>|<Registro\b.*?</Registro>`)
)

// escaparEComercial troca '&' solto por '&amp;' (entidades válidas são mantidas).
func escaparEComercial(s string) (string, int) {
	var b strings.Builder
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '&' {
			resto := s[i:]
			valida := false
			for _, e := range []string{"&amp;", "&lt;", "&gt;", "&quot;", "&apos;", "&#"} {
				if strings.HasPrefix(resto, e) {
					valida = true
					break
				}
			}
			if !valida {
				b.WriteString("&amp;")
				n++
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String(), n
}

// recuperarXML extrai os campos por expressão regular quando o registro está
// com tags quebradas (por exemplo, <valor> sem fechamento).
func recuperarXML(t, arquivo string) (Bruto, bool) {
	tag := func(nome string) string {
		m := regexp.MustCompile(`<` + nome + `[^>]*>([^<]*)`).FindStringSubmatch(t)
		if m == nil {
			return ""
		}
		return strings.TrimSpace(xmlUnescape(m[1]))
	}
	attr := func(el, nome string) string {
		m := regexp.MustCompile(`<` + el + `\b[^>]*\b` + nome + `="([^"]*)"`).FindStringSubmatch(t)
		if m == nil {
			return ""
		}
		return xmlUnescape(m[1])
	}
	var r Bruto
	if strings.HasPrefix(t, "<pagamento") {
		r = Bruto{Protocolo: tag("protocolo"), Data: tag("dataPagamento"), Valor: tag("valor"), Forma: tag("tipo"),
			Favorecido: tag("nome"), CNPJ: tag("cnpj"), CC: tag("centroCusto"), Via: "1", Layout: "xml_v1"}
		if b := attr("contaDestino", "banco"); b != "" {
			r.Conta = b + "/" + attr("contaDestino", "agencia") + "/" + attr("contaDestino", "conta")
		} else if c := tag("codigoBarras"); c != "" {
			r.Conta = "BOL:" + c
		}
		if strings.Contains(t, "<segundaVia") {
			r.Via, r.Emitido = "2", attr("segundaVia", "emitidoEm")
		}
	} else {
		r = Bruto{Protocolo: attr("Registro", "protocolo"), Data: attr("Registro", "data"), Valor: attr("Registro", "vlr"),
			Forma: attr("Registro", "forma"), Via: attr("Registro", "via"), Emitido: attr("Registro", "emitido"),
			Favorecido: tag("Fav"), CNPJ: attr("Fav", "cnpj"), CC: tag("CC"), Layout: "xml_v2"}
		if b := attr("Conta", "b"); b != "" {
			r.Conta = b + "/" + attr("Conta", "a") + "/" + attr("Conta", "c")
		} else if c := tag("CodBarras"); c != "" {
			r.Conta = "BOL:" + c
		}
	}
	r.Arquivo = arquivo
	return r, r.Protocolo != ""
}

func xmlUnescape(s string) string {
	return strings.NewReplacer("&amp;", "&", "&lt;", "<", "&gt;", ">", "&quot;", `"`, "&apos;", "'").Replace(s)
}

// LerXML lê os dois layouts (v1 <pagamento> e v2 <Registro>), mesmo misturados.
// Para não perder o arquivo inteiro por causa de um erro, cada registro é
// interpretado separadamente, depois de corrigir os defeitos conhecidos.
func LerXML(caminho string, q *Qualidade) ([]Bruto, error) {
	b, err := os.ReadFile(caminho)
	if err != nil {
		return nil, err
	}
	nome := filepath.Base(caminho)
	texto, latin1 := normaliza.DecodificaTexto(b)
	if latin1 {
		q.Anota("xml_codificacao_iso_8859_1", nome)
	}
	if m := reDeclEncoding.FindString(texto); m != "" && !strings.Contains(strings.ToUpper(m), "UTF-8") && !latin1 {
		q.Anota("xml_declara_iso_8859_1_mas_conteudo_utf8", nome)
	}
	texto = reDeclEncoding.ReplaceAllString(texto, `encoding="UTF-8"`)
	if t, n := escaparEComercial(texto); n > 0 {
		texto = t
		q.Anota("xml_e_comercial_sem_escape", fmt.Sprintf("%s (%d ocorrências)", nome, n))
	}
	if reTagAberta.MatchString(texto) {
		for range reTagAberta.FindAllStringIndex(texto, -1) {
			q.Anota("xml_tag_centro_custo_sem_fechamento", nome)
		}
		texto = reTagAberta.ReplaceAllString(texto, "<$1>$2</$1><$3")
	}
	var out []Bruto
	temV1, temV2 := false, false
	for _, trecho := range reRegistroXML.FindAllString(texto, -1) {
		if strings.HasPrefix(trecho, "<pagamento") {
			var v xmlV1
			if err := xml.Unmarshal([]byte(trecho), &v); err != nil {
				if r, ok := recuperarXML(trecho, nome); ok {
					q.Anota("xml_registro_malformado_recuperado_por_regex", nome+": "+err.Error())
					out = append(out, r)
				} else {
					q.Anota("xml_registro_malformado_descartado", nome+": "+err.Error())
				}
				continue
			}
			temV1 = true
			r := Bruto{Protocolo: v.Protocolo, Data: v.Data, Valor: v.Valor, Forma: v.Tipo,
				Favorecido: v.Favorecido.Nome, CNPJ: v.Favorecido.CNPJ, CC: v.CC, Via: "1",
				Arquivo: nome, Layout: "xml_v1"}
			if v.Conta != nil {
				r.Conta = v.Conta.Banco + "/" + v.Conta.Agencia + "/" + v.Conta.Conta
			} else if v.CodigoBarras != "" {
				r.Conta = "BOL:" + v.CodigoBarras
			}
			if v.SegundaVia != nil {
				r.Via, r.Emitido = "2", v.SegundaVia.EmitidoEm
			}
			out = append(out, r)
		} else {
			var v xmlV2
			if err := xml.Unmarshal([]byte(trecho), &v); err != nil {
				if r, ok := recuperarXML(trecho, nome); ok {
					q.Anota("xml_registro_malformado_recuperado_por_regex", nome+": "+err.Error())
					out = append(out, r)
				} else {
					q.Anota("xml_registro_malformado_descartado", nome+": "+err.Error())
				}
				continue
			}
			temV2 = true
			r := Bruto{Protocolo: v.Protocolo, Data: v.Data, Valor: v.Valor, Forma: v.Forma,
				Favorecido: v.Fav.Nome, CNPJ: v.Fav.CNPJ, CC: v.CC, Via: v.Via, Emitido: v.Emitido,
				Arquivo: nome, Layout: "xml_v2"}
			if v.Conta != nil {
				r.Conta = v.Conta.B + "/" + v.Conta.A + "/" + v.Conta.C
			} else if v.CodBarras != "" {
				r.Conta = "BOL:" + v.CodBarras
			}
			out = append(out, r)
		}
	}
	if temV1 && temV2 {
		q.Anota("xml_layouts_v1_e_v2_no_mesmo_arquivo", nome)
	}
	return out, nil
}

// ---------- TXT ----------

// data(8) valor em centavos(13) cnpj(14) favorecido(40) centro de custo(10) protocolo(14) forma(3) via(1)
var reLarguraFixa = regexp.MustCompile(`^(\d{8})([-\d]{13})([\d ]{14})(.*?)\s*(CC-[A-Z]+-\d{2})?\s*(PAG\d{10})\s*(PIX|TED|BOL)?\s*(\d)?$`)

var (
	reValorColado = regexp.MustCompile(`^((?:R\$ ?)?[\d.]+,\d{2})(\D.*)$`)
	reCNPJColado  = regexp.MustCompile(`^(.*?)(\d{2}\.\d{3}\.\d{3}/\d{4}-\d{2})$`)
)

// centavosParaReais converte "0000000816588" em "8165,88" (mantém o sinal).
func centavosParaReais(v string) string {
	v = strings.TrimSpace(v)
	sinal := ""
	if strings.HasPrefix(v, "-") {
		sinal, v = "-", v[1:]
	}
	v = strings.TrimLeft(v, "0")
	if v == "" {
		return "0,00"
	}
	for len(v) < 3 {
		v = "0" + v
	}
	return sinal + v[:len(v)-2] + "," + v[len(v)-2:]
}

// repararSeparadorFaltante corrige linhas ';' em que faltou um separador
// (valor colado no favorecido, ou favorecido colado no CNPJ).
func repararSeparadorFaltante(c []string) ([]string, bool) {
	if m := reValorColado.FindStringSubmatch(c[2]); m != nil {
		return append(append(append([]string{}, c[:2]...), m[1], m[2]), c[3:]...), true
	}
	if m := reCNPJColado.FindStringSubmatch(c[3]); m != nil && m[1] != "" {
		return append(append(append([]string{}, c[:3]...), m[1], m[2]), c[4:]...), true
	}
	return c, false
}

// LerTXT detecta o layout de cada linha: ';' com cabeçalho, '|' sem cabeçalho
// ou largura fixa de 103 caracteres.
func LerTXT(caminho string, q *Qualidade) ([]Bruto, error) {
	b, err := os.ReadFile(caminho)
	if err != nil {
		return nil, err
	}
	nome := filepath.Base(caminho)
	texto, latin1 := normaliza.DecodificaTexto(b)
	if latin1 {
		q.Anota("txt_codificacao_iso_8859_1", nome)
	}
	if strings.Contains(texto, "\r\n") {
		q.Anota("txt_quebra_de_linha_crlf", nome)
	}
	var out []Bruto
	for i, linha := range strings.Split(strings.ReplaceAll(texto, "\r\n", "\n"), "\n") {
		if strings.TrimSpace(linha) == "" {
			continue
		}
		ref := fmt.Sprintf("%s:%d", nome, i+1)
		switch {
		case strings.HasPrefix(strings.ToLower(linha), "protocolo;"):
			continue // cabeçalho
		case strings.HasPrefix(strings.ToUpper(linha), "TOTAL"):
			q.Anota("txt_linha_de_total_ignorada", ref)
			continue
		case strings.Count(linha, ";") >= 5:
			c := strings.Split(linha, ";")
			if len(c) == 8 {
				if r, ok := repararSeparadorFaltante(c); ok {
					q.Anota("txt_separador_faltante_reparado", ref)
					c = r
				}
			}
			if len(c) != 9 {
				q.Anota("txt_ponto_e_virgula_colunas_erradas_descartada", ref)
				continue
			}
			out = append(out, Bruto{Protocolo: c[0], Data: c[1], Valor: c[2], Favorecido: c[3], CNPJ: c[4],
				CC: c[5], Forma: c[6], Conta: c[7], Via: c[8], Arquivo: nome, Layout: "txt_ponto_e_virgula"})
		case strings.Count(linha, "|") >= 5:
			c := strings.Split(linha, "|")
			if len(c) == 10 && strings.TrimSpace(c[1]) == "" {
				q.Anota("txt_pipe_campo_vazio_extra_removido", ref)
				c = append(c[:1], c[2:]...)
			}
			if len(c) != 9 {
				q.Anota("txt_pipe_colunas_erradas_descartada", ref)
				continue
			}
			out = append(out, Bruto{Data: c[0], Favorecido: c[1], CNPJ: c[2], Valor: c[3], Forma: c[4],
				CC: c[5], Protocolo: c[6], Via: c[7], Conta: c[8], Arquivo: nome, Layout: "txt_pipe"})
		default:
			r := []rune(strings.TrimRight(linha, "\r"))
			var d, v, cnpj, fav, cc, proto, forma, via string
			if len(r) == 103 {
				campo := func(a, b int) string { return strings.TrimSpace(string(r[a:b])) }
				d, v, cnpj, fav, cc, proto, forma, via = campo(0, 8), campo(8, 21), campo(21, 35), campo(35, 75),
					campo(75, 85), campo(85, 99), campo(99, 102), campo(102, 103)
			} else {
				q.Anota("txt_largura_fixa_tamanho_diferente_de_103", ref)
				m := reLarguraFixa.FindStringSubmatch(strings.TrimRight(linha, " "))
				if m == nil {
					q.Anota("txt_largura_fixa_ilegivel_descartada", ref)
					continue
				}
				d, v, cnpj, fav, cc, proto, forma, via = m[1], m[2], m[3], strings.TrimSpace(m[4]), m[5], m[6], m[7], m[8]
			}
			out = append(out, Bruto{Data: d, Valor: centavosParaReais(v), CNPJ: cnpj, Favorecido: fav,
				CC: cc, Protocolo: proto, Forma: forma, Via: via, Arquivo: nome, Layout: "txt_largura_fixa"})
		}
	}
	return out, nil
}

// ---------- Excel ----------

// sinônimos de cabeçalho encontrados nas planilhas
var colunasExcel = map[string]string{
	"protocolo": "protocolo", "id": "protocolo",
	"data": "data", "dt pagamento": "data", "data pgto": "data",
	"valor": "valor", "valor r": "valor", "vlr": "valor",
	"favorecido": "favorecido", "fornecedor": "favorecido", "razao social": "favorecido",
	"cnpj": "cnpj", "cnpj cpf": "cnpj",
	"centro de custo": "cc", "c custo": "cc", "cc": "cc",
	"forma": "forma", "meio de pagamento": "forma", "tipo": "forma",
	"conta destino": "conta", "dados bancarios": "conta", "destino": "conta",
	"via": "via", "emissao": "via",
}

func chaveCabecalho(s string) string {
	s = normaliza.SemAcento(strings.ToLower(s))
	s = strings.NewReplacer("_", " ", ".", " ", "/", " ", "(", " ", ")", " ", "$", " ").Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

// LerExcel procura em cada aba a linha de cabeçalho e mapeia as colunas pelo nome.
func LerExcel(caminho string, q *Qualidade) ([]Bruto, error) {
	abas, err := xlsx.Ler(caminho)
	if err != nil {
		return nil, err
	}
	nome := filepath.Base(caminho)
	if strings.Contains(strings.ToLower(nome), "cópia") || strings.Contains(strings.ToLower(nome), "copia") {
		q.Anota("excel_arquivo_copia", nome)
	}
	var out []Bruto
	for _, aba := range abas {
		ref := nome + " / aba " + aba.Nome
		cab, mapa := -1, map[string]int{}
		for i := 0; i < len(aba.Linhas) && i < 20; i++ {
			m := map[string]int{}
			for j, c := range aba.Linhas[i] {
				if campo, ok := colunasExcel[chaveCabecalho(c)]; ok {
					m[campo] = j
				}
			}
			if len(m) >= 7 {
				cab, mapa = i, m
				break
			}
		}
		if cab < 0 {
			q.Anota("excel_aba_sem_cabecalho_ignorada", ref)
			continue
		}
		if cab > 0 {
			q.Anota("excel_cabecalho_fora_da_primeira_linha", ref)
		}
		if mapa["protocolo"] != 0 || mapa["data"] != 1 {
			q.Anota("excel_colunas_fora_de_ordem", ref)
		}
		get := func(l []string, campo string) string {
			j, ok := mapa[campo]
			if !ok || j >= len(l) {
				return ""
			}
			return l[j]
		}
		for _, l := range aba.Linhas[cab+1:] {
			vazia := true
			for _, c := range l {
				if strings.TrimSpace(c) != "" {
					vazia = false
					break
				}
			}
			if vazia {
				continue
			}
			linhaTxt := strings.ToUpper(strings.Join(l, " "))
			if strings.Contains(linhaTxt, "TOTAL") {
				q.Anota("excel_linha_de_total_ignorada", ref)
				continue
			}
			if _, ok := colunasExcel[chaveCabecalho(get(l, "protocolo"))]; ok {
				q.Anota("excel_cabecalho_repetido", ref)
				continue
			}
			out = append(out, Bruto{Protocolo: get(l, "protocolo"), Data: get(l, "data"), Valor: get(l, "valor"),
				Favorecido: get(l, "favorecido"), CNPJ: get(l, "cnpj"), CC: get(l, "cc"), Forma: get(l, "forma"),
				Conta: get(l, "conta"), Via: get(l, "via"), Arquivo: nome, Layout: "excel"})
		}
	}
	return out, nil
}

// ---------- Carga ----------

// CarregarTodos lê a pasta comprovantes/ (subpastas xml, txt, excel) e normaliza tudo.
func CarregarTodos(pasta string, q *Qualidade) ([]Registro, error) {
	var brutos []Bruto
	leitores := []struct {
		sub, ext string
		fn       func(string, *Qualidade) ([]Bruto, error)
	}{{"xml", ".xml", LerXML}, {"txt", ".txt", LerTXT}, {"excel", ".xlsx", LerExcel}}
	for _, l := range leitores {
		arqs, _ := filepath.Glob(filepath.Join(pasta, l.sub, "*"+l.ext))
		sort.Strings(arqs)
		if len(arqs) == 0 {
			return nil, fmt.Errorf("nenhum arquivo %s em %s", l.ext, filepath.Join(pasta, l.sub))
		}
		for _, a := range arqs {
			b, err := l.fn(a, q)
			if err != nil {
				q.Anota("arquivo_ilegivel", filepath.Base(a)+": "+err.Error())
				continue
			}
			brutos = append(brutos, b...)
		}
	}
	regs := make([]Registro, 0, len(brutos))
	for _, b := range brutos {
		regs = append(regs, Normalizar(b, q))
	}
	return regs, nil
}
