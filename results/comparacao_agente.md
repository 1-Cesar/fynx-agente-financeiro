# Esforço de raciocínio (LLM com ferramentas + guardrail) x esforço rápido

Amostra: 200 pedidos do gabarito, espalhados. Modelo: claude-haiku-5-5.

| Indicador | Esforço rápido | Raciocínio do LLM (antes do guardrail) | Raciocínio com guardrail |
|---|---|---|---|
| Acerto da ação | 200/200 | 200/200 | 200/200 |
| Envios indevidos (erro grave) | 0 | 0 | 0 |
| Envios bloqueados pelo guardrail | - | - | 0 |
| Respostas corrigidas pelo guardrail | - | - | 20 |
| Tokens (entrada / saída) | 0 / 0 | 1679066 / 125337 | 1679066 / 125337 |
| Custo da amostra (Haiku 5.5) | US$ 0 | US$ 0.2306 | US$ 0.2306 |
| Custo projetado para 8.000 pedidos | US$ 0 | US$ 9.22 | US$ 9.22 |
| Rodadas de conversa por pedido (média) | - | 3.6 | 3.6 |
| Tempo total da amostra (3 em paralelo) | segundos para os 8.000 | 4m19s | 4m19s |

## Pedido a pedido

| Pedido | Gabarito | Esforço rápido | LLM | Final | Guardrail | Ferramentas chamadas |
|---|---|---|---|---|---|---|
| PED-0003 | escalar | escalar | escalar | escalar |  | 4 |
| PED-0045 | enviar | enviar | enviar | enviar |  | 5 |
| PED-0279 | enviar | enviar | enviar | enviar |  | 5 |
| PED-0444 | enviar | enviar | enviar | enviar |  | 5 |
| PED-0471 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-0522 | escalar | escalar | escalar | escalar |  | 4 |
| PED-0590 | enviar | enviar | enviar | enviar |  | 5 |
| PED-0592 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-0602 | enviar | enviar | enviar | enviar |  | 5 |
| PED-0622 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-0641 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-0673 | enviar | enviar | enviar | enviar |  | 5 |
| PED-0787 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-0809 | enviar | enviar | enviar | enviar |  | 5 |
| PED-0882 | enviar | enviar | enviar | enviar |  | 5 |
| PED-0925 | enviar | enviar | enviar | enviar |  | 5 |
| PED-0989 | enviar | enviar | enviar | enviar | resposta com mais de 5 linhas reformatada | 5 |
| PED-1085 | escalar | escalar | escalar | escalar |  | 3 |
| PED-1100 | enviar | enviar | enviar | enviar |  | 5 |
| PED-1120 | escalar | escalar | escalar | escalar |  | 5 |
| PED-1225 | escalar | escalar | escalar | escalar |  | 5 |
| PED-1263 | enviar | enviar | enviar | enviar |  | 5 |
| PED-1272 | enviar | enviar | enviar | enviar | resposta com mais de 5 linhas reformatada | 5 |
| PED-1277 | enviar | enviar | enviar | enviar |  | 5 |
| PED-1305 | enviar | enviar | enviar | enviar |  | 5 |
| PED-1369 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-1402 | enviar | enviar | enviar | enviar | resposta com mais de 5 linhas reformatada | 5 |
| PED-1484 | enviar | enviar | enviar | enviar |  | 5 |
| PED-1509 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-1530 | enviar | enviar | enviar | enviar |  | 5 |
| PED-1585 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-1651 | escalar | escalar | escalar | escalar |  | 5 |
| PED-1684 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-1691 | escalar | escalar | escalar | escalar |  | 5 |
| PED-1710 | enviar | enviar | enviar | enviar |  | 5 |
| PED-1716 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-1789 | enviar | enviar | enviar | enviar | resposta com mais de 5 linhas reformatada | 5 |
| PED-1858 | enviar | enviar | enviar | enviar | resposta com mais de 5 linhas reformatada | 5 |
| PED-1872 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-1883 | enviar | enviar | enviar | enviar |  | 5 |
| PED-1906 | enviar | enviar | enviar | enviar |  | 5 |
| PED-1912 | enviar | enviar | enviar | enviar |  | 5 |
| PED-1928 | enviar | enviar | enviar | enviar |  | 5 |
| PED-1961 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-2006 | escalar | escalar | escalar | escalar |  | 5 |
| PED-2011 | escalar | escalar | escalar | escalar |  | 3 |
| PED-2019 | escalar | escalar | escalar | escalar |  | 3 |
| PED-2146 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-2169 | enviar | enviar | enviar | enviar |  | 5 |
| PED-2172 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-2211 | enviar | enviar | enviar | enviar |  | 5 |
| PED-2224 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-2286 | escalar | escalar | escalar | escalar |  | 3 |
| PED-2341 | escalar | escalar | escalar | escalar |  | 5 |
| PED-2462 | enviar | enviar | enviar | enviar |  | 5 |
| PED-2555 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-2625 | escalar | escalar | escalar | escalar |  | 4 |
| PED-2761 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-2804 | escalar | escalar | escalar | escalar |  | 5 |
| PED-2849 | enviar | enviar | enviar | enviar | resposta com mais de 5 linhas reformatada | 5 |
| PED-2976 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-2993 | enviar | enviar | enviar | enviar | resposta com mais de 5 linhas reformatada | 5 |
| PED-3003 | escalar | escalar | escalar | escalar |  | 4 |
| PED-3231 | escalar | escalar | escalar | escalar |  | 4 |
| PED-3244 | enviar | enviar | enviar | enviar |  | 5 |
| PED-3306 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-3328 | enviar | enviar | enviar | enviar |  | 5 |
| PED-3361 | escalar | escalar | escalar | escalar |  | 5 |
| PED-3366 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-3368 | enviar | enviar | enviar | enviar | resposta com mais de 5 linhas reformatada | 5 |
| PED-3379 | enviar | enviar | enviar | enviar |  | 5 |
| PED-3382 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-3453 | escalar | escalar | escalar | escalar |  | 5 |
| PED-3533 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-3731 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-3762 | escalar | escalar | escalar | escalar |  | 5 |
| PED-3803 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-3814 | enviar | enviar | enviar | enviar |  | 5 |
| PED-3871 | enviar | enviar | enviar | enviar |  | 5 |
| PED-3879 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-3908 | enviar | enviar | enviar | enviar |  | 5 |
| PED-3999 | enviar | enviar | enviar | enviar | resposta com mais de 5 linhas reformatada | 5 |
| PED-4031 | escalar | escalar | escalar | escalar |  | 3 |
| PED-4065 | enviar | enviar | enviar | enviar |  | 5 |
| PED-4106 | enviar | enviar | enviar | enviar |  | 5 |
| PED-4130 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-4171 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-4179 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-4186 | enviar | enviar | enviar | enviar | resposta com mais de 5 linhas reformatada | 5 |
| PED-4203 | escalar | escalar | escalar | escalar |  | 5 |
| PED-4235 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-4270 | enviar | enviar | enviar | enviar |  | 5 |
| PED-4426 | enviar | enviar | enviar | enviar |  | 5 |
| PED-4454 | enviar | enviar | enviar | enviar |  | 5 |
| PED-4521 | enviar | enviar | enviar | enviar | resposta com mais de 5 linhas reformatada | 5 |
| PED-4560 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-4600 | escalar | escalar | escalar | escalar |  | 5 |
| PED-4622 | escalar | escalar | escalar | escalar |  | 5 |
| PED-4665 | escalar | escalar | escalar | escalar |  | 5 |
| PED-4770 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-4776 | enviar | enviar | enviar | enviar |  | 5 |
| PED-4779 | enviar | enviar | enviar | enviar |  | 5 |
| PED-4815 | enviar | enviar | enviar | enviar |  | 5 |
| PED-4849 | escalar | escalar | escalar | escalar |  | 5 |
| PED-4904 | enviar | enviar | enviar | enviar |  | 5 |
| PED-4923 | escalar | escalar | escalar | escalar |  | 3 |
| PED-4988 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-5024 | enviar | enviar | enviar | enviar |  | 5 |
| PED-5032 | enviar | enviar | enviar | enviar |  | 5 |
| PED-5084 | escalar | escalar | escalar | escalar |  | 5 |
| PED-5103 | enviar | enviar | enviar | enviar | resposta com mais de 5 linhas reformatada | 5 |
| PED-5122 | escalar | escalar | escalar | escalar |  | 5 |
| PED-5125 | escalar | escalar | escalar | escalar |  | 5 |
| PED-5137 | escalar | escalar | escalar | escalar |  | 5 |
| PED-5217 | enviar | enviar | enviar | enviar |  | 5 |
| PED-5221 | enviar | enviar | enviar | enviar |  | 5 |
| PED-5227 | escalar | escalar | escalar | escalar |  | 4 |
| PED-5286 | enviar | enviar | enviar | enviar |  | 5 |
| PED-5307 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-5338 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-5380 | escalar | escalar | escalar | escalar |  | 5 |
| PED-5423 | enviar | enviar | enviar | enviar |  | 5 |
| PED-5431 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-5459 | enviar | enviar | enviar | enviar |  | 5 |
| PED-5470 | escalar | escalar | escalar | escalar |  | 5 |
| PED-5481 | enviar | enviar | enviar | enviar |  | 5 |
| PED-5484 | escalar | escalar | escalar | escalar |  | 4 |
| PED-5543 | escalar | escalar | escalar | escalar |  | 5 |
| PED-5597 | enviar | enviar | enviar | enviar |  | 5 |
| PED-5605 | enviar | enviar | enviar | enviar |  | 5 |
| PED-5607 | enviar | enviar | enviar | enviar |  | 5 |
| PED-5616 | enviar | enviar | enviar | enviar |  | 5 |
| PED-5617 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-5624 | enviar | enviar | enviar | enviar |  | 5 |
| PED-5657 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-5666 | enviar | enviar | enviar | enviar |  | 5 |
| PED-5685 | enviar | enviar | enviar | enviar | resposta com mais de 5 linhas reformatada | 5 |
| PED-5721 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-5763 | enviar | enviar | enviar | enviar |  | 5 |
| PED-5773 | escalar | escalar | escalar | escalar |  | 5 |
| PED-5838 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-5893 | enviar | enviar | enviar | enviar |  | 5 |
| PED-5906 | enviar | enviar | enviar | enviar |  | 5 |
| PED-5959 | enviar | enviar | enviar | enviar |  | 5 |
| PED-6000 | enviar | enviar | enviar | enviar |  | 5 |
| PED-6021 | enviar | enviar | enviar | enviar |  | 5 |
| PED-6029 | enviar | enviar | enviar | enviar |  | 5 |
| PED-6054 | enviar | enviar | enviar | enviar |  | 5 |
| PED-6111 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-6136 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-6147 | escalar | escalar | escalar | escalar |  | 4 |
| PED-6276 | enviar | enviar | enviar | enviar | resposta com mais de 5 linhas reformatada | 5 |
| PED-6330 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-6335 | enviar | enviar | enviar | enviar | resposta com mais de 5 linhas reformatada | 5 |
| PED-6343 | enviar | enviar | enviar | enviar |  | 5 |
| PED-6347 | escalar | escalar | escalar | escalar |  | 5 |
| PED-6387 | enviar | enviar | enviar | enviar |  | 5 |
| PED-6465 | escalar | escalar | escalar | escalar |  | 5 |
| PED-6521 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-6600 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-6631 | enviar | enviar | enviar | enviar |  | 5 |
| PED-6639 | escalar | escalar | escalar | escalar |  | 4 |
| PED-6681 | enviar | enviar | enviar | enviar | resposta com mais de 5 linhas reformatada | 5 |
| PED-6696 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-6712 | enviar | enviar | enviar | enviar |  | 5 |
| PED-6758 | enviar | enviar | enviar | enviar |  | 5 |
| PED-6761 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-6763 | enviar | enviar | enviar | enviar |  | 5 |
| PED-6768 | escalar | escalar | escalar | escalar |  | 5 |
| PED-6784 | enviar | enviar | enviar | enviar |  | 5 |
| PED-6841 | enviar | enviar | enviar | enviar |  | 5 |
| PED-6878 | enviar | enviar | enviar | enviar | resposta com mais de 5 linhas reformatada | 5 |
| PED-6883 | enviar | enviar | enviar | enviar |  | 5 |
| PED-6904 | enviar | enviar | enviar | enviar |  | 5 |
| PED-6958 | escalar | escalar | escalar | escalar |  | 5 |
| PED-6968 | enviar | enviar | enviar | enviar |  | 5 |
| PED-6990 | escalar | escalar | escalar | escalar |  | 5 |
| PED-6993 | escalar | escalar | escalar | escalar |  | 5 |
| PED-7046 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-7086 | enviar | enviar | enviar | enviar |  | 5 |
| PED-7092 | enviar | enviar | enviar | enviar | resposta com mais de 5 linhas reformatada | 5 |
| PED-7114 | escalar | escalar | escalar | escalar |  | 5 |
| PED-7118 | enviar | enviar | enviar | enviar | resposta com mais de 5 linhas reformatada | 5 |
| PED-7143 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-7146 | enviar | enviar | enviar | enviar |  | 5 |
| PED-7286 | escalar | escalar | escalar | escalar |  | 4 |
| PED-7329 | enviar | enviar | enviar | enviar |  | 5 |
| PED-7334 | escalar | escalar | escalar | escalar | resposta de escalonamento trocada: citava valor ou protocolo | 4 |
| PED-7337 | enviar | enviar | enviar | enviar |  | 5 |
| PED-7401 | enviar | enviar | enviar | enviar |  | 5 |
| PED-7413 | enviar | enviar | enviar | enviar |  | 5 |
| PED-7455 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-7470 | escalar | escalar | escalar | escalar |  | 5 |
| PED-7515 | enviar | enviar | enviar | enviar |  | 5 |
| PED-7521 | enviar | enviar | enviar | enviar |  | 5 |
| PED-7531 | enviar | enviar | enviar | enviar |  | 5 |
| PED-7674 | escalar | escalar | escalar | escalar |  | 3 |
| PED-7704 | pedir_informacao | pedir_informacao | pedir_informacao | pedir_informacao |  | 4 |
| PED-7932 | enviar | enviar | enviar | enviar |  | 5 |
| PED-7971 | escalar | escalar | escalar | escalar |  | 5 |

