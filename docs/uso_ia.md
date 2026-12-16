# Registro do uso de IA no desenvolvimento do Fynx

## Ferramentas

| Ferramenta | Para quê |
|---|---|
| **Claude (Opus 5.5), no app do Claude** | Leitura do enunciado, exploração da base, desenho da arquitetura, geração de código Go, testes e rascunho da documentação |
| **Claude Haiku 5.5 dentro do Fynx** | É o esforço de raciocínio do agente: conduziu os 811 pedidos difíceis chamando as ferramentas do projeto; o guardrail bloqueia envios sem permissão. Também foi usado para validar a leitura do texto feita pelo esforço rápido (`-llm-amostra`) |
| **Gemini** | Geração da imagem do logo do Fynx usado na prévia em tela |

## Como conduzi a IA

Trabalhei em etapas curtas e conferi cada resultado antes de seguir:

1. **Entender antes de construir:** pedi a explicação do desafio, do papel de cada arquivo da base e do
   que a banca espera, e um plano de estudo focado no case.
2. **Explorar os dados reais:** a IA abriu os arquivos e agrupou os textos dos pedidos em modelos. Foi aí
   que apareceram os 9 cenários do gabarito e os defeitos de cada origem.
3. **Construir por módulo:** leitores → normalização → pedidos e cadastro → extração → decisão pela política →
   avaliação. Depois de cada módulo, conferi as contagens (registros lidos e defeitos) contra o esperado.
4. **Medir no gabarito** a cada mudança, olhando acurácia, envios indevidos, protocolo e arquivo.
5. **Escrever testes** com dados sintéticos para cada formato e para cada regra da política.

### Principais pedidos (prompts)

Pedidos feitos durante o desenvolvimento, com pequenos ajustes de redação:

- "Me explique o desafio, o objetivo, o que os gestores esperam e o que significa cada arquivo da base."
- "Leia a página do desafio e garanta que vamos cumprir todos os entregáveis, com um estudo focado no que a banca
  vai avaliar." (levou ao mapa dos 8 entregáveis no README, conferido na revisão final)
- "Prefiro fazer com Golang." (troca da sugestão inicial de Python)
- "Ficou claro, vamos começar." (início da construção, módulo por módulo, medindo no gabarito)
- "Esse entregável está consistente ou simplista demais? Critique e bata os pontos frente à página do desafio."
- "Prefiro validar o LLM agora." (teste contra a API real, que revelou o erro do `temperature`)
- "Seja crítico: construímos de fato um agente de IA ou uma automação em código? Compare os prós e contras de
  colocar o LLM no centro." (levou ao esforço de raciocínio: o LLM conduz as ferramentas e um guardrail em código
  protege a permissão)
- "Como levamos o agente de IA para 100%?" (levou à investigação dos 3 erros pelo rastro, sem decorar casos)
- "O LLM deve participar das decisões onde agrega, não só como acessório." (levou ao esforço adaptativo:
  raciocínio do LLM nos casos difíceis, esforço rápido nos inequívocos)
- "Faça a revisão final." (encontrou as 7 respostas vazias)
- "Construa pelo menos uma tela de demonstração onde, ao arrastar os arquivos do desafio, chamamos o agente."
  (levou à prévia em tela, `cmd/painel`)

## O que aceitei, ajustei ou rejeitei

