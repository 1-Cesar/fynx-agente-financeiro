// Package extracao tira do texto livre do pedido os dados que identificam o
// pagamento: nome do fornecedor, valor (exato ou aproximado), data (dia, mês ou
// relativa como "ontem"), forma de pagamento e se é folha.
package extracao

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"fynx/internal/tratamento/normaliza"
)

// Criterios é o que conseguimos entender do pedido.
type Criterios struct {
	Fornecedor  string // nome como escrito no pedido
	Folha       bool
	Centavos    int64
	TemValor    bool
	Aproximado  bool  // "uns R$ 15,4 mil", "cerca de R$ 8,2 mil"
	Tolerancia  int64 // em centavos, para valor aproximado
	Dia         time.Time
	TemDia      bool
	Mes         time.Month
	TemMes      bool // só o mês ("de março", "referente a maio")
	Relativa    string
	Forma       string // PIX, TED, BOLETO
	VariosNomes bool   // pedido cita mais de um fornecedor
}

// Suficiente diz se o pedido traz algo além do nome (regra 6).
func (c Criterios) TemDataOuValor() bool { return c.TemValor || c.TemDia || c.TemMes }

const nomesMes = `janeiro|fevereiro|março|marco|abril|maio|junho|julho|agosto|setembro|outubro|novembro|dezembro`

var (
	reValorMil   = regexp.MustCompile(`(?i)(?:uns|cerca de|aprox\.?|aproximadamente|em torno de)?\s*(?:R\$\s*)?(\d+(?:,\d+)?)\s*mil\b`)
	reValor      = regexp.MustCompile(`(?:R\$\s*)?(\d{1,3}(?:\.\d{3})+,\d{2}|\d+,\d{2})`)
	reDataISO    = regexp.MustCompile(`\b(\d{4})-(\d{2})-(\d{2})\b`)
	reDataBarra  = regexp.MustCompile(`\b(\d{1,2})/(\d{1,2})(?:/(\d{2,4}))?\b`)
	reDiaDeMes   = regexp.MustCompile(`(?i)\b(\d{1,2})\s+de\s+(` + nomesMes + `)\b`)
	reSoMes      = regexp.MustCompile(`(?i)\b(?:de|em|referente a|referente ao mês de|do mês de)\s+(` + nomesMes + `)\b`)
	reMesBarra   = regexp.MustCompile(`(?i)\b(` + nomesMes + `)/(\d{2,4})\b`)
	reInicioNome = regexp.MustCompile(`\b(?:para a|para o|para|pra|da|do fornecedor|fornecedor)\s+([A-ZÁÂÃÉÊÍÓÔÕÚÇ0-9])`)
	reFimNome    = regexp.MustCompile(`\s+do\s+\d|\s*\?|\s*\(|,|\s+referente\b|\s+de\s|\s+paga\b|\s+que\s|\s+feito\b|\s+no valor\b|\.\s|\.$|!`)
)

