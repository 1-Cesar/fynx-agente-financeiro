# Fynx — agente de IA para comprovantes de pagamento

*Fin* de finanças + *lynx* (lince): um agente de olhar afiado, que só entrega o comprovante certo para
quem pode receber. Projeto do case prático do programa Next AI.

O **Fynx** atende os pedidos de comprovante que as áreas internas mandam ao time financeiro
(CSV, Slack e e-mail, em texto livre). Para cada pedido ele decide **enviar**, **pedir informação**
ou **escalar para humano**, respeitando as 6 regras da política de atendimento.

## Resumo para o negócio

- **O problema:** 8.000 pedidos de comprovante por mês, chegando por planilha, Slack e e-mail, respondidos à mão.
  Enviar um comprovante a quem não tem permissão é o erro mais grave.
- **O resultado:** o Fynx decide cada pedido (enviar, pedir informação ou escalar) e acertou **200/200** no
  gabarito, com **0 envios indevidos**.
- **O impacto:** cerca de **800 horas por mês** poupadas (premissa de 8 minutos por pedido, a validar com o time
  financeiro; ver [`docs/custo.md`](docs/custo.md)), com custo de **US$ 0,86 por mês** em IA.
- **O papel humano:** 25% dos pedidos continuam com uma pessoa (sem permissão ou sem comprovante), já com o
  motivo levantado pelo agente.

## Como o agente trabalha: esforço adaptativo

Para cada pedido, o Fynx avalia o caso e **escolhe quanto esforço gastar**:

```
Pedido → o Fynx avalia o caso ─┬─ inequívoco (90%) ─→ ESFORÇO RÁPIDO
                               │    resolve direto com as próprias ferramentas, sem acionar o LLM
                               │    (milissegundos, custo zero, mesma entrada → mesma decisão)
                               │
                               └─ há algo para interpretar (10%) ─→ ESFORÇO DE RACIOCÍNIO
                                    o LLM (Claude Haiku 5.5) planeja e chama as ferramentas passo a passo:
                                    identificar solicitante → buscar fornecedor → buscar pagamentos →
                                    verificar permissão → registrar decisão
                                    (erro de digitação, apelido, fornecedor não encontrado, texto fora do padrão)

       → GUARDRAIL DE SEGURANÇA (código, em todos os pedidos) → enviar / pedir informação / escalar
```

O guardrail é a palavra final: nenhum comprovante sai se o protocolo não veio das ferramentas ou se a
checagem de permissão (regras 1 e 2 da política) disser não, mesmo que o LLM tenha sido convencido pelo texto.

## Resultado

| Indicador | Resultado |
|---|---|
| Acerto da ação nos 200 pedidos com gabarito | **200/200 (100%)** |
| Envios indevidos (erro grave) | **0** |
| Pedidos processados | 8.000 (7.800 em `results/predicoes.csv`) |
| Esforço escolhido pelo agente | 7.189 com esforço rápido · **811 com esforço de raciocínio (LLM)** |
| Esforço de raciocínio nos 811 pedidos | 2.640 chamadas ao LLM (3,3 por pedido), **US$ 0,86 (≈ R$ 4,70)**, 12 min, 0 falhas |
| Envios bloqueados pelo guardrail | 0 (o funcionamento do guardrail é comprovado por testes que simulam o LLM errando ou sendo manipulado) |
| Respostas do LLM substituídas pela resposta padrão do guardrail | 7, que vieram vazias (achado da revisão final; ver [`docs/uso_ia.md`](docs/uso_ia.md)) |
| Consistência: raciocínio × esforço rápido nos 788 pedidos difíceis do `predicoes.csv` | **100% das ações iguais**; 100% em protocolo e arquivo nos 429 envios |
| Raciocínio em todos os 200 pedidos do gabarito (`-agente-amostra 200`) | 200/200, 0 envios indevidos |
| Comprovantes lidos | 149.869 registros → 147.144 pagamentos únicos; 38 tipos de defeito mapeados |
| Qualidade de engenharia | 23 testes automatizados com CI, zero dependências externas |

Distribuição das 7.800 predições: enviar 3.903 (50%), pedir_informacao 1.945 (25%), escalar 1.952 (25%).

**Reprodutibilidade:** o `predicoes.csv` do repositório foi gerado com a chave de API configurada, ou seja, com o
esforço de raciocínio nos 811 pedidos difíceis. Sem chave, o mesmo comando atende esses pedidos com esforço
rápido, e as **ações são idênticas** (medimos: 100% de consistência). Quem clonar o repositório reproduz o
resultado sem pagar nada.

Detalhes: [`results/metricas_treino.md`](results/metricas_treino.md), trilha por pedido em
[`results/roteamento.csv`](results/roteamento.csv) (esforço escolhido, motivo, decisão, guardrail e ferramentas
chamadas pelo LLM) e avaliação do raciocínio em [`results/comparacao_agente.md`](results/comparacao_agente.md).

