// Package normaliza concentra a limpeza dos campos que chegam em formatos
// diferentes de cada sistema legado (datas, valores, nomes, formas de pagamento).
package normaliza

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// AnoBase é o ano de todos os pagamentos da base (exercício 2026).
const AnoBase = 2026

var meses = map[string]time.Month{
	"jan": 1, "fev": 2, "mar": 3, "abr": 4, "mai": 5, "jun": 6,
	"jul": 7, "ago": 8, "set": 9, "out": 10, "nov": 11, "dez": 12,
}

// MesPorNome devolve o mês a partir do nome em português ("março", "mar").
func MesPorNome(s string) (time.Month, bool) {
	s = SemAcento(strings.ToLower(strings.TrimSpace(s)))
	if len(s) < 3 {
		return 0, false
	}
	m, ok := meses[s[:3]]
	return m, ok
}

// DecodificaTexto devolve o conteúdo como string UTF-8. Arquivos que não são
// UTF-8 válido são tratados como ISO-8859-1 (Latin-1), que é o caso da base.
func DecodificaTexto(b []byte) (string, bool) {
	b = []byte(strings.TrimPrefix(string(b), "\ufeff"))
	if utf8.Valid(b) {
		return string(b), false
	}
	r := make([]rune, len(b))
	for i, c := range b {
		r[i] = rune(c)
	}
	return string(r), true
}

var reSerial = regexp.MustCompile(`^\d{5}(\.\d+)?$`)

// Data interpreta as datas encontradas na base:
// 2026-01-07, 07/01/2026, 07/01/26, 07-jan-2026, 20260107 e o número de série do Excel.
// Devolve também se o ano precisou ser corrigido (ano diferente de 2026).
func Data(s string) (t time.Time, ok bool, anoCorrigido bool) {
	t, ok, anoCorrigido, _ = DataDetalhada(s)
	return
}

// DataDetalhada é como Data, mas informa também se dia e mês estavam invertidos.
func DataDetalhada(s string) (t time.Time, ok bool, anoCorrigido bool, invertida bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false, false, false
	}
	if i := strings.Index(s, " "); i > 0 && strings.Contains(s[i:], ":") {
		s = s[:i] // "2026-07-01 00:00:00"
	}
	if strings.Contains(s, "T") && len(s) > 10 {
		s = s[:10]
	}
	switch {
	case reSerial.MatchString(s): // número de série do Excel
		f, _ := strconv.ParseFloat(s, 64)
		t = time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC).AddDate(0, 0, int(f))
		ok = true
	default:
		for _, layout := range []string{"2006-01-02", "02/01/2006", "02/01/06", "20060102", "2/1/2006"} {
			if tt, err := time.Parse(layout, s); err == nil {
				t, ok = tt, true
				break
			}
		}
		if !ok { // 2026-13-07: dia e mês invertidos
			var y, a, b int
			if n, _ := fmt.Sscanf(s, "%d-%d-%d", &y, &a, &b); n == 3 && y > 1900 && a > 12 && b <= 12 {
				t, ok = time.Date(y, time.Month(b), a, 0, 0, 0, 0, time.UTC), true
				invertida = true
			}
		}
		if !ok { // 07-jan-2026
			p := strings.Split(s, "-")
			if len(p) == 3 {
				if m, okm := MesPorNome(p[1]); okm {
					d, e1 := strconv.Atoi(p[0])
					y, e2 := strconv.Atoi(p[2])
					if e1 == nil && e2 == nil {
						if y < 100 {
							y += 2000
						}
						t, ok = time.Date(y, m, d, 0, 0, 0, 0, time.UTC), true
					}
				}
			}
		}
	}
	if ok && t.Year() != AnoBase {
		// Todos os pagamentos são de 2026; outro ano é erro de digitação do sistema legado.
		t = time.Date(AnoBase, t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
		anoCorrigido = true
	}
	return t, ok, anoCorrigido, invertida
}

// Centavos converte um valor monetário em centavos. Aceita "R$ 1.234,56",
// "1234,56", "1234.56", "1.234" (milhar), número do Excel (12004.41).
func Centavos(s string) (int64, bool) {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "R$")
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, " ", "")
	if s == "" {
		return 0, false
	}
	hasComma := strings.Contains(s, ",")
	hasDot := strings.Contains(s, ".")
	switch {
	case hasComma && hasDot: // 1.234,56
		s = strings.ReplaceAll(s, ".", "")
		s = strings.Replace(s, ",", ".", 1)
	case hasComma: // 1234,56
		s = strings.Replace(s, ",", ".", 1)
	case hasDot:
		// "1234.56" é decimal; "1.234.567" é milhar.
		if strings.Count(s, ".") > 1 {
			s = strings.ReplaceAll(s, ".", "")
		}
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	return int64(math.Round(f * 100)), true
}

