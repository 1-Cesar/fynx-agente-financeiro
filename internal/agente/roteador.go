package agente

import (
	"context"
	"strings"

	"fynx/internal/agente/extracao"
	"fynx/internal/tratamento/pedidos"
)

// Esforço adaptativo do agente Fynx: para cada pedido, o agente avalia o caso e
// escolhe quanto esforço gastar.
//
//	esforço rápido: a resposta é inequívoca; o agente resolve direto com as
//	                próprias ferramentas, SEM acionar o LLM (milissegundos, custo zero)
//	esforço de raciocínio: há algo para interpretar (erro de digitação, apelido,
//	                fornecedor não encontrado, texto fora do padrão); o LLM planeja
//	                e chama as ferramentas passo a passo
//	guardrail de segurança (código) em todos os casos
//
// Sem LLM disponível (sem chave de API) ou se a API falhar, o pedido que pediria
// raciocínio é resolvido com esforço rápido, e o rastro registra o motivo. Assim o
// Fynx roda "do zero" sem chave de API e nenhum pedido fica sem resposta.

// Avaliação do caso (define o esforço necessário).
const (
	RotaClaro   = "claro"   // pede esforço rápido
	RotaDificil = "dificil" // pede esforço de raciocínio
)

// Esforço efetivamente usado no pedido.
const (
	EsforcoRapido         = "rapido"
	EsforcoRaciocinio     = "raciocinio"
	EsforcoRapidoSemLLM   = "rapido_sem_llm"  // pediria raciocínio, mas o LLM não está disponível
	EsforcoRapidoFallback = "rapido_fallback" // pediria raciocínio, mas a API falhou
)

// Triagem é a avaliação que o agente faz do pedido: claro ou difícil, e por quê.
func (b *Base) Triagem(p pedidos.Pedido) (rota, motivo string) {
	c := extracao.Extrair(p.Texto, p.Quando)
	if c.Folha {
		return RotaClaro, "folha de pagamento"
	}
	if strings.TrimSpace(c.Fornecedor) == "" {
		return RotaDificil, "texto fora do padrão: fornecedor não identificado pelas regras"
	}
	_, como := b.ResolverNomePedido(c.Fornecedor)
	switch como {
	case "nome_exato":
		return RotaClaro, "fornecedor com nome exato"
	case "nome_aproximado":
		return RotaDificil, "nome do fornecedor com erro de digitação"
	case "nome_parcial":
		return RotaDificil, "fornecedor citado por apelido ou nome parcial"
	default:
		return RotaDificil, "fornecedor não encontrado no cadastro"
	}
}

// Atendimento é o resultado do fluxo único para um pedido.
type Atendimento struct {
	Decisao Decisao
	Rota    string // claro ou dificil
	Motivo  string // motivo da avaliação
	Esforco string // rapido, raciocinio, rapido_sem_llm ou rapido_fallback
	Agente  *ResultadoAgente
}

// Atender avalia o pedido e decide com o esforço adequado. c pode ser nil (sem LLM).
func (b *Base) Atender(ctx context.Context, c Conversador, p pedidos.Pedido) Atendimento {
	rota, motivo := b.Triagem(p)
	a := Atendimento{Rota: rota, Motivo: motivo}
	if rota == RotaDificil && c != nil {
		r := b.DecidirComAgente(ctx, c, p)
		if r.Erro == nil || r.AcaoDoLLM != "" {
			a.Decisao, a.Esforco, a.Agente = r.Decisao, EsforcoRaciocinio, &r
			return a
		}
		// a API falhou antes de o LLM decidir: não deixa o pedido sem resposta
		a.Agente = &r
		a.Decisao, a.Esforco = b.Decidir(p), EsforcoRapidoFallback
		return a
	}
	a.Decisao, a.Esforco = b.Decidir(p), EsforcoRapido
	if rota == RotaDificil {
		a.Esforco = EsforcoRapidoSemLLM
	}
	return a
}