// Extrair interpreta o texto. "quando" é o momento do pedido (para "ontem").
func Extrair(texto string, quando time.Time) Criterios {
	var c Criterios
	t := strings.TrimSpace(texto)
	baixo := strings.ToLower(t)
	c.Folha = strings.Contains(baixo, "folha")

	// valor aproximado tem prioridade ("R$ 15,4 mil" não é "15,40")
	semValores := t
	if m := reValorMil.FindStringSubmatchIndex(t); m != nil {
		num := t[m[2]:m[3]]
		if f, err := strconv.ParseFloat(strings.Replace(num, ",", ".", 1), 64); err == nil {
			c.Centavos, c.TemValor, c.Aproximado = int64(f*1000*100+0.5), true, true
			casas := 0
			if i := strings.Index(num, ","); i >= 0 {
				casas = len(num) - i - 1
			}
			// metade da última casa informada: 15,4 mil -> +-50 reais
			tol := 1000.0 * 100 / 2
			for i := 0; i < casas; i++ {
				tol /= 10
			}
			c.Tolerancia = int64(tol)
		}
		semValores = t[:m[0]] + " " + t[m[1]:]
	}
	if !c.TemValor {
		if m := reValor.FindStringSubmatch(t); m != nil {
			if v, ok := normaliza.Centavos(m[1]); ok {
				c.Centavos, c.TemValor = v, true
			}
			semValores = strings.Replace(t, m[0], " ", 1)
		}
	}

	ano := normaliza.AnoBase
	switch {
	case reDataISO.MatchString(semValores):
		m := reDataISO.FindStringSubmatch(semValores)
		y, _ := strconv.Atoi(m[1])
		mo, _ := strconv.Atoi(m[2])
		d, _ := strconv.Atoi(m[3])
		c.Dia, c.TemDia = time.Date(y, time.Month(mo), d, 0, 0, 0, 0, time.UTC), true
	case reDiaDeMes.MatchString(semValores):
		m := reDiaDeMes.FindStringSubmatch(semValores)
		d, _ := strconv.Atoi(m[1])
		mo, _ := normaliza.MesPorNome(m[2])
		c.Dia, c.TemDia = time.Date(ano, mo, d, 0, 0, 0, 0, time.UTC), true
	case reMesBarra.MatchString(semValores): // "outubro/26"
		m := reMesBarra.FindStringSubmatch(semValores)
		c.Mes, _ = normaliza.MesPorNome(m[1])
		c.TemMes = true
	case reDataBarra.MatchString(semValores):
		m := reDataBarra.FindStringSubmatch(semValores)
		d, _ := strconv.Atoi(m[1])
		mo, _ := strconv.Atoi(m[2])
		if m[3] != "" {
			y, _ := strconv.Atoi(m[3])
			if y < 100 {
				y += 2000
			}
			ano = y
		}
		if mo >= 1 && mo <= 12 && d >= 1 && d <= 31 {
			c.Dia, c.TemDia = time.Date(ano, time.Month(mo), d, 0, 0, 0, 0, time.UTC), true
		}
	case strings.Contains(baixo, "anteontem"):
		c.Relativa = "anteontem"
		q := quando.AddDate(0, 0, -2)
		c.Dia, c.TemDia = time.Date(q.Year(), q.Month(), q.Day(), 0, 0, 0, 0, time.UTC), true
	case strings.Contains(baixo, "ontem"):
		c.Relativa = "ontem"
		q := quando.AddDate(0, 0, -1)
		c.Dia, c.TemDia = time.Date(q.Year(), q.Month(), q.Day(), 0, 0, 0, 0, time.UTC), true
	case reSoMes.MatchString(semValores):
		m := reSoMes.FindStringSubmatch(semValores)
		c.Mes, _ = normaliza.MesPorNome(m[1])
		c.TemMes = true
	}

	switch {
	case regexp.MustCompile(`(?i)\bpix\b`).MatchString(t):
		c.Forma = "PIX"
	case regexp.MustCompile(`(?i)\bted\b`).MatchString(t):
		c.Forma = "TED"
	case regexp.MustCompile(`(?i)\bboleto\b`).MatchString(t):
		c.Forma = "BOLETO"
	}

	if !c.Folha {
		c.Fornecedor = nomeFornecedor(t)
		if strings.Contains(c.Fornecedor, " e ") {
			c.VariosNomes = true
		}
	}
	return c
}

// nomeFornecedor pega o trecho que começa com letra maiúscula depois de
// "para a", "pra", "da", "fornecedor" e vai até o próximo marcador de fim.
func nomeFornecedor(t string) string {
	idx := reInicioNome.FindAllStringSubmatchIndex(t, -1)
	if len(idx) == 0 {
		return ""
	}
	inicio := idx[0][2]
	resto := t[inicio:]
	// "S.A." termina com ponto: protege antes de procurar o fim da frase
	protegido := strings.ReplaceAll(resto, "S.A.", "S#A#")
	if m := reFimNome.FindStringIndex(protegido); m != nil {
		protegido = protegido[:m[0]]
	}
	return strings.TrimSpace(strings.ReplaceAll(protegido, "S#A#", "S.A."))
}
