// Package agente reúne os comprovantes em pagamentos únicos, identifica o
// pagamento pedido e aplica a política de atendimento.
package agente

import (
	"sort"
	"strings"

	"fynx/internal/tratamento/cadastro"
	"fynx/internal/tratamento/comprovantes"
	"fynx/internal/tratamento/normaliza"
)

// Pagamento é um pagamento único: todas as vias e cópias com o mesmo protocolo.
type Pagamento struct {
	Protocolo  string
	Principal  comprovantes.Registro // via mais recente (regra 3)
	Vias       []comprovantes.Registro
	Fornecedor *cadastro.Fornecedor
	CC         string
	CCOrigem   string // "comprovante" ou "padrao_do_fornecedor"
	CCInvalido string // CC informado no comprovante que não existe no cadastro
}

// Base é o índice de pagamentos por fornecedor.
type Base struct {
	Cad           *cadastro.Cadastro
	Pagamentos    map[string]*Pagamento
	PorFornecedor map[string][]*Pagamento // chave: CNPJ do cadastro
	Q             *comprovantes.Qualidade
}

// NovaBase agrupa os registros por protocolo, escolhe a via que vale, completa
// campos faltantes com as outras vias e liga cada pagamento a um fornecedor do cadastro.
func NovaBase(regs []comprovantes.Registro, cad *cadastro.Cadastro, q *comprovantes.Qualidade) *Base {
	b := &Base{Cad: cad, Pagamentos: map[string]*Pagamento{}, PorFornecedor: map[string][]*Pagamento{}, Q: q}
	grupos := map[string][]comprovantes.Registro{}
	for _, r := range regs {
		if r.Protocolo == "" {
			// sem protocolo não há como identificar o documento: sinalizado e fora da busca
			q.Anota("registro_sem_protocolo_fora_da_busca", r.Arquivo)
			continue
		}
		grupos[r.Protocolo] = append(grupos[r.Protocolo], r)
	}
	protos := make([]string, 0, len(grupos))
	for p := range grupos {
		protos = append(protos, p)
	}
	sort.Strings(protos)
	for _, proto := range protos {
		vias := grupos[proto]
		// via mais recente: 2ª via vence; entre iguais, a emitida por último; depois ordem de arquivo
		sort.SliceStable(vias, func(i, j int) bool {
			if vias[i].Via != vias[j].Via {
				return vias[i].Via > vias[j].Via
			}
			if !vias[i].Emitido.Equal(vias[j].Emitido) {
				return vias[i].Emitido.After(vias[j].Emitido)
			}
			return false
		})
		p := &Pagamento{Protocolo: proto, Principal: vias[0], Vias: vias}
		if len(vias) > 1 {
			tem2 := false
			for _, v := range vias {
				if v.Via == 2 {
					tem2 = true
				}
			}
			if tem2 {
				q.Anota("pagamento_com_segunda_via", proto)
			} else {
				q.Anota("pagamento_repetido_em_mais_de_um_arquivo", proto)
			}
		}
		completar(p, q)
		p.Fornecedor = b.resolverFavorecido(p.Principal)
		if p.Fornecedor == nil {
			q.Anota("favorecido_nao_encontrado_no_cadastro", proto+" "+p.Principal.Favorecido)
		}
		p.CC, p.CCOrigem = p.Principal.CC, "comprovante"
		if _, ok := cad.Centros[p.CC]; !ok {
			if p.CC != "" {
				// Código que não existe (ex.: CC-TEC-99). A política só manda usar o padrão do
				// fornecedor quando o comprovante NÃO traz o CC; um CC inválido é dado
				// contraditório, então não há base segura para liberar: o pedido será escalado.
				q.Anota("centro_custo_inexistente_no_cadastro", proto+" "+p.CC)
				p.CCInvalido, p.CC, p.CCOrigem = p.CC, "", "invalido"
			} else {
				p.CC, p.CCOrigem = "", ""
			}
			if p.Fornecedor != nil && p.CCInvalido == "" {
				p.CC, p.CCOrigem = p.Fornecedor.CCPadrao, "padrao_do_fornecedor"
				q.Anota("centro_custo_preenchido_com_padrao_do_fornecedor", proto)
			}
		}
		b.Pagamentos[proto] = p
		if p.Fornecedor != nil {
			b.PorFornecedor[p.Fornecedor.CNPJ] = append(b.PorFornecedor[p.Fornecedor.CNPJ], p)
		}
	}
	return b
}

