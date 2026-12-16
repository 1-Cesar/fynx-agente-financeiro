# Fynx: relatório de qualidade de dados

A contagem completa, gerada a cada execução, está em
[`results/qualidade_dados_contagem.md`](../results/qualidade_dados_contagem.md).
Aqui está o mapeamento comentado: o defeito, quantos casos, como foi tratado e a decisão.

**Legenda da decisão:** ✅ corrigido · ⚠️ sinalizado (mantido, com tratamento conservador) · ❌ descartado.

## Visão geral

| | Quantidade |
|---|---|
| Registros declarados na base | 150.000 |
| Registros lidos e normalizados | 149.869 |
| Linhas descartadas por ilegíveis (TXT) | 132 |
| Linhas de total/cabeçalho ignoradas | 44 |
| Pagamentos únicos (vias e cópias agrupadas por protocolo) | 147.144 |
| Registros sem protocolo (fora da busca) | 886 |

## Comprovantes: estrutura dos arquivos

| Defeito | Casos | Tratamento | Decisão |
|---|---|---|---|
| XML com `&` sem escape (`Silva & Araújo`) | 3 arquivos (422 ocorrências) | `&` solto vira `&amp;` antes de interpretar | ✅ |
| XML com tag `<CC>` sem fechamento | 3 arquivos | Fechamento inserido por expressão regular | ✅ |
| XML com outras tags quebradas (`<valor>` sem fechar) | 3 registros | Registro lido isoladamente; campos recuperados por expressão regular | ✅ |
| XML declara ISO-8859-1, mas o conteúdo é UTF-8 | 5 arquivos | Codificação detectada pelo conteúdo, não pela declaração | ✅ |
| Layouts XML v1 e v2 no mesmo arquivo | 10 arquivos | Leitor reconhece os dois por registro | ✅ |
| TXT em ISO-8859-1 ("Transfer�ncia") | 8 arquivos | Detecção de UTF-8 inválido e conversão de Latin-1 | ✅ |
| TXT com quebra de linha CRLF misturada | 11 arquivos | Normalizada para LF | ✅ |
| TXT `;` com separador faltante (valor colado no nome, nome colado no CNPJ) | 29 linhas | Separação pelo padrão do valor/CNPJ | ✅ |
| TXT `;` com número errado de colunas, sem reparo seguro | 64 linhas | Não há como saber qual campo é qual | ❌ |
| TXT `\|` com campo vazio extra após a data | 68 linhas | Campo vazio removido | ✅ |
| TXT largura fixa com linha truncada (≠ 103 caracteres) | 68 linhas | Tentativa por expressão regular; sem protocolo não há registro útil | ❌ |
| TXT largura fixa com valor negativo ou CNPJ em branco | (contados em valor/CNPJ) | Leitura posicional mantém a linha; campo inválido é sinalizado | ⚠️ |
| Linhas de TOTAL no TXT e no Excel | 44 linhas | Ignoradas | ✅ |
| Excel com cabeçalho fora da 1ª linha | 39 abas | Cabeçalho procurado nas 20 primeiras linhas | ✅ |
| Excel com colunas em ordem diferente e 3 vocabulários de cabeçalho (`ID`/`Protocolo`/`protocolo`, `Emissão`/`Via`…) | 26 abas | Colunas mapeadas pelo nome, com sinônimos | ✅ |
| Abas auxiliares sem dados (`aux`) | 9 abas | Ignoradas | ✅ |
| Arquivos "(cópia)" | 6 arquivos | Lidos; os registros repetidos são unidos pelo protocolo | ✅ |

## Comprovantes: conteúdo dos campos

