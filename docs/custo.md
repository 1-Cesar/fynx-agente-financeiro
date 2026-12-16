# Fynx: estimativa de custo e impacto

## Custo no exercício

| Item | Custo |
|---|---|
| **Geração do `predicoes.csv` com esforço de raciocínio nos pedidos difíceis** (execução com a chave de API configurada: 811 pedidos, 2.640 chamadas, 6.114.349 tokens de entrada e 498.611 de saída) | **US$ 0,86 (≈ R$ 4,70)** |
| Avaliação do raciocínio forçado (execuções com 30, 30, 200, 3 e 200 pedidos do gabarito) | ≈ US$ 0,53 (≈ R$ 2,90) |
| Validação da extração do LLM (3 execuções de 50 pedidos, `-llm-amostra 50`) | ≈ US$ 0,007 (≈ R$ 0,04) |
| **Total de API no exercício** | **≈ US$ 1,40 (≈ R$ 7,70)** |
| Infraestrutura | R$ 0,00 (roda localmente, sem banco nem serviços) |
| Assistente de IA usado no desenvolvimento | Assinatura do Claude já existente, sem custo adicional de API (ver [uso de IA](uso_ia.md)) |
| Dependências e licenças | R$ 0,00 (só a biblioteca padrão do Go) |

Sem chave de API, o mesmo comando roda com custo zero: o Fynx atende também os pedidos difíceis com esforço
rápido, com as mesmas ações (consistência medida de 100%). Com a chave, `-sem-raciocinio` faz o mesmo.

## Projeção em produção

### Premissas

- **Volume:** 8.000 pedidos em ~1 mês (os pedidos da base vão de 02/11 a 27/11/2026, em 20 dias).
- **Modelo:** Claude Haiku 5.5, a US$ 0,10 por milhão de tokens de entrada e US$ 0,50 por milhão de tokens
  de saída (prompts até 100 mil tokens). Fonte: tabela de preços da Anthropic
  (https://platform.claude.com/docs/en/about-claude/pricing), conferida em dez/2026.
- **Consumo medido do esforço de raciocínio:** 3,3 chamadas e ~US$ 0,0011 por pedido (execução completa, nos 811 pedidos difíceis).
- **Fração de pedidos que pedem raciocínio:** 10% (811 de 8.000) nesta base. Em produção, com textos mais variados,
  pode ser maior.
- **Câmbio:** US$ 1 = R$ 5,50 (ajustar).

### Cenários mensais (8.000 pedidos)

| Arquitetura | Chamadas ao LLM | Custo/mês | Tempo de processamento |
|---|---|---|---|
| Só esforço rápido (sem LLM) | 0 | US$ 0 | segundos |
| **Esforço adaptativo: raciocínio só nos pedidos difíceis (atual, 10%)** | ~2.600 | **US$ 0,86 (≈ R$ 4,70)** | ~12 min |
| Esforço adaptativo com o dobro de pedidos difíceis (20%) | ~5.300 | ~US$ 1,70 (≈ R$ 9,40) | ~25 min |
| LLM só extraindo dados de todos os pedidos | 8.000 | US$ 0,53 (≈ R$ 2,90) | ~1 h |
| Raciocínio em todos os pedidos | ~29 mil | US$ 9,22 (≈ R$ 51) | ~2,5 h com 4 em paralelo |

O custo de API é baixo em qualquer cenário. O esforço adaptativo não existe para economizar centavos: ele existe pela
**velocidade** (90% dos pedidos em milissegundos), pela **previsibilidade** (mesma entrada, mesma decisão nos
pedidos inequívocos) e para usar o raciocínio do LLM **onde ele agrega**. O que pesa em produção é a infraestrutura do
serviço (ler Slack e e-mail, hospedar o binário, guardar o índice) e o tempo humano nos escalonamentos.

### Consumo por chamada (medido)

- **Esforço de raciocínio** (instruções + 5 ferramentas + conversa até ali): ~2.300 tokens de entrada e ~190 de saída por
  chamada, porque cada rodada reenvia o contexto.
- **Extração simples** (`-llm-amostra 50`): ~334 tokens de entrada e ~65 de saída por pedido.

### Otimizações

1. **Cache de prompt:** as instruções e as definições das ferramentas são fixas e podem ser cacheadas;
   isso reduz a maior parte dos tokens de entrada do esforço de raciocínio.
2. **Calibrar a escolha de esforço com dados:** os 300 casos de "fornecedor não encontrado" quase sempre terminam em
   escalonamento; se em produção o raciocínio nunca mudar essa decisão, eles podem passar para o esforço rápido.
3. **API em lote (batch)** para reprocessamentos sem urgência.
4. **Monitorar a fração de pedidos que pedem raciocínio:** se subir, é sinal de formato novo de pedido, e vale criar uma regra.

## Impacto em horas

### Premissas (a validar com o time financeiro)

- Tempo manual médio por pedido: **8 minutos** (ler o pedido, procurar no Drive, conferir a permissão, responder).
- Com o agente, **enviar** e **pedir informação** saem automáticos (75% dos pedidos).
- **Escalonamentos** (25%) continuam com uma pessoa, no mesmo tempo de antes (conservador: na prática,
  a justificativa e o protocolo já levantados pelo agente encurtam a análise).

### Cálculo

| | Pedidos/mês | Minutos | Horas/mês |
|---|---|---|---|
| Hoje (tudo manual) | 8.000 | 8.000 × 8 | **1.067 h** |
| Com o agente (só escalonamentos, 25%) | 2.000 | 2.000 × 8 | **267 h** |
| **Economia** | | | **≈ 800 h/mês (75%)** |

≈ 800 horas equivalem a cerca de **5 pessoas em tempo integral** (168 h/mês cada).

### Sensibilidade

| Tempo manual por pedido | Hoje | Com o agente | Economia |
|---|---|---|---|
| 5 min | 667 h | 167 h | 500 h |
| 8 min | 1.067 h | 267 h | 800 h |
| 12 min | 1.600 h | 400 h | 1.200 h |

Além das horas: o tempo de resposta cai de horas ou dias para segundos nos 75% automáticos, e o risco
de enviar comprovante a quem não pode deixa de depender de atenção humana.
