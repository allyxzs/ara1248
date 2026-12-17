<p align="center"><img src="assets/demo.gif" alt="ARA 1248 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1248 logo" width="120"></p>

# ARA 1248 — Asistente de Proveedores

**ARA 1248 · Assistente de Fornecedores — automatiza tarefas repetitivas de fornecedores (família ARA 12xx)**

**Borradores de pedidos recurrentes, recordatorios de reposición y listas de seguimiento para tus proveedores — planificado localmente, enviado por ti.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1248/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1248 automatiza la rutina repetitiva con proveedores a partir de los datos que aportas (stock, stock mínimo, uso diario, plazo de entrega, tamaño del paquete, precio, ciclo recurrente):

- **Recordatorios de reposición**: punto de reposición = stock mínimo + uso diario × plazo; los artículos entran en la cola como urgentes / vencen pronto / recurrentes vencidos, con la pista "pedir en N días"
- **Borradores de pedidos recurrentes**: los ciclos vencidos entran en la cola aunque el stock sea sano; un ciclo recurrente sumado a stock bajo sube la prioridad
- **Cantidades sugeridas** redondeadas a paquetes enteros con margen de 7 días, con costo estimado por línea y total
- **Lista de seguimiento** por elemento (confirmar precio, confirmar plazo, aprobación humana, programar entrega, seguir hasta la recepción) con progreso
- **Borradores de mensaje** agrupados por proveedor, listos para copiar — en inglés, portugués o español
- Panel oscuro premium violeta real con vidrio y cola de automatización; interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG generado por el propio código

No se envía nada: ARA 1248 solo genera borradores y planes locales para tu revisión.

## Interfaz

![ARA 1248](assets/print.png)

## Gráfico generado por el propio código

![grafico](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Go, solo biblioteca estándar.

```bash
./bin/ara1248 demo
./bin/ara1248 demo --lang es
./bin/ara1248 plan exemplo/fornecedores.json
./bin/ara1248 grafico assets/grafico.svg
./bin/ara1248 serve   # http://127.0.0.1:12480
make check
```

## Demo determinista

```text
ARA 1248 — Supplier Assistant (demo, 2026-12-17)
- Café Serra Alta    Coffee beans 1 kg      urgent         stock 6  reorder 16  order 24 units  est. 1029.60  order-by +0d
- MedSupply          Nitrile gloves (box)   urgent         stock 12  reorder 27  order 36 units  est. 1116.00  order-by +0d
- LimpaTudo          Detergent 5 L          due_soon       stock 9  reorder 10  order 8 units  est. 464.00  order-by +6d
- Papelaria Central  Toner cartridge        recurring_due  stock 3  reorder 2.75  order 1 units  est. 289.00  order-by +15d
6 items · 4 in queue (2 urgent, 1 due soon, 1 recurring) · estimated total 2898.60 · 4 supplier drafts (not sent)
```

## Ejemplo de entrada

Ver [`exemplo/fornecedores.json`](exemplo/fornecedores.json) — datos ficticios fijos (fecha de referencia 2026-12-17), totalmente sin conexión. Cada artículo: `supplier`, `sku`, `name`, `stock`, `min_stock`, `daily_use`, `lead_time_days`, `pack_size`, `unit_price`, `last_order_days_ago`, `recurring_every_days`.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1248","porta":12480}` |
| GET | `/api/demo?lang=en\|pt\|es` | cola y borradores de la demo determinista |
| POST | `/api/plan` | planifica desde `{"lang":"es","items":[...]}` |

## Pruebas

```bash
make test
make check   # pruebas + diff del gráfico byte a byte + demo + ejemplo
```

Las pruebas cubren el cálculo del punto de reposición, el redondeo por paquete, la prioridad de la cola, la agrupación de borradores en los tres idiomas, la página trilingüe (mismas claves i18n en EN/PT/ES, selector, `localStorage`) y los tres READMEs enlazados.

## Privacidad

Funciona solo en `127.0.0.1:12480`, sin conexión, sin telemetría, sin CDN y sin nube. Los datos de proveedores nunca salen de tu máquina y no se envía ningún mensaje a ningún sitio. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

ARA 1248 genera **solo borradores y planes locales**. No envía pedidos, no contacta proveedores, no firma nada ni paga a nadie, y no sustituye la aprobación humana, los contratos, la negociación de precios, el control de calidad ni tu política de compras. Las cantidades y estimaciones siguen las reglas simples anteriores y los precios/usos que aportas — revisa cada borrador antes de enviarlo tú.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
