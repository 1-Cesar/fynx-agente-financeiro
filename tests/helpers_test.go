// Os testes usam só dados sintéticos criados aqui ou em tests/fixtures,
// sem depender da base do case (que não vai para o repositório).
package tests

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// criarXLSX gera um .xlsx mínimo (strings inline) com as abas informadas, em ordem.
func criarXLSX(t *testing.T, caminho string, nomes []string, abas map[string][][]string) {
	t.Helper()
	f, err := os.Create(caminho)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z := zip.NewWriter(f)
	add := func(nome, conteudo string) {
		w, err := z.Create(nome)
		if err != nil {
			t.Fatal(err)
		}
		io.WriteString(w, conteudo)
	}
	var sheets, rels strings.Builder
	for i, n := range nomes {
		fmt.Fprintf(&sheets, `<sheet name="%s" sheetId="%d" r:id="rId%d"/>`, n, i+1, i+1)
		fmt.Fprintf(&rels, `<Relationship Id="rId%d" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet%d.xml"/>`, i+1, i+1)
		var rows strings.Builder
		for r, linha := range abas[n] {
			fmt.Fprintf(&rows, `<row r="%d">`, r+1)
			for c, v := range linha {
				if v == "" {
					continue
				}
				fmt.Fprintf(&rows, `<c r="%c%d" t="inlineStr"><is><t>%s</t></is></c>`, 'A'+c, r+1, escapeXML(v))
			}
			rows.WriteString(`</row>`)
		}
		add(fmt.Sprintf("xl/worksheets/sheet%d.xml", i+1),
			`<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`+rows.String()+`</sheetData></worksheet>`)
	}
	add("xl/workbook.xml", `<?xml version="1.0" encoding="UTF-8"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>`+sheets.String()+`</sheets></workbook>`)
	add("xl/_rels/workbook.xml.rels", `<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`+rels.String()+`</Relationships>`)
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
}

func escapeXML(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

// montarBase copia as fixtures para uma pasta temporária e gera os .xlsx
// (planilha de comprovantes com cabeçalho deslocado e o cadastro).
func montarBase(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	copiar(t, "fixtures", dir)
	if err := os.MkdirAll(filepath.Join(dir, "comprovantes", "excel"), 0o755); err != nil {
		t.Fatal(err)
	}
	criarXLSX(t, filepath.Join(dir, "comprovantes", "excel", "controle.xlsx"), []string{"Mai-26", "aux"}, map[string][][]string{
		"Mai-26": {
			{"Relatório de pagamentos"},
			{},
			{"Valor (R$)", "ID", "Dt. Pagamento", "Fornecedor", "CNPJ/CPF", "C. Custo", "Meio de pagamento", "Dados bancários", "Emissão"},
			{"R$ 777,00", "PAG-2026-000007", "20/05/2026", "Eta Gráfica Ltda", "99.000.006/0001-00", "", "Pix", "104/0001/99887-7", "1ª via"},
			{"R$ 888,00", "PAG-2026-000008", "21/05/2026", "Eta Gráfica Ltda", "99.000.006/0001-00", "CC-TEC-01", "Pix", "104/0001/99887-7", "1ª via"},
			{"R$ 999,00", "PAG-2026-000009", "22/05/2026", "Eta Gráfica Ltda", "99.000.006/0001-00", "CC-TEC-01", "Pix", "104/0001/99887-7", "1ª via"},
			{"R$ 111,00", "PAG-2026-000010", "23/05/2026", "Eta Gráfica Ltda", "99.000.006/0001-00", "CC-TEC-99", "Pix", "104/0001/99887-7", "1ª via"},
			{"R$ 222,00", "PAG-2026-000011", "24/05/2026", "Eta Gráfica Ltda", "99.000.006/0001-00", "CCTEC01", "Pix", "104/0001/99887-7", "1ª via"},
			{"TOTAL", "", "", "", "", "", "", "", ""},
		},
		"aux": {{"forma", "codigo"}, {"Pix", "PIX"}},
	})
	criarXLSX(t, filepath.Join(dir, "centros_de_custo.xlsx"), []string{"centros_de_custo", "fornecedores", "solicitantes"}, map[string][][]string{
		"centros_de_custo": {
			{"codigo", "descricao", "area_dona", "restrito"},
			{"CC-TEC-01", "Nuvem", "Tech", "não"},
			{"CC-MKT-01", "Marca", "Marketing", "não"},
			{"CC-RH-02", "Folha de pagamento", "RH", "sim (RH e Finanças)"},
			{"CC-FIN-01", "Auditoria", "Finanças", "não"},
			{"CC-FAC-01", "Predial", "Facilities", "não"},
		},
		"fornecedores": {
			{"razao_social", "cnpj", "centro_custo_padrao"},
			{"Alfa & Beta Sistemas Ltda", "99.000.001/0001-00", "CC-TEC-01"},
			{"Gama Consultoria ME", "99.000.002/0001-00", "CC-MKT-01"},
			{"Delta Serviços Ltda", "99.000.003/0001-00", "CC-RH-02"},
			{"Epsilon Engenharia EPP", "99.000.004/0001-00", "CC-TEC-01"},
			{"Zeta Transportes Ltda", "99.000.005/0001-00", "CC-FAC-01"},
			{"Eta Gráfica Ltda", "99.000.006/0001-00", "CC-TEC-01"},
		},
		"solicitantes": {
			{"nome", "email", "area", "id_slack"},
			{"Ana Tech", "ana.tech@empresa-ficticia.example", "Tech", "U001"},
			{"Bruno Mkt", "bruno.mkt@empresa-ficticia.example", "Marketing", "U002"},
			{"Carla RH", "carla.rh@empresa-ficticia.example", "RH", "U003"},
			{"Davi Fin", "davi.fin@empresa-ficticia.example", "Finanças", "U004"},
		},
	})
	return dir
}

func copiar(t *testing.T, de, para string) {
	t.Helper()
	err := filepath.Walk(de, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(de, p)
		dst := filepath.Join(para, rel)
		if info.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(dst, b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}
