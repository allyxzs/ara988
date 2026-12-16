# ⛏️ ARA 988 · Arqueologia Digital

![demo](assets/demo.gif)

![logo](assets/logo.svg)

> **Passado reconstruído com escaneamento e IA** — uma trincheira em grade, pincel na mão e fragmentos numerados.

Escavação **simulada e rotulada** de um sítio fictício: três camadas (Superfície, Ocupação, Fundação), 15 fragmentos numerados numa grade 8×6, reconstrução 2D procedural com tipo dominante e **incerteza explícita por célula**. Nenhum sítio real é representado.

![print da escavação](assets/print.png)

## O que faz

- **Escava** o sítio da demo ou o seu JSON: camadas por profundidade, contagem por tipo/período, preservação média.
- **Reconstrói em 2D**: cada célula ganha tipo dominante e incerteza (vazia = 0,92, quase tudo hipótese; densa e confiante = perto de 0,08).
- **Grade interativa** em `127.0.0.1:9880`: clique nas células, filtre pelo corte lateral das camadas e veja as etiquetas numeradas.
- Valida o arquivo: fragmento fora da grade, id duplicado, confiança fora de 0..1 e camadas fora de ordem são recusados com erro claro.

## Demo conferida

```text
ARA 988 · Arqueologia Digital — escavação simulada
SIMULAÇÃO rotulada: sítio, camadas e fragmentos são fictícios; reconstrução procedural não substitui trabalho arqueológico real nem autorização de escavação.

Sítio: Sítio Fictício da Colina (simulado) · grade 8x6 · referência fixa 2026-12-16
Fragmentos numerados: 15 · preservação média 0.721 · incerteza média 0.792

Camadas (da superfície ao fundo):
  Superfície    10 cm · 3 fragmentos · confiança média 0.753
  Ocupação      45 cm · 7 fragmentos · confiança média 0.786
  Fundação      95 cm · 5 fragmentos · confiança média 0.610

Por tipo:
  carvão         1
  cerâmica       6
  metal          1
  osso           3
  pedra lascada  3
  vidro          1

Célula mais densa: (3,2) · 3 fragmentos · dominante cerâmica · incerteza 0.117

Mapa de incerteza (0 = certo, 9 = quase tudo hipótese):
  9 3 9 9 9 9 4 9 
  9 9 9 4 9 9 9 9 
  9 9 9 1 4 9 9 9 
  9 9 4 9 3 4 9 9 
  9 9 4 3 9 5 9 9 
  9 9 9 9 9 9 5 9 

Reconstrução procedural (simulada): 15 fragmentos em 3 camadas; célula mais densa (3,2) com 3 fragmentos de cerâmica; incerteza média 0.792 — células vazias continuam hipótese, não ausência comprovada.
```

![mapa da escavação](assets/grafico.svg)

## Como rodar

Pré-requisito: Go 1.22+. Zero dependências — só a biblioteca padrão.

```sh
./bin/ara988 demo                        # escava o sítio fictício
./bin/ara988 escavar exemplo/sitio.json  # seu sítio em JSON
./bin/ara988 grafico assets/grafico.svg  # mapa determinístico
./bin/ara988 serve                       # http://127.0.0.1:9880/
make check                               # vet + testes + gráfico + comandos
```

## API local

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara988","porta":9880,...}` |
| `GET /api/demo` | resultado da escavação + camadas detalhadas |
| `POST /api/escavar` | escava o sítio JSON enviado no corpo |

## Testes

```sh
go test ./... -count=1   # núcleo, validação, exemplo, gráfico e servidor
```

## Privacidade e limites honestos

- Roda só em `127.0.0.1`, sem rede externa, contas ou telemetria.
- **Simulação rotulada**: sítio, camadas e fragmentos são fictícios; a reconstrução é procedural e a incerteza é um modelo de brinquedo — célula vazia é hipótese, não ausência comprovada.
- Escavação real exige autorização dos órgãos competentes, profissionais e respeito às comunidades ligadas ao patrimônio. Isto não substitui nada disso.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