| Defeito | Casos | Tratamento | Decisão |
|---|---|---|---|
| Datas em 7 formatos (`2026-01-07`, `07/01/26`, `07-jan-2026`, `20260107`, número de série do Excel…) | maioria dos registros | Normalizadas para uma data única | ✅ |
| Ano errado (ex.: `2027` no TXT de largura fixa) | 464 | Toda a base é de 2026: ano corrigido para 2026 | ✅ ⚠️ |
| Dia e mês invertidos (`2026-13-07`) | 5 | Interpretado como 13/07 | ✅ ⚠️ |
| Data impossível (`2026-04-31`, mês `00`) | 536 | Registro mantido sem data; não casa com pedidos que citam data | ⚠️ |
| Data ausente | 1.204 | Completada por outra via do mesmo protocolo, se houver; senão, sem data | ⚠️ |
| Valores em formatos BR e US (`R$ 1.234,56`, `5941.69`, centavos no TXT fixo) | maioria | Convertidos para centavos (inteiro, sem erro de arredondamento) | ✅ |
| Valor ausente | 1.028 | Completado por outra via, se houver; senão, não casa com pedidos que citam valor | ⚠️ |
| Valor zerado ou negativo | 894 | Tratado como valor desconhecido | ⚠️ |
| Protocolo sem hífen (`PAG2026139293`) | layout de largura fixa | Padronizado para `PAG-2026-139293` | ✅ |
| Protocolo ausente | 886 | Sem identificador não dá para citar nem enviar o documento: fora da busca | ❌ ⚠️ |
| CNPJ com letra O no lugar de zero (`99.9O9…`) | 636 | O → 0 | ✅ |
| CNPJ ausente | 1.715 | Fornecedor identificado pelo nome | ⚠️ |
| CNPJ com tamanho inválido (dígito faltando) | 780 | Fornecedor identificado pelo nome | ⚠️ |
| Nome do favorecido diferente do cadastro (erro de digitação, espaços duplos, truncado em 40 caracteres) | 2.311 | Cadastro é a fonte da verdade (via CNPJ) | ✅ |
| Favorecido sem CNPJ válido resolvido por nome aproximado (até 2 letras) | 285 | Só aceito se o melhor candidato for único | ⚠️ |
| Favorecido fora do cadastro de fornecedores | 1.016 pagamentos | Mantido no índice sem fornecedor; nenhum pedido os cita | ⚠️ |
| Centro de custo fora do padrão (`CCJUR06`, `FAC-03`) | 988 | Padronizado para `CC-JUR-06` | ✅ |
| Centro de custo ausente | 1.560 | Regra 2 da política: usa o CC padrão do fornecedor (1.525 pagamentos completados, somando as vias) | ✅ |
| Centro de custo inexistente no cadastro (`CC-TEC-99`) | 1.453 | Dado contraditório: não se usa palpite nem o padrão do fornecedor; um pedido desse pagamento é **escalado** | ⚠️ |
| Mesmo pagamento em mais de um arquivo | 1.340 protocolos | Agrupado pelo protocolo (regra 3) | ✅ |
| 2ª via do comprovante | 499 protocolos | Vale a mais recente (regra 3); arquivo de saída = o da 2ª via | ✅ |
| Formas de pagamento escritas de vários jeitos (`Pix`, `Transferência PIX`, `Bol.`, `boleto bancário`) | maioria | Padronizadas em PIX, TED e BOLETO | ✅ |

## Pedidos

| Observação | Casos | Tratamento |
|---|---|---|
| Área na assinatura do e-mail diferente da área no cadastro | 331 de 2.000 e-mails | A permissão usa **sempre** o cadastro (pelo e-mail do remetente). Confiar na assinatura liberaria envios indevidos |
| Nome do fornecedor com erro de digitação (`Orbitl`, `Pama`, `Cavalho`) | 432 pedidos | Busca por até 2 letras de diferença, só com candidato único |
| Apelido do fornecedor (`Horizonte`, `SegCiber`, `Café & Copa`) | 79 pedidos | Busca do nome contido na razão social |
| Valor aproximado (`uns R$ 15,4 mil`, `cerca de R$ 8,2 mil`) | 499 pedidos | Tolerância de meia unidade da última casa (±R$ 50 para 15,4 mil) |
| Data relativa (`saiu ontem`) | 100 pedidos | Calculada a partir da data/hora do pedido |
| Fornecedor inexistente (`Sirius Comunicação`, `Coral Suprimentos`) | 300 pedidos | Escalado (regra 5), sem aproximar |

## Recomendações para a origem

1. Exigir protocolo, CNPJ e centro de custo válidos na exportação dos sistemas legados (cerca de 6,3 mil registros, 4% da base, com algum desses campos ausente ou inválido).
2. Padronizar a codificação em UTF-8 e o separador dos TXT.
3. Validar o centro de custo contra o cadastro no momento do lançamento (1,4 mil pagamentos com centro de custo inexistente).
4. Parar de gerar planilhas "(cópia)" e com linhas de total no meio dos dados.
