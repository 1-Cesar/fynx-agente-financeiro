package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Ferramenta descreve uma ferramenta que o modelo pode chamar (tool use).
type Ferramenta struct {
	Nome      string         `json:"name"`
	Descricao string         `json:"description"`
	Esquema   map[string]any `json:"input_schema"`
}

// Bloco é um bloco de conteúdo da resposta. Raw guarda o JSON original para
// devolvê-lo intacto na próxima mensagem (exigência da API).
type Bloco struct {
	Tipo    string          `json:"type"`
	Texto   string          `json:"text,omitempty"`
	ID      string          `json:"id,omitempty"`
	Nome    string          `json:"name,omitempty"`
	Entrada json.RawMessage `json:"input,omitempty"`
	Raw     json.RawMessage `json:"-"`
}

// Resposta é o retorno de uma chamada com ferramentas.
type Resposta struct {
	StopReason string
	Blocos     []Bloco
	RawContent json.RawMessage
}

// Mensagem é uma mensagem da conversa (conteúdo já em JSON).
type Mensagem struct {
	Papel    string          `json:"role"`
	Conteudo json.RawMessage `json:"content"`
}

// ResultadoFerramenta é devolvido ao modelo depois de executar uma ferramenta.
type ResultadoFerramenta struct {
	Tipo      string `json:"type"`
	IDChamada string `json:"tool_use_id"`
	Conteudo  string `json:"content"`
	Erro      bool   `json:"is_error,omitempty"`
}

// ChamarComFerramentas faz uma rodada da conversa. Repete em caso de limite de
// taxa (429) ou sobrecarga (529), com espera crescente.
func (c *Cliente) ChamarComFerramentas(ctx context.Context, sistema string, ferramentas []Ferramenta, msgs []Mensagem) (Resposta, error) {
	corpo, _ := json.Marshal(map[string]any{
		"model": c.Modelo, "max_tokens": 1024, "system": sistema, "tools": ferramentas, "messages": msgs,
	})
	var b []byte
	var status int
	for tentativa := 0; tentativa < 4; tentativa++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL, bytes.NewReader(corpo))
		if err != nil {
			return Resposta{}, err
		}
		req.Header.Set("content-type", "application/json")
		req.Header.Set("x-api-key", c.Chave)
		req.Header.Set("anthropic-version", "2023-06-01")
		resp, err := c.HTTP.Do(req)
		if err != nil {
			c.Uso.soma(0, 0, true)
			return Resposta{}, err
		}
		b, _ = io.ReadAll(resp.Body)
		resp.Body.Close()
		status = resp.StatusCode
		if status == 429 || status == 529 {
			time.Sleep(time.Duration(2<<tentativa) * time.Second)
			continue
		}
		break
	}
	if status != http.StatusOK {
		c.Uso.soma(0, 0, true)
		return Resposta{}, fmt.Errorf("API respondeu %d: %s", status, string(b))
	}
	var r struct {
		StopReason string            `json:"stop_reason"`
		Content    []json.RawMessage `json:"content"`
		Usage      struct {
			In  int `json:"input_tokens"`
			Out int `json:"output_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(b, &r); err != nil {
		c.Uso.soma(0, 0, true)
		return Resposta{}, err
	}
	c.Uso.soma(r.Usage.In, r.Usage.Out, false)
	out := Resposta{StopReason: r.StopReason}
	out.RawContent, _ = json.Marshal(r.Content)
	for _, raw := range r.Content {
		var bl Bloco
		if err := json.Unmarshal(raw, &bl); err != nil {
			continue
		}
		bl.Raw = raw
		out.Blocos = append(out.Blocos, bl)
	}
	return out, nil
}
