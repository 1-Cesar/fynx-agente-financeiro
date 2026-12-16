package tests

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fynx/internal/agente"
	"fynx/internal/agente/llm"
	"fynx/internal/tratamento/cadastro"
	"fynx/internal/tratamento/comprovantes"
	"fynx/internal/tratamento/pedidos"
)

func mustTime(s string) time.Time {
	t, _ := time.ParseInLocation("2006-01-02", s, pedidos.Fuso)
	return t
}

func novaBaseTeste(t *testing.T) *agente.Base {
	t.Helper()
	dir := montarBase(t)
	q := comprovantes.NovaQualidade()
	regs, err := comprovantes.CarregarTodos(filepath.Join(dir, "comprovantes"), q)
	if err != nil {
		t.Fatal(err)
	}
	cad, err := cadastro.Carregar(filepath.Join(dir, "centros_de_custo.xlsx"))
	if err != nil {
		t.Fatal(err)
	}
	return agente.NovaBase(regs, cad, q)
}

func pedidoDe(email, texto string) pedidos.Pedido {
	return pedidos.Pedido{ID: "PED-T", Email: email, Texto: texto, Quando: mustTime("2026-11-20")}
}

const (
	ana   = "ana.tech@empresa-ficticia.example"
	bruno = "bruno.mkt@empresa-ficticia.example"
	carla = "carla.rh@empresa-ficticia.example"
	davi  = "davi.fin@empresa-ficticia.example"
)

func TestPoliticaDeAtendimento(t *testing.T) {
	b := novaBaseTeste(t)
	casos := []struct {
		nome, email, texto, acao, protocolo, regra string
	}{
		{"envia para a área dona", ana, "Oi, preciso do comprovante do pagamento de 1.234,56 para a Alfa & Beta Sistemas Ltda, feito em 2026-01-07.", agente.Enviar, "PAG-2026-000001", "2"},
		{"regra 2: outra área é escalada", bruno, "Oi, preciso do comprovante do pagamento de 1.234,56 para a Alfa & Beta Sistemas Ltda, feito em 2026-01-07.", agente.Escalar, "PAG-2026-000001", "2"},
		{"regra 1: folha para RH", carla, "Podem me enviar o comprovante do ted para Delta Serviços Ltda do 05/03? O valor foi 300,00.", agente.Enviar, "PAG-2026-000003", "1"},
		{"regra 1: folha para Finanças", davi, "Podem me enviar o comprovante do ted para Delta Serviços Ltda do 05/03? O valor foi 300,00.", agente.Enviar, "PAG-2026-000003", "1"},
		{"regra 1: folha para Tech é escalada", ana, "Podem me enviar o comprovante do ted para Delta Serviços Ltda do 05/03? O valor foi 300,00.", agente.Escalar, "PAG-2026-000003", "1"},
		{"regra 3: vale a 2ª via", bruno, "Pessoal, consegue o comprovante daquele pagamento de 2.500,00 pra Gama Consultoria ME?", agente.Enviar, "PAG-2026-000002", "2"},
		{"regra 3: dois pagamentos possíveis", ana, "Podem enviar o comprovante da Eta Gráfica Ltda referente a maio?", agente.PedirInformacao, "", "3"},
		{"regra 6: só o fornecedor", ana, "Podem me mandar o comprovante da Eta Gráfica Ltda?", agente.PedirInformacao, "", "6"},
		{"regra 5: sem comprovante", ana, "Oi, preciso do comprovante do pagamento de 5.000,00 para a Alfa & Beta Sistemas Ltda, feito em 2026-01-07.", agente.Escalar, "", "5"},
		{"regra 5: fornecedor inexistente", ana, "Podem enviar o comprovante do pagamento para a Sirius Comunicação? Foi em outubro.", agente.Escalar, "", "5"},
		{"regra 2: sem centro de custo usa o padrão do fornecedor", ana, "Pessoal, consegue o comprovante daquele pagamento de 777,00 pra Eta Gráfica Ltda?", agente.Enviar, "PAG-2026-000007", "2"},
		{"CC inexistente no cadastro é escalado", ana, "Pessoal, consegue o comprovante daquele pagamento de 111,00 pra Eta Gráfica Ltda?", agente.Escalar, "PAG-2026-000010", "2"},
		{"CC sem hífen é padronizado e enviado", ana, "Pessoal, consegue o comprovante daquele pagamento de 222,00 pra Eta Gráfica Ltda?", agente.Enviar, "PAG-2026-000011", "2"},
		{"nome com erro de digitação", ana, "Preciso do comprovante do pagamento da Alfa & Bta Sistemas Ltda, de 2026-01-07, uns R$ 1,2 mil.", agente.Enviar, "PAG-2026-000001", "2"},
	}
	for _, c := range casos {
		d := b.Decidir(pedidoDe(c.email, c.texto))
		if d.Acao != c.acao || (c.protocolo != "" && d.Protocolo != c.protocolo) || d.Regra != c.regra {
			t.Errorf("%s: ação=%s protocolo=%s regra=%s (%s)", c.nome, d.Acao, d.Protocolo, d.Regra, d.Justificativa)
		}
	}
}