// SemAcento remove acentos de letras latinas.
func SemAcento(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch r {
		case 'á', 'à', 'â', 'ã', 'ä':
			r = 'a'
		case 'é', 'è', 'ê', 'ë':
			r = 'e'
		case 'í', 'ì', 'î', 'ï':
			r = 'i'
		case 'ó', 'ò', 'ô', 'õ', 'ö':
			r = 'o'
		case 'ú', 'ù', 'û', 'ü':
			r = 'u'
		case 'ç':
			r = 'c'
		case 'Á', 'À', 'Â', 'Ã', 'Ä':
			r = 'A'
		case 'É', 'È', 'Ê', 'Ë':
			r = 'E'
		case 'Í', 'Ì', 'Î', 'Ï':
			r = 'I'
		case 'Ó', 'Ò', 'Ô', 'Õ', 'Ö':
			r = 'O'
		case 'Ú', 'Ù', 'Û', 'Ü':
			r = 'U'
		case 'Ç':
			r = 'C'
		}
		b.WriteRune(r)
	}
	return b.String()
}

// Nome gera a chave de comparação de um nome de empresa: minúsculas, sem
// acento, sem pontuação e com espaços simples. "Praça Serviços S.A." -> "praca servicos sa".
func Nome(s string) string {
	s = SemAcento(strings.ToLower(s))
	var b strings.Builder
	espaco := false
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			espaco = false
		case r == '&':
			if !espaco && b.Len() > 0 {
				b.WriteByte(' ')
			}
			b.WriteString("& ")
			espaco = true
		case r == '.' || r == '\'':
			// "S.A." -> "sa"
		default:
			if !espaco && b.Len() > 0 {
				b.WriteByte(' ')
				espaco = true
			}
		}
	}
	return strings.TrimSpace(b.String())
}

// CNPJ mantém só os dígitos (a letra O digitada no lugar do zero vira 0).
func CNPJ(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r == 'O' || r == 'o' {
			r = '0'
		}
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Forma padroniza a forma de pagamento em PIX, TED ou BOLETO.
func Forma(s string) string {
	x := SemAcento(strings.ToLower(s))
	switch {
	case strings.Contains(x, "pix"):
		return "PIX"
	case strings.Contains(x, "ted") || strings.Contains(x, "transf"):
		return "TED"
	case strings.Contains(x, "bol"):
		return "BOLETO"
	}
	return ""
}

var reProtoSemHifen = regexp.MustCompile(`^PAG(\d{4})(\d{6})$`)
var reProto = regexp.MustCompile(`^PAG-\d{4}-\d{6}$`)

// Protocolo padroniza para PAG-AAAA-NNNNNN. Devolve ok=false se não reconhecer.
func Protocolo(s string) (string, bool) {
	s = strings.ToUpper(strings.TrimSpace(s))
	if reProto.MatchString(s) {
		return s, true
	}
	if m := reProtoSemHifen.FindStringSubmatch(strings.ReplaceAll(s, "-", "")); m != nil {
		return "PAG-" + m[1] + "-" + m[2], true
	}
	return s, false
}

// Via interpreta "1", "2", "1ª via", "2ª via", "2a via". Vazio vale 1.
func Via(s string) int {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "2") {
		return 2
	}
	return 1
}

// Levenshtein calcula a distância de edição entre duas strings.
func Levenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	if len(ra) == 0 {
		return len(rb)
	}
	if len(rb) == 0 {
		return len(ra)
	}
	prev := make([]int, len(rb)+1)
	cur := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			c := 1
			if ra[i-1] == rb[j-1] {
				c = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+c)
		}
		prev, cur = cur, prev
	}
	return prev[len(rb)]
}

// FormataReais escreve centavos como "R$ 1.234,56".
func FormataReais(c int64) string {
	neg := c < 0
	if neg {
		c = -c
	}
	inteiro := strconv.FormatInt(c/100, 10)
	var b strings.Builder
	for i, d := range inteiro {
		if i > 0 && (len(inteiro)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(d)
	}
	s := "R$ " + b.String() + "," + leftPad(strconv.FormatInt(c%100, 10))
	if neg {
		s = "-" + s
	}
	return s
}

func leftPad(s string) string {
	if len(s) < 2 {
		return "0" + s
	}
	return s
}

var reCC = regexp.MustCompile(`^(?:CC)?[-_ ]?([A-Z]{2,3})[-_ ]?(\d{2})$`)

// CentroCusto padroniza "CCJUR06", "JUR-06", "cc-jur-06" para "CC-JUR-06".
// Devolve se precisou corrigir o formato.
func CentroCusto(s string) (string, bool) {
	x := strings.ToUpper(strings.TrimSpace(s))
	if x == "" {
		return "", false
	}
	if m := reCC.FindStringSubmatch(x); m != nil {
		c := "CC-" + m[1] + "-" + m[2]
		return c, c != x
	}
	return x, false
}
