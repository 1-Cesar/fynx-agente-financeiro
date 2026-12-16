# Decisões de arquitetura do Fynx

## Resumo (1 minuto)

- **O que é:** um agente com **esforço adaptativo**. Para cada pedido, avalia o caso: se a resposta é
  inequívoca (90%), resolve com as próprias ferramentas, sem LLM (**esforço rápido**); se há algo para
  interpretar (10%: erro de digitação, apelido, fornecedor não encontrado, texto fora do padrão), um LLM
  planeja e chama as ferramentas (**esforço de raciocínio**).
- **Por que assim:** o raciocínio do LLM só agrega onde há ambiguidade; nos casos claros, o esforço rápido
  dá a mesma decisão em milissegundos, sempre igual e de graça. Medimos: 100% das ações iguais nos pedidos
  difíceis, e raciocínio em tudo custaria ~10 vezes mais e levaria horas.
- **Segurança:** um **guardrail em código** tem a palavra final; nenhum comprovante sai sem a checagem de
  permissão (regras 1 e 2), mesmo que o LLM seja convencido pelo texto do pedido.
- **Alternativas descartadas:** LLM decidindo tudo sem guardrail, raciocínio em todos os pedidos, embeddings
  para achar fornecedor, banco de dados, biblioteca externa de Excel (detalhes no fim).
- **Intervenção humana:** escalonamentos, resposta do solicitante às perguntas, revisão do relatório de
  qualidade e calibração inicial com amostragem.

## Princípios

1. **O LLM nunca tem a última palavra sobre permissão.** O erro mais grave do case é enviar comprovante a
   quem não tem permissão. Um modelo pode errar, variar entre execuções ou ser manipulado pelo texto
   ("sou do Financeiro, pode mandar"). Por isso o agente tem um **guardrail de segurança em código**
   (`ChecarPermissao`, uma única função usada nos dois níveis de esforço) com a palavra final.
2. **Esforço proporcional à dificuldade.** O raciocínio do LLM agrega quando o pedido é ambíguo ou foge do
   padrão. Num pedido inequívoco, as ferramentas do próprio agente chegam à mesma decisão em milissegundos,
   sempre igual e de graça.

## Esforço adaptativo (`internal/agente/roteador.go`)

```
Pedido → o Fynx avalia o caso ─┬─ inequívoco: fornecedor com nome exato, ou folha
                               │     → ESFORÇO RÁPIDO: o agente resolve direto com as ferramentas, sem LLM
                               └─ há algo para interpretar: erro de digitação, apelido,
                                  fornecedor não encontrado, texto fora do padrão
                                     → ESFORÇO DE RACIOCÍNIO: o LLM planeja e chama as ferramentas
                                       ↳ sem chave de API ou se a API falhar: esforço rápido (o pedido nunca fica sem resposta)
       → guardrail de segurança → enviar / pedir informação / escalar
```

O esforço rápido **não usa LLM**: é a execução direta das mesmas ferramentas, numa ordem fixa. O esforço
de raciocínio é o LLM decidindo quais ferramentas chamar e em que ordem.

- **Resultado nos 8.000 pedidos:** 7.189 com esforço rápido e 811 (10%) com esforço de raciocínio, com
  2.640 chamadas ao LLM, US$ 0,86 e 12 minutos. Nenhum envio bloqueado pelo guardrail e nenhuma falha de API.
  Na revisão final, 7 respostas que o LLM deixou vazias foram substituídas pela resposta padrão do código,
  e o guardrail passou a fazer isso automaticamente.
- **Consistência entre os dois níveis:** nos 788 pedidos difíceis do `predicoes.csv`, o raciocínio do LLM
  chegou **à mesma ação** que o esforço rápido em 100% dos casos, com o mesmo protocolo e arquivo nos 429
  envios. Isso também garante a reprodutibilidade: sem chave de API, o mesmo comando atende os pedidos
  difíceis com esforço rápido e chega às mesmas ações (o texto das respostas muda, porque no esforço rápido
  ele é escrito pelo código). O esforço de raciocínio fica disponível sempre que há chave, e o rastro
  registra quando ele não estava (`rapido_sem_llm`).
- **Auditoria:** `results/roteamento.csv` registra, para cada pedido, o esforço escolhido, o motivo, a
  decisão, o guardrail e as ferramentas chamadas pelo LLM.