## O que foi implementado (entregáveis do case)

| Entregável | Onde está |
|---|---|
| README com instruções do zero, implementado e fora de escopo | este arquivo |
| Organização de pastas (entrada, tratamento, agente, testes, resultados) | `data/`, `internal/tratamento/`, `internal/agente/`, `tests/`, `results/` (ver [Estrutura](#estrutura)) |
| Decisões de arquitetura, alternativas e intervenção humana | [`docs/arquitetura.md`](docs/arquitetura.md) |
| Testes automatizados da leitura e do tratamento dos formatos | `tests/` (23 testes, com CI em `.github/workflows/`) |
| Relatório de qualidade de dados | [`docs/qualidade_dados.md`](docs/qualidade_dados.md) + contagem em `results/qualidade_dados_contagem.md` |
| `predicoes.csv` dos 7.800 pedidos sem gabarito | [`results/predicoes.csv`](results/predicoes.csv) |
| Registro do uso de IA | [`docs/uso_ia.md`](docs/uso_ia.md) |
| Estimativa de custo (exercício e produção) | [`docs/custo.md`](docs/custo.md) |

## Como rodar do zero

Pré-requisito: **Go 1.22 ou mais novo** (`go version`). Nada mais precisa ser instalado.

```bash
git clone https://github.com/1-Cesar/fynx-agente-financeiro.git
cd fynx-agente-financeiro

# 1. Coloque a base do case (NÃO versionada) em data/base_candidato/
#    Descompacte base_candidato.zip dentro de data/, ficando assim:
#    data/base_candidato/comprovantes/{xml,txt,excel}/
#    data/base_candidato/pedidos/{pedidos.csv,slack_export.json,emails/}
#    data/base_candidato/centros_de_custo.xlsx
#    data/base_candidato/treino/respostas_treino.csv

# 2. Rode os testes (usam só dados sintéticos de tests/fixtures)
go test ./...

# 3. Rode o Fynx (um único comando atende os 8.000 pedidos)
#    Por padrão, os arquivos vão para results/ e substituem a entrega do repositório.
#    Para conferir sem alterar a entrega, grave em outra pasta:
#    go run ./cmd/agente -saida /tmp/fynx      (Windows: -saida $env:TEMP\fynx)
go run ./cmd/agente

#    opções: -base <pasta da base>  -saida <pasta de saída>
#      -sem-raciocinio     não aciona o LLM, mesmo com a chave configurada
#    investigação (o LLM roda só na amostra; exigem ANTHROPIC_API_KEY):
#      -agente-ids A,B     raciocínio só nesses pedidos; mostra o rastro no terminal (investigacao_agente.md)
#      -agente-amostra N   raciocínio em N pedidos do gabarito, comparado ao esforço rápido (comparacao_agente.md)
#      -llm-amostra N      leitura do texto pelo LLM × esforço rápido em N pedidos (comparacao_llm.md)
```

**Esforço de raciocínio e chave de API.** O comando é sempre o mesmo, e o Fynx escolhe o esforço de cada pedido:

- **Com a variável `ANTHROPIC_API_KEY` definida**, os pedidos difíceis usam o LLM (na base do case: ~800 pedidos,
  ~US$ 0,86, ~12 min).
- **Sem a chave**, o Fynx avisa no log e atende esses pedidos com esforço rápido (custo zero, ~10 s). O
  `roteamento.csv` registra o motivo em cada um (`rapido_sem_llm`).

No Windows (PowerShell): `$env:ANTHROPIC_API_KEY="..."; go run ./cmd/agente`. A chave nunca vai para o código
nem para o repositório.

### Prévia em tela (extra)

A tela é um extra, além do que o case pede: os entregáveis são os do terminal, como acima, e o resultado
oficial é o `predicoes.csv` gerado por ele. Para ver o mesmo agente de forma visual, a prévia roda só no
próprio computador:

```bash
go run ./cmd/painel        # abre http://localhost:8080 no navegador
```

Arraste a pasta `base_candidato` (ou o `.zip`) para a tela, ou use a base de `data/base_candidato`. A tela
mostra as etapas, a triagem, o raciocínio do LLM pedido a pedido (ferramentas chamadas e decisão), a
conferência no gabarito e o detalhe de cada pedido, com a prévia do comprovante já mascarado nos envios.
No topo, escolha em quantos pedidos difíceis o LLM raciocina nessa execução (12, 40, todos ou nenhum).

A tela é só uma forma visual de rodar o mesmo agente do terminal: o resultado do `predicoes.csv` que ela gera é o
mesmo do terminal. A chave de API não aparece na página.

### Arquivos gerados em `results/`

| Arquivo | Conteúdo |
|---|---|
| `predicoes.csv` | 7.800 pedidos sem gabarito: `id_pedido, acao, protocolo, arquivo, justificativa, resposta_rascunho` |
| `roteamento.csv` | Para cada pedido: esforço usado (`rapido`, `raciocinio`, `rapido_sem_llm` se não havia chave, `rapido_fallback` se a API falhou), motivo, decisão, guardrail e ferramentas chamadas pelo LLM |
| `predicoes_treino.csv` | As mesmas colunas para os 200 pedidos do gabarito |
| `metricas_treino.md` | Acurácia por ação, matriz de confusão, envios indevidos, protocolo e arquivo |
| `qualidade_dados_contagem.md` | Contagem automática de cada defeito encontrado na base, com exemplos |
| `comparacao_agente.md` | Raciocínio forçado nos 200 pedidos do gabarito: acerto, guardrail, tokens, custo, tempo e rastros |
| `investigacao_agente.md` | Rastro completo dos 3 pedidos investigados quando o raciocínio tinha 197/200 |
| `comparacao_llm.md` | Leitura do texto pelo LLM × esforço rápido em 50 pedidos (50/50 iguais) |

## Como funciona

As etapas são as mesmas nos dois níveis de esforço. No esforço de raciocínio, é o LLM que decide a ordem e
chama cada etapa como ferramenta; no esforço rápido, o agente segue esta ordem direto, sem o LLM.

```
Pedido (CSV / Slack / e-mail)
  1. Quem pediu?      → cadastro de solicitantes (e-mail ou ID do Slack; nunca o que está escrito)
  2. O que pediu?     → fornecedor, valor (exato ou "uns 15,4 mil"), data ("16/10", "13 de maio",
                        "ontem", "de março") e forma; o LLM interpreta o texto, o esforço rápido usa padrões
  3. Existe?          → índice de 147 mil pagamentos únicos (vias agrupadas por protocolo)
  4. É um só?         → 0: escalar (regra 5) · vários: pedir informação (regras 3 e 6)
  5. Pode receber?    → folha só RH/Finanças (regra 1) · área dona do centro de custo (regra 2)
  6. Resposta         → até 5 linhas, conta só com 4 últimos dígitos, sem código de barras (regra 4)
```

### Por que esforço adaptativo, e não raciocínio em tudo

Medimos as duas pontas: com raciocínio em todos os pedidos, o Fynx também acerta 200/200 no gabarito, mas
custa ~US$ 9 e leva horas para 8.000 pedidos, e o mesmo pedido pode mudar de decisão entre execuções. Num
pedido inequívoco, o esforço rápido chega à mesma decisão em milissegundos, sempre igual e de graça. Por isso
o agente só aciona o LLM quando há algo para interpretar. Detalhes em [`docs/arquitetura.md`](docs/arquitetura.md).

## Estrutura

```
cmd/agente/                 ponto de entrada (lê, decide, avalia, grava results/)
cmd/painel/                 prévia em tela (extra): arrastar a base e ver o agente decidir
internal/tratamento/        leitura e limpeza dos dados de entrada
  xlsx/                     leitor de .xlsx com a biblioteca padrão (zip + XML)
  comprovantes/             leitores XML (v1/v2), TXT (3 layouts) e Excel + registro de defeitos
  pedidos/                  leitores de CSV, Slack (JSON) e e-mail (.eml)
  cadastro/                 centros de custo, fornecedores e solicitantes
  normaliza/                datas, valores, nomes, CNPJ, centro de custo, protocolo
internal/agente/            o agente: avaliação e escolha do esforço (roteador.go), esforço de raciocínio
                            com LLM e guardrail (agentico.go), esforço rápido (decisao.go), índice (base.go)
  extracao/                 extração de fornecedor, valor e data do texto livre
  llm/                      cliente do LLM: chamadas com ferramentas, validação da saída e repetição
internal/avaliacao/         comparação com o gabarito e métricas
tests/                      testes automatizados + fixtures sintéticas
data/                       onde colocar a base (não versionada)
results/                    saídas do agente
docs/                       arquitetura, qualidade de dados, uso de IA e custo
.github/workflows/          CI: gofmt, go vet e go test a cada push
```

## Documentação

- [Decisões de arquitetura](docs/arquitetura.md)
- [Relatório de qualidade de dados](docs/qualidade_dados.md)
- [Registro do uso de IA](docs/uso_ia.md)
- [Estimativa de custo e impacto](docs/custo.md)

## Fora de escopo

- Envio real de e-mail/Slack e anexo do PDF do comprovante: o agente gera a decisão e o rascunho da resposta.
- Integração com Drive, Slack e caixa de e-mail em tempo real (a entrada é a exportação da base).
- Fila de atendimento humano para os escalonamentos (o agente só marca e justifica).
- Interface para o time financeiro revisar e aprovar as respostas (a prévia em tela só demonstra o agente).
- Pagamentos de favorecidos fora do cadastro de fornecedores ou sem protocolo: ficam sinalizados no
  relatório de qualidade, mas não são enviados (não há como confirmar permissão/identificar o documento).
