package tests

import (
	"path/filepath"
	"testing"

	"fynx/internal/tratamento/comprovantes"
)

func TestLeituraXMLComDefeitos(t *testing.T) {
	q := comprovantes.NovaQualidade()
	b, err := comprovantes.LerXML(filepath.Join("fixtures", "comprovantes", "xml", "lote_teste.xml"), q)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) != 3 {
		t.Fatalf("esperava 3 registros (v1 + v2 + 2ª via), veio %d", len(b))
	}
	if b[0].Favorecido != "Alfa & Beta Sistemas Ltda" || b[0].Layout != "xml_v1" {
		t.Errorf("v1 lido errado: %+v", b[0])
	}
	if b[1].CC != "CC-MKT-01" || b[1].Conta != "BOL:12345678901234567890" {
		t.Errorf("tag <CC> sem fechamento não foi reparada: %+v", b[1])
	}
	if b[2].Via != "2" || b[2].Emitido != "15/02/2026" {
		t.Errorf("2ª via não reconhecida: %+v", b[2])
	}
	for _, d := range []string{"xml_e_comercial_sem_escape", "xml_tag_centro_custo_sem_fechamento", "xml_layouts_v1_e_v2_no_mesmo_arquivo"} {
		if q.Contagem[d] == 0 {
			t.Errorf("defeito %s não registrado", d)
		}
	}
}

func TestLeituraTXTTresLayouts(t *testing.T) {
	q := comprovantes.NovaQualidade()
	pv, _ := comprovantes.LerTXT(filepath.Join("fixtures", "comprovantes", "txt", "semicolon_latin1.txt"), q)
	if len(pv) != 2 || pv[0].Favorecido != "Delta Serviços Ltda" {
		t.Fatalf("';' em ISO-8859-1 lido errado: %+v", pv)
	}
	if pv[1].Valor != "R$ 400,00" || pv[1].Favorecido != "Delta Serviços Ltda" {
		t.Errorf("separador faltante não reparado: %+v", pv[1])
	}
	pipe, _ := comprovantes.LerTXT(filepath.Join("fixtures", "comprovantes", "txt", "pipe.txt"), q)
	if len(pipe) != 1 || pipe[0].Protocolo != "PAG-2026-000005" || pipe[0].Favorecido != "Epsilon Engenharia EPP" {
		t.Fatalf("'|' com campo extra lido errado: %+v", pipe)
	}
	fixa, _ := comprovantes.LerTXT(filepath.Join("fixtures", "comprovantes", "txt", "largura_fixa.txt"), q)
	if len(fixa) != 1 || fixa[0].Valor != "987,65" || fixa[0].Protocolo != "PAG2026000006" || fixa[0].CC != "CC-FAC-01" {
		t.Fatalf("largura fixa lida errado: %+v", fixa)
	}
	r := comprovantes.Normalizar(fixa[0], q)
	if r.Protocolo != "PAG-2026-000006" || r.Centavos != 98765 || r.Data.Format("2006-01-02") != "2026-05-02" {
		t.Errorf("normalização da largura fixa errada: %+v", r)
	}
	for _, d := range []string{"txt_codificacao_iso_8859_1", "txt_separador_faltante_reparado", "txt_pipe_campo_vazio_extra_removido", "txt_linha_de_total_ignorada"} {
		if q.Contagem[d] == 0 {
			t.Errorf("defeito %s não registrado", d)
		}
	}
}

func TestLeituraExcelCabecalhoVariavel(t *testing.T) {
	dir := montarBase(t)
	q := comprovantes.NovaQualidade()
	b, err := comprovantes.LerExcel(filepath.Join(dir, "comprovantes", "excel", "controle.xlsx"), q)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) != 5 {
		t.Fatalf("esperava 5 linhas (sem a de TOTAL), veio %d", len(b))
	}
	if b[0].Protocolo != "PAG-2026-000007" || b[0].Valor != "R$ 777,00" || b[0].Favorecido != "Eta Gráfica Ltda" {
		t.Errorf("colunas mapeadas errado: %+v", b[0])
	}
	if q.Contagem["excel_aba_sem_cabecalho_ignorada"] != 1 || q.Contagem["excel_cabecalho_fora_da_primeira_linha"] != 1 {
		t.Errorf("defeitos do Excel não registrados: %v", q.Contagem)
	}
}