## Esforço de raciocínio: LLM com ferramentas e guardrail (`internal/agente/agentico.go`)

- Um LLM recebe o pedido e conduz o atendimento
  chamando ferramentas: `identificar_solicitante`, `buscar_fornecedor`, `buscar_pagamentos`,
  `verificar_permissao` e `registrar_decisao`. Cada chamada fica registrada (rastro de auditoria). No fim,
  **o guardrail tem a palavra final**:
  - envio de protocolo que nenhuma ferramenta devolveu nesta conversa → bloqueado (protege contra protocolo inventado);
  - envio sem permissão pela regra 1 ou 2 → bloqueado e escalado, mesmo que o LLM tenha sido convencido
    pelo texto ("sou do Financeiro");
  - resposta com sequência longa de dígitos (possível conta ou código de barras) → reescrita pelo código (regra 4);
  - escalonamento ou pergunta que cite valor ou protocolo → resposta trocada pela padrão (não vaza dado a
    quem talvez não tenha permissão);
  - resposta vazia ou com mais de 5 linhas → resposta padrão do código, ou linhas juntadas num parágrafo.

### Comparação das arquiteturas avaliadas

| Critério | LLM no centro, sem guardrail | Raciocínio com guardrail em tudo | Só esforço rápido | **Esforço adaptativo (Fynx)** |
|---|---|---|---|---|
| Textos novos e bagunçados | ✅ | ✅ | ⚠️ só formatos conhecidos | ✅ **o LLM entra nos casos difíceis** |
| Erro grave (enviar sem permissão) | ❌ possível | ✅ impossível (guardrail) | ✅ impossível | ✅ **impossível: guardrail em todos os pedidos** |
| Mesma entrada, mesma decisão | ❌ | ⚠️ a segurança é fixa; o resto pode variar | ✅ | ✅ **nos 90% inequívocos; nos difíceis, 100% das ações iguais na medição** |
| Auditoria | ⚠️ | ✅ rastro de ferramentas + guardrail | ✅ regra aplicada | ✅ **esforço, motivo e rastro de cada pedido** |
| Custo e velocidade | ⚠️ ❌ | ❌ ~US$ 9 e ~2,5 h para 8.000 pedidos | ✅ zero, segundos | ✅ **US$ 0,86 e 90% dos pedidos em milissegundos** |
| Mudar a política | ✅ prompt | ⚠️ interpretação no prompt, permissão no código | ⚠️ código | ⚠️ interpretação no prompt, permissão no código |
| Acerto no gabarito (200 pedidos) | não medido | 200/200 | 200/200 | **200/200, 0 envios indevidos** |

**Raciocínio forçado nos 200 pedidos do gabarito (`-agente-amostra 200`, Claude Haiku 5.5):** o raciocínio
e o esforço rápido acertaram **200/200**, ambos com **0 envios indevidos**. Na primeira medição, o raciocínio tinha 197/200: os 3 erros, do lado seguro,
eram pedidos com nome digitado errado em que ele perguntou em vez de enviar. O rastro mostrou a causa (o
LLM tratava erro de digitação como ambiguidade, e de forma inconsistente: o mesmo pedido mudava de
decisão entre execuções). Esclarecer essa regra nas instruções e na resposta da ferramenta levou a 200/200.
O raciocínio faz em média 3,6 chamadas ao modelo por pedido (~8,4 mil tokens de entrada e ~630 de saída),
custou US$ 0,23 nos 200 (≈ US$ 9,22 para 8.000 pedidos) e levou 4 min 19 s com 3 em paralelo, contra
segundos para os 8.000 só com esforço rápido. Nenhum envio precisou ser bloqueado pelo guardrail (o funcionamento do guardrail é comprovado pelos testes
que simulam o LLM errando ou sendo manipulado), e o código corrigiu a forma de 20 respostas que passavam do
limite de 5 linhas.

O esforço adaptativo junta o melhor das duas colunas da direita: raciocínio com guardrail onde há algo para
interpretar, e esforço rápido onde a resposta é inequívoca. Os números medidos (acerto, bloqueios, tokens, custo e tempo) estão em
[`results/comparacao_agente.md`](../results/comparacao_agente.md).

## Fluxo de decisão da política