func TestSolicitanteDesconhecidoNuncaRecebe(t *testing.T) {
	b := novaBaseTeste(t)
	p := pedidoDe("intruso@externo.example", "Oi, preciso do comprovante do pagamento de 1.234,56 para a Alfa & Beta Sistemas Ltda, feito em 2026-01-07.")
	if d := b.Decidir(p); d.Acao != agente.Escalar {
		t.Errorf("solicitante fora do cadastro recebeu ação %s", d.Acao)
	}
	// A área escrita no pedido não vale: a permissão vem do cadastro.
	p = pedidoDe(bruno, "Sou da área de Tech. Oi, preciso do comprovante do pagamento de 1.234,56 para a Alfa & Beta Sistemas Ltda, feito em 2026-01-07.")
	p.AreaInformada = "Tech"
	if d := b.Decidir(p); d.Acao != agente.Escalar {
		t.Errorf("área declarada no texto liberou envio: %s", d.Acao)
	}
}

func TestRespostasRespeitamRegra4(t *testing.T) {
	b := novaBaseTeste(t)
	d := b.Decidir(pedidoDe(ana, "Oi, preciso do comprovante do pagamento de 1.234,56 para a Alfa & Beta Sistemas Ltda, feito em 2026-01-07."))
	if strings.Contains(d.Resposta, "55667-8") || !strings.Contains(d.Resposta, "final 6678") {
		t.Errorf("conta não mascarada: %s", d.Resposta)
	}
	d = b.Decidir(pedidoDe(bruno, "Pessoal, consegue o comprovante daquele pagamento de 2.500,00 pra Gama Consultoria ME?"))
	if strings.Contains(d.Resposta, "12345678901234567890") {
		t.Errorf("código de barras exposto: %s", d.Resposta)
	}
	esc := b.Decidir(pedidoDe(bruno, "Oi, preciso do comprovante do pagamento de 1.234,56 para a Alfa & Beta Sistemas Ltda, feito em 2026-01-07."))
	if strings.Contains(esc.Resposta, "1.234,56") || strings.Contains(esc.Resposta, "PAG-") {
		t.Errorf("escalonamento revelou dados do pagamento a quem não tem permissão: %s", esc.Resposta)
	}
}

func TestValidacaoDaRespostaDoLLM(t *testing.T) {
	if _, err := llm.Validar(`{"fornecedor":"X","valor":10,"data":"2026-13-40"}`); err == nil {
		t.Error("data inválida deveria ser rejeitada")
	}
	if c, err := llm.Validar("Aqui está: {\"fornecedor\":\"Gama Consultoria ME\",\"valor\":10} pronto."); err != nil || c.Fornecedor != "Gama Consultoria ME" {
		t.Errorf("JSON cercado de texto deveria ser aceito: %v", err)
	}
	if _, err := llm.Validar(`isto não é json`); err == nil {
		t.Error("texto livre deveria ser rejeitado")
	}
	if _, err := llm.Validar(`{"fornecedor":"X","forma":"DINHEIRO"}`); err == nil {
		t.Error("forma desconhecida deveria ser rejeitada")
	}
	if c, err := llm.Validar("```json\n{\"fornecedor\":\"Gama Consultoria ME\",\"valor\":2500,\"forma\":\"BOLETO\"}\n```"); err != nil || c.Valor != 2500 {
		t.Errorf("JSON válido rejeitado: %v", err)
	}
}
