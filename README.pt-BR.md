<p align="center"><img src="assets/demo.gif" alt="ARA 1248 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1248 logo" width="120"></p>

# ARA 1248 — Assistente de Fornecedores

**ARA 1248 · Assistente de Fornecedores — automatiza tarefas repetitivas de fornecedores (família ARA 12xx)**

**Rascunhos de pedidos recorrentes, lembretes de reposição e checklists de follow-up para seus fornecedores — planejado localmente, enviado por você.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1248/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1248 automatiza a rotina repetitiva com fornecedores a partir dos dados que você informa (estoque, estoque mínimo, uso diário, prazo de entrega, tamanho do pacote, preço, ciclo recorrente):

- **Lembretes de reposição**: ponto de reposição = estoque mínimo + uso diário × prazo; itens entram na fila como urgentes / vencendo logo / recorrentes vencidos, com a dica "pedir em até N dias"
- **Rascunhos de pedidos recorrentes**: ciclos vencidos entram na fila mesmo com estoque saudável; ciclo recorrente somado a estoque baixo sobe a prioridade
- **Quantidades sugeridas** arredondadas para pacotes inteiros com margem de 7 dias, com custo estimado por linha e total
- **Checklist de follow-up** por item (confirmar preço, confirmar prazo, aprovação humana, agendar entrega, acompanhar até o recebimento) com progresso
- **Rascunhos de mensagem** agrupados por fornecedor, prontos para copiar — em inglês, português ou espanhol
- Dashboard escuro premium violeta real com vidro e fila de automação; interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG gerado pelo próprio código

Nada é enviado: o ARA 1248 só gera rascunhos e planos locais para sua revisão.

## Interface

![ARA 1248](assets/print.png)

## Gráfico gerado pelo próprio código

![grafico](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Go, só biblioteca padrão.

```bash
./bin/ara1248 demo
./bin/ara1248 demo --lang pt
./bin/ara1248 plan exemplo/fornecedores.json
./bin/ara1248 grafico assets/grafico.svg
./bin/ara1248 serve   # http://127.0.0.1:12480
make check
```

## Demo determinística

```text
ARA 1248 — Supplier Assistant (demo, 2026-12-17)
- Café Serra Alta    Coffee beans 1 kg      urgent         stock 6  reorder 16  order 24 units  est. 1029.60  order-by +0d
- MedSupply          Nitrile gloves (box)   urgent         stock 12  reorder 27  order 36 units  est. 1116.00  order-by +0d
- LimpaTudo          Detergent 5 L          due_soon       stock 9  reorder 10  order 8 units  est. 464.00  order-by +6d
- Papelaria Central  Toner cartridge        recurring_due  stock 3  reorder 2.75  order 1 units  est. 289.00  order-by +15d
6 items · 4 in queue (2 urgent, 1 due soon, 1 recurring) · estimated total 2898.60 · 4 supplier drafts (not sent)
```

## Exemplo de entrada

Veja [`exemplo/fornecedores.json`](exemplo/fornecedores.json) — dados fictícios fixos (data de referência 2026-12-17), totalmente offline. Cada item: `supplier`, `sku`, `name`, `stock`, `min_stock`, `daily_use`, `lead_time_days`, `pack_size`, `unit_price`, `last_order_days_ago`, `recurring_every_days`.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1248","porta":12480}` |
| GET | `/api/demo?lang=en\|pt\|es` | fila e rascunhos da demo determinística |
| POST | `/api/plan` | planeja a partir de `{"lang":"pt","items":[...]}` |

## Testes

```bash
make test
make check   # testes + diff do gráfico byte a byte + demo + exemplo
```

Os testes cobrem a conta do ponto de reposição, o arredondamento por pacote, a prioridade da fila, o agrupamento de rascunhos nos três idiomas, a página trilíngue (mesmas chaves i18n em EN/PT/ES, seletor, `localStorage`) e os três READMEs linkados.

## Privacidade

Roda só em `127.0.0.1:12480`, offline, sem telemetria, sem CDN e sem nuvem. Os dados de fornecedores nunca saem da sua máquina e nenhuma mensagem é enviada a lugar algum. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

O ARA 1248 gera **apenas rascunhos e planos locais**. Não envia pedidos, não contata fornecedores, não assina nada nem paga ninguém, e não substitui aprovação humana, contratos, negociação de preço, conferência de qualidade nem sua política de compras. Quantidades e estimativas seguem as regras simples acima e os preços/usos que você informa — revise cada rascunho antes de enviar você mesmo.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