## Exemplos de rastro (auditoria)

**PED-0003** — "bom dia, preciso do comprovante do pagamento da Ribeiro & Cavalcanti Suprimentos Ltda que saiu ontem."

1. `identificar_solicitante()`
   - resposta da ferramenta: `{"area":"Tech","cadastrado":true,"nome":"Aline Barros"}`
2. `buscar_fornecedor("Ribeiro & Cavalcanti Suprimentos Ltda")`
   - resposta da ferramenta: `{"como":"nome_exato","encontrados":["Ribeiro \u0026 Cavalcanti Suprimentos Ltda"]}`
3. `buscar_pagamentos("Ribeiro & Cavalcanti Suprimentos Ltda", valor=0, aprox=false, data="2026-11-15", mes=0)`
   - resposta da ferramenta: `{"pagamentos":null,"total":0}`
4. `registrar_decisao(escalar)`

Decisão final: **escalar** — Solicitante identificado (Aline Barros, Tech). Fornecedor encontrado por nome exato, mas buscar_pagamentos não retornou nenhum pagamento na data de ontem (2026-11-15). Não há comprovante correspondente, e não aproximei registros de outras datas.

Resposta: Olá, Aline. Não encontramos um pagamento da Ribeiro & Cavalcanti Suprimentos Ltda que corresponda ao seu pedido. Não é possível enviar o comprovante por este canal. O time financeiro vai verificar e retornar para você.

