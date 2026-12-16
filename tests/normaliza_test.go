package tests

import (
	"testing"
	"time"

	"fynx/internal/agente"
	"fynx/internal/tratamento/normaliza"
)

func TestDatasDeTodosOsFormatos(t *testing.T) {
	casos := []struct {
		entrada  string
		esperado string
		ano      bool
	}{
		{"2026-01-07", "2026-01-07", false},
		{"07/01/2026", "2026-01-07", false},
		{"07/01/26", "2026-01-07", false},
		{"07-jan-2026", "2026-01-07", false},
		{"14-set-2026", "2026-09-14", false},
		{"20260107", "2026-01-07", false},
		{"46029", "2026-01-07", false},               // número de série do Excel
		{"2026-07-01 00:00:00", "2026-07-01", false}, // data com hora
		{"20271014", "2026-10-14", true},             // ano digitado errado
		{"2026-13-07", "2026-07-13", false},          // dia e mês invertidos
	}
	for _, c := range casos {
		d, ok, ano := normaliza.Data(c.entrada)
		if !ok || d.Format("2006-01-02") != c.esperado || ano != c.ano {
			t.Errorf("Data(%q) = %v %v %v; esperado %s ano=%v", c.entrada, d.Format("2006-01-02"), ok, ano, c.esperado, c.ano)
		}
	}
	for _, invalida := range []string{"", "2026-04-31", "2026-00-07", "abc"} {
		if _, ok, _ := normaliza.Data(invalida); ok {
			t.Errorf("Data(%q) deveria ser inválida", invalida)
		}
	}
}

func TestValoresEmCentavos(t *testing.T) {
	casos := map[string]int64{
		"R$ 1.234,56": 123456, "1234,56": 123456, "1234.56": 123456, "5941.69": 594169,
		"R$ 993,31": 99331, "1.572.281,03": 157228103, "12004.410000000002": 1200441, "0,00": 0,
	}
	for in, esp := range casos {
		if v, ok := normaliza.Centavos(in); !ok || v != esp {
			t.Errorf("Centavos(%q) = %d %v; esperado %d", in, v, ok, esp)
		}
	}
	if _, ok := normaliza.Centavos(""); ok {
		t.Error("valor vazio deveria falhar")
	}
}

func TestNomesFormasProtocolos(t *testing.T) {
	if got := normaliza.Nome("  Praça  Serviços S.A. "); got != "praca servicos sa" {
		t.Errorf("Nome = %q", got)
	}
	if normaliza.Nome("Fontes & Carvalho") != normaliza.Nome("FONTES &CARVALHO") {
		t.Error("nomes iguais com espaçamento diferente deveriam bater")
	}
	formas := map[string]string{"Transferência PIX": "PIX", "Transf. TED": "TED", "Bol.": "BOLETO", "boleto bancário": "BOLETO", "Pix": "PIX"}
	for in, esp := range formas {
		if normaliza.Forma(in) != esp {
			t.Errorf("Forma(%q) = %q", in, normaliza.Forma(in))
		}
	}
	if p, ok := normaliza.Protocolo("PAG2026139293"); !ok || p != "PAG-2026-139293" {
		t.Errorf("Protocolo sem hífen = %q %v", p, ok)
	}
	if normaliza.CNPJ("99.9O9.999/ 0001-00") != "99909999000100" {
		t.Error("CNPJ com letra O deveria virar zero")
	}
	if normaliza.Levenshtein("orbitl comunicacao", "orbital comunicacao") != 1 {
		t.Error("Levenshtein errado")
	}
}

func TestMascaraDadosBancarios(t *testing.T) {
	if got := agente.MascararDestino("001/1706/12631-5", "PIX"); got != "Conta de destino final 6315." {
		t.Errorf("máscara = %q", got)
	}
	if got := agente.MascararDestino("BOL:38623146956386132602690195048936856354615414061", "BOLETO"); got != "Pago via boleto (código de barras omitido)." {
		t.Errorf("boleto = %q", got)
	}
	_ = time.Now
}
