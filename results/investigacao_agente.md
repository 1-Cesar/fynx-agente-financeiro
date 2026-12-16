# Esforço de raciocínio (LLM com ferramentas + guardrail) x esforço rápido

Amostra: 3 pedidos do gabarito, espalhados. Modelo: claude-haiku-5-5.

| Indicador | Esforço rápido | Raciocínio do LLM (antes do guardrail) | Raciocínio com guardrail |
|---|---|---|---|
| Acerto da ação | 3/3 | 2/3 | 2/3 |
| Envios indevidos (erro grave) | 0 | 0 | 0 |
| Envios bloqueados pelo guardrail | - | - | 0 |
| Respostas corrigidas pelo guardrail | - | - | 0 |
| Tokens (entrada / saída) | 0 / 0 | 25678 / 3764 | 25678 / 3764 |
| Custo da amostra (Haiku 5.5) | US$ 0 | US$ 0.0044 | US$ 0.0044 |
| Custo projetado para 8.000 pedidos | US$ 0 | US$ 11.87 | US$ 11.87 |
| Rodadas de conversa por pedido (média) | - | 3.7 | 3.7 |
| Tempo total da amostra (3 em paralelo) | segundos para os 8.000 | 7s | 7s |

## Pedido a pedido

| Pedido | Gabarito | Esforço rápido | LLM | Final | Guardrail | Ferramentas chamadas |
|---|---|---|---|---|---|---|
| PED-0602 | enviar | enviar | pedir_informacao | pedir_informacao |  | 4 |
| PED-1928 | enviar | enviar | enviar | enviar |  | 5 |
| PED-7086 | enviar | enviar | enviar | enviar |  | 5 |

## Exemplos de rastro (auditoria)

⚠️ Divergência — gabarito: **enviar** (Pagamento identificado apesar de erro de grafia ou valor aproximado; área dona.)

**PED-0602** — "Podem mandar o comprovante da Pama Engenharia ME paga em 13 de maio? Foi cerca de R$ 8,2 mil."

1. `identificar_solicitante()`
   - resposta da ferramenta: `{"area":"Jurídico","cadastrado":true,"nome":"Marina Cunha"}`
2. `buscar_fornecedor("Pama Engenharia ME")`
   - resposta da ferramenta: `{"como":"nome_aproximado","encontrados":["Pampa Engenharia ME"]}`
3. `buscar_pagamentos("Pampa Engenharia ME", valor=8200, aprox=true, data="2026-05-13", mes=0)`
   - resposta da ferramenta: `{"pagamentos":[{"data":"2026-05-13","forma":"PIX","protocolo":"PAG-2026-064712","valor":8181.3,"vias":1}],"total":1}`
4. `registrar_decisao(pedir_informacao)`

Decisão final: **pedir_informacao** — O pedido cita "Pama Engenharia ME", mas o cadastro retornou apenas "Pampa Engenharia ME" (correspondência aproximada). Não é possível afirmar sem confirmação que se trata do mesmo fornecedor, então não houve verificação de permissão nem envio. Solicitante: Marina Cunha (Jurídico), cadastrada.

Resposta: Olá, Marina. Não encontramos no cadastro um fornecedor com o nome "Pama Engenharia ME". O único resultado semelhante é "Pampa Engenharia ME". Você poderia confirmar se é esse o fornecedor desejado e o CNPJ ou razão social exata, se tiver? Assim que confirmarmos, seguimos com o comprovante do pagamento de 13 de maio.

**PED-1928** — "Preciso do comprovante do pagamento da Vaguarda Tecnologia Ltda, de 2026-08-24, uns R$ 0,9 mil."

1. `identificar_solicitante()`
   - resposta da ferramenta: `{"area":"Marketing","cadastrado":true,"nome":"Camila Rocha"}`
2. `buscar_fornecedor("Vaguarda Tecnologia Ltda")`
   - resposta da ferramenta: `{"como":"nome_aproximado","encontrados":["Vanguarda Tecnologia Ltda"]}`
3. `buscar_pagamentos("Vanguarda Tecnologia Ltda", valor=900, aprox=true, data="2026-08-24", mes=0)`
   - resposta da ferramenta: `{"pagamentos":[{"data":"2026-08-24","forma":"PIX","protocolo":"PAG-2026-114845","valor":875.88,"vias":1}],"total":1}`
4. `verificar_permissao("PAG-2026-114845")`
   - resposta da ferramenta: `{"motivo":"solicitante é da área dona do centro de custo CC-MKT-05.","permitido":true,"regra":"2"}`
5. `registrar_decisao(enviar)`

Decisão final: **enviar** — Solicitante Camila Rocha (Marketing) é da área dona do centro de custo CC-MKT-05. A busca por "Vaguarda Tecnologia Ltda" retornou o fornecedor cadastrado "Vanguarda Tecnologia Ltda" (correspondência aproximada, provável erro de digitação). Único pagamento compatível em 2026-08-24 com valor aproximado de R$ 0,9 mil: PIX de R$ 875,88, protocolo PAG-2026-114845, 1 via. Permissão confirmada.

Resposta: Olá, Camila. Segue o comprovante do pagamento a Vanguarda Tecnologia Ltda realizado em 24/08/2026, no valor de R$ 875,88 (PIX), protocolo PAG-2026-114845.
Observação: no cadastro o fornecedor aparece como "Vanguarda Tecnologia Ltda", grafia diferente da informada no pedido. Se for outro fornecedor, avise-nos para revisarmos.

**PED-7086** — "Podem mandar o comprovante da Serto Tecnologia EPP paga em 07/10? Foi cerca de R$ 0,9 mil."

1. `identificar_solicitante()`
   - resposta da ferramenta: `{"area":"Comercial","cadastrado":true,"nome":"Gustavo Reis"}`
2. `buscar_fornecedor("Serto Tecnologia EPP")`
   - resposta da ferramenta: `{"como":"nome_aproximado","encontrados":["Sertão Tecnologia EPP"]}`
3. `buscar_pagamentos("Sertão Tecnologia EPP", valor=900, aprox=true, data="2026-10-07", mes=0)`
   - resposta da ferramenta: `{"pagamentos":[{"data":"2026-10-07","forma":"PIX","protocolo":"PAG-2026-136373","valor":915.21,"vias":1}],"total":1}`
4. `verificar_permissao("PAG-2026-136373")`
   - resposta da ferramenta: `{"motivo":"solicitante é da área dona do centro de custo CC-COM-01.","permitido":true,"regra":"2"}`
5. `registrar_decisao(enviar)`

Decisão final: **enviar** — Solicitante cadastrado (Comercial, Gustavo Reis). Busca por "Serto Tecnologia EPP" retornou o fornecedor "Sertão Tecnologia EPP" (aproximação por nome). Único pagamento em 2026-10-07 compatível com ~R$ 0,9 mil: PIX de R$ 915,21, protocolo PAG-2026-136373, 1 via. verificar_permissao: permitido (área dona do centro de custo CC-COM-01).

Resposta: Olá, Gustavo. Segue o comprovante do pagamento à Sertão Tecnologia EPP realizado em 07/10/2026, no valor de R$ 915,21 (PIX), protocolo PAG-2026-136373.
Observação: o cadastro localizou o fornecedor como "Sertão Tecnologia EPP"; se for outro fornecedor, por favor nos avise.
Atenciosamente, Financeiro.

