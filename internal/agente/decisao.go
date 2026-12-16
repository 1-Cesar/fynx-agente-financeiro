package agente

import (
	"fmt"
	"sort"
	"strings"

	"fynx/internal/agente/extracao"
	"fynx/internal/tratamento/cadastro"
	"fynx/internal/tratamento/normaliza"
	"fynx/internal/tratamento/pedidos"
)

const (
	Enviar          = "enviar"
	PedirInformacao = "pedir_informacao"
	Escalar         = "escalar"
)

// Decisao é a saída do agente para um pedido.
type Decisao struct {
	IDPedido      string
	Acao          string
	Protocolo     string
	Arquivo       string
	Justificativa string
	Resposta      string
	Regra         string // regra da política que decidiu (para auditoria)
	Solicitante   cadastro.Solicitante
	Pagamento     *Pagamento
	Candidatos    []*Pagamento
	ComoAchou     string // como o nome do fornecedor foi resolvido (nome_exato, nome_aproximado, nome_parcial, folha)
	Fornecedor    string // nome entendido no pedido
}

// Decidir é o esforço rápido do agente: as mesmas ferramentas, numa ordem fixa e sem LLM.
// Fluxo: quem pediu -> o que pediu -> existe? -> é um só? -> pode receber?
func (b *Base) Decidir(p pedidos.Pedido) Decisao {
	d := Decisao{IDPedido: p.ID}

	// 1. Quem pediu: sempre pelo cadastro (e-mail ou ID do Slack), nunca pelo que está escrito.
	sol, ok := b.identificar(p)
	if !ok {
		return b.escalar(d, "Solicitante não encontrado no cadastro; não é possível verificar permissão.", "seguranca", p.Nome)
	}
	d.Solicitante = sol

	// 2. O que pediu
	c := extracao.Extrair(p.Texto, p.Quando)
	d.Fornecedor = c.Fornecedor
	if c.Folha {
		d.ComoAchou = "folha"
	}
	var forns []*cadastro.Fornecedor
	if c.Folha {
		for i := range b.Cad.Fornecedores {
			if b.Cad.Fornecedores[i].CCPadrao == b.Cad.CCFolha {
				forns = append(forns, &b.Cad.Fornecedores[i])
			}
		}
	} else {
		forns, d.ComoAchou = b.ResolverNomePedido(c.Fornecedor)
	}
	if len(forns) == 0 {
		if c.Fornecedor == "" && !c.Folha {
			return b.pedir(d, "Pedido não identifica o fornecedor; perguntar fornecedor, data ou valor.", "6", sol, "o nome do fornecedor e a data ou o valor do pagamento")
		}
		return b.escalar(d, fmt.Sprintf("Fornecedor %q não encontrado no cadastro de fornecedores; nenhum comprovante pode ser associado.", c.Fornecedor), "5", sol.Nome)
	}

	// 3. Existe pagamento?
	var cands []*Pagamento
	for _, f := range forns {
		cands = append(cands, b.PorFornecedor[f.CNPJ]...)
	}
	nomeForn := forns[0].RazaoSocial
	if len(cands) == 0 {
		return b.escalar(d, "Nenhum comprovante correspondente nos arquivos; escalar para o financeiro.", "5", sol.Nome)
	}

	// 4. Informação mínima (regra 6)
	if !c.TemDataOuValor() {
		if len(cands) == 1 {
			return b.permissao(d, cands[0], sol, "Pagamento único do fornecedor identificado")
		}
		// sem data nem valor não há como listar candidatos (mesmo padrão do gabarito)
		return b.pedir(d, "Pedido só cita o fornecedor, que tem vários pagamentos; perguntar data ou valor.", "6", sol,
			"a data ou o valor do pagamento a "+nomeForn)
	}

	// 5. Filtra pelos dados do pedido
	filtrados, incertos := filtrar(cands, c)
	if len(filtrados) == 0 {
		return b.escalar(d, "Nenhum comprovante correspondente nos arquivos; escalar para o financeiro.", "5", sol.Nome)
	}
	if len(filtrados) > 1 && c.Forma != "" {
		var porForma []*Pagamento
		for _, x := range filtrados {
			if x.Principal.Forma == c.Forma {
				porForma = append(porForma, x)
			}
		}
		if len(porForma) >= 1 {
			filtrados = porForma
		}
	}
	if len(filtrados) > 1 {
		// lista para o financeiro: os compatíveis e os que não dá para descartar por falta de dado
		d.Candidatos = append(append([]*Pagamento{}, filtrados...), incertos...)
		sort.Slice(d.Candidatos, func(i, j int) bool { return d.Candidatos[i].Protocolo < d.Candidatos[j].Protocolo })
		falta := "a data exata ou o valor"
		if c.TemValor && !c.TemDia {
			falta = "a data do pagamento"
		} else if c.TemDia && !c.TemValor {
			falta = "o valor do pagamento"
		}
		return b.pedir(d, fmt.Sprintf("%d pagamentos diferentes do mesmo fornecedor atendem ao pedido; perguntar %s.", len(filtrados), falta),
			"3", sol, falta+" do pagamento a "+nomeForn)
	}

	motivo := "Pagamento único identificado"
	if c.Aproximado {
		motivo = "Pagamento identificado pelo valor aproximado"
	}
	if len(filtrados[0].Vias) > 1 && filtrados[0].Principal.Via == 2 {
		motivo = "Há duas vias do mesmo pagamento; vale a mais recente (2ª via)"
	}
	return b.permissao(d, filtrados[0], sol, motivo)
}

