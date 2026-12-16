# ARA 132 · Mapas Mentais

![Demonstração do ARA 132](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="Logo do ARA 132">

> **Ideia no centro, ramos em volta: o assunto inteiro num olhar só.**

O ARA 132 é o agente de **mapas mentais** da família ARA: ele organiza suas
ideias numa árvore radial para estudar e planejar, valida a estrutura
(ramos duplicados, profundidade, tamanho), calcula métricas do mapa e
exporta o esboço em Markdown. O layout é determinístico — o ângulo de cada
ramo é proporcional às suas folhas — então o mesmo mapa desenha sempre do
mesmo jeito. Tudo roda **na sua máquina**, em Go só com a biblioteca padrão.

![Interface do ARA 132](assets/print.png)

## O que ele faz

- **Mapa radial desenhado** — centro, ramos e sub-ramos posicionados pelo
  próprio código, na UI e no SVG do gráfico.
- **Adicionar ramos ao vivo** — escolha onde pendurar, digite o ramo e veja
  o mapa redesenhar com métricas atualizadas.
- **Validação honesta** — título vazio, irmãos duplicados, mapa fundo ou
  grande demais viram erro claro, não desenho quebrado.
- **Métricas** — nós, profundidade, folhas, ramos principais e maior ramo.
- **Esboço em Markdown** — o mapa como lista indentada, pronto para colar
  nas suas anotações.
- **UI índigo escura com vidro e neon rosa** — mapa radial como herói,
  pílulas de navegação e números grandes.

![Mapa radial da demonstração](assets/grafico.svg)

## Demonstração

```bash
./bin/ara132 demo
```

Saída real da demonstração (dados fictícios fixos, offline):

```text
ARA 132 · Mapas Mentais — demonstração (dados fictícios, offline)
Data de referência: 2026-12-16

Nós: 13 · profundidade: 2 · folhas: 8 · ramos principais: 4
Maior ramo: Luz (3 nós)

Esboço do mapa:
- Fotossíntese
  - Luz
    - Clorofila
    - Fase clara
  - Água
    - Raízes
    - Transpiração
  - CO₂
    - Estômatos
    - Ciclo de Calvin
  - Produtos
    - Glicose
    - Oxigênio
```

## Como rodar

Pré-requisito: Go 1.22 ou mais novo. Nada para baixar.

```bash
./bin/ara132 serve                       # UI + API em http://127.0.0.1:1320
./bin/ara132 analisar exemplo/mapa.json
./bin/ara132 grafico assets/grafico.svg
make check                               # testes + gráfico byte a byte + demo
```

## Formato do mapa

```json
{
  "titulo": "Fotossíntese",
  "filhos": [
    { "titulo": "Luz", "filhos": [ { "titulo": "Clorofila" } ] }
  ]
}
```

Até 6 níveis de profundidade e 500 nós; irmãos não podem repetir título.

## API local

Servidor só em `127.0.0.1:1320`:

| Rota | Método | O que faz |
| --- | --- | --- |
| `/` | GET | Interface web |
| `/api/health` | GET | `{"ok":true,"agente":"ara132","porta":1320}` |
| `/api/demo` | GET | Mapa da demo com métricas, posições e esboço |
| `/api/mapa` | POST | Analisa `{"mapa":{...}}` e devolve o layout radial |

## Testes

```bash
go test ./... -count=1   # ou: make test
```

Cobrem métricas, validação, layout radial determinístico, esboço, gráfico
e o servidor (health/demo/POST/página/erro 400).

## Privacidade

Local e privado por desenho: o servidor escuta apenas em `127.0.0.1`, não há
CDN, fonte externa, telemetria nem qualquer chamada de rede.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