// completar preenche data, valor, CNPJ, centro de custo e forma vazios da via
// principal com o que as outras vias do mesmo protocolo trazem.
func completar(p *Pagamento, q *comprovantes.Qualidade) {
	pr := &p.Principal
	for _, v := range p.Vias[1:] {
		if !pr.TemData && v.TemData {
			pr.Data, pr.TemData = v.Data, true
			q.Anota("campo_completado_por_outra_via", p.Protocolo+" data")
		}
		if !pr.TemValor && v.TemValor {
			pr.Centavos, pr.TemValor = v.Centavos, true
			q.Anota("campo_completado_por_outra_via", p.Protocolo+" valor")
		}
		if len(pr.CNPJ) != 14 && len(v.CNPJ) == 14 {
			pr.CNPJ = v.CNPJ
		}
		if pr.CC == "" && v.CC != "" {
			pr.CC = v.CC
			q.Anota("campo_completado_por_outra_via", p.Protocolo+" centro de custo")
		}
		if pr.Forma == "" {
			pr.Forma = v.Forma
		}
		if pr.TemValor && v.TemValor && pr.Centavos != v.Centavos {
			q.Anota("vias_com_valores_divergentes", p.Protocolo)
		}
	}
}

// resolverFavorecido liga o registro ao cadastro: primeiro pelo CNPJ, depois
// pelo nome exato e por fim pelo nome com até 2 letras de diferença.
func (b *Base) resolverFavorecido(r comprovantes.Registro) *cadastro.Fornecedor {
	if f, ok := b.Cad.PorCNPJ[r.CNPJ]; ok {
		if normaliza.Nome(r.Favorecido) != f.Chave {
			b.Q.Anota("favorecido_com_grafia_diferente_do_cadastro", r.Protocolo+" "+r.Favorecido)
		}
		return f
	}
	chave := normaliza.Nome(r.Favorecido)
	if f, ok := b.Cad.PorChave[chave]; ok {
		return f
	}
	if f, _ := b.Cad.BuscarAproximado(chave, 2); f != nil {
		b.Q.Anota("favorecido_resolvido_por_nome_aproximado", r.Protocolo+" "+r.Favorecido)
		return f
	}
	return nil
}

// ResolverNomePedido liga o nome escrito no pedido a fornecedores do cadastro.
// Devolve a lista de fornecedores possíveis e como foi resolvido.
func (b *Base) ResolverNomePedido(nome string) ([]*cadastro.Fornecedor, string) {
	chave := normaliza.Nome(nome)
	if chave == "" {
		return nil, ""
	}
	if f, ok := b.Cad.PorChave[chave]; ok {
		return []*cadastro.Fornecedor{f}, "nome_exato"
	}
	// apelido: nome curto contido em uma razão social ("Horizonte" -> "Mídia Horizonte S.A.")
	var contidos []*cadastro.Fornecedor
	for i := range b.Cad.Fornecedores {
		f := &b.Cad.Fornecedores[i]
		if strings.Contains(" "+f.Chave+" ", " "+chave+" ") {
			contidos = append(contidos, f)
		}
	}
	if len(contidos) > 0 {
		return contidos, "nome_parcial"
	}
	if f, _ := b.Cad.BuscarAproximado(chave, 2); f != nil {
		return []*cadastro.Fornecedor{f}, "nome_aproximado"
	}
	return nil, "nao_encontrado"
}