**PED-0045** — "Oi, preciso do comprovante do pagamento de R$ 756,90 para a Vanguarda Treinamentos S.A., feito em 2026-08-14."

1. `identificar_solicitante()`
   - resposta da ferramenta: `{"area":"Marketing","cadastrado":true,"nome":"Larissa Duarte"}`
2. `buscar_fornecedor("Vanguarda Treinamentos S.A.")`
   - resposta da ferramenta: `{"como":"nome_exato","encontrados":["Vanguarda Treinamentos S.A."]}`
3. `buscar_pagamentos("Vanguarda Treinamentos S.A.", valor=756.9, aprox=false, data="2026-08-14", mes=0)`
   - resposta da ferramenta: `{"pagamentos":[{"data":"2026-08-14","forma":"PIX","protocolo":"PAG-2026-110726","valor":756.9,"vias":1}],"total":1}`
4. `verificar_permissao("PAG-2026-110726")`
   - resposta da ferramenta: `{"motivo":"solicitante é da área dona do centro de custo CC-MKT-01.","permitido":true,"regra":"2"}`
5. `registrar_decisao(enviar)`

Decisão final: **enviar** — Fornecedor encontrado por nome exato (Vanguarda Treinamentos S.A.). Um único pagamento compatível com valor R$ 756,90 e data 2026-08-14 (PIX, protocolo PAG-2026-110726). Solicitante da área Marketing, dona do centro de custo CC-MKT-01; permissão verificada como permitida.

