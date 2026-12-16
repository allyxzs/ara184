![Demonstração do ARA 184](assets/demo.gif)

# ARA 184 · Carro sem Mistério

![Logo](assets/logo.svg)

**Manutenção básica e sinais de alerta, sem achismo e sem sair da sua máquina.**

Família 1xx · Fundamentos & Aprendizado. Agente local e privado em Go (só
biblioteca padrão, zero dependências): você informa o odômetro, quando cada
serviço foi feito e os sinais que o carro anda dando — ele devolve o que
venceu, o que está chegando, quanto custa o urgente e o que cada sinal
significa, com gravidade honesta (inclusive **PARE**, quando é pare mesmo).

## O que ele faz

- **Manutenção por km**: cada item (óleo, correia, pastilhas, pneus…) ganha
  vencimento, folga em km, % do intervalo já rodado e status
  `VENCIDO` / `PRÓXIMO` (≤ 1.500 km) / `OK`, ordenado do mais urgente ao
  mais tranquilo.
- **Saúde do carro 0–100**: cai com itens vencidos/próximos e com a
  gravidade dos sinais observados.
- **Catálogo de sinais de alerta**: pedal de freio macio, luz do óleo,
  superaquecimento, fumaça azul/branca/preta, partida lenta, vibração,
  estalos ao virar, cheiro de gasolina, luz da injeção e mais — cada um com
  sistema, gravidade (`pare`/`urgente`/`agendar`/`observar`) e ação concreta.
- **Custo do urgente**: soma estimada do que já venceu + o que está próximo,
  para planejar a ida à oficina sem susto.
- **Painel de instrumentos** escuro premium com acento vermelho neon,
  medidores grandes, pílulas de navegação e cartões de vidro.

## Demonstração (saída real, determinística)

```text
ARA 184 · Carro sem Mistério — Hatch 1.0 2019 (fictício)
Odômetro: 68450 km · referência 2026-12-16 · saúde do carro: 48/100

Manutenção (mais urgente primeiro):
  [VENCIDO] Correia dentada        vence aos  60000 km · venceu há 8450 km  · uso 114.1% · ~R$ 1.400,00
  [PRÓXIMO] Óleo do motor          vence aos  68700 km · faltam 250 km      · uso 96.7% · ~R$ 320,00
  [OK     ] Pneus (rodízio)        vence aos  72000 km · faltam 3550 km     · uso 64.5% · ~R$ 80,00
  [OK     ] Filtro de ar           vence aos  75000 km · faltam 6550 km     · uso 56.3% · ~R$ 90,00
  [OK     ] Pastilhas de freio     vence aos  75000 km · faltam 6550 km     · uso 78.2% · ~R$ 450,00
  [OK     ] Velas de ignição       vence aos  80000 km · faltam 11550 km    · uso 71.1% · ~R$ 260,00
  [OK     ] Bateria 12V            vence aos  83000 km · faltam 14550 km    · uso 67.7% · ~R$ 520,00
  [OK     ] Fluido de freio        vence aos  90000 km · faltam 21550 km    · uso 46.1% · ~R$ 220,00

Sinais de alerta:
  (PARE · Freios) pedal de freio macio
      → Não rode: pedal macio pode ser ar ou vazamento no circuito hidráulico. Guincho/reboque e oficina antes de qualquer trajeto.
  (AGENDAR · Elétrica/partida) partida lenta de manhã
      → Teste bateria (12,4–12,7 V em repouso) e alternador (13,8–14,4 V ligado). Terminais sulfatados imitam bateria morta.

Resumo: 1 vencido(s), 1 próximo(s) · custo estimado do urgente: R$ 1.720,00
Próxima parada: Correia dentada já venceu há 8450 km — é a primeira parada.
Nota: intervalos e custos são estimativas de planejamento — confira o manual do seu carro; sinal "pare" é pare de verdade.
```

## Painel

![Print do painel](assets/print.png)

![Gráfico de uso dos intervalos](assets/grafico.svg)

## Como rodar

Pré-requisito: Go 1.22+.

```sh
./bin/ara184 demo                                   # análise fictícia
./bin/ara184 analisar exemplo/carro-exemplo.json    # seu carro (JSON)
./bin/ara184 grafico assets/grafico.svg             # gráfico determinístico
./bin/ara184 serve                                  # http://127.0.0.1:1840
./bin/ara184 --version
make check                                          # testes + gráfico byte a byte
```

O JSON de entrada traz `veiculo`, `km_atual`, `referencia`, `itens`
(`nome`, `ultimo_km`, `intervalo_km`, `custo_estimado`) e `sinais`
(textos livres, um por sinal). Veja `exemplo/carro-exemplo.json`.

## API local

| Rota | O que devolve |
|---|---|
| `GET /` | painel de instrumentos |
| `GET /api/health` | `{"ok":true,"agente":"ara184","porta":1840}` |
| `GET /api/demo` | relatório da demo em JSON |
| `POST /api/analisar` | relatório do JSON enviado |

## Testes

```sh
make test   # go vet + go test
```

Cobrem núcleo (vencido/próximo/ok, limiar, saúde, custo, catálogo de
sinais, erros de entrada), demo/gráfico determinísticos e servidor
(health, página, demo e POST).

## Privacidade e ressalva honesta

Tudo roda em `127.0.0.1:1840`, sem rede externa, sem CDN e sem telemetria;
seus dados não saem da máquina. Intervalos e custos são **estimativas de
planejamento** — o manual do seu carro manda, e diagnóstico de verdade quem
faz é mecânico com o carro na frente. Sinal marcado como **PARE** (freio,
temperatura, pressão do óleo) é para parar de verdade, não para "ver se
melhora".

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
