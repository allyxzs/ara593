# ARA 593 · Antiguidades & Leilões

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="120" alt="logo do ARA 593: martelo de leilão e plaqueta 13">

**A mesa do leiloeiro na sua máquina** — avaliação, procedência e lances em
leilões, organizados localmente: peças com a cadeia de donos/eventos que você
registrou, lances por plaqueta, teto definido por você com alerta ao passar
dele, próximo lance sugerido pelo incremento que você informou e arremates
com a comissão informada. Família ARA 5xx (Agentes de Domínio), local e
privado: roda só em `127.0.0.1:5930`, sem rede externa, sem telemetria, só
biblioteca padrão do Go.

> **Ressalva honesta:** este agente **não avalia autenticidade nem valor** de
> nenhuma peça. Ele só organiza os registros informados pelo usuário
> (procedência declarada, lances, teto e comissão). Autenticidade e valor são
> trabalho de especialista — aqui, quem informa é você, e o agente apenas
> soma, ordena e avisa quando um lance passa do teto que você definiu.

## O que faz

- **Peças e procedência registrada** — cada lote guarda a cadeia de
  donos/eventos informada (ano, dono, evento), ordenada por ano, com o número
  de elos e os anos cobertos; lote sem procedência registrada gera aviso.
- **Lances e teto definido pelo usuário** — maior lance e plaqueta líder,
  **alerta quando o maior lance passa do teto** (e quando o próximo lance
  sugerido passaria dele), margem até o teto.
- **Próximo lance sugerido** — lance inicial informado (sem lances) ou maior
  lance + incremento informado.
- **Arremates** — total com a comissão informada por peça
  (`valor + comissão%`) e total estimado de todos os arremates.
- **Gráfico SVG determinístico** gerado pelo próprio código
  (maior lance × teto definido por lote).
- **Interface-objeto**: a mesa do leiloeiro em madeira escura, com martelo e
  base de batida, plaqueta numerada 13 que se levanta ao dar um lance e
  fichas de lote em papel creme sobre a mesa.

## Demo (saída real, dados fictícios)

```console
$ ./bin/ara593 demo
ARA 593 — Antiguidades & Leilões (demo offline, dados fictícios)
Ressalva honesta: este agente não avalia autenticidade nem valor de nenhuma peça; ele só organiza os registros informados pelo usuário (procedência declarada, lances, teto e comissão).

Lote 1 · Relógio de bolso de prata (Relojoaria)
  procedência registrada: 3 elos, 87 anos cobertos
    1924 — Família Almeida (fictícia): compra registrada em inventário
    1968 — Coleção B. Prado (fictícia): herança registrada
    2011 — Antiquário Central (fictício): consignação para leilão
  3 lances · maior R$ 1.300,00 (plaqueta 07) · próximo sugerido R$ 1.400,00 · teto definido R$ 1.500,00
  se arrematar agora: R$ 1.300,00 + comissão R$ 130,00 = R$ 1.430,00
Lote 2 · Vaso de cerâmica azul (Cerâmica)
  procedência registrada: 2 elos, 44 anos cobertos
    1955 — Ateliê Serra (fictício): peça de ateliê registrada
    1999 — M. Duarte (fictícia): compra em feira registrada
  2 lances · maior R$ 650,00 (plaqueta 13) · próximo sugerido R$ 700,00 · teto definido R$ 600,00
  se arrematar agora: R$ 650,00 + comissão R$ 65,00 = R$ 715,00
  ⚠ ALERTA: maior lance R$ 650,00 passou do teto definido R$ 600,00
Lote 3 · Mapa antigo emoldurado (Cartografia)
  procedência registrada: nenhuma
  sem lances · próximo lance sugerido R$ 450,00 · teto definido R$ 900,00
  ⚠ ALERTA: sem procedência registrada pelo usuário

Resumo: 3 peças · 5 lances · 1 acima do teto · total estimado dos arremates R$ 2.145,00
```

![print da interface](assets/print.png)

![gráfico maior lance × teto](assets/grafico.svg)

## Como rodar

Requer Go 1.22+. O lançador compila na primeira chamada:

```console
./bin/ara593 demo                              # demonstração offline
./bin/ara593 analisar exemplo/catalogo.json    # resume um catálogo JSON
./bin/ara593 arremate 1300 10                  # arremate + comissão informada
./bin/ara593 grafico assets/grafico.svg        # gráfico SVG determinístico
./bin/ara593 serve                             # http://127.0.0.1:5930
./bin/ara593 --version
```

Na interface web, o botão de cada lote levanta a sua plaqueta 13 com o
próximo lance sugerido e recalcula tudo pela API — inclusive o alerta se o
lance passar do teto que você definiu.

### Formato do catálogo (`exemplo/catalogo.json`)

```json
{
  "pecas": [{
    "id": 1, "nome": "Relógio de bolso de prata", "categoria": "Relojoaria",
    "procedencia": [{"ano": 1924, "dono": "Família Almeida (fictícia)",
                     "evento": "compra registrada em inventário"}],
    "lanceInicial": 800, "teto": 1500, "incremento": 100, "comissaoPct": 10
  }],
  "lances": [{"pecaId": 1, "plaqueta": "07", "valor": 900}]
}
```

`teto: 0` significa sem teto definido. Incremento precisa ser maior que
zero e a comissão ficar entre 0 e 100%.

## API (só localhost)

| Método | Rota | Resposta |
| --- | --- | --- |
| GET | `/api/health` | `{"ok":true,"agente":"ara593","porta":5930}` |
| GET | `/api/demo` | `{"catalogo": ..., "resumo": ...}` da demo |
| POST | `/api/analisar` | corpo `{"catalogo": {...}}` → resumo JSON |

## Testes

```console
make check   # go vet + testes + diff do gráfico + demo + exemplo
```

12 testes cobrindo o núcleo (maior lance, próximo sugerido, alertas de teto,
procedência ordenada, comissão/arremate, validações), demo e gráfico
determinísticos e o servidor (health/demo/POST/página).

## Privacidade

Tudo local: o servidor escuta só em `127.0.0.1:5930`, não faz chamadas de
rede, não tem telemetria nem dependências externas (só a biblioteca padrão
do Go). Seus registros de peças e lances nunca saem da sua máquina.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