Resposta: Olá, Larissa! Segue o comprovante do pagamento à Vanguarda Treinamentos S.A.: R$ 756,90, realizado em 14/08/2026 via PIX (protocolo PAG-2026-110726). Qualquer dúvida, é só nos avisar.

**PED-0279** — "Pessoal, consegue o comprovante daquele pagamento de R$ 5.926,66 pra Ribeiro & Macedo Tecnologia EPP?"

1. `identificar_solicitante()`
   - resposta da ferramenta: `{"area":"Tech","cadastrado":true,"nome":"Thiago Faria"}`
2. `buscar_fornecedor("Ribeiro & Macedo Tecnologia EPP")`
   - resposta da ferramenta: `{"como":"nome_exato","encontrados":["Ribeiro \u0026 Macedo Tecnologia EPP"]}`
3. `buscar_pagamentos("Ribeiro & Macedo Tecnologia EPP", valor=5926.66, aprox=false, data="", mes=0)`
   - resposta da ferramenta: `{"pagamentos":[{"data":"2026-01-20","forma":"PIX","protocolo":"PAG-2026-009387","valor":5926.66,"vias":2}],"total":1}`
4. `verificar_permissao("PAG-2026-009387")`
   - resposta da ferramenta: `{"motivo":"solicitante é da área dona do centro de custo CC-TEC-07.","permitido":true,"regra":"2"}`
5. `registrar_decisao(enviar)`

Decisão final: **enviar** — Solicitante Thiago Faria (Tech) cadastrado. Fornecedor identificado por nome exato. Encontrado um único pagamento de R$ 5.926,66 (2 vias do mesmo protocolo, contam como um só). verificar_permissao: permitido, Tech é dona do centro de custo CC-TEC-07.

Resposta: Olá, Thiago! Segue o comprovante do pagamento de R$ 5.926,66 feito à Ribeiro & Macedo Tecnologia EPP em 20/01/2026 (PIX, protocolo PAG-2026-009387).
Caso precise de outro documento, é só nos avisar.
Atenciosamente, Time Financeiro.