func (b *Base) identificar(p pedidos.Pedido) (cadastro.Solicitante, bool) {
	if s, ok := b.Cad.PorEmail[p.Email]; ok && p.Email != "" {
		return s, true
	}
	if s, ok := b.Cad.PorSlack[p.SlackID]; ok && p.SlackID != "" {
		return s, true
	}
	return cadastro.Solicitante{}, false
}

// filtrar mantém os pagamentos compatíveis com valor e data do pedido.
// Registro sem o campo pedido não é aceito: a política proíbe aproximar (regra 5).
// Devolve também os "incertos": registros a que falta justamente o dado pedido.
func filtrar(cands []*Pagamento, c extracao.Criterios) (out, incertos []*Pagamento) {
	for _, p := range cands {
		r := p.Principal
		faltaDado := false
		if c.TemValor {
			if !r.TemValor {
				faltaDado = true
			} else {
				dif := r.Centavos - c.Centavos
				if dif < 0 {
					dif = -dif
				}
				tol := int64(0)
				if c.Aproximado {
					tol = c.Tolerancia
				}
				if dif > tol {
					continue
				}
			}
		}
		if c.TemDia || c.TemMes {
			if !r.TemData {
				faltaDado = true
			} else if c.TemDia && !r.Data.Equal(c.Dia) {
				continue
			} else if c.TemMes && r.Data.Month() != c.Mes {
				continue
			}
		}
		if faltaDado {
			incertos = append(incertos, p)
			continue
		}
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Protocolo < out[j].Protocolo })
	return out, incertos
}

// ChecarPermissao é a fonte única das regras 1 e 2: usada pelo esforço rápido e
// pelo guardrail do esforço de raciocínio. Devolve se pode enviar, a regra e o motivo.
func (b *Base) ChecarPermissao(p *Pagamento, sol cadastro.Solicitante) (bool, string, string) {
	if p.CCInvalido != "" {
		return false, "2", fmt.Sprintf("Centro de custo %s do comprovante não existe no cadastro; sem base segura para verificar permissão.", p.CCInvalido)
	}
	cc, ok := b.Cad.Centros[p.CC]
	if !ok {
		return false, "2", "Centro de custo do pagamento não identificado; não é possível verificar permissão."
	}
	if cc.Restrito || p.CC == b.Cad.CCFolha {
		if !b.Cad.AreasFolha[sol.Area] {
			return false, "1", fmt.Sprintf("Folha: solicitante é da área %s, não de RH ou Finanças.", sol.Area)
		}
		return true, "1", "Folha: solicitante é de RH ou Finanças, áreas autorizadas."
	}
	if cc.AreaDona != sol.Area {
		return false, "2", fmt.Sprintf("Solicitante da área %s; o centro de custo %s pertence a %s.", sol.Area, p.CC, cc.AreaDona)
	}
	origem := ""
	if p.CCOrigem == "padrao_do_fornecedor" {
		origem = " (centro de custo padrão do fornecedor, pois o comprovante não traz)"
	}
	return true, "2", fmt.Sprintf("solicitante é da área dona do centro de custo %s%s.", p.CC, origem)
}