| Sugestão ou versão da IA | Decisão | Motivo |
|---|---|---|
| Regras em código para a decisão; LLM só para extrair texto fora do padrão | ✅ Aceito como base | O erro grave é de permissão, uma regra exata; por isso a checagem de permissão ficou em código desde o início e depois virou o guardrail do raciocínio do LLM |
| Biblioteca externa para ler Excel | 🔁 Trocado | O ambiente de desenvolvimento não tinha acesso ao repositório de módulos; como um `.xlsx` é um zip de XMLs, troquei por um leitor com a biblioteca padrão, e o projeto ficou sem dependências |
| 1ª versão do leitor XML (interpretava o arquivo inteiro de uma vez) | ❌ Rejeitado | Ao conferir a contagem (144.664 de 150.000), vi que um erro de sintaxe derrubava o arquivo inteiro. Trocado por leitura registro a registro com reparos |
| 1ª versão do leitor de largura fixa (por expressão regular) | ❌ Rejeitado | Descartava 716 linhas válidas com valor negativo ou CNPJ em branco. Trocado por leitura posicional |
| Corrigir ano 2027 para 2026 e dia/mês invertidos | ✅ Aceito, com sinalização | A base inteira é de 2026; cada correção fica contada no relatório |
| Aceitar comprovante sem valor/data como correspondência | ❌ Rejeitado | A regra 5 proíbe aproximar; aumentaria o risco de enviar o documento errado |
| Deduzir a área de um centro de custo inexistente pelo prefixo (`CC-TEC-99` → Tech) | ❌ Rejeitado | Seria palpite sobre permissão |
| Usar o CC padrão do fornecedor quando o CC do comprovante é inexistente | 🔁 Revisto na revisão crítica | A política só manda usar o padrão quando o comprovante não traz o CC; CC inexistente passou a ser escalado (na dúvida, não envia) |
| Leitura da resposta do LLM só pelo 1º bloco de texto | 🔁 Corrigido após teste real | Na 2ª execução, 45/50 chamadas concordaram com o esforço rápido e 5 voltaram em formato não esperado (bloco de raciocínio antes do texto ou JSON cercado de texto). A validação da saída rejeitou as 5; depois disso, a leitura passou a juntar só os blocos de texto e extrair o objeto JSON. Na 3ª execução: 50/50 |
| Chamada ao LLM com `temperature: 0` | 🔁 Corrigido após teste real | Na 1ª execução com a API, as 50 chamadas falharam (erro 400: o Claude Haiku 5.5 não aceita mais `temperature`). Removido o parâmetro; a consistência vem do JSON obrigatório e da validação |
| Resposta do raciocínio do LLM com 7 linhas (a política limita a 5) | 🔁 Corrigido após teste real | No primeiro teste do esforço de raciocínio com a API, o LLM escreveu respostas em formato de lista, com 7 linhas. Acrescentei ao código a correção de forma (junta as linhas num parágrafo) e um teste |
| Medir o raciocínio só em 30 pedidos | 🔁 Ampliado para os 200 | Com 30 pedidos, o raciocínio tinha menos evidência que o esforço rápido (200). Rodei nos 200 do gabarito: 197/200, 0 envios indevidos |
| Raciocínio com 197/200: 3 pedidos com nome digitado errado ("Pama" → "Pampa") viraram "pedir informação" | 🔁 Investigado e corrigido | Rodei o raciocínio só nesses 3 (`-agente-ids`) com o rastro completo. A ferramenta achava o fornecedor certo e um único pagamento, mas o LLM tratava o erro de digitação como ambiguidade, e de forma inconsistente: na reexecução, 2 dos 3 mudaram de decisão. Em vez de decorar os casos, esclareci a regra ("erro de digitação não é ambiguidade") nas instruções e na resposta da ferramenta. Resultado: 200/200 |
| 1ª versão: decisão só por código em todos os pedidos (o LLM não entrava no `predicoes.csv`) | 🔁 Evoluído para agente com esforço adaptativo | Cada pedido passou a receber o esforço de que precisa. Nos inequívocos (90%), o agente resolve direto com as ferramentas: milissegundos, custo zero e sempre a mesma decisão. Nos difíceis (10%), o LLM interpreta o texto (erro de digitação, apelido, fornecedor não encontrado) e conduz as ferramentas. Assim o LLM entra só onde agrega: US$ 0,86 para os 8.000 pedidos, contra US$ 9,22 com raciocínio em todos. Antes de adotar, comparei pedido a pedido com o esforço rápido: 100% de concordância nas ações dos 788 casos difíceis |
| Revisão final: 7 respostas vazias no `predicoes.csv` (o LLM decidiu, mas não escreveu a resposta) | 🔁 Corrigido | Encontrado na auditoria linha a linha antes do envio. O guardrail passou a preencher resposta vazia com a resposta padrão do código, e as 7 linhas foram corrigidas com exatamente essa resposta. Na mesma revisão, o guardrail passou a proteger também as perguntas (pedir informação não pode citar valores nem protocolos) e removi um caminho de código que tinha ficado sem uso |
| Prévia em tela para a demonstração (`cmd/painel`) | ✅ Aceito como extra | Usa o mesmo código do terminal. Validei na minha máquina: sem o LLM, o `predicoes.csv` da tela é idêntico ao do terminal; com o LLM em 12 pedidos difíceis, as decisões dos 7.800 pedidos são as mesmas e só muda o texto escrito pelo LLM. A chave fica só no programa local. O comprovante aparece mascarado e só nos envios |
| Discussão "criamos um agente de IA ou uma automação?" | ✅ Aceito: LLM conduzindo as ferramentas, com guardrail | Na revisão crítica, concluí que decidir só por código seria uma automação com um componente de IA. Com o LLM conduzindo as ferramentas, o Fynx passou a entender pedidos que regras fixas não cobrem, sem abrir mão da segurança: o código tem a palavra final na permissão, e o raciocínio teve 0 envios indevidos nos 200 pedidos do gabarito |
| Justificativa "não encontrado no cadastro nem nos comprovantes" | 🔁 Corrigido na revisão crítica | O código só verifica o cadastro de fornecedores; a frase afirmava mais do que foi checado |
| Usar a área escrita na assinatura do e-mail | ❌ Rejeitado | 331 e-mails têm área diferente do cadastro; a permissão vem só do cadastro |
| Formato da coluna `protocolo` em "pedir informação" (só o 1º candidato) | 🔁 Ajustado | Comparando com o gabarito, ele lista os candidatos separados por ` \| `; ajustei para o mesmo padrão |
| Limite de 2 letras para nomes com erro de digitação | ✅ Aceito | Resolve "Orbitl" → "Orbital" sem confundir "Ltda" com "ME" (distância ≥ 3) |
| Escalonamento sem citar valor, data ou protocolo na resposta | ✅ Aceito | O solicitante pode não ter permissão; a resposta não pode vazar o dado |

