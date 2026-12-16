// Package xlsx é um leitor mínimo de planilhas .xlsx usando só a biblioteca
// padrão. Um .xlsx é um arquivo zip com XMLs dentro: lemos a lista de abas,
// as strings compartilhadas e as células de cada aba.
package xlsx

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"path"
	"sort"
	"strings"
)

// Aba é uma planilha com suas linhas já como texto.
type Aba struct {
	Nome   string
	Linhas [][]string
}

type workbook struct {
	Sheets []struct {
		Name string `xml:"name,attr"`
		RID  string `xml:"http://schemas.openxmlformats.org/officeDocument/2006/relationships id,attr"`
	} `xml:"sheets>sheet"`
}

type rels struct {
	Rel []struct {
		ID     string `xml:"Id,attr"`
		Target string `xml:"Target,attr"`
	} `xml:"Relationship"`
}

type sst struct {
	SI []struct {
		T string `xml:"t"`
		R []struct {
			T string `xml:"t"`
		} `xml:"r"`
	} `xml:"si"`
}

type worksheet struct {
	Rows []struct {
		R     int `xml:"r,attr"`
		Cells []struct {
			Ref string `xml:"r,attr"`
			T   string `xml:"t,attr"`
			V   string `xml:"v"`
			IS  struct {
				T string `xml:"t"`
			} `xml:"is"`
		} `xml:"c"`
	} `xml:"sheetData>row"`
}

// Ler abre o arquivo e devolve todas as abas.
func Ler(caminho string) ([]Aba, error) {
	z, err := zip.OpenReader(caminho)
	if err != nil {
		return nil, err
	}
	defer z.Close()
	arquivos := map[string]*zip.File{}
	for _, f := range z.File {
		arquivos[f.Name] = f
	}
	var wb workbook
	if err := lerXML(arquivos, "xl/workbook.xml", &wb); err != nil {
		return nil, err
	}
	var rl rels
	if err := lerXML(arquivos, "xl/_rels/workbook.xml.rels", &rl); err != nil {
		return nil, err
	}
	alvo := map[string]string{}
	for _, r := range rl.Rel {
		t := r.Target
		if strings.HasPrefix(t, "/") {
			t = strings.TrimPrefix(t, "/")
		} else {
			t = path.Join("xl", t)
		}
		alvo[r.ID] = t
	}
	var compartilhadas []string
	if _, ok := arquivos["xl/sharedStrings.xml"]; ok {
		var s sst
		if err := lerXML(arquivos, "xl/sharedStrings.xml", &s); err != nil {
			return nil, err
		}
		for _, si := range s.SI {
			if len(si.R) > 0 {
				var b strings.Builder
				for _, r := range si.R {
					b.WriteString(r.T)
				}
				compartilhadas = append(compartilhadas, b.String())
			} else {
				compartilhadas = append(compartilhadas, si.T)
			}
		}
	}
	var abas []Aba
	for _, sh := range wb.Sheets {
		var ws worksheet
		if err := lerXML(arquivos, alvo[sh.RID], &ws); err != nil {
			return nil, fmt.Errorf("aba %q: %w", sh.Name, err)
		}
		porLinha := map[int][]string{}
		maxLinha := 0
		for i, row := range ws.Rows {
			nl := row.R
			if nl == 0 {
				nl = i + 1
			}
			linha := []string{}
			for j, c := range row.Cells {
				col := j
				if c.Ref != "" {
					col = coluna(c.Ref)
				}
				var v string
				switch c.T {
				case "s":
					var idx int
					fmt.Sscan(c.V, &idx)
					if idx < len(compartilhadas) {
						v = compartilhadas[idx]
					}
				case "inlineStr":
					v = c.IS.T
				default:
					v = c.V
				}
				for len(linha) <= col {
					linha = append(linha, "")
				}
				linha[col] = v
			}
			porLinha[nl] = linha
			if nl > maxLinha {
				maxLinha = nl
			}
		}
		chaves := make([]int, 0, len(porLinha))
		for k := range porLinha {
			chaves = append(chaves, k)
		}
		sort.Ints(chaves)
		linhas := make([][]string, maxLinha)
		for _, k := range chaves {
			linhas[k-1] = porLinha[k]
		}
		abas = append(abas, Aba{Nome: sh.Name, Linhas: linhas})
	}
	return abas, nil
}

func lerXML(arquivos map[string]*zip.File, nome string, v any) error {
	f, ok := arquivos[nome]
	if !ok {
		return fmt.Errorf("parte %q ausente no xlsx", nome)
	}
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	b, err := io.ReadAll(rc)
	if err != nil {
		return err
	}
	return xml.Unmarshal(b, v)
}

// coluna converte a referência "C12" no índice 2.
func coluna(ref string) int {
	n := 0
	for _, r := range ref {
		if r < 'A' || r > 'Z' {
			break
		}
		n = n*26 + int(r-'A'+1)
	}
	return n - 1
}