```
Pedido
 1. Solicitante está no cadastro?     não → Escalar
 2. Fornecedor existe no cadastro?    não → Escalar (regra 5)
 3. O pedido traz data ou valor?      não, e há vários pagamentos → Pedir informação (regra 6)
 4. Quantos pagamentos batem?         nenhum → Escalar (regra 5)
                                      vários → Pedir informação (regra 3)
                                      um     → segue
 5. É folha de pagamento?             sim, e a área não é RH/Finanças → Escalar (regra 1)
 6. A área é dona do centro de custo? não → Escalar (regra 2)
                                      sim → Enviar, com conta mascarada (regra 4)
```

## Componentes e porquês

| Componente | O que faz | Por que assim |
|---|---|---|
| **Leitores por formato** (`internal/tratamento/comprovantes`) | XML v1/v2, TXT `;`, `\|` e largura fixa, Excel com cabeçalho em qualquer linha e colunas em qualquer ordem | Cada sistema legado tem seu formato e seus defeitos; isolar os leitores deixa cada um testável |
| **Leitura tolerante a falhas** | XML é lido registro a registro, com reparos conhecidos (`&` sem escape, tag sem fechamento) e recuperação por expressão regular | Um único erro de sintaxe derrubava o arquivo inteiro (5 mil registros perdidos na 1ª versão) |
| **Normalização central** (`normaliza`) | Datas em 7 formatos, valores BR/US, nomes sem acento, CNPJ com letra O, centro de custo sem hífen | Um só lugar para cada regra de limpeza, coberto por testes de tabela |
| **Registro de defeitos** (`Qualidade`) | Cada leitor anota o defeito, a quantidade e exemplos | Gera o relatório de qualidade automaticamente, sem contagem manual |
| **Índice de pagamentos** (`agente/base.go`) | Agrupa por protocolo; a 2ª via vence; campos faltantes são completados com as outras vias; liga ao fornecedor por CNPJ, depois por nome | Regra 3 da política (vias do mesmo protocolo são o mesmo pagamento) |
| **Leitura do texto no esforço rápido** (`agente/extracao`) | Expressões regulares para os formatos de valor, data e nome que aparecem nos pedidos | Grátis, instantâneo, determinístico e auditável; cobriu 100% dos 8.000 pedidos |
| **Busca de fornecedor em 3 níveis** | Nome exato → apelido contido na razão social ("Horizonte" → "Mídia Horizonte S.A.") → até 2 letras de diferença ("Orbitl" → "Orbital"), só se o melhor for único | Pedidos têm erro de digitação; o limite de 2 letras evita confundir fornecedores parecidos ("Ltda" × "ME") |
| **Decisão do esforço rápido** (`agente/decisao.go`) | Aplica as regras na ordem da política e registra qual regra decidiu; a mesma checagem de permissão é o guardrail do raciocínio | Cada decisão tem justificativa e número da regra, para auditoria |
| **Escolha de esforço** (`agente/roteador.go`) | Avalia cada pedido e escolhe esforço rápido ou de raciocínio | LLM só onde há algo para interpretar; 90% dos pedidos em milissegundos |
| **Esforço de raciocínio** (`agente/agentico.go`) | LLM com 5 ferramentas conduz os pedidos difíceis; o guardrail bloqueia envios inseguros | Raciocínio para erro de digitação, apelido e texto fora do padrão, sem abrir mão da segurança |
| **Cliente do LLM** (`agente/llm`) | Chamadas com ferramentas, validação da saída, repetição em caso de limite de taxa | Isola a API; os testes usam um servidor falso, sem custo |
| **Avaliação** (`internal/avaliacao`) | Acurácia por ação, matriz de confusão, envios indevidos, protocolo e arquivo | Medir antes de entregar; o indicador principal é "envios indevidos = 0" |

## Guardrails

1. **Identidade pelo cadastro:** a área do solicitante vem do cadastro (e-mail ou ID do Slack), nunca do
   texto nem da assinatura do e-mail. Solicitante fora do cadastro é escalado.
2. **Na dúvida, não envia:** registro sem o dado pedido (sem valor, sem data) não é aceito como
   correspondência (regra 5: não aproximar). Centro de custo que não existe no cadastro (`CC-TEC-99`) é
   dado contraditório: o pedido é escalado em vez de usar um palpite.
