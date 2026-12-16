# Métricas no conjunto de treino (200 pedidos com gabarito)

- **Acurácia da ação:** 200/200 (100.0%)
- **Envios indevidos (erro grave):** 0
- **Protocolo correto nos envios:** 100/100 (100.0%)
- **Arquivo correto nos envios:** 100/100 (100.0%)

## Acerto por ação

| Ação esperada | Acertos | Total | % |
|---|---|---|---|
| enviar | 100 | 100 | 100.0% |
| pedir_informacao | 50 | 50 | 100.0% |
| escalar | 50 | 50 | 100.0% |

## Matriz de confusão (linhas = esperado, colunas = previsto)

| | enviar | pedir_informacao | escalar |
|---|---|---|---|
| **enviar** | 100 | 0 | 0 |
| **pedir_informacao** | 0 | 50 | 0 |
| **escalar** | 0 | 0 | 50 |
