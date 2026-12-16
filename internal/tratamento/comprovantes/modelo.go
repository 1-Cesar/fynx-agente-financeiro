// Package comprovantes lê os comprovantes de pagamento das três origens
// (XML, TXT e Excel), normaliza os campos e registra os defeitos encontrados.
package comprovantes

import (
	"sort"
	"strings"
	"sync"
	"time"

	"fynx/internal/tratamento/normaliza"
)

// Bruto é um registro como veio do arquivo, ainda sem tratamento.
type Bruto struct {
	Protocolo, Data, Valor, Favorecido, CNPJ, CC, Forma, Conta, Via, Emitido string
	Arquivo, Layout                                                          string
}

// Registro é um comprovante já normalizado.
type Registro struct {
	Protocolo  string
	Data       time.Time
	TemData    bool
	Centavos   int64
	TemValor   bool
	Favorecido string
	CNPJ       string // só dígitos
	CC         string
	Forma      string // PIX, TED ou BOLETO
	Conta      string // conta de destino ou código de barras, como veio
	Via        int
	Emitido    time.Time
	Arquivo    string
	Layout     string
	Defeitos   []string
}

// Qualidade conta os defeitos encontrados e guarda exemplos para o relatório.
type Qualidade struct {
	mu       sync.Mutex
	Contagem map[string]int
	Exemplos map[string][]string
}

func NovaQualidade() *Qualidade {
	return &Qualidade{Contagem: map[string]int{}, Exemplos: map[string][]string{}}
}

// Anota registra uma ocorrência de defeito com um exemplo (até 3 por defeito).
func (q *Qualidade) Anota(defeito, exemplo string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.Contagem[defeito]++
	if len(q.Exemplos[defeito]) < 3 && exemplo != "" {
		q.Exemplos[defeito] = append(q.Exemplos[defeito], exemplo)
	}
}

// Ordenados devolve os defeitos do mais para o menos frequente.
func (q *Qualidade) Ordenados() []string {
	k := make([]string, 0, len(q.Contagem))
	for d := range q.Contagem {
		k = append(k, d)
	}
	sort.Slice(k, func(i, j int) bool {
		if q.Contagem[k[i]] != q.Contagem[k[j]] {
			return q.Contagem[k[i]] > q.Contagem[k[j]]
		}
		return k[i] < k[j]
	})
	return k
}

// Normalizar converte um registro bruto e anota os defeitos.
func Normalizar(b Bruto, q *Qualidade) Registro {
	r := Registro{Arquivo: b.Arquivo, Layout: b.Layout, Favorecido: strings.TrimSpace(b.Favorecido), Conta: strings.TrimSpace(b.Conta)}
	ref := b.Arquivo + " " + b.Protocolo
	marca := func(d string) {
		r.Defeitos = append(r.Defeitos, d)
		q.Anota(d, ref)
	}

	if strings.TrimSpace(b.Protocolo) == "" {
		marca("protocolo_ausente")
	} else if p, ok := normaliza.Protocolo(b.Protocolo); ok {
		r.Protocolo = p
	} else {
		r.Protocolo = p
		marca("protocolo_fora_do_padrao")
	}

	if d, ok, corrigido, invertida := normaliza.DataDetalhada(b.Data); ok {
		r.Data, r.TemData = d, true
		if corrigido {
			marca("data_ano_errado_corrigido_para_2026")
		}
		if invertida {
			marca("data_dia_mes_invertidos_corrigida")
		}
	} else if strings.TrimSpace(b.Data) == "" {
		marca("data_ausente")
	} else {
		marca("data_invalida")
	}

	if strings.TrimSpace(b.Valor) == "" {
		marca("valor_ausente")
	} else if c, ok := normaliza.Centavos(b.Valor); ok {
		r.Centavos, r.TemValor = c, true
		if c <= 0 {
			r.TemValor = false
			marca("valor_zerado_ou_negativo")
		}
	} else {
		marca("valor_invalido")
	}

	if strings.ContainsAny(b.CNPJ, "Oo") {
		marca("cnpj_letra_O_no_lugar_de_zero_corrigido")
	}
	r.CNPJ = normaliza.CNPJ(b.CNPJ)
	if r.CNPJ == "" {
		marca("cnpj_ausente")
	} else if len(r.CNPJ) != 14 {
		marca("cnpj_tamanho_invalido")
	}

	cc, corrigido := normaliza.CentroCusto(b.CC)
	r.CC = cc
	if corrigido {
		marca("centro_custo_fora_do_padrao_corrigido")
	}
	if r.CC == "" {
		marca("centro_custo_ausente")
	}

	r.Forma = normaliza.Forma(b.Forma)
	if r.Forma == "" {
		if strings.TrimSpace(b.Forma) == "" {
			marca("forma_ausente")
		} else {
			marca("forma_desconhecida")
		}
	}

	r.Via = normaliza.Via(b.Via)
	if d, ok, _ := normaliza.Data(b.Emitido); ok {
		r.Emitido = d
	}
	if r.Favorecido == "" {
		marca("favorecido_ausente")
	}
	return r
}
