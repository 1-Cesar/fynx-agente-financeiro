package tests

import (
	"path/filepath"
	"testing"

	"fynx/internal/agente/extracao"
	"fynx/internal/tratamento/pedidos"
)

func TestLeituraDasTresOrigensDePedidos(t *testing.T) {
	ps, err := pedidos.CarregarTodos(filepath.Join("fixtures", "pedidos"))
	if err != nil {
		t.Fatal(err)
	}
	if len(ps) != 3 {
		t.Fatalf("esperava 3 pedidos, veio %d", len(ps))
	}
	if ps[0].Origem != "csv" || ps[0].Email != "ana.tech@empresa-ficticia.example" {
		t.Errorf("csv: %+v", ps[0])
	}
	if ps[1].Origem != "slack" || ps[1].SlackID != "U002" {
		t.Errorf("slack: %+v", ps[1])
	}
	e := ps[2]
	if e.Origem != "email" || e.Email != "carla.rh@empresa-ficticia.example" || e.AreaInformada != "RH" {
		t.Errorf("email: %+v", e)
	}
	if e.Texto != "Bom dia! Podem me enviar o comprovante do ted para Delta Serviços Ltda do 05/03? O valor foi 300,00." {
		t.Errorf("corpo do e-mail sem saudação/assinatura: %q", e.Texto)
	}
}

func TestExtracaoDosModelosDePedido(t *testing.T) {
	casos := []struct {
		texto, fornecedor string
		centavos          int64
		aprox             bool
		dia               string
		mes               int
	}{
		{"Oi, preciso do comprovante do pagamento de R$ 756,90 para a Vanguarda Treinamentos S.A., feito em 2026-08-14.", "Vanguarda Treinamentos S.A.", 75690, false, "2026-08-14", 0},
		{"Bom dia! Podem me enviar o comprovante do pix para Praça Serviços S.A. do 16/10? O valor foi 27.907,02.", "Praça Serviços S.A.", 2790702, false, "2026-10-16", 0},
		{"Pessoal, consegue o comprovante daquele pagamento de 4.281,74 pra Tavares & Bastos Telecom EPP?", "Tavares & Bastos Telecom EPP", 428174, false, "", 0},
		{"Preciso do comprovante da Rota Representações Ltda (7.569,90) para a prestação de contas.", "Rota Representações Ltda", 756990, false, "", 0},
		{"Preciso do comprovante do pagamento da Orbitl Comunicação Ltda, de 2026-08-10, uns R$ 15,4 mil.", "Orbitl Comunicação Ltda", 1540000, true, "2026-08-10", 0},
		{"Podem mandar o comprovante da Pama Engenharia ME paga em 13 de maio? Foi cerca de R$ 8,2 mil.", "Pama Engenharia ME", 820000, true, "2026-05-13", 0},
		{"Podem enviar o comprovante da Jacarandá Engenharia S.A. referente a maio?", "Jacarandá Engenharia S.A.", 0, false, "", 5},
		{"Preciso do comprovante de pagamento do fornecedor Litoral Consultoria ME, é urgente.", "Litoral Consultoria ME", 0, false, "", 0},
		{"Podem enviar o comprovante do pagamento para a Sirius Comunicação? Foi em outubro.", "Sirius Comunicação", 0, false, "", 10},
	}
	for _, c := range casos {
		x := extracao.Extrair(c.texto, mustTime("2026-11-20"))
		dia := ""
		if x.TemDia {
			dia = x.Dia.Format("2006-01-02")
		}
		if x.Fornecedor != c.fornecedor || x.Centavos != c.centavos || x.Aproximado != c.aprox || dia != c.dia || int(x.Mes) != c.mes {
			t.Errorf("Extrair(%q)\n  = %q %d aprox=%v dia=%s mes=%d", c.texto, x.Fornecedor, x.Centavos, x.Aproximado, dia, x.Mes)
		}
	}
	folha := extracao.Extrair("Oi, preciso do comprovante do pagamento da folha de outubro, no valor de R$ 1.572.281,03.", mustTime("2026-11-20"))
	if !folha.Folha || folha.Centavos != 157228103 || int(folha.Mes) != 10 {
		t.Errorf("folha: %+v", folha)
	}
	ontem := extracao.Extrair("bom dia, preciso do comprovante do pagamento da Ribeiro & Cavalcanti Suprimentos Ltda que saiu ontem.", mustTime("2026-11-20"))
	if ontem.Dia.Format("2006-01-02") != "2026-11-19" || ontem.Fornecedor != "Ribeiro & Cavalcanti Suprimentos Ltda" {
		t.Errorf("ontem: %+v", ontem)
	}
}