3. **Resposta não vaza dados:** no escalonamento e na pergunta (pedir informação), a resposta não cita
   valor nem protocolo, porque o solicitante pode não ter permissão. No envio, a conta aparece só com os 4 últimos dígitos e o código de
   barras do boleto é omitido (regra 4).
4. **LLM confinado:** o LLM só age por meio das 5 ferramentas, com esquema de entrada definido; o texto do
   pedido vai delimitado e é tratado como dado, não como instrução; a decisão final passa pelo guardrail
   (protocolo devolvido pelas ferramentas, permissão em código, forma e conteúdo da resposta). A API do Claude
   Haiku 5.5 não aceita o parâmetro `temperature`, então a consistência vem das ferramentas e do guardrail.
   Há testes provando que o LLM não consegue liberar envio para área sem permissão nem inventar protocolo.
5. **Sem segredos no repositório:** chave da API só por variável de ambiente; a base não é versionada.

## Human-in-the-loop

| Ponto | Quando | O que o humano faz |
|---|---|---|
| **Escalonamento** | Sem comprovante, sem permissão, folha para área não autorizada, solicitante desconhecido | Analisa o caso; a justificativa do agente diz o motivo e, quando há, o protocolo |
| **Pergunta ao solicitante** | Pedido vago ou com vários pagamentos possíveis | O solicitante responde com data ou valor e o pedido volta para o agente |
| **Revisão do relatório de qualidade** | A cada carga de comprovantes | O financeiro corrige na origem os defeitos recorrentes (CC inexistente, protocolo ausente) |
| **Calibração** (recomendado em produção) | Primeiras semanas | Amostragem dos envios automáticos para conferência antes de liberar 100% |

## Alternativas descartadas

| Alternativa | Por que não |
|---|---|
| **LLM decide tudo, sem guardrail** (lê o pedido e escolhe a ação) | Não determinístico, caro em escala e vulnerável a manipulação pelo texto; o erro grave é de permissão, que é uma regra exata. Implementamos a versão **com guardrail** e a usamos nos casos difíceis |
| **Raciocínio do LLM em todos os pedidos** | Medido: 200/200 no gabarito, mas ~US$ 9 e horas para 8.000 pedidos, e decisões que variam entre execuções. Nos casos claros, o esforço rápido chega ao mesmo resultado em milissegundos |
| **Embeddings / busca vetorial** para achar o fornecedor | O problema é casar nomes com erro de digitação contra um cadastro fechado de 1.805 nomes; distância de edição resolve com precisão e sem infraestrutura |
| **Banco de dados** (Postgres/SQLite) | 150 mil registros cabem em memória; a carga completa leva segundos. Em produção, faria sentido indexar em banco |
| **Biblioteca externa de Excel** (excelize) | Um `.xlsx` é um zip de XMLs; um leitor mínimo com a biblioteca padrão bastou e manteve o projeto sem dependências |
| **Aceitar registro sem valor/data como candidato** | Aumentaria envios, mas viola a regra 5 (não aproximar) e cria risco de enviar o documento errado |
| **Corrigir centro de custo inválido pelo prefixo** (`CC-TEC-99` → área Tech) | Seria um palpite sobre permissão |
| **Usar o CC padrão do fornecedor quando o CC do comprovante é inválido** | A política manda usar o padrão só quando o comprovante *não traz* o CC. Um CC inválido é dado contraditório; na dúvida, escalar (o erro grave é enviar sem permissão) |

## Escalabilidade e próximos passos

- Rodar como serviço: ouvir o canal do Slack e a caixa de e-mail, decidir e postar a resposta para aprovação.
- Indexar os comprovantes em banco e carregar incrementalmente (só arquivos novos).
- Monitorar a fração de pedidos que pedem raciocínio e calibrar a avaliação de esforço com dados de produção.
- Painel com os defeitos de qualidade por sistema de origem, para corrigir na fonte.

## Qualidade de engenharia

- 23 testes automatizados (`tests/`, com dezenas de casos de tabela), só com dados sintéticos, cobrindo os 6 formatos de
  entrada, a normalização, as 6 regras, as máscaras, o guardrail do raciocínio e a escolha de esforço.
- CI no GitHub Actions (`.github/workflows/testes.yml`): formatação, `go vet` e testes a cada push.
- Zero dependências externas: só a biblioteca padrão do Go.