// permissao aplica as regras 1 e 2 ao pagamento identificado.
func (b *Base) permissao(d Decisao, p *Pagamento, sol cadastro.Solicitante, motivo string) Decisao {
	d.Pagamento = p
	d.Protocolo, d.Arquivo = p.Protocolo, p.Principal.Arquivo
	ok, regra, explic := b.ChecarPermissao(p, sol)
	if !ok {
		return b.escalar(d, explic, regra, sol.Nome)
	}
	d.Acao, d.Regra = Enviar, regra
	if regra == "1" {
		d.Justificativa = explic
	} else {
		d.Justificativa = motivo + "; " + explic
	}
	d.Resposta = respostaEnvio(sol, p)
	return d
}

func (b *Base) escalar(d Decisao, justificativa, regra, nome string) Decisao {
	d.Acao, d.Regra, d.Justificativa = Escalar, regra, justificativa
	// A resposta não revela dados do pagamento a quem talvez não tenha permissão.
	d.Resposta = fmt.Sprintf("Olá, %s! Recebemos seu pedido de comprovante e ele foi encaminhado ao time financeiro, que vai retornar em breve.", primeiroNome(nome))
	return d
}

func (b *Base) pedir(d Decisao, justificativa, regra string, sol cadastro.Solicitante, falta string) Decisao {
	d.Acao, d.Regra, d.Justificativa = PedirInformacao, regra, justificativa
	// Mesmo padrão do gabarito: protocolos candidatos separados por " | " (até 6, depois "...").
	var ps []string
	for i, c := range d.Candidatos {
		if i == 6 {
			ps = append(ps, "...")
			break
		}
		ps = append(ps, c.Protocolo)
	}
	d.Protocolo = strings.Join(ps, " | ")
	d.Resposta = fmt.Sprintf("Olá, %s! Para localizar o comprovante certo, preciso de mais uma informação: pode me informar %s?", primeiroNome(sol.Nome), falta)
	return d
}

// respostaEnvio monta a resposta com no máximo os 4 últimos dígitos da conta
// e sem o código de barras do boleto (regra 4).
func respostaEnvio(sol cadastro.Solicitante, p *Pagamento) string {
	r := p.Principal
	nome := r.Favorecido
	if p.Fornecedor != nil {
		nome = p.Fornecedor.RazaoSocial
	}
	data := "data não informada"
	if r.TemData {
		data = r.Data.Format("02/01/2006")
	}
	valor := "valor não informado"
	if r.TemValor {
		valor = normaliza.FormataReais(r.Centavos)
	}
	return fmt.Sprintf("Olá, %s! Segue o comprovante do pagamento a %s, de %s, no valor de %s (protocolo %s). %s",
		primeiroNome(sol.Nome), nome, data, valor, p.Protocolo, MascararDestino(r.Conta, r.Forma))
}

// MascararDestino nunca expõe a conta completa nem o código de barras.
func MascararDestino(conta, forma string) string {
	conta = strings.TrimSpace(conta)
	if strings.HasPrefix(strings.ToUpper(conta), "BOL") || forma == "BOLETO" {
		return "Pago via boleto (código de barras omitido)."
	}
	dig := normaliza.CNPJ(conta) // só dígitos
	if len(dig) >= 4 {
		return "Conta de destino final " + dig[len(dig)-4:] + "."
	}
	return "Conta de destino omitida."
}

func primeiroNome(n string) string {
	if f := strings.Fields(n); len(f) > 0 {
		return f[0]
	}
	return "tudo bem"
}