## Revisão manual

Conferido por mim em 16/12/2026, antes da entrega:

- [x] Li o código de cada pacote e sei explicar o fluxo do pedido até a decisão: a escolha de esforço
  (`roteador.go`), o esforço rápido e a checagem de permissão (`decisao.go`), o raciocínio com ferramentas
  e o guardrail (`agentico.go`) e a leitura dos formatos com defeito (`leitores.go`).
- [x] Rodei `go test ./...` e `go run ./cmd/agente -saida <pasta temporária>` na minha máquina: testes
  passando, 200/200 no gabarito e 0 envios indevidos.
- [x] Conferi manualmente uma amostra de 9 pedidos do `predicoes.csv` (3 de cada ação, sendo 3 decididos
  pelo raciocínio do LLM): folha para RH, 2ª via, nome com erro de digitação, pedido só com o fornecedor,
  apelido, escalonamentos por permissão e fornecedor inexistente. Concordo com todas as decisões.
- [x] Conferi que nenhuma resposta mostra conta completa ou código de barras: busca por sequências de 5 ou
  mais dígitos fora do protocolo nas 7.800 respostas, com 0 ocorrências.
- [x] Revisei as premissas de horas e custo em `docs/custo.md`. A de 8 minutos por pedido é uma estimativa
  minha e precisa ser validada com o time financeiro; por isso o documento traz a sensibilidade de 5 a 12 minutos.

## Validação

- **Gabarito:** 200/200 ações corretas, 0 envios indevidos, 100/100 protocolos e arquivos corretos nos envios.
- **Testes automatizados:** 23 testes (com CI no GitHub Actions) cobrindo a escolha de esforço, o guardrail do raciocínio, os 6 formatos de
  entrada, a normalização, as 6 regras e as máscaras de dados bancários.
- **LLM contra a API real (Claude Haiku 5.5, 50 pedidos espalhados pela base):** 50/50 com o mesmo fornecedor
  e valor do esforço rápido, 0 falhas, ~334 tokens de entrada e ~65 de saída por pedido (`results/comparacao_llm.md`).
- **Raciocínio forçado nos 200 pedidos do gabarito (`-agente-amostra 200`):** **200/200** corretos, 0 envios
  indevidos, 0 envios bloqueados pelo guardrail, 20 respostas com a forma corrigida, 3,6 chamadas e US$ 0,0012 por pedido
  (`results/comparacao_agente.md`).
- **Fluxo completo com esforço adaptativo (com a chave de API configurada):** 811 pedidos com esforço de raciocínio (2.640
  chamadas ao LLM, US$ 0,86, 0 falhas de API, 0 envios bloqueados pelo guardrail), 200/200 no gabarito e 100%
  de consistência de ações com o esforço rápido nos 788 pedidos difíceis do `predicoes.csv` (`results/roteamento.csv`).
- **Limites conhecidos:** o gabarito tem só 200 pedidos e a base é sintética; em produção, eu faria uma fase
  de calibração com amostragem humana dos envios automáticos. O texto das respostas escritas pelo LLM é menos
  padronizado que o do código (às vezes comenta o erro de digitação do pedido): o guardrail garante a segurança
  e a forma, não o estilo. Em produção, eu daria ao LLM um modelo de resposta.
