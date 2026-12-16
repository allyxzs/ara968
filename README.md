<p align="center">
  <img src="assets/demo.gif" width="820" alt="Carta náutica de pergaminho: boias amarelas surgindo com suas setas de corrente, ao lado do diário de bordo">
</p>

<p align="center">
  <img src="assets/logo.svg" width="96" alt="Boia amarela sobre as ondas">
</p>

<h1 align="center">ARA 968 — Oceanos Inteligentes</h1>

<p align="center"><em>Mares monitorados por sensores e satélites — na carta de pergaminho.</em></p>

<p align="center">
  <img src="assets/print.png" width="820" alt="Carta náutica com boias amarelas, correntes, rosa dos ventos e diário de bordo">
</p>

> **Simulação rotulada:** as boias são **fictícias** e os valores vêm de
> **fórmulas de brinquedo** com seed fixa. Nenhum sensor ou satélite
> real é consultado. Alertas e incertezas servem para aprender o método
> de um monitoramento oceânico — não para navegar nem decidir nada.

O **Oceanos Inteligentes** lança uma grade de boias fictícias num
Atlântico de brinquedo e lê, para cada uma, temperatura da superfície
(com **incerteza explícita** de ±0,15 °C e anomalia contra a base),
**pH**, **corrente** (velocidade e direção), salinidade e altura de
ondas. Você controla o cenário — **aquecimento**, **acidificação** e
**correnteza** — e o agente levanta **alertas** de onda de calor
marinha simulada, pH baixo e mar grosso, com médias do conjunto.

## Exemplo conferido (demo determinística)

`./bin/ara968 demo` — seed 968, 8 boias, aquecimento +0,90 °C:

```text
ARA 968 — Oceanos Inteligentes (carta náutica com boias amarelas)
SIMULAÇÃO ROTULADA: boias e mar fictícios, gerados por fórmulas de brinquedo. Não é monitoramento oceânico real; alertas e incertezas servem para aprender o método.

params: seed=968 boias=8 aquecimento_c=0.90 acidificacao_ph=0.08 correnteza=1.00 data_referencia=2026-12-16
temp_media_c: 23.5
anomalia_media_c: 1.07
ph_medio: 8.00
corrente_media_ms: 0.78

alertas (1):
  - nenhum alerta na simulação — mar fictício calmo

boias fictícias (nome lat lon temp_c±inc anomalia ph corrente ondas):
  Albatroz          -30.2  -50.4   19.9±0.15  +1.32  8.02  0.61 m/s  84°  2.5 m
  Baleia-Franca     -19.5  -49.9   22.7±0.15  +1.16  8.03  0.69 m/s 116°  0.8 m
  Caravela          -12.1  -49.9   24.7±0.15  +1.09  8.01  0.63 m/s 143°  0.8 m
  Dourado            -3.7  -50.4   27.2±0.15  +1.23  8.00  0.63 m/s 193°  1.9 m
  Estrela-do-Mar    -31.3  -35.3   19.4±0.15  +1.21  7.99  0.90 m/s 260°  2.2 m
  Farol-Perdido     -19.3  -34.3   22.8±0.15  +1.17  8.01  0.76 m/s 291°  1.2 m
  Gaivota           -12.0  -36.4   24.4±0.15  +0.78  7.98  1.06 m/s  347°  2.1 m
  Horizonte          -2.0  -38.9   27.1±0.15  +0.63  7.98  1.06 m/s  16°  2.1 m
```

<p align="center">
  <img src="assets/grafico.svg" width="820" alt="Carta náutica SVG gerada pelo código, com boias, correntes e rosa dos ventos">
</p>

A carta é gerada pelo próprio código
(`./bin/ara968 grafico assets/grafico.svg`) e conferida byte a byte no CI.

## Como rodar

Só Go 1.22+ e biblioteca padrão — zero dependências, sem rede.

```sh
./bin/ara968 demo                          # mar fictício da demo
./bin/ara968 monitorar exemplo/boias.json  # seus parâmetros (JSON)
./bin/ara968 monitorar --aquecimento-c 2.5 --acidificacao-ph 0.3
./bin/ara968 grafico assets/grafico.svg    # carta náutica SVG
./bin/ara968 serve                         # carta web em 127.0.0.1:9680
./bin/ara968 --version
```

Ou pelos atalhos: `make demo`, `make serve`, `make test`, `make check`.

## A interface: carta náutica

A página é o objeto: pergaminho manchado com grade lat/lon tracejada,
costa de terra firme fictícia, rosa dos ventos e **boias amarelas
clicáveis** (vermelhas quando em alerta), cada uma com sua **seta de
corrente animada**. Ao lado, o diário de bordo com os controles do
cenário, selos de médias e a ficha da boia clicada.

## API JSON local

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok": true, "agente": "ara968", "nome": "Oceanos Inteligentes", "porta": 9680, "simulacao_rotulada": true}` |
| `GET /api/demo` | monitoramento completo da demo (boias, médias, alertas) |
| `POST /api/monitorar` | idem, com `{"seed", "boias", "aquecimento_c", "acidificacao_ph", "correnteza"}` |

## Testes

```sh
make test    # 9 testes: núcleo, alertas, gráfico, servidor
make check   # testes + gráfico byte a byte + demo + exemplo
```

## Privacidade

Local e privado: o servidor escuta só em `127.0.0.1:9680`, nada sai da
máquina, sem telemetria e sem CDN.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
