// Package pedidos lê os pedidos de comprovante das três origens: planilha CSV,
// exportação do Slack (JSON) e e-mails (.eml).
package pedidos

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/mail"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Fuso dos pedidos (horário de Brasília).
var Fuso = time.FixedZone("BRT", -3*3600)

type Pedido struct {
	ID            string
	Origem        string // csv, slack ou email
	Nome          string
	Email         string
	SlackID       string
	AreaInformada string // área escrita no pedido (só CSV e assinatura do e-mail)
	Quando        time.Time
	Texto         string
}

func LerCSV(caminho string) ([]Pedido, error) {
	f, err := os.Open(caminho)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	cab, err := r.Read()
	if err != nil {
		return nil, err
	}
	col := map[string]int{}
	for i, h := range cab {
		col[strings.TrimPrefix(strings.TrimSpace(h), "\ufeff")] = i
	}
	var out []Pedido
	for {
		l, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		q, _ := time.ParseInLocation("2006-01-02 15:04", l[col["data_hora"]], Fuso)
		out = append(out, Pedido{ID: l[col["id_pedido"]], Origem: "csv", Nome: l[col["solicitante"]],
			Email: strings.ToLower(strings.TrimSpace(l[col["email"]])), AreaInformada: l[col["area"]], Quando: q, Texto: l[col["texto"]]})
	}
	return out, nil
}

func LerSlack(caminho string) ([]Pedido, error) {
	b, err := os.ReadFile(caminho)
	if err != nil {
		return nil, err
	}
	var exp struct {
		Messages []struct {
			PedidoID string `json:"pedido_id"`
			TS       string `json:"ts"`
			User     string `json:"user"`
			UserName string `json:"user_name"`
			Text     string `json:"text"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(b, &exp); err != nil {
		return nil, err
	}
	out := make([]Pedido, 0, len(exp.Messages))
	for _, m := range exp.Messages {
		var q time.Time
		if f, err := strconv.ParseFloat(m.TS, 64); err == nil {
			q = time.Unix(int64(f), 0).In(Fuso)
		}
		out = append(out, Pedido{ID: m.PedidoID, Origem: "slack", Nome: m.UserName, SlackID: m.User, Quando: q, Texto: m.Text})
	}
	return out, nil
}

func LerEmails(pasta string) ([]Pedido, error) {
	arqs, err := filepath.Glob(filepath.Join(pasta, "*.eml"))
	if err != nil {
		return nil, err
	}
	sort.Strings(arqs)
	var out []Pedido
	for _, a := range arqs {
		p, err := LerEmail(a)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Base(a), err)
		}
		out = append(out, p)
	}
	return out, nil
}

// LerEmail interpreta um .eml: remetente, data e corpo (sem saudação e assinatura).
func LerEmail(caminho string) (Pedido, error) {
	f, err := os.Open(caminho)
	if err != nil {
		return Pedido{}, err
	}
	defer f.Close()
	msg, err := mail.ReadMessage(f)
	if err != nil {
		return Pedido{}, err
	}
	corpo, _ := io.ReadAll(msg.Body)
	de, _ := mail.ParseAddress(msg.Header.Get("From"))
	q, _ := mail.ParseDate(msg.Header.Get("Date"))
	p := Pedido{ID: strings.TrimSuffix(filepath.Base(caminho), ".eml"), Origem: "email", Quando: q.In(Fuso)}
	if de != nil {
		p.Nome, p.Email = de.Name, strings.ToLower(de.Address)
	}
	texto := strings.ReplaceAll(string(corpo), "\r\n", "\n")
	// A assinatura (nome e área) fica depois de "Obrigado," — guardamos a área informada.
	if i := strings.LastIndex(texto, "Obrigado,"); i >= 0 {
		ass := strings.Split(strings.TrimSpace(texto[i+len("Obrigado,"):]), "\n")
		if len(ass) >= 2 {
			p.AreaInformada = strings.TrimSpace(ass[len(ass)-1])
		}
		texto = texto[:i]
	}
	texto = strings.Replace(texto, "Olá, time financeiro,", "", 1)
	p.Texto = strings.Join(strings.Fields(texto), " ")
	return p, nil
}

// CarregarTodos lê as três origens da pasta pedidos/ e ordena por ID.
func CarregarTodos(pasta string) ([]Pedido, error) {
	a, err := LerCSV(filepath.Join(pasta, "pedidos.csv"))
	if err != nil {
		return nil, fmt.Errorf("pedidos.csv: %w", err)
	}
	b, err := LerSlack(filepath.Join(pasta, "slack_export.json"))
	if err != nil {
		return nil, fmt.Errorf("slack_export.json: %w", err)
	}
	c, err := LerEmails(filepath.Join(pasta, "emails"))
	if err != nil {
		return nil, err
	}
	todos := append(append(a, b...), c...)
	sort.Slice(todos, func(i, j int) bool { return todos[i].ID < todos[j].ID })
	return todos, nil
}
